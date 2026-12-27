package p74

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p64"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, e4, e5, e6, e7, e8, L, e9, fa, fb, fc, Y, N, bd, Z, fd int32
	var fe, ff, fg, fh, fi, fj, ay, fk, v, e, az, l, n, f, w, x int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, o, C, bx, by, p, s, g, y, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, fl, fm, fn int32
	var q, t, h, z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, fo, fp, fq, r, u, i, A, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, fr int32
	var fs, ft, fu, fv, O, aa, P, cr, cs, aA, aB, ab, ac, ad, aC, j int32
	var aD, fw, ct, fx, fy, fz, fA, fB, cu, fC, fD, cv, aE, fE, fF, fG int32
	var fH, fI, fJ, fK, cw, fL, cx, fM, aF, fN, aG, aH, fO, cy, fP, fQ int32
	var fR, fS, fT, Q, fU, fV, fW, fX, fY, R, cz, cA, D, cB, fZ, f0 int32
	var f1, f2, f3, f4, f5, aI, f6, f7, cC, K, cD, f8, d, b, cE, cF int32
	var cG, f9, ga, gb, cH, aJ, gc, gd, ge, cI, gf, gg, aK, gh, cJ, cK int32
	var cL, cM, gi, gj, aL, gk, cN, cO, cP, cQ, gl, gm, aM, gn, cR, cS int32
	var cT, aN, gp, cU, cV, cW, cX, gq, gr, ae, gs, cY, cZ, c0, gt, c1 int32
	var c2, c3, c4, gu, gv, aO, gw, c5, c6, c7, af, gx, c8, c9, da, gy int32
	var db, dc, dd, de, gz, gA, S, gB, df, dg, dh, gC, di, dj, dk, gD int32
	var dl, dm, dn, do, gE, gF, B, dp, dq, E, ag, ah, ai, gG, aj, gH int32
	var dr, ak, al, gI, ds, gJ, gK, am, gL, dt, du, dv, an, gM, gN, dw int32
	var dx, dy, gO, T, gP, gQ, gR, gS, gT, gU, gV, gW, dz, gX, gY, gZ int32
	var g0, g1, g2, g3, dA, g4, g5, g6, g7, g8, g9, ha, dB, hb, hc, aP int32
	var aQ, hd, dC, he, hf, hg, hh, hi, aR, hj, hk, hl, dD, ao, aS, hm int32
	var hn, ho, hp, hq, hr, hs, dE, ht, hu, dF, hv, aT, hw, dG, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, aU, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, dH, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, dI int32
	var h2, h3, dJ, dK, dL, dM, h4, h5, h6, h7, h8, h9, U, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, dN, il, im, in, io, ip, dO, iq, aV int32
	var ir, is, it, iu, aW, aX, aY, iv, aZ, iw, ix, iy, iz, iA, V, iB int32
	var iC, iD, iE, iF, F, a0, H, dP, ap, iG, iH, iI, iJ, iK, iL, iM int32
	var a1, iN, aq, iO, ar, iP, dQ, as, at, iQ, dR, iR, iS, au, iT, dS int32
	var a2, dT, dU, iU, dV, dW, dX, dY, iV, dZ, iW, iX, d0, d1, d2, d3 int32
	var iY, iZ, i0, i1, i2, i3, W, i4, i5, i6, d4, i7, i8, k, I, i9 int32
	var d5, d6, ja, d7, d8, jb, av, jc, J, jd, a3, d9, ea, eb, ec, ed int32
	var a4, ee, ef, eg, a5, eh, je, a6, a7, ei, jf, jg, jh, a8, ej, ji int32
	var jj, ek, el, em, en, jk, jl, jm, jn, jo, jp, X, jq, jr, js int32
	var jt, eo, a9, aw, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, ju, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, ba, ax, bb int64
	var jv, e3, bc int64
	_, _ = hx, jc
	G = 0
	e4 = m.G1
	if e4 == 2 {
		goto t
	}
	Y = l0
	N = l1
	bd = G
	Z = G
	eo = 0
u:
	fd = m.G1
	if fd == 2 {
		goto v
	}
	ay = G
w:
	fk = m.G1
	if fk == 0 {
		goto x
	}
	ad = Y
	aC = N
	j = bd
	aD = Z
	bb = eo
y:
	fw = m.G1
	ct = 0
	if base.B2i32(fw == ct)|base.B2i32(ay == ct) != 0 {
		goto z
	}
A:
	ip = m.G1
	if ip == 0 {
		goto B
	}
	aV = ad
C:
	ir = m.G1
	if ir == 0 {
		goto D
	}
	aW = aV
	aX = aC
	aY = aD
E:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ay == 1) != 0 {
		goto F
	}
i:
	i8 = m.G1
	if i8 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(L)))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jt = *(*int64)(unsafe.Add(a, uint32(L)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(L)+20))
	Y = e9
	N = fa
	bd = fb
	Z = fc
	eo = jt
	goto u
j:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = en
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = em
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 24
	m.StepsLeft = c
	return 0
v:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	ay = fj
	goto w
x:
	v = m.G0
	e = v + -64
	m.G0 = e
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Y + N
	if N <= 0 {
		ab = N
		ac = Z
		ax = a9
		goto g
	}
	az = Z
	aw = a9
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = v + -16
	n = v + -32
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(w) <= uint32(f) {
		o = 0
		goto d
	}
	x = 1
	be = f + x
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	bf = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ep = base.I64_extend_i32_u(bf & 127)
	*(*int64)(unsafe.Add(a, uint32(n))) = ep
	if 0 <= bf {
		o = x
		goto d
	}
	if uint32(w) <= uint32(be) {
		goto I
	}
	bg = f + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	bh = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	eq = base.I64_extend_i32_u(bh&127)<<7 | ep
	*(*int64)(unsafe.Add(a, uint32(n))) = eq
	if 0 <= bh {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bg) {
		goto J
	}
	bi = f + 3
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	er = base.I64_extend_i32_u(bj&127)<<14 | eq
	*(*int64)(unsafe.Add(a, uint32(n))) = er
	if 0 <= bj {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bi) {
		goto K
	}
	bk = f + 4
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	es = base.I64_extend_i32_u(bl&127)<<21 | er
	*(*int64)(unsafe.Add(a, uint32(n))) = es
	if 0 <= bl {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bk) {
		goto L
	}
	bm = f + 5
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	et = base.I64_extend_i32_u(bn&127)<<28 | es
	*(*int64)(unsafe.Add(a, uint32(n))) = et
	if 0 <= bn {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bm) {
		goto M
	}
	bo = f + 6
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	eu = base.I64_extend_i32_u(bp&127)<<35 | et
	*(*int64)(unsafe.Add(a, uint32(n))) = eu
	if 0 <= bp {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bo) {
		goto N
	}
	bq = f + 7
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	br = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ev = base.I64_extend_i32_u(br&127)<<42 | eu
	*(*int64)(unsafe.Add(a, uint32(n))) = ev
	if 0 <= br {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bq) {
		goto O
	}
	bs = f + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ew = base.I64_extend_i32_u(bt&127)<<49 | ev
	*(*int64)(unsafe.Add(a, uint32(n))) = ew
	if 0 <= bt {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bs) {
		goto P
	}
	bu = f + 9
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	ex = base.I64_extend_i32_u(bv&127)<<56 | ew
	*(*int64)(unsafe.Add(a, uint32(n))) = ex
	if 0 <= bv {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bu) {
		o = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 10
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bw)<<63 | ex
	o = base.B2i32(0 <= bw)
d:
	C = o
f:
	if C == 0 {
		ab = n
		ac = az
		ax = aw
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bx = base.I32_wrap_i64(ey) & 7
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bx
	by = base.I32_wrap_i64(int64(uint64(ey) >> 3))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = by
	if by == 1 {
		goto Q
	}
	switch bx {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	case 5:
		goto U
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+52))
	O = fv
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = O
	aa = O
V:
	P = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cr = base.B2i32(uint32(aa) <= uint32(P))
	if uint32(aa) <= uint32(P) {
		cs = aa
		aA = P
		aB = cr
		ba = aw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	ab = P
	ac = cr
	ax = aw
g:
	ad = v + -32
	aC = ab
	j = e
	aD = ac
	bb = ax
	goto y
W:
	ab = aA
	ac = aB
	ax = ba
	goto g
I:
	C = 0
	goto f
J:
	C = 0
	goto f
K:
	C = 0
	goto f
L:
	C = 0
	goto f
M:
	C = 0
	goto f
N:
	C = 0
	goto f
O:
	C = 0
	goto f
P:
	C = 0
	goto f
k:
	if uint32(cs) < uint32(aA) {
		az = aB
		aw = ba
		goto H
	}
	goto W
Q:
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ez
	p = v + -16
	s = v + -32
	*(*int64)(unsafe.Add(a, uint32(s))) = ez
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(y) <= uint32(g) {
		goto a
	}
	bz = g + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	bA = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	eA = base.I64_extend_i32_u(bA & 127)
	*(*int64)(unsafe.Add(a, uint32(s))) = eA
	if 0 <= bA {
		goto a
	}
	if uint32(y) <= uint32(bz) {
		goto a
	}
	bB = g + 2
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	bC = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	eB = base.I64_extend_i32_u(bC&127)<<7 | eA
	*(*int64)(unsafe.Add(a, uint32(s))) = eB
	if 0 <= bC {
		goto a
	}
	if uint32(y) <= uint32(bB) {
		goto a
	}
	bD = g + 3
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	bE = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	eC = base.I64_extend_i32_u(bE&127)<<14 | eB
	*(*int64)(unsafe.Add(a, uint32(s))) = eC
	if 0 <= bE {
		goto a
	}
	if uint32(y) <= uint32(bD) {
		goto a
	}
	bF = g + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	eD = base.I64_extend_i32_u(bG&127)<<21 | eC
	*(*int64)(unsafe.Add(a, uint32(s))) = eD
	if 0 <= bG {
		goto a
	}
	if uint32(y) <= uint32(bF) {
		goto a
	}
	bH = g + 5
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	eE = base.I64_extend_i32_u(bI&127)<<28 | eD
	*(*int64)(unsafe.Add(a, uint32(s))) = eE
	if 0 <= bI {
		goto a
	}
	if uint32(y) <= uint32(bH) {
		goto a
	}
	bJ = g + 6
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	eF = base.I64_extend_i32_u(bK&127)<<35 | eE
	*(*int64)(unsafe.Add(a, uint32(s))) = eF
	if 0 <= bK {
		goto a
	}
	if uint32(y) <= uint32(bJ) {
		goto a
	}
	bL = g + 7
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	eG = base.I64_extend_i32_u(bM&127)<<42 | eF
	*(*int64)(unsafe.Add(a, uint32(s))) = eG
	if 0 <= bM {
		goto a
	}
	if uint32(y) <= uint32(bL) {
		goto a
	}
	bN = g + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	eH = base.I64_extend_i32_u(bO&127)<<49 | eG
	*(*int64)(unsafe.Add(a, uint32(s))) = eH
	if 0 <= bO {
		goto a
	}
	if uint32(y) <= uint32(bN) {
		goto a
	}
	bP = g + 9
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	eI = base.I64_extend_i32_u(bQ&127)<<56 | eH
	*(*int64)(unsafe.Add(a, uint32(s))) = eI
	if 0 <= bQ {
		goto a
	}
	if uint32(y) <= uint32(bP) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 10
	fl = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(fl)<<63 | eI
a:
	ju = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cs = fn
	aA = fm
	aB = az
	ba = ju
	goto k
U:
	fu = *(*int32)(unsafe.Add(a, uint32(e)+48))
	O = fu + 4
	goto h
T:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eT
	r = v + -16
	u = v + -32
	*(*int64)(unsafe.Add(a, uint32(u))) = eT
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(A) <= uint32(i) {
		goto b
	}
	b9 = i + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	eU = base.I64_extend_i32_u(ca & 127)
	*(*int64)(unsafe.Add(a, uint32(u))) = eU
	if 0 <= ca {
		goto b
	}
	if uint32(A) <= uint32(b9) {
		goto b
	}
	cb = i + 2
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	eV = base.I64_extend_i32_u(cc&127)<<7 | eU
	*(*int64)(unsafe.Add(a, uint32(u))) = eV
	if 0 <= cc {
		goto b
	}
	if uint32(A) <= uint32(cb) {
		goto b
	}
	cd = i + 3
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	ce = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	eW = base.I64_extend_i32_u(ce&127)<<14 | eV
	*(*int64)(unsafe.Add(a, uint32(u))) = eW
	if 0 <= ce {
		goto b
	}
	if uint32(A) <= uint32(cd) {
		goto b
	}
	cf = i + 4
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	cg = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	eX = base.I64_extend_i32_u(cg&127)<<21 | eW
	*(*int64)(unsafe.Add(a, uint32(u))) = eX
	if 0 <= cg {
		goto b
	}
	if uint32(A) <= uint32(cf) {
		goto b
	}
	ch = i + 5
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	ci = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	eY = base.I64_extend_i32_u(ci&127)<<28 | eX
	*(*int64)(unsafe.Add(a, uint32(u))) = eY
	if 0 <= ci {
		goto b
	}
	if uint32(A) <= uint32(ch) {
		goto b
	}
	cj = i + 6
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	ck = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	eZ = base.I64_extend_i32_u(ck&127)<<35 | eY
	*(*int64)(unsafe.Add(a, uint32(u))) = eZ
	if 0 <= ck {
		goto b
	}
	if uint32(A) <= uint32(cj) {
		goto b
	}
	cl = i + 7
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	cm = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	e0 = base.I64_extend_i32_u(cm&127)<<42 | eZ
	*(*int64)(unsafe.Add(a, uint32(u))) = e0
	if 0 <= cm {
		goto b
	}
	if uint32(A) <= uint32(cl) {
		goto b
	}
	cn = i + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	co = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	e1 = base.I64_extend_i32_u(co&127)<<49 | e0
	*(*int64)(unsafe.Add(a, uint32(u))) = e1
	if 0 <= co {
		goto b
	}
	if uint32(A) <= uint32(cn) {
		goto b
	}
	cp = i + 9
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	cq = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	e2 = base.I64_extend_i32_u(cq&127)<<56 | e1
	*(*int64)(unsafe.Add(a, uint32(u))) = e2
	if 0 <= cq {
		goto b
	}
	if uint32(A) <= uint32(cp) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = i + 10
	fr = int32(*(*int8)(unsafe.Add(a, uint32(i)+9)))
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(fr)<<63 | e2
b:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+32))
	O = fs + ft
	goto h
S:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	O = fq + 8
	goto h
R:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eJ
	q = v + -16
	t = v + -32
	*(*int64)(unsafe.Add(a, uint32(t))) = eJ
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(z) <= uint32(h) {
		goto c
	}
	bR = h + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	bS = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	eK = base.I64_extend_i32_u(bS & 127)
	*(*int64)(unsafe.Add(a, uint32(t))) = eK
	if 0 <= bS {
		goto c
	}
	if uint32(z) <= uint32(bR) {
		goto c
	}
	bT = h + 2
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	bU = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	eL = base.I64_extend_i32_u(bU&127)<<7 | eK
	*(*int64)(unsafe.Add(a, uint32(t))) = eL
	if 0 <= bU {
		goto c
	}
	if uint32(z) <= uint32(bT) {
		goto c
	}
	bV = h + 3
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	eM = base.I64_extend_i32_u(bW&127)<<14 | eL
	*(*int64)(unsafe.Add(a, uint32(t))) = eM
	if 0 <= bW {
		goto c
	}
	if uint32(z) <= uint32(bV) {
		goto c
	}
	bX = h + 4
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	bY = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	eN = base.I64_extend_i32_u(bY&127)<<21 | eM
	*(*int64)(unsafe.Add(a, uint32(t))) = eN
	if 0 <= bY {
		goto c
	}
	if uint32(z) <= uint32(bX) {
		goto c
	}
	bZ = h + 5
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	eO = base.I64_extend_i32_u(b0&127)<<28 | eN
	*(*int64)(unsafe.Add(a, uint32(t))) = eO
	if 0 <= b0 {
		goto c
	}
	if uint32(z) <= uint32(bZ) {
		goto c
	}
	b1 = h + 6
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	eP = base.I64_extend_i32_u(b2&127)<<35 | eO
	*(*int64)(unsafe.Add(a, uint32(t))) = eP
	if 0 <= b2 {
		goto c
	}
	if uint32(z) <= uint32(b1) {
		goto c
	}
	b3 = h + 7
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	eQ = base.I64_extend_i32_u(b4&127)<<42 | eP
	*(*int64)(unsafe.Add(a, uint32(t))) = eQ
	if 0 <= b4 {
		goto c
	}
	if uint32(z) <= uint32(b3) {
		goto c
	}
	b5 = h + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	eR = base.I64_extend_i32_u(b6&127)<<49 | eQ
	*(*int64)(unsafe.Add(a, uint32(t))) = eR
	if 0 <= b6 {
		goto c
	}
	if uint32(z) <= uint32(b5) {
		goto c
	}
	b7 = h + 9
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	eS = base.I64_extend_i32_u(b8&127)<<56 | eR
	*(*int64)(unsafe.Add(a, uint32(t))) = eS
	if 0 <= b8 {
		goto c
	}
	if uint32(z) <= uint32(b7) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 10
	fo = int32(*(*int8)(unsafe.Add(a, uint32(h)+9)))
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(fo)<<63 | eS
c:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aa = fp
	goto V
z:
	fx = m.G1
	if fx == 2 {
		goto X
	}
	cv = G
	aE = ad
Y:
	fE = m.G1
	if fE == 2 {
		goto Z
	}
	cw = G
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	aH = cv
ac:
	fO = m.G1
	cy = 0
	if base.B2i32(fO == cy)|base.B2i32(cw == cy) != 0 {
		goto ad
	}
l:
	io = m.G1
	if io == 1 {
		ek = ad
		el = aC
		em = aD
		en = 0
		goto j
	}
	goto A
X:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cu)))
	fD = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = fD
	aE = fC
	goto Y
ae:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aE
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = aH
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 8
	goto l
Z:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cw = fK
	goto aa
ab:
	cx = -1
	if bb != 1 {
		aG = cx
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	if fM == 0 {
		aG = cx
		goto m
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	m.StepsLeft = c - 1
	fN = Fn9546(m, 5, aF, aF)
	a = m.M
	c = m.StepsLeft
	aG = fN
m:
	aH = aG
	goto ac
ad:
	fP = m.G1
	if fP == 2 {
		goto af
	}
	R = aH
	cz = G
	cA = 0
	D = aE
	cB = G
ag:
	fZ = m.G1
	if fZ == 2 {
		goto ah
	}
	aI = G
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	E = R
	ag = cz
	ah = cA
	ai = cB
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	aj = ah
am:
	gH = m.G1
	if gH == 0 {
		goto an
	}
	ak = ag
	al = aj
ao:
	gI = m.G1
	ds = 0
	if base.B2i32(gI == ds)|base.B2i32(aI == ds) != 0 {
		goto ap
	}
	am = al
aq:
	gL = m.G1
	if gL == 0 {
		goto ar
	}
	dt = D
as:
	du = ak
	dv = am
	an = dt
at:
	gM = m.G1
	if gM == 0 {
		goto au
	}
	dw = du
	dx = dv
	dy = an
av:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(aI == 1) != 0 {
		goto aw
	}
ax:
	h3 = m.G1
	if h3 == 0 {
		goto ay
	}
n:
	id = m.G1
	if id == 1 {
		goto ae
	}
	goto l
af:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 20
	fT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = fX
	cz = fW
	cA = fY
	D = fU
	cB = fV
	goto ag
o:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dM
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = dJ
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 20
	goto n
ah:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aI = f5
	goto ai
aj:
	f7 = m.G0
	cC = 16
	K = f7 - cC
	m.G0 = K
	cD = K + cC
	if R < 0 {
		goto az
	}
	d = R
	b = K + 5
aA:
	cE = cD - b
	if cE <= 9 {
		goto aB
	}
aC:
	if uint32(d) <= 999999 {
		goto aD
	}
	if uint32(d) <= 99999999 {
		goto aE
	}
	aO = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto aF
	}
	S = 1
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gB)
	df = d - aO*100000000
	dg = 1000000
	dh = base.I32_div_u_s(df, dg)
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gC)
	di = df - dh*dg
	dj = 10000
	dk = base.I32_div_u_s(di, dj)
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gD)
	dl = di - dk*dj
	dm = 65535
	dn = 100
	do = base.I32_div_u_s(dl&dm, dn)
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(do<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(gE)
	gF = int32(*(*uint16)(unsafe.Add(a, uint32((dl-do*dn)&dm<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(gF)
	B = b + 10
e:
	dp = B
aG:
	dq = dp - (K + 5)
	E = dq
	ag = b
	ah = base.B2i32(2147483639 <= uint32(dq))
	ai = K
	goto ak
az:
	f8 = 45
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(f8)
	d = 0 - R
	b = K + 6
	goto aA
aB:
	cF = 1
	cG = int32(uint32((32-base.I32_clz(d|cF))*1233) >> 12)
	f9 = *(*int32)(unsafe.Add(a, uint32(cG<<2)+uint32(_consts[2])))
	if cE < cG-base.B2i32(uint32(d) < uint32(f9))+cF {
		dp = cD
		goto aG
	}
	goto aC
aD:
	if uint32(d) <= 9999 {
		goto aH
	}
	aK = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto aI
	}
	aL = 1
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gk)
	cN = d - aK*10000
	cO = 65535
	cP = 100
	cQ = base.I32_div_u_s(cN&cO, cP)
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gl)
	gm = int32(*(*uint16)(unsafe.Add(a, uint32((cN-cQ*cP)&cO<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gm)
	B = b + 6
	goto e
aH:
	if uint32(d) <= 99 {
		goto aJ
	}
	cH = d & 65535
	aJ = base.I32_div_u_s(cH, int32(100))
	if uint32(d) <= 999 {
		goto aK
	}
	cI = 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(cI)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gf)
	gg = int32(*(*uint16)(unsafe.Add(a, uint32((d-aJ*100)&65535<<(uint(cI)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gg)
	B = b + 4
	goto e
aJ:
	if !(uint32(d) <= 9) {
		gb = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gb)
		B = b + 2
		goto e
	}
	ga = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ga)
	B = b + 1
	goto e
aK:
	gc = aJ | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gc)
	gd = base.I32_rem_u_s(cH, int32(100))
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gd<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ge)
	B = b + 3
	goto e
aI:
	gh = aK | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gh)
	cJ = base.I32_rem_u_s(d, int32(10000))
	cK = 100
	cL = base.I32_div_u_s(cJ, cK)
	cM = 1
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<(uint(cM)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gi)
	gj = int32(*(*uint16)(unsafe.Add(a, uint32((cJ-cL*cK)&65535<<(uint(cM)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gj)
	B = b + 5
	goto e
aE:
	aM = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		ae = 1
		gs = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gs)
		cY = d - aM*1000000
		cZ = 10000
		c0 = base.I32_div_u_s(cY, cZ)
		gt = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gt)
		c1 = cY - c0*cZ
		c2 = 65535
		c3 = 100
		c4 = base.I32_div_u_s(c1&c2, c3)
		gu = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gu)
		gv = int32(*(*uint16)(unsafe.Add(a, uint32((c1-c4*c3)&c2<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(gv)
		B = b + 8
		goto e
	}
	gn = aM + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gn)
	cR = base.I32_rem_u_s(d, int32(1000000))
	cS = 10000
	cT = base.I32_div_u_s(cR, cS)
	aN = 1
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gp)
	cU = cR - cT*cS
	cV = 65535
	cW = 100
	cX = base.I32_div_u_s(cU&cV, cW)
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cX<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gq)
	gr = int32(*(*uint16)(unsafe.Add(a, uint32((cU-cX*cW)&cV<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(gr)
	B = b + 7
	goto e
aF:
	gw = aO | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gw)
	c5 = base.I32_rem_u_s(d, int32(100000000))
	c6 = 1000000
	c7 = base.I32_div_u_s(c5, c6)
	af = 1
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gx)
	c8 = c5 - c7*c6
	c9 = 10000
	da = base.I32_div_u_s(c8, c9)
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(da<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gy)
	db = c8 - da*c9
	dc = 65535
	dd = 100
	de = base.I32_div_u_s(db&dc, dd)
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(de<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(gz)
	gA = int32(*(*uint16)(unsafe.Add(a, uint32((db-de*dd)&dc<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(gA)
	B = b + 9
	goto e
al:
	if ah != 0 {
		dw = ag
		dx = ah
		dy = D
		goto av
	}
	aj = base.B2i32(10 < uint32(E))
	goto am
an:
	if aj != 0 {
		dr = E & 2147483640
		ak = dr
		al = dr + 8
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(E)
	du = ag
	dv = aj
	an = D
	goto at
ap:
	m.StepsLeft = c - 1
	gJ = Fn9569(m, al)
	a = m.M
	c = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		dJ = ak
		dK = al
		dL = D
		dM = 0
		goto o
	}
	am = gJ
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ak - 2147483640
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	dt = am
	goto as
au:
	if E != 0 {
		goto aL
	}
aM:
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(E+an))) = uint8(gN)
	m.G0 = ai + 16
	goto n
aL:
	base.MemoryCopy(m, an, ai+5, E)
	goto aM
aw:
	T = 0
	gP = m.G1
	gQ = m.G1
	if gQ == 2 {
		goto aN
	}
	dz = 0
aO:
	if base.B2i32(gP == T)|base.B2i32(dz == 0) != 0 {
		goto aP
	}
aQ:
	hW = m.G1
	if hW == 0 {
		goto aR
	}
aS:
	dI = 1
	h2 = m.G1
	if h2 == dI {
		dJ = dw
		dK = dx
		dL = dy
		dM = dI
		goto o
	}
	goto ax
aT:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	goto aS
aN:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	dz = gW
	goto aO
aP:
	gX = m.G1
	if gX == 2 {
		goto aU
	}
	dA = T
aV:
	g4 = m.G1
	if g4 == 2 {
		goto aW
	}
	dB = T
aX:
	hb = m.G1
	if hb == 0 {
		goto aY
	}
	aQ = dA
aZ:
	hd = m.G1
	dC = 0
	if base.B2i32(hd == dC)|base.B2i32(dB == dC) != 0 {
		goto a0
	}
a1:
	hK = m.G1
	if hK == 0 {
		goto a2
	}
a3:
	hV = m.G1
	if hV == 1 {
		goto aT
	}
	goto aQ
aU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	dA = g3
	goto aV
a4:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + dH
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = aQ
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + dH
	goto a3
aW:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dB = ha
	goto aX
aY:
	hc = m.G0
	aP = hc - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = 16858435
	aQ = aP
	goto aZ
a0:
	he = m.G1
	if he == 2 {
		goto a5
	}
	dD = T
	ao = aQ
	aS = 16978796
a6:
	hm = m.G1
	if hm == 2 {
		goto a7
	}
	dE = T
a8:
	ht = m.G1
	if ht == 0 {
		goto a9
	}
	aT = dD
ba:
	hw = m.G1
	dG = 0
	if base.B2i32(hw == dG)|base.B2i32(dE == dG) != 0 {
		goto bb
	}
bc:
	hz = m.G1
	if hz == 0 {
		goto bd
	}
be:
	hJ = m.G1
	if hJ == 1 {
		goto a4
	}
	goto a1
a5:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aR)))
	hk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dD = hl
	ao = hk
	aS = hj
	goto a6
bf:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	goto be
a7:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	dE = hs
	goto a8
a9:
	hu = m.G0
	dF = hu - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ao
	hv = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = hv
	goto ba
bb:
	m.StepsLeft = c - 1
	hx = Fn9564(m, aT, aS, ao)
	a = m.M
	c = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dO
	iq = int32(*(*int8)(unsafe.Add(a, uint32(j)+43)))
	aV = base.B2i32(iq < dO)
	goto C
D:
	if aV != 0 {
		it = *(*int32)(unsafe.Add(a, uint32(j)+32))
		iu = *(*int32)(unsafe.Add(a, uint32(j)+36))
		aW = j + 8
		aX = it
		aY = iu
		goto E
	}
	is = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = is
	jv = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = jv
	goto i
F:
	aZ = 0
	iw = m.G1
	if iw == 2 {
		goto bg
	}
	F = aW
	a0 = aX
	H = aY
	dP = aZ
	ap = aZ
bh:
	iG = m.G1
	if iG == 2 {
		goto bi
	}
	a1 = aZ
bj:
	iN = m.G1
	if iN != 0 {
		goto bk
	}
	aq = base.B2i32(2147483639 <= uint32(H))
bl:
	iO = m.G1
	if iO == 0 {
		goto bm
	}
	ar = aq
bn:
	iP = m.G1
	if iP == 0 {
		goto bo
	}
	as = ar
	at = ap
bp:
	iQ = m.G1
	dR = 0
	if base.B2i32(iQ == dR)|base.B2i32(a1 == dR) != 0 {
		goto bq
	}
	au = as
br:
	iT = m.G1
	if iT == 0 {
		goto bs
	}
	dS = F
bt:
	a2 = dS
	dT = au
	dU = at
bu:
	iU = m.G1
	if iU == 0 {
		goto bv
	}
	dW = a2
	dX = dT
	dY = dU
bw:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(a1 == 1) != 0 {
		goto bx
	}
by:
	iX = m.G1
	if iX == 0 {
		goto bz
	}
p:
	d4 = 1
	i7 = m.G1
	if i7 == d4 {
		ek = aW
		el = aX
		em = aY
		en = d4
		goto j
	}
	goto i
bg:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	iC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	F = iB
	a0 = iF
	H = iC
	dP = iD
	ap = iE
	goto bh
q:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = d3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = d2
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 20
	goto p
bi:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	a1 = iM
	goto bj
bk:
	aq = dP
	goto bl
bm:
	if aq != 0 {
		dW = F
		dX = aq
		dY = ap
		goto bw
	}
	ar = base.B2i32(10 < uint32(H))
	goto bn
bo:
	if ar != 0 {
		dQ = H & 2147483640
		as = dQ + 8
		at = dQ
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(F)+11)) = uint8(H)
	a2 = F
	dT = ar
	dU = ap
	goto bu
bq:
	m.StepsLeft = c - 1
	iR = Fn9569(m, as)
	a = m.M
	c = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		d0 = F
		d1 = as
		d2 = at
		d3 = 0
		goto q
	}
	au = iR
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at - 2147483640
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	dS = au
	goto bt
bv:
	dV = H + 1
	if dV != 0 {
		goto bA
	}
bB:
	goto p
bA:
	base.MemoryCopy(m, a2, a0, dV)
	goto bB
bx:
	m.StepsLeft = c - 1
	Fn43(m)
	a = m.M
	c = m.StepsLeft
	dZ = 1
	iW = m.G1
	if iW == dZ {
		d0 = dW
		d1 = dX
		d2 = dY
		d3 = dZ
		goto q
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k = j + 20
	I = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if d5 < 0 {
		goto bC
	}
	d6 = d5
bD:
	if d6 != 0 {
		goto bE
	}
bF:
	jg = int32(*(*int8)(unsafe.Add(a, uint32(j)+19)))
	if jg < 0 {
		goto bG
	}
bH:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ej == 0 {
		goto bI
	}
	bc = base.I64_extend_i32_u(ej) | base.I64_extend_i32_u(a8)<<32
r:
	ji = int32(*(*int8)(unsafe.Add(a, uint32(j)+43)))
	if ji < 0 {
		goto bJ
	}
bK:
	m.G0 = j - -64
	m.StepsLeft = c
	return bc
bC:
	d6 = i9
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn41(m, k, 10)
	a = m.M
	c = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if d7 < 0 {
		goto bL
	}
	d8 = d7
bM:
	m.StepsLeft = c - 1
	Fn41(m, k, base.I64_extend_i32_u(d8))
	a = m.M
	c = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	av = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	jc = base.B2i32(av < 0)
	if av < 0 {
		goto bN
	}
	J = av
bO:
	jd = *(*int32)(unsafe.Add(a, uint32(I)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a3 != 0 {
		goto bP
	}
	eg = 128
	if J <= eg {
		goto bQ
	}
	a5 = J
bR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	m.StepsLeft = c - 1
	eh = Fn9751(m, a5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	je = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = eh
	a7 = je
s:
	if J != 0 {
		goto bS
	}
bT:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = jf + J
	goto bF
bL:
	d8 = ja
	goto bM
bN:
	J = jb
	goto bO
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ea+J <= d9 {
		a6 = a3
		a7 = ea
		goto s
	}
	eb = a3
	ec = d9
bU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ed = ec << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ed
	m.StepsLeft = c - 1
	a4 = Fn9754(m, eb, ed)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	ee = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ee < ef+J {
		eb = a4
		ec = ee
		goto bU
	}
	a6 = a4
	a7 = ef
	goto s
bQ:
	a5 = eg
	goto bR
bS:
	if av < 0 {
		goto bV
	}
	ei = I
bW:
	base.MemoryCopy(m, a6+a7, ei, J)
	goto bT
bV:
	ei = jd
	goto bW
bG:
	jh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = c - 1
	Fn9752(m, jh)
	a = m.M
	c = m.StepsLeft
	goto bH
bI:
	e3 = 0
	if a8 == 0 {
		bc = e3
		goto r
	}
	m.StepsLeft = c - 1
	Fn9752(m, a8)
	a = m.M
	c = m.StepsLeft
	bc = e3
	goto r
bJ:
	jj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = c - 1
	Fn9752(m, jj)
	a = m.M
	c = m.StepsLeft
	goto bK
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, fN, fO, fP, fQ, fR, G, fS, fT, fU, fV, fW, fX, fY, fZ, H int32
	var z, dK, b5, aP, dL, C, D, f0, f1, f2, f3, f4, f5, f6, c, f7 int32
	var f8, dM, aQ, A, f9, ga, gb, dN, b6, dO, gc, gd, aj, ak, ge, gf int32
	var dP, b7, gg, gh, gi, gj, gk, dQ, gl, gm, X, dR, gn, gp, gq, gr int32
	var gs, gt, gu, b8, gv, dS, aR, dT, gw, aS, gx, dU, gy, gz, b9, gA int32
	var al, dV, gB, gC, ca, gD, gE, dW, gF, dX, gG, dY, dZ, d0, gH, gI int32
	var gJ, gK, gL, gM, d1, gN, gO, gP, cb, gQ, aT, gR, d2, E, N, gS int32
	var cc, gT, d3, gU, am, O, P, gV, cd, gW, gX, gY, gZ, g0, aU, g1 int32
	var g2, g3, g4, aV, d4, aW, d5, g5, g6, g7, g8, g9, ha, hb, ce, hc int32
	var hd, cf, Q, cg, he, d6, d7, hf, hg, ch, hh, ci, hi, hj, aX, aY int32
	var hk, hl, cj, hm, d8, hn, ho, hp, d9, ck, hq, ea, eb, ec, hr, hs int32
	var ht, hu, hv, hw, aZ, hx, hy, hz, ed, ee, hA, Y, hB, hC, hD, Z int32
	var hE, hF, a0, ef, aa, an, ao, ap, hG, eg, hH, hI, a1, eh, cl, cm int32
	var cn, hJ, hK, co, ei, ej, cp, cq, ek, a2, hL, el, hM, a3, cr, hN int32
	var hO, hP, a4, a5, a6, a7, a8, hQ, hR, hS, hT, hU, hV, hW, hX, a9 int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, em, en, h6, h7, eo, h8, h9, ia int32
	var ib, ic, id, ep, ie, ig, ih, ii, ij, eq, ik, cs, il, er, ct, cu int32
	var cv, ba, im, cw, in, cx, io, ip, iq, ir, is, bb, it, iu, iv, iw int32
	var bc, es, bd, et, ix, iy, iz, iA, iB, iC, iD, cy, iE, iF, cz, R int32
	var cA, iG, eu, ev, iH, iI, cB, iJ, cC, iK, iL, be, bf, iM, iN, cD int32
	var iO, ew, iP, iQ, iR, ex, cE, iS, ey, ez, eA, iT, iU, iV, iW, iX int32
	var iY, bg, iZ, i0, i1, eB, i2, eC, cF, cG, cH, cI, cJ, bh, eD, aq int32
	var l, r, cK, ar, i3, bi, i4, i5, i6, eE, i7, bj, bk, i8, i9, ja int32
	var I, cL, jb, n, jc, jd, cM, cN, bl, eF, as, at, eG, eH, eI, eJ int32
	var eK, cO, cP, cQ, je, jf, jg, cR, jh, cS, F, au, J, ji, cT, jj int32
	var av, eL, cU, cV, cW, jk, jl, jm, eM, cX, jn, eN, jo, cY, jp, ab int32
	var p, jq, aw, jr, js, jt, ju, jv, ax, jw, jx, jy, jz, jA, ac, eO int32
	var cZ, eP, ad, jB, jC, jD, jE, jF, jG, jH, ay, jI, jJ, eQ, eR, bm int32
	var S, jK, eS, jL, jM, q, jN, ae, jO, jP, eT, eU, c0, az, aA, jQ int32
	var bn, c1, c2, jR, eV, jS, jT, eW, jU, jV, c3, jW, eX, jX, c4, eY int32
	var eZ, jY, jZ, j0, bo, bp, bq, j1, j2, j3, br, bs, bt, bu, bv, j4 int32
	var j5, j6, j7, j8, j9, aB, ka, kb, kc, e0, kd, s, ke, kf, e1, e2 int32
	var c5, bw, af, kg, aC, e3, c6, c7, c8, kh, ki, kj, e4, c9, kk, e5 int32
	var kl, K, T, km, kn, ko, kp, kq, aD, kr, e6, e7, da, db, e8, ks int32
	var dc, dd, de, kt, ku, kv, df, kw, t, bx, by, x, o, u, kx, ky int32
	var e9, bz, B, kz, U, kA, kB, kC, kD, dg, kE, bA, kF, dh, kG, kH int32
	var kI, kJ, kK, aE, kL, kM, kN, kO, kP, bB, bC, aF, fa, fb, kQ, kR int32
	var kS, kT, kU, kV, kW, aG, kX, kY, fc, aH, aI, kZ, k0, k1, fd, di int32
	var bD, dj, k2, fe, k3, k4, aJ, V, ff, k5, k6, bE, k7, k8, fg, k9 int32
	var bF, la, lb, bG, bH, lc, ld, le, lf, fh, fi, bI, lg, lh, li, fj int32
	var fk, lj, bJ, bK, bL, bM, bN, lk, ll, lm, ln, lo, lp, aK, lq, lr int32
	var ls, fl, lt, dk, lu, fm, ag, lv, lw, bO, lx, dl, ly, lz, lA, lB int32
	var lC, dm, lD, lE, lF, y, fn, fo, lG, lH, lI, lJ, lK, lL, lM, fp int32
	var lN, lO, fq, dn, aL, lP, lQ, fr, fs, ft, lR, lS, bP, lT, fu, fv int32
	var lU, lV, fw, lW, fx, bQ, lX, lY, lZ, l3, l4, l5, l6, do, l7, l8 int32
	var l9, fy, ma, aM, mb, mc, bR, md, me, mf, dp, mg, mh, dq, dr, bS int32
	var mi, mj, mk, ds, ml, bT, bU, ah, v, mm, mn, mo, ai, mp, dt, mq int32
	var fz, mr, ms, fA, aN, bV, mt, fB, du, mu, fC, dv, bW, dw, mv, mw int32
	var mx, bX, dx, my, mz, mA, dy, mB, dz, dA, dB, bY, dC, dD, mC, mD int32
	var mE, dE, mF, bZ, aO, b0, b1, b2, b3, mG, mH, mI, fD, fE, fF, dF int32
	var dG, fG, mJ, fH, mK, mL, mM, mN, mO, fI, mP, mQ, dH, fJ, mR, mS int32
	var mT, mU, mV, mW, mX, fK, mY, mZ, b4, m0, dI, dJ, m1, fL, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, fM, na, nb, nc, nd, ne, w, nf, d, e int32
	var f, g, h, i, j, k, ng, nh, ni, nj, nk, nl, L, nm, nn, no int32
	W = 0
	fN = m.G1
	if fN == 2 {
		goto F
	}
	H = l0
	z = l1
	dK = l2
	b5 = W
	aP = W
	dL = W
	C = W
	D = W
G:
	f0 = m.G1
	if f0 == 2 {
		goto H
	}
	c = W
I:
	f7 = m.G1
	if f7 == 0 {
		goto J
	}
	aQ = dK
	A = dL
K:
	f9 = m.G1
	if f9 == 0 {
		goto L
	}
	aj = aQ
	ak = b5
M:
	ge = m.G1
	if ge|aj == 0 {
		goto N
	}
	gf = m.G1
	dP = 0
	if base.B2i32(gf == dP)|base.B2i32(c == dP) != 0 {
		goto O
	}
	aT = aP
P:
	gR = m.G1
	if gR == 0 {
		goto Q
	}
	E = H
	N = aT
j:
	gS = m.G1
	if gS == 0 {
		goto R
	}
	am = E
	O = aj
	P = ak
S:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 1) != 0 {
		goto T
	}
	Y = N
U:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(c == 2) != 0 {
		goto V
	}
	Z = am
W:
	hE = m.G1
	if hE == 0 {
		goto X
	}
	aa = Z
	an = O
	ao = P
	ap = Y
f:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(c == 3) != 0 {
		goto Y
	}
Z:
	hI = m.G1
	if hI == 0 {
		goto aa
	}
	a1 = aa
	eh = z
	cl = an
	cm = ao
	cn = ap
ab:
	hJ = m.G1
	if hJ == 0 {
		goto ac
	}
	ei = eh
ad:
	ej = a1
	cp = ei
	cq = cl
	ek = cm
	a2 = cn
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	a3 = ej
	cr = ek
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 4) != 0 {
		goto ah
	}
ai:
	hP = m.G1
	if hP == 0 {
		goto aj
	}
	a4 = a3
	a5 = cp
	a6 = cq
	a7 = cr
	a8 = a2
ak:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(c == 5) != 0 {
		goto al
	}
	cs = a4
am:
	il = m.G1
	if il == 0 {
		cF = cs
		cG = a5
		cH = a6
		cI = a7
		cJ = a8
		goto k
	}
	er = cs
	ct = a5
	cu = a6
	cv = a7
	ba = a8
an:
	im = m.G1
	if im != 0 {
		goto ao
	}
	cw = -1
ap:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	eC = ba
ar:
	cF = cw
	cG = ct
	cH = cu
	cI = cv
	cJ = eC
k:
	bh = cF
	eD = cG
	aq = cH
	l = cI
	r = cJ
	cK = C
	ar = D
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto at
	}
	bi = eD
au:
	i4 = m.G1
	if i4 == 0 {
		goto av
	}
	bj = bh
	bk = bi
aw:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 7) != 0 {
		goto ax
	}
ay:
	ja = m.G1
	if ja == 0 {
		goto az
	}
	I = bj
	cL = bk
l:
	jb = m.G1
	if jb != 0 {
		goto aA
	}
	n = l & 3
aB:
	jc = m.G1
	if jc == 0 {
		goto aC
	}
	cO = cL
	cP = aq
	cQ = ar
aD:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 8) != 0 {
		goto aE
	}
	cR = l
aF:
	jh = m.G1
	if jh == 0 {
		w = cR
		goto b
	}
	cS = cO
	F = cP
	au = cR
	J = cQ
aG:
	ji = m.G1
	if ji == 0 {
		goto aH
	}
	cT = I
aI:
	jj = m.G1
	if jj == 0 {
		goto aJ
	}
	cV = cT
	cW = cS
aK:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
aM:
	jm = m.G1
	if jm == 0 {
		goto aN
	}
	eM = cV
	cX = cW
aO:
	jn = m.G1
	if jn == 0 {
		goto aP
	}
	ab = eM
	p = au
aQ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(c == 10) != 0 {
		goto aR
	}
	s = cX
aS:
	ke = m.G1
	if ke == 0 {
		goto aT
	}
	c5 = ab
	bw = r
	af = J
aU:
	kg = m.G1
	if kg == 0 {
		goto aV
	}
	c7 = c5
	c8 = F
aW:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 11) != 0 {
		goto aX
	}
aY:
	kj = m.G1
	if kj == 0 {
		goto aZ
	}
	e4 = c7
	c9 = c8
a0:
	kk = m.G1
	if kk == 0 {
		goto a1
	}
	dc = e4
	dd = c9
	de = bw
a2:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(c == 12) != 0 {
		goto a3
	}
	df = p
a4:
	kw = m.G1
	if kw == 0 {
		w = df
		goto b
	}
	t = dc
	bx = s
	by = dd
	x = df
	o = de
	u = af
m:
	kx = m.G1
	if kx == 0 {
		goto a5
	}
	bz = bx
	B = by
a6:
	kz = m.G1
	if kz == 0 {
		goto a7
	}
	U = bz
a8:
	kA = m.G1
	if kA == 0 {
		goto a9
	}
ba:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 13) != 0 {
		goto bb
	}
	dg = x
bc:
	kE = m.G1
	if kE == 0 {
		w = dg
		goto b
	}
	bA = dg
bd:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(c == 14) != 0 {
		goto be
	}
	dk = bA
bf:
	lu = m.G1
	if lu == 0 {
		w = dk
		goto b
	}
	fm = U
	ag = dk
bg:
	lv = m.G1
	if lv == 0 {
		goto bh
	}
	bO = fm
bi:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(c == 15) != 0 {
		goto bj
	}
	aM = bO
bk:
	mb = m.G1
	if mb == 0 {
		goto bl
	}
	bR = t
bm:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 16) != 0 {
		goto bn
	}
bo:
	mf = m.G1
	if mf == 0 {
		goto bp
	}
	dp = bR
bq:
	mg = m.G1
	if mg == 0 {
		goto br
	}
	dq = dp
	dr = aM
	bS = ag
bs:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(c == 17) != 0 {
		goto bt
	}
	ds = bS
bu:
	ml = m.G1
	if ml == 0 {
		w = ds
		goto b
	}
	bT = dq
	bU = dr
	ah = B
	v = ds
n:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(c == 18) != 0 {
		goto bv
	}
	ai = bT
bw:
	mp = m.G1
	if mp != 0 {
		goto bx
	}
	dt = base.B2i32(ai == 0)
by:
	mq = m.G1
	if mq == 0 {
		goto bz
	}
	bW = ai
	dw = dt
bA:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(c == 19) != 0 {
		goto bB
	}
bC:
	mx = m.G1
	if mx == 0 {
		goto bD
	}
	bX = bW
	dx = dw
bE:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(c == 20) != 0 {
		goto bF
	}
	dy = v
bG:
	mB = m.G1
	if mB == 0 {
		w = dy
		goto b
	}
	dz = bX
	dA = dx
	dB = ah
	bY = dy
	dC = o
	dD = u
bH:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(c == 21) != 0 {
		goto bI
	}
	dE = bY
bJ:
	mF = m.G1
	if mF == 0 {
		w = dE
		goto b
	}
	bZ = dz
	aO = dA
	b0 = dB
	b1 = dE
	b2 = dC
	b3 = dD
o:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(c == 22) != 0 {
		goto bK
	}
bL:
	mI = m.G1
	if mI == 0 {
		goto bM
	}
	fD = bZ
	fE = aO
	fF = b0
	dF = b1
	dG = b2
	fG = b3
bN:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(c == 23) != 0 {
		goto bO
	}
bP:
	ne = m.G1
	if ne == 0 {
		goto bQ
	}
	w = dF
b:
	nf = m.G1
	if nf == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 32
	fR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(G)))
	fT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = fS
	z = fZ
	dK = fT
	b5 = fU
	aP = fV
	dL = fW
	C = fX
	D = fY
	goto G
a:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = k
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 32
	m.StepsLeft = b
	return 0
H:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	c = f6
	goto I
J:
	f8 = m.G0
	dM = f8 - 32
	m.G0 = dM
	aQ = base.B2i32(H <= 0)
	A = dM
	goto K
L:
	if aQ != 0 {
		aa = H
		an = aQ
		ao = b5
		ap = aP
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(H<<2+z-4)))
	gb = m.G0
	dN = 16
	b6 = gb - dN
	m.G0 = b6
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dO
	gc = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	m.StepsLeft = b - 1
	gd = Fn8478(m, gc)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dN
	aj = gd
	ak = ga
	goto M
N:
	E = H
	N = 2
	goto j
O:
	b7 = 0
	gg = m.G1
	if gg == 2 {
		goto bS
	}
	X = ak
	dR = b7
bT:
	gn = m.G1
	if gn == 2 {
		goto bU
	}
	b8 = b7
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aR = dR
	dT = b7
bX:
	gw = m.G1
	if gw == 0 {
		goto bY
	}
	aS = aR
bZ:
	gx = m.G1
	dU = 0
	if base.B2i32(gx == dU)|base.B2i32(b8 == dU) != 0 {
		goto b0
	}
	b9 = X
b1:
	gA = m.G1
	if gA == 0 {
		goto b2
	}
	al = b9
	dV = aS
b3:
	gB = m.G1
	if gB == 0 {
		goto b4
	}
	ca = dV
b5:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(b8 == 1) != 0 {
		goto b6
	}
	dX = al
b7:
	gG = m.G1
	if gG == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gQ = m.G1
	if gQ == 1 {
		d = H
		e = z
		f = aj
		g = ak
		h = aP
		i = C
		j = D
		k = 0
		goto a
	}
	aT = cb
	goto P
bS:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gm = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	X = gl
	dR = gm
	goto bT
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = d0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	cb = 0
	goto g
bU:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	b8 = gu
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = dS
	dT = dS & 32768
	goto bX
bY:
	if dT != 0 {
		al = X
		dV = aR
		goto b3
	}
	aS = int32(uint32(aR)>>16) & 15
	goto bZ
b0:
	m.StepsLeft = b - 1
	gy = Fn4637(m, X, aS)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		dY = X
		dZ = aS
		d0 = 0
		goto p
	}
	b9 = gy
	goto b1
b2:
	cb = b9
	goto g
b4:
	gC = *(*int32)(unsafe.Add(a, uint32(al+28)))
	ca = gC
	goto b5
b6:
	m.StepsLeft = b - 1
	gE = Fn4637(m, al, ca)
	a = m.M
	b = m.StepsLeft
	dW = 1
	gF = m.G1
	if gF == dW {
		dY = al
		dZ = ca
		d0 = dW
		goto p
	}
	dX = gE
	goto b7
b8:
	cb = dX
	goto g
Q:
	d2 = H - 1
	if d2 != 0 {
		E = d2
		N = aT
		goto j
	}
	aa = 0
	an = aj
	ao = ak
	ap = aT
	goto f
R:
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	gT = base.B2i32(uint32(E) < 2)
	if uint32(E) < 2 {
		er = E
		ct = z
		cu = gT
		cv = cc
		ba = N
		goto an
	}
	d3 = base.B2i32(E != 2)
	if E != 2 {
		aa = E
		an = d3
		ao = cc
		ap = N
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	am = gU
	O = d3
	P = cc
	goto S
T:
	cd = 0
	gW = m.G1
	if gW == 2 {
		goto b9
	}
	aV = N
	d4 = cd
	aW = 1
	d5 = cd
ca:
	g5 = m.G1
	if g5 == 2 {
		goto cb
	}
	ce = cd
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	Q = d4
	cg = d5
ce:
	he = m.G1
	d6 = 0
	if base.B2i32(he == d6)|base.B2i32(ce == d6) != 0 {
		goto cf
	}
	ch = aV
cg:
	hh = m.G1
	if hh != 0 {
		goto ch
	}
	ci = base.B2i32(ch == 0)
ci:
	hi = m.G1
	if hi == 0 {
		goto cj
	}
	aX = ci
	aY = aW
ck:
	hk = m.G1
	if hk == 0 {
		goto cl
	}
	cj = aX
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ce == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
cq:
	hp = m.G1
	if hp != 0 {
		goto cr
	}
	d9 = 0
cs:
	ck = d9
q:
	hq = m.G1
	if hq == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ee = 1
	hA = m.G1
	if hA == ee {
		d = am
		e = z
		f = O
		g = P
		h = N
		i = C
		j = D
		k = ee
		goto a
	}
	Y = ed
	goto U
b9:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 16
	g0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = g1
	d4 = g4
	aW = g3
	d5 = g2
	goto ca
s:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ec
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ea
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cg
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	ed = 0
	goto r
cb:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	ce = hb
	goto cc
cd:
	hd = m.G0
	cf = hd - 16
	m.G0 = cf
	Q = cf
	cg = cf + 12
	goto ce
cf:
	d7 = 1
	m.StepsLeft = b - 1
	hf = Fn3371(m, aV, 17968692, d7, cg)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == d7 {
		ea = aV
		eb = aW
		ec = 0
		goto s
	}
	ch = hf
	goto cg
ch:
	ci = ch
	goto ci
cj:
	if ci != 0 {
		ck = aW
		goto q
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aX = hj
	aY = 1
	goto ck
cl:
	switch aX {
	case 0:
		goto cq
	default:
	case 6:
		ck = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 16837765
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	hl = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = hl
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3887(m, cj, 17968656, Q)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	hn = m.G1
	if hn == d8 {
		ea = cj
		eb = aY
		ec = d8
		goto s
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	d9 = aY
	goto cs
ct:
	m.G0 = Q + 16
	ed = ck
	goto r
V:
	m.StepsLeft = b - 1
	hC = Fn5989(m, am)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		d = am
		e = z
		f = O
		g = P
		h = Y
		i = C
		j = D
		k = 2
		goto a
	}
	Z = hC
	goto W
X:
	hF = base.B2i32(Z&1 == 0)
	if Z&1 == 0 {
		a1 = Z
		eh = hF
		cl = O
		cm = P
		cn = Y
		goto ab
	}
	a0 = Z >> 1
	ef = base.B2i32(a0 < 0)
	if a0 < 0 {
		ej = a0
		cp = ef
		cq = O
		ek = P
		a2 = Y
		goto ae
	}
	cF = a0
	cG = ef
	cH = O
	cI = P
	cJ = Y
	goto k
Y:
	eg = 1
	m.StepsLeft = b - 1
	Fn8492(m, aa, eg, 2)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == eg {
		d = aa
		e = z
		f = an
		g = ao
		h = ap
		i = C
		j = D
		k = 3
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hK = *(*int32)(unsafe.Add(a, uint32(a1)))
	co = int32(uint32(hK)>>13) & 1
	if co != 0 {
		a4 = a1
		a5 = co
		a6 = cl
		a7 = cm
		a8 = cn
		goto ak
	}
	ei = co
	goto ad
af:
	el = 2
	if a2 == 0 {
		w = el
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = hM
	cr = el
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3887(m, a3, 16843185, 0)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		d = a3
		e = cp
		f = cq
		g = cr
		h = a2
		i = C
		j = D
		k = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hR = m.G1
	if hR == 2 {
		goto cu
	}
	a9 = a4
cv:
	hY = m.G1
	hZ = m.G1
	if hZ == 2 {
		goto cw
	}
	em = 0
cx:
	if base.B2i32(hY == 0)|base.B2i32(em == 0) != 0 {
		goto cy
	}
	eo = a9
cz:
	h8 = m.G1
	if h8 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ik = m.G1
	if ik == 1 {
		d = a4
		e = a5
		f = a6
		g = a7
		h = a8
		i = C
		j = D
		k = 5
		goto a
	}
	cs = eq
	goto am
cu:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	a9 = hX
	goto cv
cB:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = en
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ep = 4
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + ep
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = a9
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + ep
	eq = 0
	goto t
cw:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	em = h5
	goto cx
cy:
	en = 0
	m.StepsLeft = b - 1
	h6 = Fn5817(m, a9, en)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cB
	}
	eo = h6
	goto cz
cA:
	eq = eo
	goto t
ao:
	cw = er
	goto ap
aq:
	cx = 0
	io = m.G1
	if io == 2 {
		goto cC
	}
	bc = ba
	es = cx
	bd = 1
	et = cx
cD:
	ix = m.G1
	if ix == 2 {
		goto cE
	}
	cy = cx
cF:
	iE = m.G1
	if iE == 0 {
		goto cG
	}
	R = es
	cA = et
cH:
	iG = m.G1
	eu = 0
	if base.B2i32(iG == eu)|base.B2i32(cy == eu) != 0 {
		goto cI
	}
	cB = bc
cJ:
	iJ = m.G1
	if iJ != 0 {
		goto cK
	}
	cC = base.B2i32(cB == 0)
cL:
	iK = m.G1
	if iK == 0 {
		goto cM
	}
	be = cC
	bf = bd
cN:
	iM = m.G1
	if iM == 0 {
		goto cO
	}
	cD = be
cP:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cy == 1) != 0 {
		goto cQ
	}
cR:
	iQ = m.G1
	if iQ == 0 {
		goto cS
	}
cT:
	iR = m.G1
	if iR != 0 {
		goto cU
	}
	ex = 0
cV:
	cE = ex
u:
	iS = m.G1
	if iS == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i2 = m.G1
	if i2 == 1 {
		d = cw
		e = ct
		f = cu
		g = cv
		h = ba
		i = C
		j = D
		k = 6
		goto a
	}
	eC = eB
	goto ar
cC:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 16
	is = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bb)))
	iu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = it
	es = iw
	bd = iv
	et = iu
	goto cD
w:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = eA
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ey
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cA
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	eB = 0
	goto v
cE:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cy = iD
	goto cF
cG:
	iF = m.G0
	cz = iF - 16
	m.G0 = cz
	R = cz
	cA = cz + 12
	goto cH
cI:
	ev = 1
	m.StepsLeft = b - 1
	iH = Fn3371(m, bc, 17968692, ev, cA)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == ev {
		ey = bc
		ez = bd
		eA = 0
		goto w
	}
	cB = iH
	goto cJ
cK:
	cC = cB
	goto cL
cM:
	if cC != 0 {
		cE = bd
		goto u
	}
	iL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	be = iL
	bf = 1
	goto cN
cO:
	switch be {
	case 0:
		goto cT
	default:
	case 6:
		cE = bf
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 16837765
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = be
	iN = *(*int32)(unsafe.Add(a, _consts[5]))
	cD = iN
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3887(m, cD, 17968656, R)
	a = m.M
	b = m.StepsLeft
	ew = 1
	iP = m.G1
	if iP == ew {
		ey = cD
		ez = bf
		eA = ew
		goto w
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ex = bf
	goto cV
cW:
	m.G0 = R + 16
	eB = cE
	goto v
at:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	bi = base.B2i32(6 < uint32(l))
	goto au
av:
	if bi != 0 {
		I = bh
		cL = bi
		goto l
	}
	i5 = base.B2i32(int32(1)<<(uint(l)%32)&69 == 0)
	if int32(1)<<(uint(l)%32)&69 == 0 {
		I = bh
		cL = i5
		goto l
	}
	if r == 0 {
		goto cX
	}
	if uint32(l) <= 6 {
		goto cY
	}
	eE = 0
cZ:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eE
	i7 = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = i7
	bk = A + 16
	goto aw
cX:
	w = 2
	goto b
cY:
	i6 = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[7])))
	eE = i6
	goto cZ
ax:
	m.StepsLeft = b - 1
	Fn3887(m, bj, 16851001, bk)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		d = bj
		e = bk
		f = aq
		g = l
		h = r
		i = cK
		j = ar
		k = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	n = cK
	goto aB
aC:
	if n != 0 {
		as = aq
		at = ar
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l)))
	if jd&31 != 12 {
		as = aq
		at = ar
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cN = cM & -2
	bl = cN
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 17208896 {
		cS = bl
		F = cN
		au = l
		J = cM
		goto aG
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bl)+52))
	if eF != 0 {
		bl = eF
		goto c0
	}
	as = cN
	at = cM
x:
	eG = l & 1
	if eG == 0 {
		goto c1
	}
	eK = eG
c2:
	cO = eK
	cP = as
	cQ = at
	goto aD
c1:
	eH = l & 2
	if eH != 0 {
		t = I
		bx = eH
		by = as
		x = l
		o = r
		u = at
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	eJ = base.B2i32(eI&31 != 10)
	if eI&31 != 10 {
		t = I
		bx = eJ
		by = as
		x = l
		o = r
		u = at
		goto m
	}
	eK = eJ
	goto c2
aE:
	m.StepsLeft = b - 1
	jf = Fn505(m, l)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		d = I
		e = cO
		f = cP
		g = l
		h = r
		i = n
		j = cQ
		k = 8
		goto a
	}
	cR = jf
	goto aF
aH:
	if I == -1 {
		dz = I
		dA = cS
		dB = F
		bY = au
		dC = r
		dD = J
		goto bH
	}
	cT = F
	goto aI
aJ:
	av = cT
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.B2i32(av == 17208896)
	if av == 17208896 {
		eM = av
		cX = eL
		goto aO
	}
	cU = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if cU != 0 {
		av = cU
		goto c3
	}
	cV = cU
	cW = eL
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3913(m, F, 17208896)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		d = cV
		e = cW
		f = F
		g = au
		h = r
		i = n
		j = J
		k = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	eN = au + 20
	if J&1 == 0 {
		goto c4
	}
	cY = eN
c5:
	jp = *(*int32)(unsafe.Add(a, uint32(cY)))
	ab = jp
	p = cY
	goto aQ
c4:
	jo = *(*int32)(unsafe.Add(a, uint32(eN)))
	cY = jo
	goto c5
aR:
	aw = 0
	jr = m.G1
	if jr == 2 {
		goto c6
	}
	ac = ab
	eO = aw
	cZ = aw
	eP = aw
	ad = aw
c7:
	jB = m.G1
	if jB == 2 {
		goto c8
	}
	ay = aw
c9:
	jI = m.G1
	if jI == 0 {
		goto da
	}
	bm = eO
	S = eP
db:
	jK = m.G1
	eS = 0
	if base.B2i32(jK == eS)|base.B2i32(ay == eS) != 0 {
		goto dc
	}
	q = cZ
dd:
	jN = m.G1
	if jN != 0 {
		goto de
	}
	ae = base.B2i32(q == 0)
df:
	jO = m.G1
	if jO == 0 {
		goto dg
	}
	c0 = ae
	az = S
	aA = ad
dh:
	jQ = m.G1
	if jQ == 0 {
		goto di
	}
	c2 = c0
dj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(ay == 1) != 0 {
		goto dk
	}
dl:
	jT = m.G1
	if jT == 0 {
		goto dm
	}
	eW = c2
dn:
	jU = m.G1
	jV = m.G1
	if jV != 0 {
		goto do
	}
	c3 = q + 20
	if aA&1 != 0 {
		goto dp
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c3)))
	eX = jW
dq:
	*(*int32)(unsafe.Add(a, uint32(eX))) = ac
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	c4 = c3
	eY = jX & 8
dr:
	if eY != 0 {
		goto ds
	}
	eZ = 1
dt:
	if eZ != 0 {
		goto du
	}
dv:
	j0 = m.G1
	if j0 == 0 {
		goto dw
	}
	bo = c4
	bp = az
	bq = aA
h:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(ay == 3) != 0 {
		goto dx
	}
dy:
	j3 = m.G1
	if j3 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kd = m.G1
	if kd == 1 {
		d = ab
		e = cX
		f = F
		g = p
		h = r
		i = n
		j = J
		k = 10
		goto a
	}
	s = e0
	goto aS
c6:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 20
	jv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(ax)))
	jx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	jA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ac = jw
	eO = jx
	cZ = jA
	eP = jy
	ad = jz
	goto c7
c:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = bv
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bu
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 20
	e0 = 0
	goto y
c8:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ay = jH
	goto c9
da:
	jJ = *(*int32)(unsafe.Add(a, _consts[8]))
	eQ = 1
	if uint32(ac) <= uint32(eQ) {
		goto dA
	}
	eR = ac
dB:
	bm = jJ
	S = eR<<2 + 16
	goto db
dA:
	eR = eQ
	goto dB
dc:
	m.StepsLeft = b - 1
	jL = Fn4367(m, bm, S, 17208896)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		br = bm
		bs = cZ
		bt = S
		bu = ad
		bv = 0
		goto c
	}
	q = jL
	goto dd
de:
	ae = bm
	goto df
dg:
	if ae != 0 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	if q&3 != 0 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(q)))
	if jP&31 != 12 {
		bo = ae
		bp = S
		bq = ad
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eU = eT & -2
	c0 = eU
	az = eU
	aA = eT
	goto dh
di:
	bn = c0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 17208896 {
		eW = bn
		goto dn
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if c1 != 0 {
		bn = c1
		goto dC
	}
	c2 = c1
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3913(m, az, 17208896)
	a = m.M
	b = m.StepsLeft
	eV = 1
	jS = m.G1
	if jS == eV {
		br = c2
		bs = q
		bt = az
		bu = aA
		bv = eV
		goto c
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	c4 = eW
	eY = ac
	goto dr
dp:
	eX = c3
	goto dq
ds:
	eZ = jU
	goto dt
du:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ay == 2) != 0 {
		goto dD
	}
dE:
	goto dv
dD:
	m.StepsLeft = b - 1
	Fn8322(m, q)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		br = c4
		bs = q
		bt = az
		bu = aA
		bv = 2
		goto c
	}
	goto dE
dw:
	e0 = q
	goto y
dx:
	m.StepsLeft = b - 1
	Fn3914(m, q, 16851092)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		br = bo
		bs = q
		bt = bp
		bu = bq
		bv = 3
		goto c
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if s&3 != 0 {
		bZ = ab
		aO = s
		b0 = F
		b1 = p
		b2 = r
		b3 = J
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(s)))
	if kf&31 != 12 {
		bZ = ab
		aO = s
		b0 = F
		b1 = p
		b2 = r
		b3 = J
		goto o
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e2 = e1 & -2
	c5 = e2
	bw = e1
	af = e2
	goto aU
aV:
	aC = c5
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = base.B2i32(aC == 17208896)
	if aC == 17208896 {
		e4 = aC
		c9 = e3
		goto a0
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if c6 != 0 {
		aC = c6
		goto dF
	}
	c7 = c6
	c8 = e3
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3913(m, af, 17208896)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		d = c7
		e = s
		f = c8
		g = p
		h = bw
		i = n
		j = af
		k = 11
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	e5 = s + 20
	if bw&1 == 0 {
		goto dG
	}
	K = e5
dH:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(K))) = T
	km = int32(*(*uint16)(unsafe.Add(a, uint32(p)+12)))
	*(*uint16)(unsafe.Add(a, uint32(K)+12)) = uint16(km)
	kn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = kn
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(p)+14)))
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(ko)
	kp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = kp
	if 1073741824 <= uint32(T) {
		fD = K
		fE = s
		fF = c9
		dF = p
		dG = T
		fG = af
		goto bN
	}
	kq = base.B2i32(T == 0)
	if T == 0 {
		da = kq
		db = T
		goto z
	}
	aD = T << 2
	kr = base.B2i32(aD == 0)
	if aD == 0 {
		da = kr
		db = aD
		goto z
	}
	e6 = 16
	e7 = p + e6
	base.MemoryCopy(m, K+e6, e7, aD)
	da = e7
	db = aD
z:
	e8 = A + 28
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = e8
	ks = *(*int32)(unsafe.Add(a, uint32(e8)))
	dc = ks
	dd = da
	de = db
	goto a2
dG:
	kl = *(*int32)(unsafe.Add(a, uint32(e5)))
	K = kl
	goto dH
a3:
	m.StepsLeft = b - 1
	ku = Fn506(m, s)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		d = dc
		e = s
		f = dd
		g = p
		h = de
		i = n
		j = af
		k = 12
		goto a
	}
	df = ku
	goto a4
a5:
	if n != 0 {
		bT = t
		bU = bx
		ah = by
		v = x
		goto n
	}
	ky = *(*int32)(unsafe.Add(a, uint32(x)))
	e9 = ky & 31
	bz = e9
	B = base.B2i32(e9 == 14)
	goto a6
a7:
	if B != 0 {
		fm = bz
		ag = x
		goto bg
	}
	U = bz - 4
	goto a8
a9:
	switch U {
	case 0:
	case 1:
		dq = t
		dr = U
		bS = x
		goto bs
	default:
		bT = t
		bU = U
		ah = B
		v = x
		goto n
	case 11:
		bA = x
		goto bd
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	kC = Fn507(m, x, t, o)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = t
		e = U
		f = B
		g = x
		h = o
		i = n
		j = u
		k = 13
		goto a
	}
	dg = kC
	goto bc
be:
	dh = 0
	kG = m.G1
	if kG == 2 {
		goto dI
	}
	bB = bA
	bC = t
	aF = o
	fa = dh
	fb = dh
dJ:
	kQ = m.G1
	if kQ == 2 {
		goto dK
	}
	aG = dh
dL:
	kX = m.G1
	if kX == 0 {
		goto dM
	}
	aH = fa
	aI = fb
dN:
	kZ = m.G1
	if kZ == 0 {
		goto dO
	}
	di = bB
	bD = bC
	dj = aF
dP:
	k2 = m.G1
	fe = 0
	if base.B2i32(k2 == fe)|base.B2i32(aG == fe) != 0 {
		goto dQ
	}
dR:
	k4 = m.G1
	if k4 == 0 {
		goto dS
	}
	aJ = di
	V = bD
	ff = dj
dT:
	k5 = m.G1
	if k5 == 0 {
		goto dU
	}
	bE = ff
dV:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(aG == 1) != 0 {
		goto dW
	}
	bF = bE
dX:
	la = m.G1
	if la == 0 {
		goto dY
	}
	bG = aJ
	bH = aH
dZ:
	lc = m.G1
	if lc|bH != 0 {
		goto d0
	}
	fi = 1
	bI = V<<(uint(fi)%32) | fi
d1:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aG == 3) != 0 {
		goto d2
	}
	fj = bI
d3:
	fk = fj
d4:
	lj = m.G1
	if lj == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lt = m.G1
	if lt == 1 {
		d = t
		e = U
		f = B
		g = bA
		h = o
		i = n
		j = u
		k = 14
		goto a
	}
	dk = fl
	goto bf
dI:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 20
	kK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bB = kL
	bC = kP
	aF = kM
	fa = kN
	fb = kO
	goto dJ
d:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = bN
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = aI
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 20
	fl = 0
	goto A
dK:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aG = kW
	goto dL
dM:
	kY = m.G0
	fc = kY - 16
	m.G0 = fc
	aH = base.B2i32(bC != -1)
	aI = fc
	goto dN
dO:
	if aH != 0 {
		aJ = bB
		V = bC
		ff = aF
		goto dT
	}
	k0 = base.B2i32(aF == 0)
	if aF == 0 {
		fk = 2
		goto d4
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	fd = Fn188(m, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	di = fd
	bD = k1
	dj = k0
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3887(m, bD, 16955195, aI)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bJ = di
		bK = bD
		bL = dj
		bM = aH
		bN = 0
		goto d
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	k6 = Fn3387(m, aJ)
	a = m.M
	b = m.StepsLeft
	bE = k6
	goto dV
dW:
	m.StepsLeft = b - 1
	k8 = Fn505(m, bE)
	a = m.M
	b = m.StepsLeft
	fg = 1
	k9 = m.G1
	if k9 == fg {
		bJ = aJ
		bK = V
		bL = bE
		bM = aH
		bN = fg
		goto d
	}
	bF = k8
	goto dX
dY:
	m.StepsLeft = b - 1
	lb = Fn3388(m, aJ)
	a = m.M
	b = m.StepsLeft
	bG = lb
	bH = base.B2i32(1073741823 < uint32(V))
	goto dZ
d0:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(aG == 2) != 0 {
		goto d6
	}
	fh = V
d7:
	bI = fh
	goto d1
d6:
	m.StepsLeft = b - 1
	le = Fn3163(m, V)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		bJ = bG
		bK = V
		bL = bF
		bM = bH
		bN = 2
		goto d
	}
	fh = le
	goto d7
d2:
	m.StepsLeft = b - 1
	lh = Fn518(m, bF, bG, bI)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		bJ = bG
		bK = bI
		bL = bF
		bM = bH
		bN = 3
		goto d
	}
	fj = lh
	goto d3
d5:
	m.G0 = aI + 16
	fl = fk
	goto A
bh:
	lw = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bO = lw
	goto bi
bj:
	dl = 0
	ly = m.G1
	if ly == 2 {
		goto d8
	}
	y = bO
	fn = dl
	fo = dl
d9:
	lG = m.G1
	if lG == 2 {
		goto ea
	}
	fp = dl
eb:
	lN = m.G1
	if lN == 0 {
		goto ec
	}
	dn = fn
	aL = fo
ed:
	lP = m.G1
	if lP == 0 {
		goto ee
	}
	bP = dn
ef:
	lT = m.G1
	fu = 0
	if base.B2i32(lT == fu)|base.B2i32(fp == fu) != 0 {
		goto eg
	}
	fw = y
eh:
	lW = m.G1
	if lW != 0 {
		goto ei
	}
	fx = base.B2i32(fw&-3 != 0)
ej:
	bQ = fx
i:
	lX = m.G1
	if lX == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ma = m.G1
	if ma == 1 {
		d = t
		e = bO
		f = B
		g = ag
		h = o
		i = n
		j = u
		k = 15
		goto a
	}
	aM = fy
	goto bk
d8:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(dm)))
	lE = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	y = lD
	fn = lF
	fo = lE
	goto d9
el:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(do))) = y
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = aL
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 12
	fy = 0
	goto B
ea:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fp = lM
	goto eb
ec:
	lO = m.G0
	fq = lO - 16
	m.G0 = fq
	dn = base.B2i32(y == 0)
	aL = fq
	goto ed
ee:
	if dn != 0 {
		goto C
	}
	if y&3 != 0 {
		goto C
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(y)))
	ft = lQ & 31
em:
	switch ft - 10 {
	case 0:
		bQ = 0
		goto i
	default:
	case 5:
		goto en
	case 11:
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	lS = *(*int32)(unsafe.Add(a, _consts[9]))
	bP = lS
	goto ef
C:
	fr = base.I32_rotl(y, int32(31))
	if int32(1)<<(uint(fr)%32)&43 != 0 {
		goto eq
	}
	fs = 0
er:
	if fs != 0 {
		goto ep
	}
	ft = y&1 | 20
	goto em
eq:
	fs = base.B2i32(uint32(fr) <= 5)
	goto er
en:
	lR = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bQ = base.B2i32(lR == 1)
	goto i
eo:
	bQ = base.B2i32(uint32(y) < 2)
	goto i
eg:
	fv = 1
	m.StepsLeft = b - 1
	lU = Fn8516(m, y, bP, fv, aL)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == fv {
		goto el
	}
	fw = lU
	goto eh
ei:
	fx = bP
	goto ej
ek:
	m.G0 = aL + 16
	fy = bQ
	goto B
bl:
	if aM != 0 {
		dp = t
		goto bq
	}
	if o != 0 {
		mc = *(*int32)(unsafe.Add(a, _consts[5]))
		bR = mc
		goto bm
	}
	w = 2
	goto b
bn:
	m.StepsLeft = b - 1
	Fn3887(m, bR, 16829836, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		d = bR
		e = aM
		f = B
		g = ag
		h = o
		i = n
		j = u
		k = 16
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	mh = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	bh = dp
	eD = aM
	aq = B
	l = mh
	r = o
	cK = n
	ar = u
	goto as
bt:
	m.StepsLeft = b - 1
	mj = Fn509(m, bS, o)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		d = dq
		e = dr
		f = B
		g = bS
		h = o
		i = n
		j = u
		k = 17
		goto a
	}
	ds = mj
	goto bu
bv:
	m.StepsLeft = b - 1
	mn = Fn5986(m, v, 5, 16859653, 16819851)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = bT
		e = bU
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 18
		goto a
	}
	ai = mn
	goto bw
bx:
	dt = bU
	goto by
bz:
	if dt != 0 {
		goto D
	}
	if ai&3 != 0 {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ai)))
	mr = base.B2i32(fz&31 == 5)
	if fz&31 == 5 {
		bX = ai
		dx = mr
		goto bE
	}
D:
	if o == 0 {
		goto es
	}
	ms = *(*int32)(unsafe.Add(a, _consts[6]))
	if v == 0 {
		goto E
	}
	if v&3 != 0 {
		goto E
	}
	aN = v + 4
e:
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bV == 0 {
		goto et
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if mt&8220 != 0 {
		goto eu
	}
	fC = bV
ev:
	dv = fC
ew:
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	bW = ms
	dw = dv
	goto bA
es:
	w = 2
	goto b
E:
	switch v {
	case 0:
		aN = 18728596
		goto e
	default:
	case 2:
		goto ex
	case 6:
		goto ey
	}
	if v&1 != 0 {
		goto ez
	}
	fA = 18730076
eA:
	aN = fA
	goto e
ey:
	aN = 18728592
	goto e
ex:
	aN = 18728588
	goto e
ez:
	fA = 18728524
	goto eA
et:
	dv = 0
	goto ew
eu:
	fB = bV
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(fB+20)))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if mu&8220 != 0 {
		fB = du
		goto eB
	}
	fC = du
	goto ev
bB:
	m.StepsLeft = b - 1
	Fn3887(m, bW, 16851068, A)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		d = bW
		e = dw
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 19
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	mz = Fn509(m, bX, o)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		d = bX
		e = dx
		f = ah
		g = v
		h = o
		i = n
		j = u
		k = 20
		goto a
	}
	dy = mz
	goto bG
bI:
	m.StepsLeft = b - 1
	mD = Fn506(m, bY)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		d = dz
		e = dA
		f = dB
		g = bY
		h = dC
		i = n
		j = dD
		k = 21
		goto a
	}
	dE = mD
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3914(m, aO, 16851092)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		d = bZ
		e = aO
		f = b0
		g = b1
		h = b2
		i = n
		j = b3
		k = 22
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	fH = 0
	mK = m.G1
	if mK == 2 {
		goto eC
	}
	dH = 4
	fJ = fH
eD:
	mR = m.G1
	if mR == 2 {
		goto eE
	}
	fK = fH
eF:
	mY = m.G1
	if mY == 0 {
		goto eG
	}
	dI = dH
	dJ = fJ
eH:
	m1 = m.G1
	fL = 0
	if base.B2i32(m1 == fL)|base.B2i32(fK == fL) != 0 {
		goto eI
	}
eJ:
	m3 = m.G1
	if m3 == 0 {
		goto eK
	}
eL:
	nd = m.G1
	if nd == 1 {
		d = fD
		e = fE
		f = fF
		g = dF
		h = dG
		i = n
		j = fG
		k = 23
		goto a
	}
	goto bP
eC:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 8
	mO = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(fI)))
	mQ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	dH = mP
	fJ = mQ
	goto eD
eM:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = 0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = dI
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = dJ
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 8
	goto eL
eE:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 4
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	fK = mX
	goto eF
eG:
	mZ = m.G0
	b4 = mZ - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4))) = dH
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dG
	m0 = *(*int32)(unsafe.Add(a, _consts[5]))
	dI = m0
	dJ = b4
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn3887(m, dI, 16956367, dJ)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		goto eM
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = A + 32
	m.StepsLeft = b
	return w
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fh, fi, fj, fk, fl, I, fm, fn, fo, fp, fq, fr, fs, g, A int32
	var d, at, dc, dd, au, ft, fu, fv, fw, fx, fy, fz, f, fA, fB, de int32
	var aO, c, fC, df, dg, fD, dh, di, b0, aP, v, fE, aQ, b1, b2, fF int32
	var dj, fG, fH, dk, fI, dl, fJ, X, dm, fK, fL, fM, fN, b3, dn, aR int32
	var N, ah, b4, fO, b5, fP, fQ, fR, fS, fT, do, fU, fV, aS, dp, fW int32
	var fX, fY, fZ, f0, f1, f2, dq, f3, dr, Y, ds, f4, f5, f6, dt, f7 int32
	var f8, b6, f9, du, ga, gb, gc, gd, ge, gf, gg, dv, gh, gi, gj, dw int32
	var dx, gk, dy, gl, dz, gm, av, b7, gn, aT, gp, gq, gr, gs, gt, b8 int32
	var gu, gv, gw, aw, dA, dB, gx, gy, gz, gA, gB, gC, gD, ax, gE, gF int32
	var dC, dD, Z, dE, ay, gG, gH, gI, dF, gJ, gK, b9, gL, aU, gM, az int32
	var gN, gO, dG, gP, aV, gQ, dH, gR, aW, gS, gT, gU, ca, gV, cb, gW int32
	var gX, gY, aX, aY, aZ, gZ, g0, g1, g2, g3, g4, cc, g5, g6, g7, dI int32
	var g8, cd, g9, aA, aB, aC, aD, aE, ha, hb, hc, ce, a0, a1, a2, a3 int32
	var hd, he, hf, hg, hh, hi, hj, hk, a4, hl, hm, hn, ho, hp, hq, hr int32
	var cf, hs, dJ, ht, hu, a5, hv, hw, dK, hx, dL, hy, dM, dN, hz, hA int32
	var hB, hC, hD, dO, hE, hF, hG, hH, hI, dP, hJ, a6, hK, hL, hM, dQ int32
	var a7, a8, cg, a9, hN, ba, hO, ch, hP, hQ, hR, hS, hT, dR, hU, hV int32
	var bb, dS, hW, hX, hY, hZ, h0, h1, h2, dT, h3, dU, aa, dV, h4, h5 int32
	var h6, dW, h7, h8, ci, h9, dX, ia, ib, ic, id, ie, ig, ih, dY, ii int32
	var ij, ik, dZ, il, cj, im, aF, bc, bd, be, bf, in, d0, io, ip, bg int32
	var ai, h, u, ab, iq, ir, bh, is, it, d1, ac, iu, ck, iv, iw, ix int32
	var iy, iz, cl, iA, iB, d2, d3, iC, iD, iE, iF, iG, iH, iI, cm, iJ int32
	var iK, aG, bi, iL, d4, iM, d5, iN, iO, cn, iP, d6, d7, iQ, iR, d8 int32
	var iS, d9, ea, iT, eb, ec, iU, iV, iW, iX, iY, iZ, co, i0, i1, i2 int32
	var ed, i3, w, i4, ee, ef, i5, i6, cp, cq, i7, i8, O, ad, i9, ja int32
	var jb, jc, jd, je, B, jf, jg, jh, ji, jj, jk, jl, jm, jn, eg, eh int32
	var e, aH, ei, bj, ej, aj, bk, jo, jp, jq, jr, js, jt, ju, J, jv int32
	var ek, el, em, ae, jw, jx, en, af, eo, cr, jy, cs, ep, aI, eq, bl int32
	var ct, cu, er, jz, es, aJ, bm, cv, et, jA, cw, ak, K, al, aK, cx int32
	var cy, cz, cA, cB, bn, cC, cD, aL, x, i, jB, eu, jC, jD, y, jE int32
	var bo, jF, ev, jG, ew, jH, am, jI, jJ, bp, jK, jL, bq, jM, jN, jO int32
	var cE, jP, jQ, jR, jS, jT, ex, ey, ez, jU, jV, P, jW, jX, jY, jZ int32
	var j0, j1, an, j2, j3, j4, eA, j5, j6, eB, br, j7, j8, j9, bs, ka int32
	var eC, kb, eD, cF, eE, ao, cG, eF, cH, cI, cJ, eG, eH, kc, kd, eI int32
	var bt, cK, eJ, ke, kf, eK, cL, cM, cN, cO, eL, kg, kh, cP, ki, kj int32
	var kk, eM, bu, bv, eN, G, ag, ap, aq, ar, kl, km, bw, kn, ko, bx int32
	var kp, kq, kr, cQ, ks, kt, ku, kv, kw, eO, eP, eQ, eR, kx, ky, cR int32
	var kz, kA, kB, cS, kC, aM, eS, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var kD, Q, R, S, T, U, V, W, kE, kF, kG, kH, kI, kJ, C, kK int32
	var kL, kM, eT, cT, cU, cV, cW, eU, cX, cY, eV, kN, bH, eW, bI, as int32
	var cZ, c0, bJ, c1, kO, kP, kQ, bK, kR, kS, kT, c2, bL, bM, bN, bO int32
	var bP, bQ, bR, kU, kV, kW, kX, kY, kZ, k0, k1, bS, k2, k3, k4, k5 int32
	var k6, k7, k8, c3, k9, eX, la, lb, bT, lc, ld, eY, le, eZ, lf, e0 int32
	var e1, lg, lh, li, lj, lk, e2, ll, lm, ln, lo, lp, e3, lq, bU, lr int32
	var ls, lt, e4, e5, e6, e7, e8, e9, bV, fa, lu, lv, c4, lw, lx, ly int32
	var j, k, l, n, o, p, q, r, lz, lA, lB, lC, lD, lE, L, lF int32
	var lG, lH int32
	var fb, lI, lJ, D, E, fc, H, F, lK, c5, fd, lL, lM, c6, aN, fe int64
	var ff, bW, bX, c7, c8, c9, da, bY, bZ, db, fg, s, t int64
	_, _, _, _ = jQ, jS, kt, kv
	z = 0
	fb = 0
	fh = m.G1
	if fh == 2 {
		goto F
	}
	g = l0
	A = l1
	d = l2
	at = z
	dc = z
	dd = z
	au = z
	D = fb
	E = fb
G:
	ft = m.G1
	if ft == 2 {
		goto H
	}
	f = z
I:
	fA = m.G1
	if fA == 0 {
		goto J
	}
	aO = dc
	c = dd
K:
	fC = m.G1
	if fC == 0 {
		goto L
	}
	b0 = at
	aP = aO
	v = au
M:
	fE = m.G1
	if fE == 0 {
		goto N
	}
	b2 = b0
O:
	fF = m.G1
	dj = 0
	if base.B2i32(fF == dj)|base.B2i32(f == dj) != 0 {
		goto P
	}
Q:
	fH = m.G1
	if fH == 0 {
		goto R
	}
	dk = b2
S:
	fI = m.G1
	if fI == 0 {
		goto T
	}
	aR = g
	N = A
	ah = dk
	b4 = aP
U:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	dy = aR
W:
	gl = m.G1
	if gl == 0 {
		goto X
	}
	av = dy
	b7 = b4
Y:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	cd = b7
aa:
	g9 = m.G1
	if g9 == 0 {
		bg = av
		ai = N
		h = ah
		u = cd
		ab = v
		goto f
	}
	aA = av
	aB = N
	aC = ah
	aD = cd
	aE = v
g:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	hc = m.G1
	if hc == 0 {
		goto ad
	}
	ce = aA
	a0 = aB
	a1 = aC
	a2 = aD
	a3 = aE
ae:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	a6 = ce
ag:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
ai:
	hM = m.G1
	if hM == 0 {
		goto aj
	}
	dQ = a6
	a7 = a0
	a8 = a1
	cg = a2
	a9 = a3
ak:
	hN = m.G1
	if hN == 0 {
		goto al
	}
	ba = dQ
am:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	cj = ba
ao:
	im = m.G1
	if im == 0 {
		goto ap
	}
	aF = cj
	bc = a7
	bd = a8
	be = cg
	bf = a9
l:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
ar:
	ip = m.G1
	if ip == 0 {
		goto as
	}
	bg = aF
	ai = bc
	h = bd
	u = be
	ab = bf
f:
	iq = m.G1
	if iq == 0 {
		goto at
	}
	bh = bg
au:
	is = m.G1
	if is == 0 {
		goto av
	}
	ac = bh
	H = D
	F = E
aw:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
	w = ai
ay:
	i4 = m.G1
	if i4 == 0 {
		goto az
	}
	O = ac
	ad = ab
aA:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	bH = O
	eW = w
	bI = d
	as = h
	cZ = u
	c0 = f
	bJ = c
	c1 = ad
	c9 = H
	da = F
aC:
	kO = m.G1
	if kO == 0 {
		goto aD
	}
	bK = eW
aE:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(c0 == 10) != 0 {
		goto aF
	}
aG:
	kT = m.G1
	if kT == 0 {
		goto aH
	}
	c2 = bH
	bL = bK
	bM = bI
	bN = as
	bO = cZ
	bP = c0
	bQ = bJ
	bR = c1
	bY = c9
	bZ = da
aI:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(bP == 11) != 0 {
		goto aJ
	}
	bU = c2
aK:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(bP == 12) != 0 {
		goto aL
	}
aM:
	lt = m.G1
	if lt == 0 {
		goto aN
	}
	e4 = bU
	e5 = bL
	e6 = bM
	e7 = bN
	e8 = bO
	e9 = bP
	bV = bQ
	fa = bR
	db = bY
	fg = bZ
aO:
	lu = m.G1
	if lu == 0 {
		goto aP
	}
	c4 = e4
aQ:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e9 == 13) != 0 {
		goto aR
	}
aS:
	ly = m.G1
	if ly == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 44
	fl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	fn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lI = *(*int64)(unsafe.Add(a, uint32(I)+28))
	lJ = *(*int64)(unsafe.Add(a, uint32(I)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = fm
	A = fs
	d = fn
	at = fo
	dc = fp
	dd = fq
	au = fr
	D = lI
	E = lJ
	goto G
a:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = r
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = t
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 44
	m.StepsLeft = b
	return 0
H:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto I
J:
	fB = m.G0
	de = fB - 16
	m.G0 = de
	aO = base.B2i32(d == 0)
	c = de
	goto K
L:
	if aO != 0 {
		aA = g
		aB = A
		aC = at
		aD = aO
		aE = au
		goto g
	}
	df = d & 3
	if df != 0 {
		aA = g
		aB = A
		aC = at
		aD = df
		aE = au
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	fD = base.B2i32(dg&31 != 12)
	if dg&31 != 12 {
		aA = g
		aB = A
		aC = at
		aD = fD
		aE = au
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	di = dh & -2
	b0 = di
	aP = di
	v = dh
	goto M
N:
	aQ = b0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17921028 {
		dk = aQ
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if b1 != 0 {
		aQ = b1
		goto aU
	}
	b2 = b1
	goto O
P:
	m.StepsLeft = b - 1
	Fn3913(m, aP, 17921028)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = g
		k = A
		l = d
		n = b2
		o = aP
		p = c
		q = v
		s = D
		t = E
		r = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dl = d + 20
	if v&1 == 0 {
		goto aV
	}
	X = dl
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	fK = base.B2i32(dm == 0)
	if dm == 0 {
		ce = g
		a0 = A
		a1 = X
		a2 = fK
		a3 = v
		goto ae
	}
	fL = base.B2i32(g <= 0)
	if g <= 0 {
		aF = g
		bc = A
		bd = X
		be = fL
		bf = v
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fM
	fN = base.B2i32(g == 1)
	if g == 1 {
		dQ = g
		a7 = A
		a8 = X
		cg = fN
		a9 = v
		goto ak
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	dn = base.B2i32(g != 2)
	if g != 2 {
		aF = g
		bc = b3
		bd = X
		be = dn
		bf = v
		goto l
	}
	aR = c + 12
	N = b3
	ah = X
	b4 = dn
	goto U
aV:
	fJ = *(*int32)(unsafe.Add(a, uint32(dl)))
	X = fJ
	goto aW
V:
	b5 = 0
	fP = m.G1
	if fP == 2 {
		goto aX
	}
	aS = aR
	dp = b5
aY:
	fW = m.G1
	if fW == 2 {
		goto aZ
	}
	dq = b5
a0:
	f3 = m.G1
	if f3 == 0 {
		goto a1
	}
	Y = dp
	ds = b5
a2:
	f4 = m.G1
	if f4 == 0 {
		goto a3
	}
a4:
	f6 = m.G1
	dt = 0
	if base.B2i32(f6 == dt)|base.B2i32(dq == dt) != 0 {
		goto a5
	}
	b6 = Y
a6:
	f9 = m.G1
	if f9 == 0 {
		goto a7
	}
a8:
	du = b6
a9:
	ga = m.G1
	if ga == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dx = 1
	gk = m.G1
	if gk == dx {
		j = aR
		k = N
		l = d
		n = ah
		o = b4
		p = c
		q = v
		s = D
		t = E
		r = dx
		goto a
	}
	dy = dw
	goto W
aX:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(do)))
	fV = *(*int32)(unsafe.Add(a, uint32(do)+4))
	aS = fU
	dp = fV
	goto aY
bb:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aS
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = Y
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	dw = 0
	goto m
aZ:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	dq = f2
	goto a0
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(aS)))
	Y = dr
	ds = base.B2i32(dr == 0)
	goto a2
a3:
	if ds != 0 {
		goto n
	}
	if Y&3 != 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if f5&31 == 5 {
		du = Y
		goto a9
	}
n:
	goto a4
a5:
	m.StepsLeft = b - 1
	f7 = Fn5985(m, Y, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bb
	}
	b6 = f7
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6
	goto a8
ba:
	dw = du
	goto m
X:
	dz = 0
	gm = base.B2i32(N == 2)
	if N == 2 {
		bg = gm
		ai = N
		h = ah
		u = dz
		ab = v
		goto f
	}
	av = c + 8
	b7 = dz
	goto Y
Z:
	aT = 0
	gp = m.G1
	if gp == 2 {
		goto bc
	}
	aw = av
	dA = aT
	dB = aT
bd:
	gx = m.G1
	if gx == 2 {
		goto be
	}
	ax = aT
bf:
	gE = m.G1
	if gE == 0 {
		goto bg
	}
	Z = dA
	dE = aT
	ay = dB
bh:
	gG = m.G1
	if gG == 0 {
		goto bi
	}
bj:
	gI = m.G1
	dF = 0
	if base.B2i32(gI == dF)|base.B2i32(ax == dF) != 0 {
		goto bk
	}
	b9 = Z
bl:
	gL = m.G1
	if gL == 0 {
		goto bm
	}
bn:
	aU = b9
bo:
	gM = m.G1
	if gM != 0 {
		goto bp
	}
	az = ay + 12
bq:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(ax == 1) != 0 {
		goto br
	}
	aV = aU
bs:
	gQ = m.G1
	if gQ == 0 {
		goto bt
	}
	aW = aV
bu:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ax == 2) != 0 {
		goto bv
	}
bw:
	gU = m.G1
	if gU == 0 {
		goto bx
	}
	ca = aW
by:
	gV = m.G1
	if gV == 0 {
		goto bz
	}
	cb = ca
bA:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ax == 3) != 0 {
		goto bB
	}
bC:
	gY = m.G1
	if gY == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g8 = m.G1
	if g8 == 1 {
		j = av
		k = N
		l = d
		n = ah
		o = b7
		p = c
		q = v
		s = D
		t = E
		r = 2
		goto a
	}
	cd = dI
	goto aa
bc:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(b8)))
	gv = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aw = gu
	dA = gv
	dB = gw
	goto bd
c:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = aZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aX
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = ay
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	dI = 0
	goto o
be:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ax = gD
	goto bf
bg:
	gF = m.G0
	dC = gF - 16
	m.G0 = dC
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	Z = dD
	dE = base.B2i32(dD == 0)
	ay = dC
	goto bh
bi:
	if dE != 0 {
		goto p
	}
	if Z&3 != 0 {
		goto p
	}
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gH&31 == 5 {
		aU = Z
		goto bo
	}
p:
	goto bj
bk:
	m.StepsLeft = b - 1
	gJ = Fn5985(m, Z, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		aX = aw
		aY = Z
		aZ = 0
		goto c
	}
	b9 = gJ
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	goto bn
bp:
	az = aw
	goto bq
br:
	m.StepsLeft = b - 1
	gO = Fn7504(m, aU, az)
	a = m.M
	b = m.StepsLeft
	dG = 1
	gP = m.G1
	if gP == dG {
		aX = az
		aY = aU
		aZ = dG
		goto c
	}
	aV = gO
	goto bs
bt:
	if aV != 0 {
		ca = aV
		goto by
	}
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if gR != 0 {
		cb = dH
		goto bA
	}
	aW = dH
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3887(m, aW, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		aX = az
		aY = aW
		aZ = 2
		goto c
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.G0 = ay + 16
	dI = ca
	goto o
bB:
	m.StepsLeft = b - 1
	Fn3887(m, cb, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		aX = az
		aY = cb
		aZ = 3
		goto c
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn3914(m, d, 16872366)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		j = aA
		k = aB
		l = d
		n = aC
		o = aD
		p = c
		q = aE
		s = D
		t = E
		r = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	he = m.G1
	if he == 2 {
		goto bE
	}
	a4 = 16838476
bF:
	hl = m.G1
	if hl == 2 {
		goto bG
	}
	cf = 0
bH:
	hs = m.G1
	dJ = 0
	if base.B2i32(hs == dJ)|base.B2i32(cf == dJ) != 0 {
		goto bI
	}
	a5 = a4
bJ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(cf == 1) != 0 {
		goto bK
	}
	dL = a5
bL:
	hy = m.G1
	if hy == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hJ = m.G1
	if hJ == 1 {
		j = ce
		k = a0
		l = d
		n = a1
		o = a2
		p = c
		q = a3
		s = D
		t = E
		r = 4
		goto a
	}
	a6 = dP
	goto ag
bE:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	a4 = hk
	goto bF
r:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dN
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + dO
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = dM
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + dO
	dP = 0
	goto q
bG:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cf = hr
	goto bH
bI:
	m.StepsLeft = b - 1
	ht = Fn7437(m, a4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		dM = a4
		dN = 0
		goto r
	}
	a5 = ht
	goto bJ
bK:
	m.StepsLeft = b - 1
	hw = Fn8326(m, a5)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hx = m.G1
	if hx == dK {
		dM = a5
		dN = dK
		goto r
	}
	dL = hw
	goto bL
bM:
	dP = dL
	goto q
ah:
	m.StepsLeft = b - 1
	Fn3887(m, a6, 16872254, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		j = a6
		k = a0
		l = d
		n = a1
		o = a2
		p = c
		q = a3
		s = D
		t = E
		r = 5
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	ba = c + 12
	goto am
an:
	ch = 0
	hP = m.G1
	if hP == 2 {
		goto bN
	}
	bb = ba
	dS = ch
bO:
	hW = m.G1
	if hW == 2 {
		goto bP
	}
	dT = ch
bQ:
	h3 = m.G1
	if h3 == 0 {
		goto bR
	}
	aa = dS
	dV = ch
bS:
	h4 = m.G1
	if h4 == 0 {
		goto bT
	}
bU:
	h6 = m.G1
	dW = 0
	if base.B2i32(h6 == dW)|base.B2i32(dT == dW) != 0 {
		goto bV
	}
	ci = aa
bW:
	h9 = m.G1
	if h9 == 0 {
		goto bX
	}
bY:
	dX = ci
bZ:
	ia = m.G1
	if ia == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	il = m.G1
	if il == 1 {
		j = ba
		k = a7
		l = d
		n = a8
		o = cg
		p = c
		q = a9
		s = D
		t = E
		r = 6
		goto a
	}
	cj = dZ
	goto ao
bN:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 8
	hT = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(dR)))
	hV = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bb = hU
	dS = hV
	goto bO
b1:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bb
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aa
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	dZ = 0
	goto s
bP:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = h2
	goto bQ
bR:
	dU = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = dU
	dV = base.B2i32(dU == 0)
	goto bS
bT:
	if dV != 0 {
		goto t
	}
	if aa&3 != 0 {
		goto t
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h5&31 == 5 {
		dX = aa
		goto bZ
	}
t:
	goto bU
bV:
	m.StepsLeft = b - 1
	h7 = Fn5985(m, aa, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		goto b1
	}
	ci = h7
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ci
	goto bY
b0:
	dZ = dX
	goto s
ap:
	bg = cj
	ai = a7
	h = a8
	u = 0
	ab = a9
	goto f
aq:
	d0 = 1
	m.StepsLeft = b - 1
	Fn8492(m, aF, d0, 2)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == d0 {
		j = aF
		k = bc
		l = d
		n = bd
		o = be
		p = c
		q = bf
		s = D
		t = E
		r = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ir = *(*int32)(unsafe.Add(a, uint32(h)+60))
	bh = ir
	goto au
av:
	if bh != 0 {
		c2 = bh
		bL = ai
		bM = d
		bN = h
		bO = u
		bP = f
		bQ = c
		bR = ab
		bY = D
		bZ = E
		goto aI
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+12))
	fc = base.I64_extend_i32_s(d1)
	ac = d1
	H = fc + 20
	F = fc
	goto aw
ax:
	ck = 0
	iv = m.G1
	if iv == 2 {
		goto b2
	}
	c5 = H
	d2 = ck
	d3 = ck
b3:
	iC = m.G1
	if iC == 2 {
		goto b4
	}
	cm = ck
b5:
	iJ = m.G1
	if iJ == 0 {
		goto b6
	}
	aG = d2
	bi = d3
b7:
	iL = m.G1
	if aG != 0 {
		goto b8
	}
	d4 = 1
b9:
	if d4 != 0 {
		goto ca
	}
	d7 = aG
cb:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(cm == 1) != 0 {
		goto cc
	}
	d9 = bi
cd:
	ea = d9
ce:
	iT = m.G1
	if iT == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i3 = m.G1
	if i3 == 1 {
		j = ac
		k = ai
		l = d
		n = h
		o = u
		p = c
		q = ab
		s = H
		t = F
		r = 8
		goto a
	}
	w = ed
	goto ay
b2:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 16
	iz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(iz)))
	lK = *(*int64)(unsafe.Add(a, uint32(cl)))
	iA = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	c5 = lK
	d2 = iB
	d3 = iA
	goto b3
v:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = ec
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int64)(unsafe.Add(a, uint32(co))) = c5
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = bi
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	ed = 0
	goto u
b4:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cm = iI
	goto b5
b6:
	iK = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = iK
	bi = 0
	goto b7
b8:
	d4 = iL
	goto b9
ca:
	iM = m.G1
	d5 = 0
	if base.B2i32(iM == d5)|base.B2i32(cm == d5) != 0 {
		goto cg
	}
	cn = aG
ch:
	iP = m.G1
	if cn != 0 {
		goto ci
	}
	d6 = 1
cj:
	if d6 == 0 {
		ea = bi
		goto ce
	}
	d7 = cn
	goto cb
cg:
	m.StepsLeft = b - 1
	iN = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		eb = aG
		ec = 0
		goto v
	}
	cn = iN
	goto ch
ci:
	d6 = iP
	goto cj
cc:
	m.StepsLeft = b - 1
	iR = Fn1588(m, c5)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	iS = m.G1
	if iS == d8 {
		eb = d7
		ec = d8
		goto v
	}
	d9 = iR
	goto cd
cf:
	ed = ea
	goto u
az:
	if w == 0 {
		e4 = ac
		e5 = w
		e6 = d
		e7 = h
		e8 = u
		e9 = f
		bV = c
		fa = ab
		db = H
		fg = F
		goto aO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ef = ee + 16
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+1)))
	if i5&32 != 0 {
		goto ck
	}
	cp = ef
cl:
	if ac != 0 {
		goto cm
	}
cn:
	cq = ac + w
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = 0
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = fd
	*(*int64)(unsafe.Add(a, uint32(cq))) = fd
	i7 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = i7 + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(h)))
	O = i8
	ad = cp
	goto aA
ck:
	i6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	cp = i6
	goto cl
cm:
	base.MemoryCopy(m, w, cp, ac)
	goto cn
aB:
	ja = m.G1
	if ja == 2 {
		goto co
	}
	eg = z
	eh = z
	e = O
	aH = z
	ei = z
	bj = u
	ej = z
	aj = w
	bk = 3
	c6 = F
	aN = F
cp:
	jo = m.G1
	if jo == 2 {
		goto cq
	}
	J = z
cr:
	jv = m.G1
	if jv == 0 {
		goto cs
	}
	em = eg
	ae = ej
ct:
	jw = m.G1
	if jw == 0 {
		goto cu
	}
	cC = em
	cD = eh
	aL = aH
	x = ei
	i = bj
cv:
	jB = m.G1
	eu = 0
	if base.B2i32(jB == eu)|base.B2i32(J == eu) != 0 {
		goto cw
	}
	y = cD
cx:
	jE = m.G1
	if jE == 0 {
		goto cy
	}
	bo = cC
cz:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(J == 1) != 0 {
		goto cA
	}
	am = bo
cB:
	jI = m.G1
	if jI == 0 {
		goto cC
	}
	bp = aL
cD:
	jK = m.G1
	if jK == 0 {
		goto cE
	}
	bq = bp
cF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(J == 2) != 0 {
		goto cG
	}
	cE = bq
cH:
	jP = m.G1
	if jP == 0 {
		goto cI
	}
	ey = cE
cJ:
	ez = ey
cK:
	jU = m.G1
	if jU == 0 {
		goto cL
	}
	P = ez
cM:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(J == 3) != 0 {
		goto cN
	}
cO:
	jY = m.G1
	if jY == 0 {
		goto cP
	}
	an = am
cQ:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(J == 4) != 0 {
		goto cR
	}
	eA = y
cS:
	j5 = m.G1
	if j5 == 0 {
		goto cT
	}
	br = eA
cU:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(J == 5) != 0 {
		goto cV
	}
	bs = an
cW:
	ka = m.G1
	if ka == 0 {
		goto cX
	}
	eN = bs
cY:
	G = eN
	ag = br
	ap = P
	aq = x
	ar = i
d:
	kl = m.G1
	if kl == 0 {
		goto cZ
	}
	bw = e
c0:
	kn = m.G1
	if kn == 0 {
		goto c1
	}
	bx = bw
c2:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(J == 6) != 0 {
		goto c3
	}
	cQ = ag
c4:
	ks = m.G1
	if ks == 0 {
		goto c5
	}
	eP = bx
c6:
	eQ = cQ
	eR = eP
c7:
	kx = m.G1
	if kx == 0 {
		goto c8
	}
	cR = eR
c9:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(J == 7) != 0 {
		goto da
	}
db:
	kB = m.G1
	if kB == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	cS = G
dc:
	kC = m.G1
	if kC == 0 {
		goto dd
	}
	eS = cS
de:
	by = O
	bz = w
	bA = d
	bB = eS
	bC = h
	bD = u
	bE = f
	bF = c
	bG = ad
	bW = H
	bX = F
h:
	kD = m.G1
	if kD == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kN = m.G1
	if kN == 1 {
		j = eT
		k = cT
		l = cU
		n = cV
		o = cW
		p = cX
		q = cY
		s = c7
		t = c8
		r = 9
		goto a
	}
	bH = eV
	eW = cT
	bI = cU
	as = cV
	cZ = cW
	c0 = eU
	bJ = cX
	c1 = cY
	c9 = c7
	da = c8
	goto aC
co:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 52
	je = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(B)))
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	lL = *(*int64)(unsafe.Add(a, uint32(B)+12))
	lM = *(*int64)(unsafe.Add(a, uint32(B)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(B)+32))
	jj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+44))
	jl = *(*int32)(unsafe.Add(a, uint32(B)+48))
	jm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(B)+36))
	eg = ji
	eh = jn
	e = jf
	aH = jj
	ei = jk
	bj = jm
	ej = jl
	aj = jg
	bk = jh
	c6 = lL
	aN = lM
	goto cp
b:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = W
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = c6
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = ae
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 52
	eT = O
	cT = w
	cU = d
	cV = h
	cW = u
	eU = f
	cX = c
	cY = ad
	c7 = H
	c8 = F
	eV = 0
	goto w
cq:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	J = ju
	goto cr
cs:
	ek = m.G0
	el = ek - 16
	m.G0 = el
	em = ek
	ae = el
	goto ct
cu:
	if bj != 0 {
		af = bj
		goto x
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	en = *(*int32)(unsafe.Add(a, uint32(jx)))
	if en != 0 {
		af = en
		goto x
	}
	ak = aH
	K = -1
	al = 0
i:
	aK = 1
	cx = base.B2i32(aK < K)
	if aK < K {
		cy = aK
		cz = cx
		cA = ak
		cB = K
		bn = al
		goto y
	}
	if K != 0 {
		G = aK
		ag = cx
		ap = ak
		aq = K
		ar = al
		goto d
	}
	cy = aK
	cz = cx
	cA = ak
	cB = K
	bn = al
y:
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn
	cC = cy
	cD = cz
	aL = cA
	x = cB
	i = bn
	goto cv
x:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = eo - 1
	if eo <= 0 {
		ak = aH
		K = cr
		al = af
		goto i
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = jy + cr<<4
	ep = aH
	aI = cr
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if eq == 0 {
		es = ep
		goto z
	}
	bl = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl+eq))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bl+af))))
	if ct == cu {
		goto di
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[11]))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[11]))))
	if er != jz {
		es = er
		goto z
	}
dj:
	bl = bl + 1
	goto dh
dk:
	ak = cw
	K = -1
	al = af
	goto i
z:
	if aI != 0 {
		cw = es
		goto A
	}
	aJ = 0
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+af))))
	if bm == cv {
		goto dm
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[11]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[11]))))
	if et != jA {
		cw = et
		goto A
	}
dn:
	aJ = aJ + 1
	goto dl
di:
	if ct != 0 {
		goto dj
	}
	ak = cu
	K = aI
	al = af
	goto i
A:
	if 0 < aI {
		cs = cs - 16
		ep = cw
		aI = aI - 1
		goto dg
	}
	goto dk
dm:
	if bm != 0 {
		goto dn
	}
	cy = aJ
	cz = bm
	cA = cv
	cB = 0
	bn = af
	goto y
cw:
	m.StepsLeft = b - 1
	jC = Fn1608(m, 16919893, ae)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		Q = cC
		R = cD
		S = e
		T = aL
		U = x
		V = i
		W = 0
		goto b
	}
	y = jC
	goto cx
cy:
	if y != 0 {
		bo = ae + 12
		goto cz
	}
	G = 7
	ag = y
	ap = aL
	aq = x
	ar = i
	goto d
cA:
	ev = 0
	m.StepsLeft = b - 1
	jG = Fn1632(m, e, y, -1, 128, ev, bo, ev)
	a = m.M
	b = m.StepsLeft
	ew = 1
	jH = m.G1
	if jH == ew {
		Q = bo
		R = y
		S = e
		T = aL
		U = x
		V = i
		W = ew
		goto b
	}
	am = jG
	goto cB
cC:
	jJ = *(*int32)(unsafe.Add(a, _consts[13]))
	bp = base.B2i32(jJ == 0)
	goto cD
cE:
	if bp != 0 {
		ez = bp
		goto cK
	}
	jL = *(*int32)(unsafe.Add(a, _consts[14]))
	bq = jL
	goto cF
cG:
	m.StepsLeft = b - 1
	jN = m.T0[bq].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		Q = am
		R = y
		S = e
		T = bq
		U = x
		V = i
		W = 2
		goto b
	}
	cE = jN
	goto cH
cI:
	jQ = 18703064
	jR = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = jR - cE
	jS = 18703100
	jT = *(*int32)(unsafe.Add(a, _consts[16]))
	ex = jT - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = ex
	ey = ex
	goto cJ
cL:
	jV = *(*int32)(unsafe.Add(a, _consts[17]))
	P = jV
	goto cM
cN:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		Q = am
		R = y
		S = e
		T = P
		U = x
		V = i
		W = 3
		goto b
	}
	goto cO
cP:
	if am != 0 {
		G = am
		ag = y
		ap = P
		aq = x
		ar = i
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(x)
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	j0 = jZ | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+202)) = uint8(j0)
	j1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	an = j1
	goto cQ
cR:
	m.StepsLeft = b - 1
	j3 = Fn1633(m, an)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		Q = an
		R = y
		S = e
		T = P
		U = x
		V = i
		W = 4
		goto b
	}
	eA = j3
	goto cS
cT:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	eB = j6 & 247
	*(*uint8)(unsafe.Add(a, uint32(e)+202)) = uint8(eB)
	br = eB
	goto cU
cV:
	m.StepsLeft = b - 1
	j8 = Fn1639(m, an)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		Q = an
		R = br
		S = e
		T = P
		U = x
		V = i
		W = 5
		goto b
	}
	bs = j8
	goto cW
cX:
	if bs != 0 {
		G = bs
		ag = br
		ap = P
		aq = x
		ar = i
		goto d
	}
	eC = 0
	if i == eC {
		goto do
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eD <= 0 {
		goto dp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eE = eD - 1
	ao = eE
	cG = cF + eE<<4
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if eF == 0 {
		goto B
	}
	cH = eF
	cI = i
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if cJ == eG {
		goto ds
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11]))))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[11]))))
	if kc != kd {
		goto B
	}
dt:
	eI = 1
	cH = cH + eI
	cI = cI + eI
	goto dr
j:
	if bv != 0 {
		cS = bv
		goto dc
	}
	eN = 1
	goto cY
e:
	bv = bu
	goto j
k:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(cM+cL<<4)+4))
	if cO == cN {
		bu = cN
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(eL)))
	cP = *(*int32)(unsafe.Add(a, uint32(kh)+64))
	ki = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ki != 17924664 {
		bu = cN
		goto e
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+52))
	if kk != 0 {
		goto du
	}
	eM = cP
dv:
	bv = eM
	goto j
do:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = eC
	cM = kb
	goto k
dp:
	bv = 0
	goto j
dw:
	bu = eK
	goto e
B:
	if ao != 0 {
		goto C
	}
	bt = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[12]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bt+i))))
	if cK == eJ {
		goto dy
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[11]))))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[11]))))
	if ke != kf {
		goto C
	}
dz:
	bt = bt + 1
	goto dx
ds:
	if cJ != 0 {
		goto dt
	}
	eH = 0
	if ao < eH {
		bu = eH
		goto e
	}
	cL = ao
	cM = cF
	goto k
C:
	eK = 0
	if eK < ao {
		ao = ao - 1
		cG = cG - 16
		goto dq
	}
	goto dw
dy:
	if cK != 0 {
		goto dz
	}
	cL = 0
	cM = cF
	goto k
du:
	eM = 0
	goto dv
cZ:
	if aj == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	if bk&1 == 0 {
		by = O
		bz = w
		bA = d
		bB = G
		bC = h
		bD = u
		bE = f
		bF = c
		bG = ad
		bW = H
		bX = F
		goto h
	}
	km = *(*int32)(unsafe.Add(a, _consts[13]))
	bw = base.B2i32(km == 0)
	goto c0
c1:
	if bw != 0 {
		eQ = ag
		eR = bw
		goto c7
	}
	ko = *(*int32)(unsafe.Add(a, _consts[14]))
	bx = ko
	goto c2
c3:
	m.StepsLeft = b - 1
	kq = m.T0[bx].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		Q = G
		R = ag
		S = bx
		T = ap
		U = aq
		V = ar
		W = 6
		goto b
	}
	cQ = kq
	goto c4
c5:
	kt = 18703064
	ku = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ku - cQ
	kv = 18703100
	kw = *(*int32)(unsafe.Add(a, _consts[16]))
	eO = kw - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = eO
	eP = eO
	goto c6
c8:
	ky = *(*int32)(unsafe.Add(a, _consts[17]))
	cR = ky
	goto c9
da:
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		Q = G
		R = eQ
		S = cR
		T = ap
		U = aq
		V = ar
		W = 7
		goto b
	}
	goto db
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(aM))) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = bk
	fe = *(*int64)(unsafe.Add(a, _consts[18]))
	if fe < aN {
		goto dA
	}
	ff = fe
dB:
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ff
	eS = 0
	goto de
dA:
	ff = aN
	goto dB
df:
	m.G0 = ae + 16
	eT = by
	cT = bz
	cU = bA
	cV = bC
	cW = bD
	eU = bE
	cX = bF
	cY = bG
	c7 = bW
	c8 = bX
	eV = bB
	goto w
aD:
	kP = *(*int32)(unsafe.Add(a, uint32(as)+56))
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = kP - 1
	kQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bK = kQ
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1474(m, bK, bH)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = bH
		k = bK
		l = bI
		n = as
		o = cZ
		p = bJ
		q = c1
		s = c9
		t = da
		r = 10
		goto a
	}
	goto aG
aH:
	m.G0 = bJ + 16
	m.StepsLeft = b
	return bI
aJ:
	kV = m.G1
	if kV == 2 {
		goto dC
	}
	bS = 16837799
dD:
	k2 = m.G1
	if k2 == 2 {
		goto dE
	}
	c3 = 0
dF:
	k9 = m.G1
	eX = 0
	if base.B2i32(k9 == eX)|base.B2i32(c3 == eX) != 0 {
		goto dG
	}
	bT = bS
dH:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c3 == 1) != 0 {
		goto dI
	}
	eZ = bT
dJ:
	lf = m.G1
	if lf == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lq = m.G1
	if lq == 1 {
		j = c2
		k = bL
		l = bM
		n = bN
		o = bO
		p = bQ
		q = bR
		s = bY
		t = bZ
		r = 11
		goto a
	}
	bU = e3
	goto aK
dC:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	bS = k1
	goto dD
E:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = e1
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	e2 = 4
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + e2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = e0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + e2
	e3 = 0
	goto D
dE:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	c3 = k8
	goto dF
dG:
	m.StepsLeft = b - 1
	la = Fn7437(m, bS)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		e0 = bS
		e1 = 0
		goto E
	}
	bT = la
	goto dH
dI:
	m.StepsLeft = b - 1
	ld = Fn8326(m, bT)
	a = m.M
	b = m.StepsLeft
	eY = 1
	le = m.G1
	if le == eY {
		e0 = bT
		e1 = eY
		goto E
	}
	eZ = ld
	goto dJ
dK:
	e3 = eZ
	goto D
aL:
	m.StepsLeft = b - 1
	Fn3887(m, bU, 16900393, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		j = bU
		k = bL
		l = bM
		n = bN
		o = bO
		p = bQ
		q = bR
		s = bY
		t = bZ
		r = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(bV))) = db
	lv = *(*int32)(unsafe.Add(a, _consts[19]))
	c4 = lv
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3887(m, c4, 16840364, bV)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		j = c4
		k = e5
		l = e6
		n = e7
		o = e8
		p = bV
		q = fa
		s = db
		t = fg
		r = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1752(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var q, j, ap, aq, B, ar, r, as, at, C, s, au, D, av, E, F int64
	var aw, ax, ay, d, g, G, az, aA, aB, H, I, t, J, aC, aD, c int64
	var bl, bm, bn, bo, aE, aF, aG, u, aH, K, aI, aJ, e, aK, aL, v int64
	var L, N, aM, O, h, P, f, aN, aO, i int64
	var k, bp, aP, Q, bq, aQ, br, bs, R, bt, bu, bv, aR, w, aS, bw int32
	var aT, bx, by, bz, bA, bB, aU, bC, aV, bD, aW, aX, bE, bF, bG, S int32
	var T, bH, U, aY, V, bI, aZ, a0, W, bJ, X, x, a1, bK, bL, a2 int32
	var bM, bN, Y, a3, bO, bP, bQ, a4, a5, a6, y, Z, bR, bS, bT, aa int32
	var ab, bU, bV, a7, a8, bW, bX, a9, ac, ba, bY, ad, ae, bZ, b0, af int32
	var b1, b2, z, A, l, bb, bc, bd, b3, be, ag, n, ah, ai, bf, aj int32
	var ak, bg, al, bh, o, bi, bj, bk, b4, am, an, p, b5, ao, b6, b7 int32
	q = 0
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))))
	switch bp {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 27:
		e = j
		goto b
	case 3:
		goto h
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 18:
		goto K
	case 19:
		goto L
	case 20:
		goto M
	case 21:
		goto N
	case 22:
		goto O
	case 23:
		goto P
	case 24:
		goto Q
	case 25:
		goto R
	case 26:
		goto S
	default:
	case 29:
		goto T
	case 30:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
a:
	i = 1
c:
	m.StepsLeft = b
	return i
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[21]))))
	if b5&70 == 0 {
		i = f
		goto c
	}
	ao = base.I32_wrap_i64(f) + l0 + 1
	aN = f
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	aO = aN + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[21]))))
	if b7&70 != 0 {
		ao = ao + 1
		aN = aO
		goto V
	}
	i = aO
	goto c
f:
	z = 0
	A = aX
	l = aW
	v = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((A-58)&255) <= 245 {
		goto X
	}
	bd = l
Y:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(l0+1)))))
	z = z + 1
	A = b3
	l = bd
	v = v + 1
	goto W
b:
	af = l0 + base.I32_wrap_i64(e)
	aK = e - 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = aK + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[21]))))
	if b2&70 != 0 {
		af = af + 1
		aK = aL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aL
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 110
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return 0
U:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bZ != 187 {
		e = j
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b0 != 191 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return 3
v:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bX != 39 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 155
	a9 = l0 + 1
	aG = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aG + 1
	ac = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[21]))))
	if bY&8 != 0 {
		a9 = ac
		aG = u
		goto aa
	}
	if ba == 39 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	ad = ac
	K = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 0 {
		goto j
	}
	if ae == 39 {
		goto j
	}
	ad = ad + 1
	K = K + 1
	goto ad
w:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[20]))))
	if 2 < uint32(bN) {
		e = j
		goto b
	}
	Y = l0 + 2
	aD = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aD + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[20]))))
	if uint32(bO) < 3 {
		Y = Y + 1
		aD = c
		goto ae
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[21]))))
	if bP&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(c)-1))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[11]))))
	bn = base.I64_rem_s(c^(bl*3^bm<<2), int64(127))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bn))+uint32(_consts[22]))))
	if a5 != 0 {
		goto ag
	}
k:
	m.StepsLeft = b
	return c
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aZ == 0 {
		goto ah
	}
	a0 = aZ
	d = 1
	g = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = a0 & 255
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[21]))))
	if bJ&70 != 0 {
		goto aj
	}
	if W != 40 {
		goto l
	}
	if g <= 0 {
		goto l
	}
	X = l0 + base.I32_wrap_i64(d) + 1
	G = d + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if x == 0 {
		goto al
	}
	az = G + 1
	if x != 41 {
		goto am
	}
an:
	if x == 41 {
		i = az
		goto c
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return G
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	V = l0 + 1
	ax = q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 246 <= uint32((bI-58)&255) {
		V = V + 1
		ax = ay
		goto ao
	}
	i = ay
	goto c
ap:
	U = l0 + 1
	F = 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY == 0 {
		goto ar
	}
	aw = F + 1
	if aY != 93 {
		U = U + 1
		F = aw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aw
h:
	aW = 156
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 48 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bE|32 != 120 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[21]))))
	if bG&8 == 0 {
		goto f
	}
	S = l0 + 3
	E = 3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[21]))))
	if bH&8 == 0 {
		goto at
	}
au:
	S = S + 1
	E = E + 1
	goto as
S:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 245 < uint32((bD-58)&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 142
	goto a
av:
	if k == 39 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return s
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return av
ax:
	aU = aP
	C = 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aU&255 {
		goto az
	}
	au = C
aA:
	D = au + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(D)))))
	if aV != 0 {
		aU = aV
		C = D
		goto ay
	}
	av = D
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 115
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 103
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	goto a
C:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bB != 124 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 112
	m.StepsLeft = b
	return 2
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bA != 61 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
F:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bz - 61 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch by - 60 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 54
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bx == 61 {
		goto aI
	}
	at = 1
aJ:
	m.StepsLeft = b
	return at
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 111
	goto a
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bv != 42 {
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aR == 0 {
		goto i
	}
	w = l0 + 3
	aS = aR
	r = 3
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS&255 == 42 {
		goto aL
	}
aM:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aT == 0 {
		as = r
		goto n
	}
	w = w + 1
	aS = aT
	r = r + 1
	goto aK
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 109
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 107
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 22
	goto a
D:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bs - 45 {
	case 0:
		goto aN
	default:
	case 17:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 108
	goto a
z:
	Q = l0 + 1
	ap = q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aQ = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[21]))))
	if br&aQ != 0 {
		Q = Q + aQ
		ap = aq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return aq
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aP != 0 {
		goto ax
	}
	av = 1
	goto m
B:
	if k != 93 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 113
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bu == 62 {
		goto aQ
	}
	ar = 2
aR:
	m.StepsLeft = b
	return ar
aN:
	R = l0 + 2
	B = 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch bt {
	case 0, 10:
		goto aT
	default:
	}
	R = R + 1
	B = B + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return B
aQ:
	ar = 3
	goto aR
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return as
aU:
	as = r + 1
	goto n
aL:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw == 47 {
		goto aU
	}
	goto aM
aI:
	at = 2
	goto aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 105
	m.StepsLeft = b
	return 2
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 56
	m.StepsLeft = b
	return 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 106
	m.StepsLeft = b
	return 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 58
	m.StepsLeft = b
	return 2
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 104
	goto a
az:
	s = C + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(s)))))
	if bC != k {
		goto av
	}
	au = s
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 118
	m.StepsLeft = b
	return s
at:
	if T != 95 {
		p = T
		f = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return F
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return aC
ah:
	aC = 1
	goto o
aV:
	if J != 0 {
		i = t
		goto c
	}
	aC = t
	goto o
g:
	goto aV
p:
	I = aB + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(I)))))
	if a2 != 0 {
		a0 = a2
		d = I
		g = H
		goto ai
	}
	t = I
	J = H
	goto g
aj:
	aB = d
	H = g + 1
	goto p
l:
	if W != 58 {
		t = d
		J = g
		goto g
	}
	aA = d + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(aA)))))
	if bL != 58 {
		t = d
		J = g
		goto g
	}
	aB = aA
	H = g
	goto p
am:
	a1 = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[21]))))
	if bK&a1 == 0 {
		X = X + a1
		G = az
		goto ak
	}
	goto an
af:
	e = c + 1
	goto b
q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	goto k
ag:
	a6 = a5
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = a6 & 255
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))))
	if c != bo {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[25]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[26]))))
	if a4&223 != bR {
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bS != bT&223 {
		goto e
	}
	if c < 3 {
		goto q
	}
	aa = l0 + 2
	ab = Z + 17922050
	aE = c - 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bU != bV&223 {
		goto e
	}
	a7 = 1
	aF = aE - 1
	if aF != 0 {
		aa = aa + a7
		ab = ab + a7
		aE = aF
		goto aX
	}
	goto q
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[28]))))
	if a8 != 0 {
		a6 = a8
		goto aW
	}
	goto k
r:
	m.StepsLeft = b
	return aJ + aI
ab:
	aH = 1
	if u&aH == 0 {
		aI = u
		aJ = aH
		goto r
	}
	goto ac
aY:
	aI = K
	aJ = base.I64_extend_i32_u(base.B2i32(ae != 0))
	goto r
j:
	goto aY
s:
	if (o|32)&255 != 101 {
		p = o
		f = h
		goto d
	}
	bj = l0 + bh
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if uint32((bk-58)&255) <= 245 {
		goto aZ
	}
a0:
	if bi == 156 {
		goto a1
	}
a2:
	am = base.I32_wrap_i64(h) + l0 + 2
	P = h + 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((an-58)&255) <= 245 {
		goto a4
	}
a5:
	am = am + 1
	P = P + 1
	goto a3
t:
	n = be
	ai = 154
	aj = l
	N = v
	ag = n
	ah = ai
	bf = aj
	L = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto a6
	}
	ak = base.I32_wrap_i64(L)
	aM = L
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = ak + 1
	O = aM + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(l0+1)))))
	if 245 < uint32((al-58)&255) {
		ak = bg
		aM = O
		goto a7
	}
	if al&255 != 95 {
		bh = bg
		o = al
		bi = bf
		h = O
		goto s
	}
	n = 0
	ai = 183
	N = O
	ag = n
	ah = ai
	L = N
	goto u
a8:
	be = 1
	goto t
X:
	bb = A & 255
	if bb == 95 {
		bc = 183
		*(*int32)(unsafe.Add(a, uint32(l1))) = bc
		bd = bc
		goto Y
	}
	if bb != 46 {
		bh = z
		o = A
		bi = l
		h = v
		goto s
	}
	if l != 156 {
		goto a8
	}
	be = 0
	goto t
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	n = 1
	aj = ah
	ag = n
	bf = aj
	goto u
aZ:
	switch bk - 43 {
	case 0, 2:
	default:
		p = o
		f = h
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	if uint32((b4-58)&255) < 246 {
		p = o
		f = h
		goto d
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 154
	goto a2
a4:
	if an&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 183
		goto a5
	}
	p = an
	f = P
	goto d
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, h, L, aL, g, w, z, A, b5, b6, br, bs int32
	var ae, b7, bt, dU, dV, dW, dX, dY, dZ, d0, i, d1, d2, b8, b9, d3 int32
	var aM, b, t, d4, d5, bu, d6, d7, d8, af, aN, P, S, d9, ca, ea int32
	var cb, bv, eb, ec, aO, ed, cc, bw, ee, cd, aP, ag, ef, ce, cf, cg int32
	var W, X, ch, eg, eh, ei, ej, aQ, ek, aR, el, em, ci, en, aS, eo int32
	var cj, ck, ep, cl, aT, cm, cn, co, cp, cq, bx, by, eq, er, cr, es int32
	var et, cs, ct, aU, aV, Y, Q, e, eu, ev, cu, aW, aX, ew, ex, aY int32
	var ey, ez, eA, bz, cv, eB, ah, bA, cw, ai, aZ, a0, a1, eC, eD, eE int32
	var bB, bC, bD, bE, eF, eG, aj, cx, bF, bG, eH, a2, eI, eJ, eK, cy int32
	var eL, a3, eM, eN, a4, a5, eO, cz, bH, cA, cB, cC, cD, cE, cF, f int32
	var bI, J, ak, al, eP, a6, eQ, eR, cG, eS, eT, am, eU, cH, cI, cJ int32
	var eV, cK, an, Z, aa, eW, ao, eX, eY, eZ, ap, e0, a7, e1, e2, e3 int32
	var cL, e4, a8, e5, e6, e7, cM, a9, ba, cN, bJ, cO, cP, cQ, cR, cS int32
	var cT, d, bK, K, aq, ar, e8, bb, e9, fa, cU, fb, fc, as, fd, cV int32
	var cW, cX, fe, cY, at, ab, ac, ff, fg, fh, fi, fj, bc, fk, fl, fm int32
	var cZ, fn, bd, fo, fp, fq, au, be, c0, bL, c1, c2, c3, c4, c5, c6 int32
	var bM, bf, N, x, fr, bg, fs, ft, fu, bh, av, c7, fv, bN, bO, bi int32
	var aw, fw, c8, fx, fy, bj, fz, c9, ax, bk, ay, fA, fB, az, fC, da int32
	var fD, db, dc, bP, fE, fF, fG, dd, de, u, fH, df, dg, dh, di, dj int32
	var dk, dl, dm, bQ, O, fI, fJ, fK, bl, fL, fM, fN, aA, fO, fP, fQ int32
	var dn, do, T, bm, U, fR, dp, fS, fT, fU, dq, fV, bn, V, dr, ds int32
	var fW, dt, fX, fY, bR, fZ, bo, f0, du, f1, aB, ad, bS, bT, bU, bV int32
	var bW, bp, bX, f2, f3, I, B, C, D, E, F, G, H, f4, dv, dw int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, f5, f6, dx, bY, bZ, b0, b1, b2 int32
	var b3, b4, f7, f8, aK, dy, f9, ga, gb, gc, dz, dA, gd, ge, gf, j int32
	var k, l, n, o, p, q, r, s, gg, gh, gi, gj, gk, gl, y, gm int32
	var gn, gp int32
	var bq int64
	R = 0
	dB = m.G1
	if dB == 2 {
		goto j
	}
	h = l0
	L = l1
	aL = l2
	g = l3
	w = l4
	z = l5
	A = l6
	b5 = R
	b6 = R
	br = R
	bs = R
	ae = R
	b7 = R
	bt = R
k:
	dU = m.G1
	if dU == 2 {
		goto l
	}
	i = R
m:
	d1 = m.G1
	if d1 == 0 {
		goto n
	}
	aM = b5
	b = b6
	t = b7
o:
	d4 = m.G1
	if d4 == 0 {
		goto p
	}
	af = aM
	aN = br
	P = bs
	S = bt
q:
	d9 = m.G1
	if af != 0 {
		goto r
	}
	ca = 1
s:
	if ca != 0 {
		goto t
	}
	bw = ae
u:
	ee = m.G1
	if ee == 0 {
		goto v
	}
	aP = af
	ag = aN
w:
	ef = m.G1
	if ef == 0 {
		goto x
	}
	cf = aP
	cg = ag
y:
	W = cf
	X = cg
	ch = bw
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = m.G1
	if eg == 0 {
		goto A
	}
	aQ = ch
B:
	ek = m.G1
	if ek == 0 {
		goto C
	}
	aR = aQ
D:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aS = aR
F:
	eo = m.G1
	if aS != 0 {
		goto G
	}
	cj = 1
H:
	if cj == 0 {
		ad = h
		bS = L
		bT = g
		bU = W
		bV = X
		bW = P
		bp = aS
		bX = S
		goto e
	}
	ck = aS
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	cn = W
	co = X
	cp = ck
K:
	cq = cn
	bx = co
	by = cp
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	ct = cq
N:
	aU = ct
	aV = bx
	Y = P
	Q = by
	e = S
f:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	aW = aU
	aX = aV
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	aY = aW
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	ai = L
	aZ = aY
	a0 = aX
	a1 = Y
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	eE = m.G1
	if eE == 0 {
		aC = h
		aD = ai
		aE = g
		aF = aZ
		aG = a0
		aH = a1
		aI = Q
		aJ = e
		goto c
	}
	bB = ai
	bC = aZ
	bD = a0
	bE = a1
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
	aj = bB
	cx = bC
	bF = bD
	bG = bE
Y:
	eH = m.G1
	if eH != 0 {
		goto Z
	}
	a2 = b + 84
aa:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
	cy = a2
ac:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	cC = cy
	cD = bF
	cE = bG
	cF = Q
ae:
	f = aj
	bI = cC
	J = cD
	ak = cE
	al = cF
g:
	eP = m.G1
	if eP != 0 {
		goto af
	}
	a6 = base.B2i32(z == 0)
ag:
	eQ = m.G1
	if eQ == 0 {
		goto ah
	}
	an = a6
	Z = ak
	aa = al
ai:
	eW = m.G1
	if eW == 0 {
		goto aj
	}
	ao = h
ak:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 4) != 0 {
		goto al
	}
am:
	eZ = m.G1
	if eZ == 0 {
		I = ao
		B = f
		C = g
		D = an
		E = J
		F = Z
		G = aa
		H = e
		goto b
	}
	ap = ao
an:
	e0 = m.G1
	if e0 != 0 {
		goto ao
	}
	a7 = b + 84
ap:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(i == 5) != 0 {
		goto aq
	}
	cL = a7
ar:
	e4 = m.G1
	if e4 == 0 {
		goto as
	}
	cQ = cL
	cR = J
	cS = Z
	cT = aa
at:
	d = ap
	bK = cQ
	K = cR
	aq = cS
	ar = cT
h:
	e8 = m.G1
	if e8 != 0 {
		goto au
	}
	bb = base.B2i32(A == 0)
av:
	e9 = m.G1
	if e9 == 0 {
		goto aw
	}
	at = bb
	ab = aq
	ac = ar
ax:
	ff = m.G1
	if ff == 0 {
		goto ay
	}
az:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(i == 6) != 0 {
		goto aA
	}
aB:
	fi = m.G1
	if fi == 0 {
		I = d
		B = f
		C = g
		D = at
		E = K
		F = ab
		G = ac
		H = e
		goto b
	}
aC:
	fj = m.G1
	if fj != 0 {
		goto aD
	}
	bc = b + 84
aE:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(i == 7) != 0 {
		goto aF
	}
	cZ = bc
aG:
	fn = m.G1
	if fn == 0 {
		goto aH
	}
	c3 = cZ
	c4 = K
	c5 = ab
	c6 = ac
aI:
	bM = c3
	bf = c4
	N = c5
	x = c6
i:
	fr = m.G1
	if fr != 0 {
		goto aJ
	}
	bg = base.B2i32(g == 0)
aK:
	fs = m.G1
	if fs == 0 {
		goto aL
	}
	bO = g
	bi = bg
	aw = bf
aM:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	bj = bO
aO:
	fz = m.G1
	if bj != 0 {
		goto aP
	}
	c9 = 1
aQ:
	if c9 == 0 {
		I = d
		B = f
		C = bj
		D = bi
		E = aw
		F = N
		G = x
		H = e
		goto b
	}
	ax = bj
	bk = bi
	ay = aw
d:
	fA = m.G1
	if fA == 0 {
		goto aR
	}
	az = bk
aS:
	fC = m.G1
	if fC == 0 {
		goto aT
	}
	bP = ax
aU:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
	dd = az
aW:
	de = bP
	u = dd
aX:
	fH = m.G1
	if fH == 0 {
		goto aY
	}
	bQ = de
	O = ay
aZ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(i == 10) != 0 {
		goto a0
	}
a1:
	fK = m.G1
	if fK != 0 {
		goto a2
	}
	bl = O + 1
a3:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 11) != 0 {
		goto a4
	}
a5:
	fN = m.G1
	if fN != 0 {
		goto a6
	}
	aA = O + 2
a7:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 12) != 0 {
		goto a8
	}
a9:
	fQ = m.G1
	if fQ == 0 {
		goto ba
	}
	T = aA
	bm = O
	U = N
bb:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 13) != 0 {
		goto bc
	}
bd:
	fT = m.G1
	fU = m.G1
	if fU != 0 {
		goto be
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)+108))
	fV = *(*int32)(unsafe.Add(a, uint32(u)+112))
	bn = dq
	V = base.B2i32(f == 24)
	dr = base.B2i32(dq < fV)
bf:
	if dr != 0 {
		goto bg
	}
	ds = 1
bh:
	if ds != 0 {
		goto bi
	}
	bo = bn
bj:
	f0 = m.G1
	if f0 == 0 {
		goto bk
	}
	ad = bo
	bS = f
	bT = T
	bU = u
	bV = V
	bW = U
	bp = x
	bX = e
e:
	f2 = m.G1
	if f2 == 0 {
		goto bl
	}
bm:
	I = ad
	B = bS
	C = bT
	D = bU
	E = bV
	F = bW
	G = bp
	H = bX
b:
	f4 = m.G1
	if f4 == 0 {
		goto bn
	}
	dw = I
bo:
	aC = dw
	aD = B
	aE = C
	aF = D
	aG = E
	aH = F
	aI = G
	aJ = H
c:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 15) != 0 {
		goto bp
	}
bq:
	dx = aC
	bY = aD
	bZ = aE
	b0 = aF
	b1 = aG
	b2 = aH
	b3 = aI
	b4 = aJ
br:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto bs
	}
	aK = base.B2i32(z == 0)
bt:
	if aK != 0 {
		goto bu
	}
	dy = 1
bv:
	if dy != 0 {
		goto bw
	}
bx:
	gb = m.G1
	gc = m.G1
	if gc != 0 {
		goto by
	}
	dz = base.B2i32(A == 0)
bz:
	if dz != 0 {
		goto bA
	}
	dA = 1
bB:
	if dA != 0 {
		goto bC
	}
bD:
	gf = m.G1
	if gf == 0 {
		goto bE
	}
bF:
	m.StepsLeft = c
	return
j:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 56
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
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = dG
	L = dT
	aL = dH
	g = dI
	w = dJ
	z = dK
	A = dL
	b5 = dM
	b6 = dN
	br = dO
	bs = dP
	ae = dQ
	b7 = dR
	bt = dS
	goto k
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = s
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = r
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 56
	m.StepsLeft = c
	return
l:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	i = d0
	goto m
n:
	d2 = m.G0
	b8 = d2 - 112
	m.G0 = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+201)))
	aM = d3
	b = b8
	t = b9
	goto o
p:
	if aM != 0 {
		aU = aM
		aV = br
		Y = bs
		Q = ae
		e = bt
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+77)))
	*(*uint8)(unsafe.Add(a, uint32(t)+80)) = uint8(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+78)))
	af = d8 & 1
	aN = bu
	P = h + 4
	S = d7
	goto q
r:
	ca = d9
	goto s
t:
	ea = m.G1
	cb = 0
	if base.B2i32(ea == cb)|base.B2i32(i == cb) != 0 {
		goto bG
	}
	aO = ae
bH:
	ed = m.G1
	if aO != 0 {
		goto bI
	}
	cc = 1
bJ:
	if cc == 0 {
		ad = h
		bS = L
		bT = g
		bU = af
		bV = aN
		bW = P
		bp = aO
		bX = S
		goto e
	}
	bw = aO
	goto u
bG:
	bv = 0
	m.StepsLeft = c - 1
	eb = Fn1770(m, t, bv, P, bv)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = h
		k = L
		l = g
		n = af
		o = aN
		p = P
		q = ae
		r = S
		s = bv
		goto a
	}
	aO = eb
	goto bH
bI:
	cc = ed
	goto bJ
v:
	cd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aP = base.B2i32(cd < 2)
	ag = cd
	goto w
x:
	if aP != 0 {
		cq = aP
		bx = ag
		by = bw
		goto L
	}
	ce = 4
	cf = ag + 1
	cg = ag<<(uint(ce)%32) - ce
	goto y
A:
	eh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+X)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+78)))
	aQ = ej & 1
	goto B
C:
	if aQ != 0 {
		ck = aQ
		goto I
	}
	aR = W - 2
	goto D
E:
	m.StepsLeft = c - 1
	em = Fn1770(m, t, aR, P, 0)
	a = m.M
	c = m.StepsLeft
	ci = 1
	en = m.G1
	if en == ci {
		j = h
		k = L
		l = g
		n = W
		o = X
		p = P
		q = aR
		r = S
		s = ci
		goto a
	}
	aS = em
	goto F
G:
	cj = eo
	goto H
J:
	cl = X - 16
	aT = W - 1
	cm = base.B2i32(2 < uint32(aT))
	if 2 < uint32(aT) {
		W = aT
		X = cl
		ch = cm
		goto z
	}
	cn = aT
	co = cl
	cp = cm
	goto K
M:
	if S&1 == 0 {
		goto bK
	}
bL:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+91)))
	es = base.B2i32(cr == 0)
	if cr == 0 {
		aU = es
		aV = bx
		Y = P
		Q = by
		e = S
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cs = et | 16
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cs
	ct = cs
	goto N
bK:
	er = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = er & -2
	goto bL
O:
	ev = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ev != 0 {
		I = h
		B = L
		C = g
		D = aU
		E = aV
		F = Y
		G = Q
		H = e
		goto b
	}
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	cu = 0
	aW = base.B2i32(w == cu)
	aX = cu
	goto P
Q:
	if aW != 0 {
		f = L
		bI = aW
		J = aX
		ak = Y
		al = Q
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aY = base.B2i32(ex == 60)
	goto R
S:
	if aY != 0 {
		bB = L
		bC = aY
		bD = aX
		bE = Y
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+248))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bz = ez + eA
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = bz
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1143
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1144
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(eB)+140))
	bA = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	cw = base.B2i32(bz <= ah)
	if bz <= ah {
		aj = L
		cx = cw
		bF = ah
		bG = bA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = b + 32
	aZ = cw
	a0 = ah
	a1 = bA
	goto T
U:
	m.StepsLeft = c - 1
	Fn1644(m, h, 16966677, ai)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = h
		k = ai
		l = g
		n = aZ
		o = a0
		p = a1
		q = Q
		r = e
		s = 2
		goto a
	}
	goto V
X:
	eG = 118
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eG)
	f = bB
	bI = bC
	J = bD
	ak = bE
	al = Q
	goto g
Z:
	a2 = cx
	goto aa
ab:
	m.StepsLeft = c - 1
	eJ = Fn1763(m, a2, w)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = h
		k = aj
		l = g
		n = a2
		o = bF
		p = bG
		q = Q
		r = e
		s = 3
		goto a
	}
	cy = eJ
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+248))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(a3)+248)) = eM - eN
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = a4 & 32784
	eO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a5 | eO
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bH = base.B2i32(0 < cz)
	if 0 < cz {
		aC = h
		aD = aj
		aE = g
		aF = a3
		aG = a4
		aH = bH
		aI = a5
		aJ = e
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	cB = base.B2i32(0 < cA)
	if 0 < cA {
		aC = h
		aD = aj
		aE = g
		aF = cB
		aG = a4
		aH = bH
		aI = a5
		aJ = e
		goto c
	}
	cC = cB
	cD = a4
	cE = bH
	cF = a5
	goto ae
af:
	a6 = bI
	goto ag
ah:
	if a6 != 0 {
		d = h
		bK = a6
		K = J
		aq = ak
		ar = al
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cG = base.B2i32(eR != 60)
	if cG == 0 {
		goto bM
	}
	eT = *(*int32)(unsafe.Add(a, uint32(z)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+248))
	cH = eT + eU
	*(*int32)(unsafe.Add(a, uint32(am)+248)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1144
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J & -134254609
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	if J&524288 != 0 {
		goto bN
	}
	cJ = 1143
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	cK = *(*int32)(unsafe.Add(a, uint32(eV)+140))
	an = am
	Z = base.B2i32(cH <= cK)
	aa = cK
	goto ai
bM:
	eS = 118
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(eS)
	d = h
	bK = cG
	K = J
	aq = ak
	ar = al
	goto h
bN:
	cJ = cI
	goto bO
aj:
	if Z != 0 {
		ap = h
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ao = b + 16
	goto ak
al:
	m.StepsLeft = c - 1
	Fn1644(m, an, 16966677, ao)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		j = ao
		k = f
		l = g
		n = an
		o = J
		p = Z
		q = aa
		r = e
		s = 4
		goto a
	}
	goto am
ao:
	a7 = an
	goto ap
aq:
	m.StepsLeft = c - 1
	e2 = Fn1763(m, a7, z)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		j = ap
		k = f
		l = g
		n = a7
		o = J
		p = Z
		q = aa
		r = e
		s = 5
		goto a
	}
	cL = e2
	goto ar
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)+248))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+248)) = e5 - e6
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = e7 | cM&32784
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a9
	ba = cM | J&134254608
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = base.B2i32(0 < cN)
	if 0 < cN {
		I = ap
		B = f
		C = g
		D = a8
		E = ba
		F = bJ
		G = a9
		H = e
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+40))
	cP = base.B2i32(0 < cO)
	if 0 < cO {
		I = ap
		B = f
		C = g
		D = cP
		E = ba
		F = bJ
		G = a9
		H = e
		goto b
	}
	cQ = cP
	cR = ba
	cS = bJ
	cT = a9
	goto at
au:
	bb = bK
	goto av
aw:
	if bb != 0 {
		bM = bb
		bf = K
		N = aq
		x = ar
		goto i
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cU = base.B2i32(fa != 60)
	if cU == 0 {
		goto bP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(A)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(as)+248))
	cV = fc + fd
	*(*int32)(unsafe.Add(a, uint32(as)+248)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1144
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K & -134254609
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	if K&524288 != 0 {
		goto bQ
	}
	cX = 1143
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 48
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	cY = *(*int32)(unsafe.Add(a, uint32(fe)+140))
	at = as
	ab = base.B2i32(cV <= cY)
	ac = cY
	goto ax
bP:
	fb = 118
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fb)
	bM = cU
	bf = K
	N = aq
	x = ar
	goto i
bQ:
	cX = cW
	goto bR
ay:
	if ab != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto az
aA:
	m.StepsLeft = c - 1
	Fn1644(m, at, 16966677, b)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		j = d
		k = f
		l = g
		n = at
		o = K
		p = ab
		q = ac
		r = e
		s = 6
		goto a
	}
	goto aB
aD:
	bc = at
	goto aE
aF:
	m.StepsLeft = c - 1
	fl = Fn1763(m, bc, A)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = d
		k = f
		l = g
		n = bc
		o = K
		p = ab
		q = ac
		r = e
		s = 7
		goto a
	}
	cZ = fl
	goto aG
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(bd)+248))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(bd)+248)) = fo - fp
	fq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	be = fq | au&32784
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au | K&134254608
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = base.B2i32(0 < c0)
	if 0 < c0 {
		I = d
		B = f
		C = g
		D = bd
		E = bL
		F = au
		G = be
		H = e
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	c2 = base.B2i32(0 < c1)
	if 0 < c1 {
		I = d
		B = f
		C = g
		D = c2
		E = bL
		F = au
		G = be
		H = e
		goto b
	}
	c3 = c2
	c4 = bL
	c5 = au
	c6 = be
	goto aI
aJ:
	bg = bM
	goto aK
aL:
	if bg != 0 {
		ax = g
		bk = bg
		ay = bf
		goto d
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ft == 118 {
		goto bS
	}
	bh = 0
bT:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+388))
	fv = base.B2i32(c7 == 0)
	if c7 == 0 {
		ax = fv
		bk = av
		ay = bh
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+201)))
	if bN != 0 {
		ax = bN
		bk = av
		ay = bh
		goto d
	}
	bO = bN
	bi = av
	aw = bh
	goto aM
bS:
	fu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = fu
	goto bT
aN:
	c8 = 0
	m.StepsLeft = c - 1
	fx = Fn2211(m, d, f, aw, c8, c8)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = d
		k = f
		l = bO
		n = bi
		o = aw
		p = N
		q = x
		r = e
		s = 8
		goto a
	}
	bj = fx
	goto aO
aP:
	c9 = fz
	goto aQ
aR:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = fB
	goto aS
aT:
	if az != 0 {
		de = ax
		u = az
		goto aX
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if da == 0 {
		goto bU
	}
	dc = da
bV:
	bP = dc
	goto aU
bU:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	db = fD | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(db)
	dc = db
	goto bV
aV:
	m.StepsLeft = c - 1
	fF = Fn1764(m, d)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = d
		k = f
		l = bP
		n = az
		o = ay
		p = N
		q = x
		r = e
		s = 9
		goto a
	}
	dd = fF
	goto aW
aY:
	df = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 4 <= df {
		goto bW
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dk = dj + 4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dk
	dl = dk
	dm = dj + 1
bX:
	bQ = dl
	O = dm
	goto aZ
bW:
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = df - dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	di = dh + dg
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = di
	dl = di
	dm = dh
	goto bX
a0:
	m.StepsLeft = c - 1
	Fn2210(m, d, w, O)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = d
		k = f
		l = bQ
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 10
		goto a
	}
	goto a1
a2:
	bl = bQ
	goto a3
a4:
	m.StepsLeft = c - 1
	Fn2210(m, d, z, bl)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		j = d
		k = f
		l = bl
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 11
		goto a
	}
	goto a5
a6:
	aA = bl
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn2210(m, d, A, aA)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = d
		k = f
		l = aA
		n = u
		o = O
		p = N
		q = x
		r = e
		s = 12
		goto a
	}
	goto a9
ba:
	if u == 0 {
		I = d
		B = f
		C = aA
		D = u
		E = O
		F = N
		G = x
		H = e
		goto b
	}
	dn = O + 3
	do = int32(*(*int16)(unsafe.Add(a, uint32(aL))))
	T = dn - do
	bm = dn
	U = do
	goto bb
bc:
	dp = 0
	m.StepsLeft = c - 1
	Fn2390(m, d, dp, T, bm, U, aL, dp)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = d
		k = f
		l = T
		n = u
		o = bm
		p = U
		q = x
		r = e
		s = 13
		goto a
	}
	goto bd
be:
	bn = d
	V = bm
	dr = f
	goto bf
bg:
	ds = fT
	goto bh
bi:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 14) != 0 {
		goto bY
	}
	bR = bn
bZ:
	fZ = m.G1
	if fZ == 0 {
		I = bR
		B = f
		C = T
		D = u
		E = V
		F = U
		G = x
		H = e
		goto b
	}
	bo = bR
	goto bj
bY:
	dt = 0
	m.StepsLeft = c - 1
	fX = Fn1777(m, u, 170, V, dt, dt)
	a = m.M
	c = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = bn
		k = f
		l = T
		n = u
		o = V
		p = U
		q = x
		r = e
		s = 14
		goto a
	}
	bR = fX
	goto bZ
bk:
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = bo + 1
	du = bo * 20
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+104))
	aB = du + f1
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aB))) = 170
	I = du
	B = f
	C = T
	D = aB
	E = V
	F = U
	G = x
	H = e
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bp
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = f3 + 1
	goto bm
bn:
	dv = base.B2i32(w == 0)
	if w == 0 {
		dx = dv
		bY = B
		bZ = C
		b0 = D
		b1 = E
		b2 = F
		b3 = G
		b4 = H
		goto br
	}
	dw = dv
	goto bo
bp:
	m.StepsLeft = c - 1
	Fn1583(m, t, w)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = aI
		r = aJ
		s = 15
		goto a
	}
	goto bq
bs:
	aK = dx
	goto bt
bu:
	dy = f7
	goto bv
bw:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 16) != 0 {
		goto b0
	}
b1:
	goto bx
b0:
	m.StepsLeft = c - 1
	Fn1583(m, t, z)
	a = m.M
	c = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		j = aK
		k = bY
		l = bZ
		n = b0
		o = b1
		p = b2
		q = b3
		r = b4
		s = 16
		goto a
	}
	goto b1
by:
	dz = aK
	goto bz
bA:
	dA = gb
	goto bB
bC:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(i == 17) != 0 {
		goto b2
	}
b3:
	goto bD
b2:
	m.StepsLeft = c - 1
	Fn1583(m, t, A)
	a = m.M
	c = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = aK
		k = bY
		l = bZ
		n = b0
		o = b1
		p = b2
		q = b3
		r = b4
		s = 17
		goto a
	}
	goto b3
bE:
	m.G0 = b + 112
	goto bF
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d7, d8, d9, ea, eb, e, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, Q, X, an, bo, bp, bZ, b0, b1, b2, K int32
	var bq, b3, ao, b4, b5, er, es, et, eu, ev, ew, ex, n, ey, aT, b6 int32
	var b7, b8, ez, eA, eB, eC, E, ap, R, c, aq, d, br, ar, eD, b9 int32
	var eE, ca, eF, eG, as, eH, f, eI, eJ, aU, eK, aV, eL, cb, aW, eM int32
	var bs, ah, cc, cd, ce, cf, bt, cg, ch, ci, bu, cj, ck, eN, at, cl int32
	var cm, L, au, eO, cn, eP, eQ, co, eR, bv, eS, bw, eT, eU, eV, cp int32
	var av, eW, cq, cr, aX, aw, ax, g, eX, aY, h, eY, eZ, cs, e0, ay int32
	var az, ai, l, e1, ct, e2, e3, e4, bx, e5, by, e6, cu, aA, cv, cw int32
	var cx, cy, cz, e7, cA, e8, cB, aZ, aB, Y, e9, cC, fa, cD, fb, fc int32
	var bz, fd, a0, fe, cE, Z, bA, cF, cG, cH, cI, ff, cJ, fg, aC, a1 int32
	var fh, cK, fi, bB, fj, fk, bC, fl, a2, fm, cL, fn, aD, fo, cM, cN int32
	var cO, aE, cP, fp, cQ, cR, fq, a3, aF, aG, fr, cS, fs, a4, ft, fu int32
	var fv, fw, fx, aa, fy, fz, fA, fB, fC, fD, fE, N, a5, a6, a7, a8 int32
	var bD, cT, fF, fG, fH, fI, fJ, fK, fL, cU, fM, fN, cV, fO, a9, cW int32
	var cX, fP, cY, fQ, fR, bE, fS, ba, fT, fU, ab, bF, bG, fV, fW, fX int32
	var fY, cZ, fZ, f0, f1, f2, f3, f4, f5, ac, f6, f7, f8, c0, f9, bH int32
	var ga, bb, gb, gc, S, c1, gd, c2, bI, c3, ge, c4, gf, c5, c6, gg int32
	var c7, c8, c9, da, db, dc, ad, dd, de, df, gh, dg, gi, aj, bc, aH int32
	var gj, dh, gk, gl, gm, bJ, gn, bd, gp, di, ak, dj, dk, dl, bK, gq int32
	var be, dm, dn, do, dp, dq, dr, ds, dt, gr, gs, bL, du, dv, bM, dw int32
	var dx, bf, F, gt, dy, gu, gv, O, bN, i, gw, gx, gy, ae, gz, bg int32
	var gA, dz, gB, al, aI, gC, dA, gD, gE, gF, bO, gG, bP, gH, dB, am int32
	var dC, dD, dE, bQ, bR, T, gI, dF, U, bS, gJ, bT, gK, gL, gM, dG int32
	var gN, gO, gP, bU, p, gQ, dH, V, dI, dJ, gR, dK, aJ, bh, gS, gT int32
	var dL, bi, bV, gU, aK, aL, gV, aM, dM, dN, gW, dO, gX, gY, bj, af int32
	var aN, gZ, dP, g0, g1, g2, dQ, g3, bk, g4, dR, aO, dS, dT, bW, bX int32
	var g5, g6, q, r, g7, g8, aP, ag, k, g9, dU, dV, dW, dX, P, s int32
	var bl, ha, dY, dZ, d0, hb, aQ, bm, d1, hc, aR, aS, hd, d2, d3, d4 int32
	var d5, G, H, I, J, he, bY, hf, hg, t, u, v, w, x, y, z int32
	var A, B, hh, hi, hj, hk, hl, hm, j, hn, ho, hp int32
	var hq, bn, W, C, d6, D int64
	o = 0
	d7 = m.G1
	if d7 == 2 {
		goto o
	}
	Q = l0
	X = l1
	an = l2
	bo = l3
	bp = l4
	bZ = o
	b0 = o
	b1 = o
	b2 = o
	K = o
	bq = o
	b3 = o
	ao = o
	b4 = o
	b5 = o
	bn = 0
p:
	er = m.G1
	if er == 2 {
		goto q
	}
	n = o
r:
	ey = m.G1
	if ey == 0 {
		goto s
	}
	E = bo
	ap = bZ
	R = b0
	c = b1
	aq = b2
	d = b3
	br = b4
	ar = b5
t:
	eD = m.G1
	if ap != 0 {
		goto u
	}
	b9 = 1
v:
	if b9 == 0 {
		f = ap
		goto j
	}
	eE = m.G1
	ca = 0
	if base.B2i32(eE == ca)|base.B2i32(n == ca) != 0 {
		goto w
	}
	as = ap
x:
	eH = m.G1
	if eH == 0 {
		goto y
	}
	f = as
j:
	eI = m.G1
	if eI == 0 {
		goto z
	}
	L = aq
	au = bq
	W = bn
A:
	eO = m.G1
	if au != 0 {
		goto B
	}
	cn = 1
C:
	if cn != 0 {
		goto D
	}
	bw = au
E:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	cp = bw
G:
	av = cp
H:
	eW = m.G1
	if eW == 0 {
		goto I
	}
	cr = E
J:
	aX = cr
	aw = f
	ax = L
	g = av
	C = W
h:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	aY = aX
	h = ao
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	ay = aY
	az = aw
	ai = R
	l = ax
N:
	e1 = m.G1
	if az != 0 {
		goto O
	}
	ct = 1
P:
	if ct != 0 {
		goto Q
	}
	by = ay
R:
	e6 = m.G1
	if e6 == 0 {
		goto S
	}
	cv = az
	cw = ai
T:
	cx = by
	cy = cv
	cz = cw
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	aZ = cx
	aB = cy
	Y = cz
W:
	e9 = m.G1
	if aB != 0 {
		goto X
	}
	cC = 1
Y:
	if cC != 0 {
		goto Z
	}
	a0 = aZ
aa:
	fe = m.G1
	if fe == 0 {
		goto ab
	}
	cF = a0
	cG = aB
ac:
	cH = cF
	cI = cG
ad:
	ff = m.G1
	if ff == 0 {
		goto ae
	}
	aC = cH
	a1 = cI
af:
	fh = m.G1
	if aC != 0 {
		goto ag
	}
	cK = 1
ah:
	if cK != 0 {
		goto ai
	}
	a2 = a1
aj:
	fm = m.G1
	if fm == 0 {
		goto ak
	}
	cM = aC
	cN = Y
al:
	cO = cM
	aE = a2
	cP = cN
am:
	fp = m.G1
	if fp == 0 {
		goto an
	}
	a3 = cO
	aF = cP
	aG = K
ao:
	fr = m.G1
	if aF != 0 {
		goto ap
	}
	cS = 1
aq:
	if cS != 0 {
		goto ar
	}
	bb = a3
as:
	gb = m.G1
	if gb == 0 {
		goto at
	}
	c2 = aF
au:
	bI = bb
	c3 = c2
av:
	ge = m.G1
	if ge == 0 {
		goto aw
	}
	c9 = bI
	da = aE
	db = c3
	dc = aG
ax:
	ad = c9
	dd = da
	de = db
	df = dc
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto az
	}
	aj = dd
	bc = de
	aH = df
aA:
	gj = m.G1
	if aH != 0 {
		goto aB
	}
	dh = 1
aC:
	if dh != 0 {
		goto aD
	}
	bd = bc
aE:
	gp = m.G1
	if gp == 0 {
		goto aF
	}
	dj = bd
	dk = aH
aG:
	dl = dj
	bK = dk
aH:
	gq = m.G1
	if gq == 0 {
		goto aI
	}
	dn = ad
	do = dl
aJ:
	dp = dn
	dq = aj
	dr = do
	ds = l
	dt = bK
aK:
	gr = m.G1
	gs = m.G1
	if gs != 0 {
		goto aL
	}
	bL = base.B2i32(uint32(ar) <= uint32(d))
aM:
	if bL != 0 {
		goto aN
	}
	du = 1
aO:
	if du != 0 {
		goto aP
	}
aQ:
	hg = m.G1
	if hg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 68
	eb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+36))
	el = *(*int32)(unsafe.Add(a, uint32(e)+40))
	em = *(*int32)(unsafe.Add(a, uint32(e)+44))
	en = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(e)+60))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = ec
	X = eq
	an = ed
	bo = ee
	bp = ef
	bZ = eg
	b0 = eh
	b1 = ei
	b2 = ej
	K = ek
	bq = em
	b3 = el
	ao = en
	b4 = eo
	b5 = ep
	bn = hq
	goto p
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = B
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = D
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 68
	m.StepsLeft = b
	return 0
q:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	n = ex
	goto r
s:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+24)))
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = b7 + (b8 + bo)
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+46)))
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	E = eC
	ap = eB
	R = b7
	c = ez
	aq = b6
	d = eA
	br = aT
	ar = b8
	goto t
u:
	b9 = eD
	goto v
w:
	m.StepsLeft = b - 1
	eF = Fn2320(m, E, aq)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		t = E
		u = ap
		v = R
		w = aq
		x = K
		y = bq
		z = d
		A = ao
		D = bn
		B = 0
		goto a
	}
	as = eF
	goto x
y:
	if as != 0 {
		f = as
		goto j
	}
	aX = E
	aw = as
	ax = aq
	g = 0
	C = bn
	goto h
z:
	if f&3 == 0 {
		ah = f
		goto d
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eJ == 0 {
		goto aS
	}
	aU = f + 1
	if aU&3 == 0 {
		ah = aU
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eK == 0 {
		at = aU
		goto e
	}
	aV = f + 2
	if aV&3 == 0 {
		ah = aV
		goto d
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eL == 0 {
		at = aV
		goto e
	}
	cb = 3
	aW = f + cb
	if aW&cb == 0 {
		ah = aW
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eM == 0 {
		at = aW
		goto e
	}
	bs = f + 4
	if bs&3 != 0 {
		at = bs
		goto e
	}
	ah = bs
d:
	cc = ah - 5
	cd = ah - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	bt = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(bt)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = bt
		goto aT
	}
	ci = cf
	bu = bt
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if eN != 0 {
		ci = ck
		bu = bu + cj
		goto aU
	}
	at = ck
e:
	cl = at - f
aV:
	cm = cl + 1
	L = cm
	au = base.B2i32(E == 0)
	W = base.I64_extend_i32_u(cm)
	goto A
aS:
	cl = 0
	goto aV
B:
	cn = eO
	goto C
D:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(n == 1) != 0 {
		goto aW
	}
	bv = au
aX:
	eS = m.G1
	if eS == 0 {
		av = bv
		goto H
	}
	bw = bv
	goto E
aW:
	m.StepsLeft = b - 1
	eQ = Fn1603(m, E, W)
	a = m.M
	b = m.StepsLeft
	co = 1
	eR = m.G1
	if eR == co {
		t = E
		u = f
		v = R
		w = L
		x = K
		y = au
		z = d
		A = ao
		D = W
		B = co
		goto a
	}
	bv = eQ
	goto aX
F:
	m.StepsLeft = b - 1
	eU = Fn1588(m, W)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		t = E
		u = f
		v = R
		w = L
		x = K
		y = bw
		z = d
		A = ao
		D = W
		B = 2
		goto a
	}
	cp = eU
	goto G
I:
	if av == 0 {
		goto aY
	}
	cq = base.B2i32(L == 0)
	if L == 0 {
		aX = cq
		aw = f
		ax = L
		g = av
		C = W
		goto h
	}
	base.MemoryCopy(m, av, f, L)
	cr = cq
	goto J
aY:
	aX = E
	aw = f
	ax = L
	g = 0
	C = W
	goto h
K:
	aY = base.B2i32(d == 0)
	h = R + 1
	goto L
M:
	if aY != 0 {
		dp = aY
		dq = aw
		dr = R
		ds = ax
		dt = K
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = R + d
	az = base.B2i32(cs < e0)
	ai = cs
	l = eZ
	goto N
O:
	ct = e1
	goto P
Q:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(n == 3) != 0 {
		goto aZ
	}
	bx = ay
a0:
	e5 = m.G1
	if e5 == 0 {
		cx = bx
		cy = az
		cz = ai
		goto U
	}
	by = bx
	goto R
aZ:
	m.StepsLeft = b - 1
	e3 = Fn1777(m, c, 76, 0, h, ay)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		t = ay
		u = az
		v = ai
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 3
		goto a
	}
	bx = e3
	goto a0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = cu + ai*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(aA))) = 76
	cv = cu
	cw = aA
	goto T
V:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if an != 0 {
		goto a1
	}
	cB = 35
a2:
	aZ = cA
	aB = base.B2i32(cA < e8)
	Y = cB
	goto W
a1:
	cB = 31
	goto a2
X:
	cC = e9
	goto Y
Z:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(n == 4) != 0 {
		goto a3
	}
	bz = aZ
a4:
	fd = m.G1
	if fd == 0 {
		cH = bz
		cI = aB
		goto ad
	}
	a0 = bz
	goto aa
a3:
	cD = 0
	m.StepsLeft = b - 1
	fb = Fn1777(m, c, Y, l, cD, cD)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		t = aZ
		u = aB
		v = Y
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 4
		goto a
	}
	bz = fb
	goto a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a0 + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = cE + a0*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(bA)
	cF = Z
	cG = cE
	goto ac
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = base.B2i32(cJ < fg)
	a1 = cJ
	goto af
ag:
	cK = fh
	goto ah
ai:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 5) != 0 {
		goto a5
	}
	bC = a1
a6:
	fl = m.G1
	if fl == 0 {
		cO = aC
		aE = bC
		cP = Y
		goto am
	}
	a2 = bC
	goto aj
a5:
	bB = 0
	m.StepsLeft = b - 1
	fj = Fn1777(m, c, 9, bB, bB, bB)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		t = aC
		u = a1
		v = Y
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 5
		goto a
	}
	bC = fj
	goto a6
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a2 + 1
	cL = a2 * 20
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = cL + fn
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+1)) = d6
	fo = 9
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(aD)+9)) = d6
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	cM = aD
	cN = cL
	goto al
an:
	if an != 0 {
		goto a7
	}
	cQ = 24
a8:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a3 = cR
	aF = base.B2i32(cR < fq)
	aG = cQ
	goto ao
a7:
	cQ = 21
	goto a8
ap:
	cS = fr
	goto aq
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(n == 6) != 0 {
		goto a9
	}
	bH = a3
ba:
	ga = m.G1
	if ga == 0 {
		bI = bH
		c3 = aF
		goto av
	}
	bb = bH
	goto as
a9:
	a4 = 0
	ft = m.G1
	if ft == 2 {
		goto bb
	}
	N = c
	a5 = aG
	a6 = l
	a7 = a4
	a8 = h
	bD = d
	cT = a4
bc:
	fF = m.G1
	if fF == 2 {
		goto bd
	}
	cU = a4
be:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+108))
	fO = *(*int32)(unsafe.Add(a, uint32(N)+112))
	a9 = cV
	cW = base.B2i32(cV < fO)
bg:
	if cW != 0 {
		goto bh
	}
	cX = 1
bi:
	if cX != 0 {
		goto bj
	}
	ba = a9
bk:
	fT = m.G1
	if fT == 0 {
		goto bl
	}
bm:
	bG = ba
bn:
	fV = m.G1
	if fV == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		t = a3
		u = aE
		v = aF
		w = l
		x = aG
		y = g
		z = d
		A = h
		D = C
		B = 6
		goto a
	}
	bH = c0
	goto ba
bb:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 28
	fx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	N = fy
	a5 = fz
	a6 = fA
	a7 = fB
	a8 = fC
	bD = fD
	cT = fE
	goto bc
bp:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = a9
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 28
	c0 = 0
	goto k
bd:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cU = fL
	goto be
bf:
	a9 = cT
	cW = a4
	goto bg
bh:
	cX = fM
	goto bi
bj:
	fP = m.G1
	cY = 0
	if base.B2i32(fP == cY)|base.B2i32(cU == cY) != 0 {
		goto bq
	}
	bE = a9
br:
	fS = m.G1
	if fS == 0 {
		bG = bE
		goto bn
	}
	ba = bE
	goto bk
bq:
	m.StepsLeft = b - 1
	fQ = Fn1777(m, N, a5, a6, a7, a8)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bp
	}
	bE = fQ
	goto br
bl:
	*(*int32)(unsafe.Add(a, uint32(N)+108)) = ba + 1
	fU = *(*int32)(unsafe.Add(a, uint32(N)+104))
	ab = fU + ba*20
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a6
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(bF)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ab)+1)) = uint8(bF)
	goto bm
bo:
	fW = *(*int32)(unsafe.Add(a, uint32(N)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+83)))
	if fX == 0 {
		goto bs
	}
bt:
	c0 = bG
	goto k
bs:
	fY = *(*int32)(unsafe.Add(a, uint32(N)+104))
	cZ = fY + bG*20
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = bD
	fZ = 253
	*(*uint8)(unsafe.Add(a, uint32(cZ)+1)) = uint8(fZ)
	goto bt
at:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bb + 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	S = gc + bb*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(c1)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aG)
	gd = 253
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(gd)
	c2 = S
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bI
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+83)))
	if c5 != 0 {
		goto bu
	}
	c6 = aE * 20
	gg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c7 = c6
	c8 = c6 + gg
bv:
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c4
	c9 = 0
	da = c7
	db = c4
	dc = c5
	goto ax
bu:
	c7 = aE
	c8 = 18703480
	goto bv
az:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = ad + h
	bc = dg
	aH = base.B2i32(dg < gi)
	goto aA
aB:
	dh = gj
	goto aC
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(n == 7) != 0 {
		goto bw
	}
	bJ = bc
bx:
	gn = m.G1
	if gn == 0 {
		dl = bJ
		bK = aH
		goto aH
	}
	bd = bJ
	goto aE
bw:
	m.StepsLeft = b - 1
	gl = Fn1777(m, c, 95, l, ad, aj)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		t = ad
		u = aj
		v = bc
		w = l
		x = aH
		y = g
		z = d
		A = h
		D = C
		B = 7
		goto a
	}
	bJ = gl
	goto bx
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = di + bd*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ak))) = 95
	dj = ak
	dk = di
	goto aG
aI:
	be = ad + 1
	dm = base.B2i32(d != be)
	if d != be {
		ad = be
		dd = aj
		de = dm
		df = bK
		goto ay
	}
	dn = be
	do = dm
	goto aJ
aL:
	bL = dp
	goto aM
aN:
	du = gr
	goto aO
aP:
	dv = bL
	bM = dq
	dw = dr
	dx = ds
	bf = dt
	F = d
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto bz
	}
	O = dv
	bN = dw
	i = dx
bA:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(n == 8) != 0 {
		goto bB
	}
	ae = bN
bC:
	gz = m.G1
	if gz != 0 {
		goto bD
	}
	bg = base.B2i32(ae == i)
bE:
	gA = m.G1
	if gA == 0 {
		goto bF
	}
	al = bg
	aI = bf
bG:
	gC = m.G1
	if aI != 0 {
		goto bH
	}
	dA = 1
bI:
	if dA != 0 {
		goto bJ
	}
	bP = ae
bK:
	gH = m.G1
	if gH == 0 {
		goto bL
	}
	dD = al
	dE = aI
bM:
	bQ = dD
	bR = bP
	T = dE
l:
	gI = m.G1
	if gI == 0 {
		goto bN
	}
	U = bQ
	bS = bR
bO:
	gJ = m.G1
	if gJ == 0 {
		goto bP
	}
	bU = O
	p = bS
bQ:
	gQ = m.G1
	if gQ == 0 {
		goto bR
	}
	dH = bU
bS:
	V = dH
	dI = U
	dJ = T
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	aJ = dI
	bh = dJ
bV:
	gS = m.G1
	if gS == 0 {
		goto bW
	}
	bj = V
	af = aJ
	aN = bh
bX:
	gZ = m.G1
	if aN != 0 {
		goto bY
	}
	dP = 1
bZ:
	if dP != 0 {
		goto b0
	}
	bk = bj
b1:
	g4 = m.G1
	if g4 == 0 {
		goto b2
	}
	dT = bk
	bW = af
	bX = aN
b3:
	g5 = m.G1
	if g5 == 0 {
		goto b4
	}
	q = bW
	r = bX
b:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	d2 = q
	d3 = p
	d4 = i
	d5 = r
b6:
	G = d2
	H = d3
	I = d4
	J = d5
c:
	he = m.G1
	if he == 0 {
		goto b7
	}
b8:
	goto aQ
bz:
	dy = F << 2
	gu = *(*int32)(unsafe.Add(a, uint32(br)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(dy+gu)))
	O = gv
	bN = dy
	i = F + h
	goto bA
bB:
	m.StepsLeft = b - 1
	gx = Fn2480(m, Q, O, X, F, an, i)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		t = O
		u = bM
		v = bN
		w = i
		x = bf
		y = g
		z = F
		A = h
		D = C
		B = 8
		goto a
	}
	ae = gx
	goto bC
bD:
	bg = bM
	goto bE
bF:
	if bg != 0 {
		bQ = bg
		bR = ae
		T = bf
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	al = dz
	aI = base.B2i32(dz < gB)
	goto bG
bH:
	dA = gC
	goto bI
bJ:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(n == 9) != 0 {
		goto b9
	}
	bO = ae
ca:
	gG = m.G1
	if gG == 0 {
		bQ = al
		bR = bO
		T = aI
		goto l
	}
	bP = bO
	goto bK
b9:
	m.StepsLeft = b - 1
	gE = Fn1777(m, c, 81, ae, i, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		t = O
		u = al
		v = ae
		w = i
		x = aI
		y = g
		z = F
		A = h
		D = C
		B = 9
		goto a
	}
	bO = gE
	goto ca
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al + 1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = dB + al*20
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(am))) = 81
	dD = am
	dE = dB
	goto bM
bN:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(O)+12)))
	U = base.B2i32(dF&1 == 0)
	bS = dF
	goto bO
bP:
	if U == 0 {
		goto cb
	}
	dG = bS & 256
	if dG != 0 {
		G = U
		H = dG
		I = i
		J = T
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(O)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+11)))
	bU = gP & 8
	p = gO
	goto bQ
cb:
	bT = base.B2i32(g == 0)
	if g == 0 {
		G = U
		H = bT
		I = i
		J = T
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if gL&4096 == 0 {
		G = U
		H = bT
		I = i
		J = T
		goto c
	}
	gM = 65
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(gM)
	G = U
	H = bT
	I = i
	J = T
	goto c
bR:
	if bU != 0 {
		q = U
		r = T
		goto b
	}
	dH = p
	goto bS
bU:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aJ = dK
	bh = base.B2i32(uint32(dK-173) < 2)
	goto bV
bW:
	if bh != 0 {
		dT = V
		bW = aJ
		bX = bh
		goto b3
	}
	if aJ == 176 {
		goto cc
	}
	dL = aJ
cd:
	bi = dL & 255
	bV = bi - 154
	switch bV {
	case 0, 1, 2:
		q = bi
		r = bV
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 14:
		goto ce
	default:
	}
	if bi == 118 {
		q = bi
		r = bV
		goto b
	}
f:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	gY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bj = dO
	af = gY
	aN = base.B2i32(dO < gX)
	goto bX
ce:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	if gU&32 != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if aK == 0 {
		goto f
	}
	aL = int32(*(*int16)(unsafe.Add(a, uint32(V)+32)))
	gV = base.B2i32(aL < 0)
	if aL < 0 {
		q = aK
		r = gV
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aM == 0 {
		q = aK
		r = aM
		goto b
	}
	dM = int32(*(*int16)(unsafe.Add(a, uint32(aK)+34)))
	dN = base.B2i32(dM <= aL)
	if dM <= aL {
		q = dN
		r = aM
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aL*12)+4)))
	if gW&15 != 0 {
		q = dN
		r = aM
		goto b
	}
	goto f
cc:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	dL = gT
	goto cd
bY:
	dP = gZ
	goto bZ
b0:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(n == 10) != 0 {
		goto cf
	}
	dQ = bj
cg:
	g3 = m.G1
	if g3 == 0 {
		q = af
		r = aN
		goto b
	}
	bk = dQ
	goto b1
cf:
	m.StepsLeft = b - 1
	g1 = Fn1777(m, c, 51, i, af, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		t = bj
		u = af
		v = p
		w = i
		x = aN
		y = g
		z = F
		A = h
		D = C
		B = 10
		goto a
	}
	dQ = g1
	goto cg
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bk + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aO = dR + bk*20
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aO))) = 51
	q = af
	r = dR
	goto b
b4:
	g6 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	V = g6
	dI = bW
	dJ = bX
	goto bT
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if g8 != 0 {
		G = q
		H = p
		I = i
		J = r
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn2311(m, p)
	a = m.M
	b = m.StepsLeft
	ag = g + F
	k = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if k < 65 {
		goto m
	}
	if aP < 65 {
		goto m
	}
	g9 = base.B2i32(k == 65)
	if k == 65 {
		aR = g9
		aS = p
		goto g
	}
	dU = 67
	dV = base.B2i32(uint32(k) < uint32(dU))
	if dV&base.B2i32(uint32(aP) < uint32(dU)) == 0 {
		goto n
	}
	aR = dV
	aS = p
g:
	hd = 65
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(hd)
	d2 = aR
	d3 = aS
	d4 = k
	d5 = ag
	goto b6
n:
	P = 0
	s = p
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 2 <= uint32(bl-173) {
		goto ci
	}
	if bl == 174 {
		goto cj
	}
	d1 = P
ck:
	hc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	P = d1
	s = hc
	goto ch
m:
	dW = base.B2i32(aP < 65)
	if aP < 65 {
		goto cl
	}
	dX = aP
cm:
	if dX&-65 == 1 {
		aR = dW
		aS = p
		goto g
	}
	if k == 65 {
		aR = dW
		aS = p
		goto g
	}
	goto n
cl:
	dX = k
	goto cm
cn:
	aR = P
	aS = aQ
	goto g
ci:
	if bl == 176 {
		goto co
	}
	dY = bl
cp:
	dZ = dY & 255
	switch dZ - 154 {
	case 0, 2:
		goto cq
	case 1:
		goto cr
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		G = P
		H = s
		I = k
		J = ag
		goto c
	case 14:
		goto cs
	default:
	}
	if dZ != 118 {
		G = P
		H = s
		I = k
		J = ag
		goto c
	}
	d0 = base.B2i32(P == 0)
	aQ = d0
	bm = d0 & base.B2i32(k == 66)
i:
	if bm == 0 {
		G = P
		H = aQ
		I = k
		J = ag
		goto c
	}
	goto cn
cs:
	if k < 67 {
		G = P
		H = s
		I = k
		J = ag
		goto c
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+32)))
	aQ = s
	bm = int32(uint32(hb) >> 15)
	goto i
cr:
	aQ = s
	bm = P ^ 1
	goto i
cq:
	aQ = s
	bm = base.B2i32(66 < k)
	goto i
co:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	dY = ha
	goto cp
cj:
	d1 = 1
	goto ck
b7:
	bY = F + 1
	hf = base.B2i32(ar != bY)
	if ar != bY {
		dv = hf
		bM = G
		dw = H
		dx = I
		bf = J
		F = bY
		goto by
	}
	goto b8
aR:
	*(*int32)(unsafe.Add(a, uint32(bp))) = g
	m.StepsLeft = b
	return h
}
func Fn2673(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cW, cX, cY, cZ, c0, t, c1, c2, c3, c4, c5, c6, c7, c8, q int32
	var r, bx, by, N, O, bz, bA, c9, da, db, dc, dd, de, df, f, dg int32
	var dh, bB, di, dj, bC, dk, al, am, e, an, dl, bD, dm, bE, ao, dn int32
	var do, dp, dq, dr, ap, ds, dt, du, dv, aq, G, bF, bG, dw, dx, dy int32
	var dz, dA, dB, dC, aZ, dD, dE, ar, g, dF, dG, as, dH, bH, dI, bI int32
	var dJ, dK, dL, dM, dN, bJ, a0, dO, dP, X, dQ, bK, dR, dS, bL, dT int32
	var bM, dU, dV, bN, dW, bO, bP, a1, dX, dY, dZ, d0, bQ, bR, bS, d1 int32
	var d2, d3, d4, d5, d6, at, d7, d8, d9, au, ea, a2, eb, a3, ec, ed int32
	var bT, c, ee, av, ef, Y, eg, bU, eh, bV, bW, ei, ej, ek, el, em int32
	var aw, en, eo, ep, eq, H, a4, P, a5, er, es, et, eu, ev, ew, ex int32
	var ey, bX, ez, eA, bY, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ax, eK int32
	var eL, eM, bZ, eN, eO, eP, b0, eQ, b1, eR, b2, b3, b4, a6, eS, eT int32
	var ay, eU, eV, b5, eW, eX, eY, a7, b6, b7, az, b8, a8, eZ, Q, aA int32
	var R, Z, e0, b9, e1, e2, e3, e4, e5, aB, e6, e7, e8, e9, I, a9 int32
	var S, ba, fa, fb, fc, fd, fe, ff, fg, fh, ca, fi, fj, cb, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, aC, ft, fu, fv, fw, fx, cc, cd, bb int32
	var fy, ce, fz, fA, aD, aE, aF, fB, fC, aa, cf, fD, cg, ch, fE, fF int32
	var fG, ci, fH, fI, bc, bd, be, bf, fJ, fK, cj, ck, cl, A, bg, cm int32
	var fL, fM, ab, T, aG, fN, cn, fO, co, fP, cp, fQ, fR, ac, cq, fS int32
	var cr, fT, cs, ct, ad, d, cu, x, fU, fV, J, cv, fW, fX, fY, aH int32
	var fZ, cw, f0, aI, cx, f1, aJ, K, f2, f3, aK, f4, f5, f6, bh, f7 int32
	var f8, f9, ga, gb, cy, cz, cA, aL, gc, gd, ae, ge, gf, gg, cB, aM int32
	var aN, gh, bi, bj, cC, cD, gi, gj, aO, B, C, gk, gl, cE, af, gm int32
	var cF, gn, gp, gq, bk, gr, cG, gs, gt, bl, cH, D, u, y, gu, gv int32
	var bm, gw, gx, bn, gy, aP, ag, gz, gA, aQ, gB, gC, gD, bo, gE, gF int32
	var gG, gH, gI, cI, cJ, cK, cL, gJ, gK, bp, gL, gM, gN, gO, gP, bq int32
	var gQ, gR, gS, gT, h, i, j, k, l, n, gU, gV, gW, gX, gY, gZ int32
	var v, g0, g1, g2 int32
	var cM, g3, g4, aR, aS, cN, cO, aT, s, g5, g6, g7, ah, ai, g8, aU int64
	var aV, br, bs, g9, cP, bt, cQ, ha, w, L, cR, cS, U, aj, bu, hb int64
	var aW, cT, cU, cV, z, V, aX, ak, aY, hc, W, hd, E, bv, bw, o int64
	var p int64
	_, _, _, _ = f8, ga, gF, gH
	F = 0
	cM = 0
	cW = m.G1
	if cW == 2 {
		goto n
	}
	q = l0
	r = l1
	bx = F
	by = F
	N = F
	O = F
	bz = F
	bA = F
	aR = cM
	aS = cM
o:
	c9 = m.G1
	if c9 == 2 {
		goto p
	}
	f = F
q:
	dg = m.G1
	if dg == 0 {
		goto r
	}
	al = bx
	am = by
	e = bz
	an = bA
s:
	dl = m.G1
	if al != 0 {
		goto t
	}
	bD = 1
u:
	if bD != 0 {
		goto v
	}
	a3 = am
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	bT = a3
y:
	c = bT
z:
	ee = m.G1
	if ee != 0 {
		goto A
	}
	av = base.B2i32(c == 0)
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	Y = av
	aT = aR
	s = aS
D:
	eg = m.G1
	if Y != 0 {
		goto E
	}
	bU = 1
F:
	if bU != 0 {
		goto G
	}
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	b2 = Y
	b3 = N
J:
	b4 = b2
	a6 = b3
K:
	eS = m.G1
	if eS == 0 {
		goto L
	}
	ay = b4
M:
	eU = m.G1
	if eU == 0 {
		goto N
	}
O:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	eX = m.G1
	if eX == 0 {
		goto f
	}
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	aA = ay
	R = a6
	Z = O
	ai = aT
T:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	bb = aA
X:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	fA = m.G1
	if fA == 0 {
		goto f
	}
	aD = bb
	aE = R
	aF = Z
	aU = ai
	aV = s
aa:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto ab
	}
	aa = base.B2i32(an&16 == 0)
ac:
	if aa != 0 {
		goto ad
	}
	cf = 1
ae:
	if cf != 0 {
		goto af
	}
ag:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	fI = m.G1
	if fI == 0 {
		goto c
	}
	bc = aa
	bd = aD
	be = aE
	bf = aF
	br = aU
	bs = aV
h:
	fJ = m.G1
	if fJ == 0 {
		goto aj
	}
	cj = bd
	ck = be
ak:
	cl = bc
	A = cj
	bg = ck
	cm = bf
	cP = br
	bt = bs
al:
	fL = m.G1
	if fL == 0 {
		goto am
	}
	cs = bg
	ct = cm
	cU = cP
	cV = bt
an:
	ad = cl
	d = A
	cu = cs
	x = ct
	z = cU
	V = cV
ao:
	fU = m.G1
	fV = m.G1
	if fV != 0 {
		goto ap
	}
	J = base.B2i32(an&16 == 0)
aq:
	if J != 0 {
		goto ar
	}
	cv = 1
as:
	if cv != 0 {
		goto at
	}
	bj = ad
	cC = J
	cD = x
	W = V
au:
	gi = m.G1
	if gi == 0 {
		goto av
	}
	aO = bj
	B = cC
	C = cD
aw:
	gk = m.G1
	if gk == 0 {
		goto ax
	}
	af = aO
ay:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	gp = m.G1
	if gp == 0 {
		goto aB
	}
	bk = af
aC:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	gt = m.G1
	if gt == 0 {
		goto aF
	}
	cH = bk
aG:
	D = cH
	u = B
	y = C
	E = W
b:
	gu = m.G1
	if gu == 0 {
		goto aH
	}
	bm = D
aI:
	gw = m.G1
	if gw == 0 {
		goto aJ
	}
	aP = bm
	ag = c
	bw = E
aK:
	gz = m.G1
	if gz == 0 {
		goto aL
	}
	aQ = aP
aM:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 12) != 0 {
		goto aN
	}
	bo = u
aO:
	gE = m.G1
	if gE == 0 {
		goto aP
	}
	cJ = aQ
aQ:
	cK = cJ
	cL = bo
aR:
	gJ = m.G1
	if gJ == 0 {
		goto aS
	}
	bp = cK
aT:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 13) != 0 {
		goto aU
	}
g:
	gN = m.G1
	if gN == 0 {
		goto aV
	}
c:
	gP = m.G1
	if gP == 0 {
		goto aW
	}
f:
	gT = m.G1
	if gT == 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return
n:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 48
	c0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	g3 = *(*int64)(unsafe.Add(a, uint32(t)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	g4 = *(*int64)(unsafe.Add(a, uint32(t)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	q = c1
	r = c8
	bx = c2
	by = c3
	N = c4
	O = c5
	bz = c6
	bA = c7
	aR = g3
	aS = g4
	goto o
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = n
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = an
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 48
	m.StepsLeft = b
	return
p:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	f = df
	goto q
r:
	dh = m.G0
	bB = dh - 128
	m.G0 = bB
	di = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(bC)+16)))
	al = base.B2i32(dk < 0)
	am = bC
	e = bB
	an = dj
	goto s
t:
	bD = dl
	goto u
v:
	dm = m.G1
	bE = 0
	if base.B2i32(dm == bE)|base.B2i32(f == bE) != 0 {
		goto aZ
	}
	a2 = am
a0:
	eb = m.G1
	if eb == 0 {
		c = a2
		goto z
	}
	a3 = a2
	goto w
aZ:
	ao = 0
	dn = m.G1
	if dn == 2 {
		goto a1
	}
	aq = q
	G = ao
	bF = ao
	bG = ao
a2:
	dw = m.G1
	if dw == 2 {
		goto a3
	}
	aZ = ao
a4:
	dD = m.G1
	if dD == 0 {
		goto a5
	}
	ar = bF
	g = bG
a6:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	as = aq
a8:
	dH = m.G1
	if as != 0 {
		goto a9
	}
	bH = 1
ba:
	if bH != 0 {
		goto bb
	}
bc:
	dL = m.G1
	if dL == 0 {
		goto bd
	}
i:
	dN = m.G1
	if dN == 0 {
		goto be
	}
	a0 = as
bf:
	dO = m.G1
	if dO == 0 {
		goto bg
	}
	X = ar
bh:
	dQ = m.G1
	if X != 0 {
		goto bi
	}
	bK = 1
bj:
	if bK != 0 {
		goto bk
	}
	bN = X
bl:
	dW = m.G1
	if dW == 0 {
		goto bm
	}
	bP = bN
bn:
	a1 = bP
bo:
	dX = m.G1
	if dX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ea = m.G1
	if ea == 1 {
		h = r
		i = al
		j = am
		k = N
		l = O
		o = aR
		p = aS
		n = 0
		goto a
	}
	a2 = au
	goto a0
a1:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ds
	G = dt
	bF = dv
	bG = du
	goto a2
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bR
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	au = 0
	goto d
a3:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aZ = dC
	goto a4
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(0 < G)
	g = dE
	goto a6
a7:
	if ar != 0 {
		a0 = aq
		goto bf
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	as = base.B2i32(dG&144 == 0)
	goto a8
a9:
	bH = dH
	goto ba
bb:
	dI = m.G1
	bI = 0
	if base.B2i32(dI == bI)|base.B2i32(aZ == bI) != 0 {
		goto bq
	}
br:
	dK = m.G1
	if dK == 0 {
		goto i
	}
	goto bc
bq:
	m.StepsLeft = b - 1
	Fn1649(m, g)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bQ = as
		bR = ar
		bS = 0
		goto j
	}
	goto br
bd:
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dM)
	goto i
be:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bJ
	au = bJ
	goto d
bg:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	X = base.B2i32(G <= dP)
	goto bh
bi:
	bK = dQ
	goto bj
bk:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aZ == 1) != 0 {
		goto bs
	}
	bM = X
bt:
	dU = m.G1
	if dU == 0 {
		goto bu
	}
	bN = bM
	goto bl
bs:
	m.StepsLeft = b - 1
	dS = Fn1645(m, g, G, 0)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dT = m.G1
	if dT == bL {
		bQ = a0
		bR = X
		bS = bL
		goto j
	}
	bM = dS
	goto bt
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = dV
	goto bo
bm:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	bP = bO
	goto bn
bp:
	dY = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if a1 == 0 {
		goto bv
	}
	if G != 0 {
		goto bw
	}
bx:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = d0
	goto d
bv:
	au = 0
	goto d
bw:
	base.MemoryFill(m, a1, int32(0), G)
	goto bx
x:
	ed = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bT = ed
	goto y
A:
	av = al
	goto B
C:
	if av != 0 {
		aD = av
		aE = N
		aF = O
		aU = aR
		aV = aS
		goto aa
	}
	cN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Y = base.B2i32(uint64(cO+2) < uint64(cN))
	aT = cN
	s = cO
	goto D
E:
	bU = eg
	goto F
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 1) != 0 {
		goto by
	}
bz:
	eO = m.G1
	if eO == 0 {
		b4 = Y
		a6 = N
		goto K
	}
	goto H
by:
	bV = 2
	bW = 0
	ei = m.G1
	if ei == bV {
		goto bA
	}
	H = c
	a4 = 16777334
	P = bV
	a5 = bW
bB:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bC
	}
	bX = bW
bD:
	if base.B2i32(er == 0)|base.B2i32(bX == 0) != 0 {
		goto bE
	}
	bY = a5
bF:
	eB = m.G1
	if bY|eB == 0 {
		goto bG
	}
k:
	bZ = 1
	eN = m.G1
	if eN == bZ {
		h = r
		i = Y
		j = c
		k = N
		l = O
		o = aT
		p = s
		n = bZ
		goto a
	}
	goto bz
bA:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = en
	a4 = eo
	P = ep
	a5 = eq
	goto bB
bH:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = H
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a5
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto k
bC:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bX = ey
	goto bD
bE:
	m.StepsLeft = b - 1
	ez = Fn2129(m, H, P)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bH
	}
	bY = ez
	goto bF
bG:
	if P != 0 {
		goto bI
	}
bJ:
	g5 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = g5 + base.I64_extend_i32_u(P)
	goto k
bI:
	eC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, eC+eD, a4, P)
	goto bJ
I:
	b0 = base.I32_wrap_i64(s)
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = b0 + eQ
	eR = 125
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(eR)
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g6 + 2
	b2 = b1
	b3 = b0
	goto J
L:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ay = base.B2i32(eT == 0)
	goto M
N:
	if ay != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto O
P:
	b5 = 0
	m.StepsLeft = b - 1
	Fn2135(m, c, b5, b5)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = r
		i = ay
		j = c
		k = a6
		l = O
		o = aT
		p = s
		n = 2
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ah = g7 - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	b7 = base.B2i32(b6 == 123)
	if b6 == 123 {
		ad = r
		d = c
		cu = a7
		x = b7
		z = ah
		V = s
		goto ao
	}
	if r != 0 {
		cl = r
		A = c
		bg = a7
		cm = b7
		cP = ah
		bt = s
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	az = e + 26
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 100
	b8 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(b8)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = eZ + b8
	if !(uint32(Q) <= 99) {
		aA = Q
		R = a8
		Z = az
		ai = ah
		goto T
	}
	if Q != 0 {
		goto bK
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(Q)
	bc = r
	bd = Q
	be = a8
	bf = az
	br = ah
	bs = s
	goto h
bK:
	base.MemoryCopy(m, az, a8, Q)
	goto bL
U:
	b9 = 0
	e1 = m.G1
	if e1 == 2 {
		goto bM
	}
	I = e
	a9 = R
	S = aA
	ba = b9
bN:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto bO
	}
	ca = b9
bP:
	if base.B2i32(fa == 0)|base.B2i32(ca == 0) != 0 {
		goto bQ
	}
	cb = ba
bR:
	fk = m.G1
	if cb|fk == 0 {
		goto bS
	}
l:
	fw = m.G1
	if fw == 1 {
		h = r
		i = aA
		j = c
		k = R
		l = Z
		o = ai
		p = s
		n = 3
		goto a
	}
	goto V
bM:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = e6
	a9 = e7
	S = e8
	ba = e9
	goto bN
bT:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = I
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ba
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	goto l
bO:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	ca = fh
	goto bP
bQ:
	m.StepsLeft = b - 1
	fi = Fn2129(m, I, S)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bT
	}
	cb = fi
	goto bR
bS:
	if S != 0 {
		goto bU
	}
bV:
	g8 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = g8 + base.I64_extend_i32_u(S)
	goto l
bU:
	fl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, fl+fm, a9, S)
	goto bV
W:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		bc = r
		bd = cd
		be = R
		bf = Z
		br = ai
		bs = s
		goto h
	}
	bb = cd
	goto X
Y:
	ce = 0
	m.StepsLeft = b - 1
	Fn2135(m, e, ce, ce)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		h = r
		i = bb
		j = c
		k = R
		l = Z
		o = ai
		p = s
		n = 4
		goto a
	}
	goto Z
ab:
	aa = r
	goto ac
ad:
	cf = fB
	goto ae
af:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 5) != 0 {
		goto bW
	}
bX:
	fF = m.G1
	if fF == 0 {
		goto c
	}
	goto ag
bW:
	cg = 1
	ch = 0
	m.StepsLeft = b - 1
	Fn1719(m, q, 17945632, cg, ch, ch)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == cg {
		h = aa
		i = aD
		j = c
		k = aE
		l = aF
		o = aU
		p = aV
		n = 5
		goto a
	}
	goto bX
ah:
	ci = 1
	m.StepsLeft = b - 1
	Fn1719(m, q, 16777241, 2, ci, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == ci {
		h = aa
		i = aD
		j = c
		k = aE
		l = aF
		o = aU
		p = aV
		n = 6
		goto a
	}
	goto ai
aj:
	g9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g9 - 1
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = e
	ck = fK
	goto ak
am:
	fM = 123
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fM)
	cQ = 1
	ha = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if 2 <= uint64(ha) {
		goto bY
	}
	aW = cQ
	cT = bt
bZ:
	cq = base.I32_wrap_i64(aW)
	fS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = cq + fS
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(fT)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = aW
	cs = cr
	ct = cq
	cU = aW
	cV = cT
	goto an
bY:
	ab = 0
	w = cQ
	L = 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(L)))))
	if aG != 92 {
		goto b1
	}
	cn = base.I32_wrap_i64(w)
	fO = 92
	*(*uint8)(unsafe.Add(a, uint32(T+cn))) = uint8(fO)
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cR = L + 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR)+co))))
	*(*uint8)(unsafe.Add(a, uint32(co+cn+1))) = uint8(fP)
	ac = ab
	U = w + 2
	aj = cR
e:
	bu = aj + 1
	hb = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if uint64(bu) < uint64(hb) {
		ab = ac
		w = U
		L = bu
		goto b0
	}
	aW = U
	cT = bu
	goto bZ
b2:
	if aG != 64 {
		goto m
	}
	if ab != 0 {
		goto m
	}
	cp = 0
	cS = L + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(cS)))))
	if fQ == 44 {
		goto b3
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(w)-1))))
	ac = cp
	U = w - base.I64_extend_i32_u(base.B2i32(fR == 44))
	aj = L
	goto e
b1:
	if aG != 34 {
		goto b2
	}
	fN = 34
	*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(w)))) = uint8(fN)
	ac = base.B2i32(ab == 0)
	U = w + 1
	aj = L
	goto e
m:
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)+T))) = uint8(aG)
	ac = ab
	U = w + 1
	aj = L
	goto e
b3:
	ac = cp
	U = w
	aj = cS
	goto e
ap:
	J = cu
	goto aq
ar:
	cv = fU
	goto as
at:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 7) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if fY != 0 {
		goto b6
	}
	aH = base.B2i32(ad == 0)
b7:
	fZ = m.G1
	if fZ == 0 {
		goto b8
	}
	aJ = aH
	K = J
	ak = V
b9:
	f2 = m.G1
	if f2 == 0 {
		goto ca
	}
	aK = aJ
cb:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 8) != 0 {
		goto cc
	}
	bh = x
cd:
	f7 = m.G1
	if f7 == 0 {
		goto ce
	}
	cz = aK
cf:
	cA = cz
	aL = bh
cg:
	gc = m.G1
	if gc == 0 {
		goto ch
	}
	ae = cA
ci:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto cj
	}
ck:
	gg = m.G1
	if gg == 0 {
		D = ae
		u = K
		y = aL
		E = ak
		goto b
	}
	cB = ae
	aM = K
	aN = aL
	aY = ak
cl:
	gh = m.G1
	if gh == 0 {
		goto cm
	}
	bj = cB
	cC = aM
	cD = aN
	W = aY
	goto au
b4:
	m.StepsLeft = b - 1
	Fn2138(m, d)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = ad
		i = d
		j = c
		k = J
		l = x
		o = z
		p = V
		n = 7
		goto a
	}
	goto b5
b6:
	aH = ad
	goto b7
b8:
	if aH != 0 {
		cB = aH
		aM = J
		aN = x
		aY = V
		goto cl
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cw != 0 {
		D = cw
		u = J
		y = x
		E = V
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = f0 - 8
	aX = *(*int64)(unsafe.Add(a, uint32(aI)))
	cx = base.B2i32(uint64(aX) < 2)
	if cx != 0 {
		f1 = *(*int32)(unsafe.Add(a, _consts[13]))
		aJ = base.B2i32(f1 == 0)
		K = aI
		ak = aX
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = aX - 1
	D = cx
	u = aI
	y = x
	E = aX
	goto b
ca:
	if aJ != 0 {
		cA = aJ
		aL = x
		goto cg
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = f3
	goto cb
cc:
	m.StepsLeft = b - 1
	f5 = m.T0[aK].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		h = aK
		i = d
		j = c
		k = K
		l = x
		o = z
		p = ak
		n = 8
		goto a
	}
	bh = f5
	goto cd
ce:
	f8 = 18703064
	f9 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = f9 - bh
	ga = 18703100
	gb = *(*int32)(unsafe.Add(a, _consts[16]))
	cy = gb - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = cy
	cz = cy
	goto cf
ch:
	gd = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = gd
	goto ci
cj:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		h = ae
		i = d
		j = c
		k = K
		l = aL
		o = z
		p = ak
		n = 9
		goto a
	}
	goto ck
cm:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bi != 0 {
		D = bi
		u = aM
		y = aN
		E = aY
		goto b
	}
	hc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hc - 1
	D = bi
	u = aM
	y = aN
	E = aY
	goto b
av:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = base.B2i32(bj == 0)
	B = base.I32_wrap_i64(z)
	C = gj
	goto aw
ax:
	if aO != 0 {
		bk = aO
		goto aC
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if gl != 0 {
		goto cn
	}
	cE = 1079
co:
	af = cE
	goto ay
cn:
	cE = -1
	goto co
az:
	cF = 1
	m.StepsLeft = b - 1
	Fn1719(m, q, C, B, cF, af)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == cF {
		h = af
		i = d
		j = c
		k = B
		l = C
		o = z
		p = W
		n = 10
		goto a
	}
	goto aA
aB:
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(gq)
	D = af
	u = B
	y = C
	E = W
	goto b
aD:
	cG = 1
	m.StepsLeft = b - 1
	Fn1719(m, q, C, B, cG, -1)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == cG {
		h = bk
		i = d
		j = c
		k = B
		l = C
		o = z
		p = W
		n = 11
		goto a
	}
	goto aE
aF:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bl != 0 {
		D = bl
		u = B
		y = C
		E = W
		goto b
	}
	hd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hd - 1
	cH = bl
	goto aG
aH:
	if d == c {
		goto c
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	bm = gv
	goto aI
aJ:
	if bm != 0 {
		goto g
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = gx - 8
	bv = *(*int64)(unsafe.Add(a, uint32(bn)))
	if !(2 <= uint64(bv)) {
		gy = *(*int32)(unsafe.Add(a, _consts[13]))
		aP = base.B2i32(gy == 0)
		ag = bn
		bw = bv
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(bn))) = bv - 1
	goto g
aL:
	if aP != 0 {
		cK = aP
		cL = u
		goto aR
	}
	gA = *(*int32)(unsafe.Add(a, _consts[14]))
	aQ = gA
	goto aM
aN:
	m.StepsLeft = b - 1
	gC = m.T0[aQ].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		h = aQ
		i = d
		j = ag
		k = u
		l = y
		o = z
		p = bw
		n = 12
		goto a
	}
	bo = gC
	goto aO
aP:
	gF = 18703064
	gG = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = gG - bo
	gH = 18703100
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	cI = gI - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = cI
	cJ = cI
	goto aQ
aS:
	gK = *(*int32)(unsafe.Add(a, _consts[17]))
	bp = gK
	goto aT
aU:
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		h = bp
		i = d
		j = ag
		k = cL
		l = y
		o = z
		p = bw
		n = 13
		goto a
	}
	goto g
aV:
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(gO)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 26
	goto c
aW:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	gQ = 74
	*(*uint8)(unsafe.Add(a, uint32(bq)+19)) = uint8(gQ)
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+16)))
	gS = gR | 2048
	*(*uint16)(unsafe.Add(a, uint32(bq)+16)) = uint16(gS)
	goto f
aX:
	m.G0 = e + 128
	goto aY
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dq, dr, ds, dt, du, C, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, f, e, g, b5, b6, b7, b8, E, F, A, b9, dG, dH, dI int32
	var dJ, dK, dL, dM, h, dN, dO, bt, bu, ca, cb, K, G, b, aF, w int32
	var dP, dQ, d, dR, dS, cc, ai, bv, dT, cd, dU, dV, bw, dW, ce, cf int32
	var dX, dY, cg, ch, bx, dZ, aj, aG, aH, aI, d0, d1, ci, d2, by, d3 int32
	var cj, ck, cl, aJ, d4, d5, d6, cm, d7, ak, aK, aL, d8, d9, ea, bz int32
	var eb, cn, bA, al, bB, ec, co, ed, aM, bC, ee, cp, aN, am, aO, ef int32
	var eg, eh, bD, ei, cq, cr, T, cs, ct, U, cu, ej, Z, cv, ek, cw int32
	var aP, el, em, bE, cx, cy, aQ, aR, an, aS, en, eo, ep, bF, eq, cz int32
	var cA, cB, ao, aa, V, W, R, er, es, aT, et, bG, eu, bH, cC, cD int32
	var ap, cE, cF, bI, bJ, ev, aU, ew, ex, cG, cH, ab, aV, aW, aq, cI int32
	var ey, ez, ac, eA, ar, aX, ad, eB, eC, eD, aY, eE, cJ, cK, bK, as int32
	var bL, bM, eF, aZ, cL, cM, cN, at, au, av, x, H, eG, eH, a0, a1 int32
	var X, eI, eJ, eK, ae, eL, eM, eN, a2, eO, eP, a3, eQ, eR, eS, bN int32
	var eT, eU, cO, eV, eW, cP, cQ, cR, cS, a4, eX, eY, aw, eZ, e0, e1 int32
	var cT, bO, a5, a6, a7, e2, e3, cU, ax, e4, e5, e6, bP, e7, cV, bQ int32
	var a8, a9, ba, e8, e9, cW, ay, fa, fb, fc, bR, fd, cX, cY, bS, bT int32
	var bU, fe, ff, bb, bc, fg, fh, fi, cZ, S, v, L, I, z, fj, N int32
	var fk, c0, fl, c1, fm, bd, be, fn, c2, fo, fp, O, fq, c3, fr, c4 int32
	var fs, bf, P, ft, fu, bg, fv, fw, fx, bV, fy, fz, fA, fB, fC, c5 int32
	var c6, c7, fD, fE, Q, fF, fG, fH, c8, bW, fI, c9, fJ, fK, bh, fL int32
	var fM, fN, bi, fO, fP, fQ, fR, bX, fS, fT, da, db, az, aA, af, aB int32
	var aC, aD, fU, bj, fV, dc, dd, de, df, bk, ag, bl, ah, y, bm, bn int32
	var bo, bp, fW, fX, aE, Y, fY, dg, fZ, f0, f1, f2, f3, bq, f4, bY int32
	var f5, f6, f7, f8, bZ, f9, ga, gb, gc, gd, dh, ge, gf, B, b0, gg int32
	var gh, gi, gj, gk, gl, gm, di, gn, gp, br, dj, gq, gr, dk, bs, gs int32
	var dl, gt, b1, b2, dm, gu, dn, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var do, gE, gF, gG, gH, b3, b4, gI, i, j, k, l, n, o, p, q int32
	var r, s, t, u, gJ, gK, gL, gM, gN, gO, D, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, dp int64
	_, _, _, _ = eU, eV, fz, fB
	J = 0
	dq = m.G1
	if dq == 2 {
		goto k
	}
	f = l0
	e = l1
	g = l2
	b5 = J
	b6 = J
	b7 = J
	b8 = J
	E = J
	F = J
	A = J
	b9 = J
l:
	dG = m.G1
	if dG == 2 {
		goto m
	}
	h = J
n:
	dN = m.G1
	if dN == 0 {
		goto o
	}
	K = b5
	G = b6
	b = b7
	aF = b8
	w = b9
p:
	dP = m.G1
	if dP == 0 {
		goto q
	}
	d = aF
r:
	dR = m.G1
	if dR == 0 {
		goto s
	}
	ai = K
	bv = G
t:
	dT = m.G1
	cd = 0
	if base.B2i32(dT == cd)|base.B2i32(h == cd) != 0 {
		goto u
	}
	bw = bv
v:
	dW = m.G1
	if dW == 0 {
		S = ai
		v = bw
		L = E
		I = F
		z = A
		goto b
	}
	ce = ai
	cf = bw
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	aj = ce
	aG = cf
	aH = E
	aI = F
y:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	by = aG
A:
	d3 = m.G1
	if d3 == 0 {
		S = aj
		v = by
		L = aH
		I = aI
		z = A
		goto b
	}
	cj = aj
	ck = by
	cl = aH
	aJ = aI
B:
	d4 = m.G1
	if d4 == 0 {
		goto C
	}
	ak = cj
	aK = ck
	aL = cl
D:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bz = aK
F:
	eb = m.G1
	if eb == 0 {
		S = ak
		v = bz
		L = aL
		I = aJ
		z = A
		goto b
	}
	cn = ak
	bA = bz
	al = aL
	bB = aJ
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	aM = cn
	bC = A
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	aN = aM
	am = bA
	aO = bC
K:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	bD = bB
M:
	ei = m.G1
	if ei == 0 {
		goto N
	}
	cr = aN
O:
	T = cr
	cs = am
	ct = al
	U = bD
	cu = aO
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ej = m.G1
	if ej == 0 {
		goto Q
	}
	aQ = T
	aR = cs
	an = ct
	aS = cu
R:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bF = U
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	cB = aR
V:
	ao = aQ
	aa = cB
	V = an
	W = bF
	R = aS
c:
	er = m.G1
	if er == 0 {
		goto W
	}
	aT = ao
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	cC = aT
	cD = aa
Z:
	ap = cC
	cE = cD
	cF = V
	bI = W
	bJ = R
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ev = m.G1
	if ev == 0 {
		goto ab
	}
	cG = cE
	cH = cF
ac:
	ab = ap
	aV = cG
	aW = cH
	aq = bI
	cI = bJ
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = m.G1
	if ey == 0 {
		goto ae
	}
	ac = cI
af:
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	ar = ab
	aX = aV
	ad = aW
ah:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	aY = aq
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	bK = ar
	as = aX
	bL = ad
	bM = aY
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
	cM = bK
	cN = ac
an:
	at = cM
	au = as
	av = bL
	x = bM
	H = cN
d:
	eG = m.G1
	if eG == 0 {
		goto ao
	}
	a0 = at
	a1 = au
	X = av
ap:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
	ae = a1
ar:
	eL = m.G1
	if eL == 0 {
		goto as
	}
	a2 = a0
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	a3 = a2
av:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	bN = a3
ax:
	eT = m.G1
	if eT == 0 {
		goto ay
	}
	cQ = bN
	cR = X
az:
	cS = cQ
	a4 = cR
aA:
	eX = m.G1
	if eX == 0 {
		goto aB
	}
	aw = cS
aC:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	e1 = m.G1
	if e1 == 0 {
		S = aw
		v = ae
		L = a4
		I = x
		z = H
		goto b
	}
	cT = aw
	bO = ae
	a5 = a4
	a6 = x
	a7 = H
aF:
	e2 = m.G1
	if e2 == 0 {
		goto aG
	}
	ax = cT
aH:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 9) != 0 {
		goto aI
	}
	bP = bO
aJ:
	e7 = m.G1
	if e7 == 0 {
		S = ax
		v = bP
		L = a5
		I = a6
		z = a7
		goto b
	}
	cV = ax
	bQ = bP
	a8 = a5
	a9 = a6
	ba = a7
aK:
	e8 = m.G1
	if e8 == 0 {
		goto aL
	}
	ay = cV
aM:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 10) != 0 {
		goto aN
	}
	bR = bQ
aO:
	fd = m.G1
	if fd == 0 {
		S = ay
		v = bR
		L = a8
		I = a9
		z = ba
		goto b
	}
	cX = ay
	cY = bR
	bS = a8
	bT = a9
	bU = ba
aP:
	fe = m.G1
	if fe == 0 {
		goto aQ
	}
	bb = cX
	bc = cY
aR:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
	cZ = bc
aT:
	S = bb
	v = cZ
	L = bS
	I = bT
	z = bU
b:
	fj = m.G1
	if fj != 0 {
		goto aU
	}
	N = w + 32
aV:
	fk = m.G1
	if fk == 0 {
		goto aW
	}
	bd = S
	be = L
aX:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
	O = bd
aZ:
	fq = m.G1
	if fq == 0 {
		goto a0
	}
	bf = be
	P = I
a1:
	ft = m.G1
	if ft == 0 {
		goto a2
	}
	bg = bf
a3:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 13) != 0 {
		goto a4
	}
	bV = bg
a5:
	fy = m.G1
	if fy == 0 {
		goto a6
	}
	c6 = bV
a7:
	c7 = c6
a8:
	fD = m.G1
	if fD == 0 {
		goto a9
	}
	Q = c7
ba:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 14) != 0 {
		goto bb
	}
bc:
	fH = m.G1
	if fH == 0 {
		goto bd
	}
	bh = e
be:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 15) != 0 {
		goto bf
	}
	bi = bh
bg:
	fO = m.G1
	if fO == 0 {
		goto bh
	}
bi:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 16) != 0 {
		goto bj
	}
	bX = d
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
	db = f
bm:
	az = db
	aA = bi
	af = O
	aB = bX
	aC = Q
	aD = P
e:
	fU = m.G1
	if fU == 0 {
		goto bn
	}
	dc = az
	dd = aB
bo:
	de = dc
	df = aA
	bk = g
	ag = af
	bl = v
	ah = b
	y = dd
	bm = aC
	bn = aD
	bo = z
	bp = N
bp:
	fW = m.G1
	if fW == 0 {
		goto bq
	}
	aE = de
	Y = df
br:
	fY = m.G1
	if aE != 0 {
		goto bs
	}
	dg = 1
bt:
	if dg != 0 {
		goto bu
	}
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 18) != 0 {
		goto bw
	}
	bq = aE
bx:
	f4 = m.G1
	if f4 == 0 {
		goto by
	}
bz:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 19) != 0 {
		goto bA
	}
bB:
	b3 = ag
	b4 = ah
h:
	gI = m.G1
	if gI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 44
	du = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(C)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = dv
	e = dF
	g = dw
	b5 = dx
	b6 = dA
	b7 = dy
	b8 = dz
	E = dB
	F = dC
	A = dD
	b9 = dE
	goto l
a:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = u
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = t
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 44
	m.StepsLeft = c
	return 0
m:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	h = dM
	goto n
o:
	dO = m.G0
	bt = dO - 192
	m.G0 = bt
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+188)) = bu
	ca = e<<2 + f
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	K = bu
	G = base.B2i32(cb == bu)
	b = bt
	aF = cb
	w = ca
	goto p
q:
	if G != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(f)))
		d = dQ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	de = f
	df = e
	bk = g
	ag = K
	bl = G
	ah = b
	y = aF
	bm = E
	bn = F
	bo = A
	bp = w
	goto bp
s:
	switch e {
	case 0, 1:
		ce = K
		cf = G
		goto w
	case 2, 3:
		cj = K
		ck = G
		cl = E
		aJ = F
		goto B
	case 4, 5:
		cn = K
		bA = G
		al = E
		bB = F
		goto G
	default:
		cX = K
		cY = G
		bS = E
		bT = F
		bU = A
		goto aP
	case 7:
		cT = K
		bO = G
		a5 = E
		a6 = F
		a7 = A
		goto aF
	case 9:
		cV = K
		bQ = G
		a8 = E
		a9 = F
		ba = A
		goto aK
	case 11:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	ai = b + 32
	bv = cc
	goto t
u:
	m.StepsLeft = c - 1
	dU = Fn1608(m, 16915683, ai)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = f
		j = e
		k = g
		l = ai
		n = bv
		o = b
		p = d
		q = E
		r = F
		s = A
		t = w
		u = 0
		goto a
	}
	bw = dU
	goto v
x:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ch = b - -64
	bx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(ch))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	aj = dZ
	aG = b + 48
	aH = cg
	aI = ch
	goto y
z:
	m.StepsLeft = c - 1
	d1 = Fn1608(m, aj, aG)
	a = m.M
	c = m.StepsLeft
	ci = 1
	d2 = m.G1
	if d2 == ci {
		i = f
		j = e
		k = g
		l = aj
		n = aG
		o = b
		p = d
		q = aH
		r = aI
		s = A
		t = w
		u = ci
		goto a
	}
	by = d1
	goto A
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	ak = d7
	aK = b + 80
	aL = cm
	goto D
E:
	m.StepsLeft = c - 1
	d9 = Fn1608(m, ak, aK)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = f
		j = e
		k = g
		l = ak
		n = aK
		o = b
		p = d
		q = aL
		r = aJ
		s = A
		t = w
		u = 2
		goto a
	}
	bz = d9
	goto F
H:
	co = 0
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = base.B2i32(co <= ed)
	bC = co
	goto I
J:
	if aM != 0 {
		cp = 1
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = 17010062
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
		aN = b + 188
		am = b + 144
		aO = cp
		goto K
	}
	ao = aM
	aa = bA
	V = al
	W = 0
	R = bC
	goto c
L:
	m.StepsLeft = c - 1
	eg = Fn2727(m, aN, 16902459, am)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = f
		j = e
		k = g
		l = aN
		n = am
		o = b
		p = d
		q = al
		r = bB
		s = aO
		t = w
		u = 3
		goto a
	}
	bD = eg
	goto M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cq != 0 {
		ao = cq
		aa = am
		V = al
		W = bD
		R = aO
		goto c
	}
	cr = 1
	goto O
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = base.B2i32(T <= Z)
	ek = base.B2i32(Z < T)
	if Z < T {
		ao = T
		aa = Z
		V = ek
		W = U
		R = cv
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = T - 1
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cw == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+24))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+aP))))
	if em != 0 {
		goto i
	}
	bE = aP + 1
	if bE < Z {
		aP = bE
		goto bD
	}
	ao = bE
	aa = Z
	V = cw
	W = U
	R = 0
	goto c
i:
	cx = aP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	if U != 0 {
		goto bE
	}
	cy = 17010062
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	aQ = cx
	aR = b + 188
	an = b + 128
	aS = cv
	goto R
bE:
	cy = 16955375
	goto bF
S:
	m.StepsLeft = c - 1
	eo = Fn2727(m, aR, 16902459, an)
	a = m.M
	c = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = f
		j = e
		k = g
		l = aQ
		n = aR
		o = b
		p = d
		q = an
		r = U
		s = aS
		t = w
		u = 4
		goto a
	}
	bF = eo
	goto T
U:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cA = base.B2i32(cz == 0)
	if cz == 0 {
		T = aQ
		cs = cA
		ct = an
		U = bF
		cu = aS
		goto P
	}
	cB = cA
	goto V
W:
	es = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aT = base.B2i32(es == 0)
	goto X
Y:
	if aT != 0 {
		at = aT
		au = aa
		av = V
		x = W
		H = R
		goto d
	}
	bG = 0
	eu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bH = R | base.B2i32(eu != bG)
	if bH != 0 {
		at = bG
		au = bH
		av = V
		x = W
		H = R
		goto d
	}
	cC = bG
	cD = bH
	goto Z
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ew = base.B2i32(aU <= ap)
	if aU <= ap {
		at = ap
		au = aU
		av = ew
		x = bI
		H = bJ
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cG = aU
	cH = ex
	goto ac
ae:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aW))))
	ac = ez
	goto af
ag:
	if ac != 0 {
		bK = ab
		as = aV
		bL = aW
		bM = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab + aV + 2
	ar = ab + 1
	aX = b + 188
	ad = b + 112
	goto ah
ai:
	m.StepsLeft = c - 1
	eC = Fn2727(m, aX, 16902467, ad)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = f
		j = e
		k = g
		l = ar
		n = aX
		o = b
		p = d
		q = ad
		r = aq
		s = ac
		t = w
		u = 5
		goto a
	}
	aY = eC
	goto aj
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		ap = ar
		cE = cK
		cF = ad
		bI = aY
		bJ = ac
		goto aa
	}
	at = ar
	au = cK
	av = ad
	x = aY
	H = ac
	goto d
am:
	aZ = bK + 1
	cL = base.B2i32(aZ < as)
	if aZ < as {
		ab = aZ
		aV = as
		aW = bL
		aq = bM
		cI = cL
		goto ad
	}
	cM = aZ
	cN = cL
	goto an
ao:
	gS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gS
	eH = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	a0 = b + 188
	a1 = eH
	X = b + 96
	goto ap
aq:
	m.StepsLeft = c - 1
	eJ = Fn2727(m, a0, a1, X)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = f
		j = e
		k = g
		l = a0
		n = a1
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 6
		goto a
	}
	ae = eJ
	goto ar
as:
	eM = base.B2i32(x == 0)
	if x == 0 {
		S = eM
		v = ae
		L = X
		I = x
		z = H
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = base.B2i32(eN == 0)
	goto at
au:
	if a2 != 0 {
		cS = a2
		a4 = X
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, _consts[14]))
	a3 = eP
	goto av
aw:
	m.StepsLeft = c - 1
	eR = m.T0[a3].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		i = f
		j = e
		k = g
		l = a3
		n = ae
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 7
		goto a
	}
	bN = eR
	goto ax
ay:
	eU = 18703064
	cO = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = cO - bN
	eV = 18703100
	eW = *(*int32)(unsafe.Add(a, _consts[16]))
	cP = eW - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = cP
	cQ = cP
	cR = cO
	goto az
aB:
	eY = *(*int32)(unsafe.Add(a, _consts[17]))
	aw = eY
	goto aC
aD:
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, x)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = f
		j = e
		k = g
		l = aw
		n = ae
		o = b
		p = d
		q = a4
		r = x
		s = H
		t = w
		u = 8
		goto a
	}
	goto aE
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gT
	if e3 != 0 {
		goto bG
	}
	cU = 17010062
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	ax = b + 160
	goto aH
bG:
	cU = 16937923
	goto bH
aI:
	m.StepsLeft = c - 1
	e5 = Fn1608(m, 16958985, ax)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = f
		j = e
		k = g
		l = ax
		n = bO
		o = b
		p = d
		q = a5
		r = a6
		s = a7
		t = w
		u = 9
		goto a
	}
	bP = e5
	goto aJ
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = gU
	if e9 != 0 {
		goto bI
	}
	cW = 17010062
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	ay = b + 176
	goto aM
bI:
	cW = 16843824
	goto bJ
aN:
	m.StepsLeft = c - 1
	fb = Fn1608(m, 16937749, ay)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		i = f
		j = e
		k = g
		l = ay
		n = bQ
		o = b
		p = d
		q = a8
		r = a9
		s = ba
		t = w
		u = 10
		goto a
	}
	bR = fb
	goto aO
aQ:
	gV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	ff = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	bb = ff
	bc = b + 16
	goto aR
aS:
	m.StepsLeft = c - 1
	fh = Fn1608(m, bb, bc)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = f
		j = e
		k = g
		l = bb
		n = bc
		o = b
		p = d
		q = bS
		r = bT
		s = bU
		t = w
		u = 11
		goto a
	}
	cZ = fh
	goto aT
aU:
	N = w
	goto aV
aW:
	if v == 0 {
		goto bK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fl = *(*int32)(unsafe.Add(a, uint32(c0)+108))
	*(*int32)(unsafe.Add(a, uint32(c0)+108)) = fl + 1
	if 3 < uint32(e) {
		goto bL
	}
	c1 = 161
bM:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = fm
	be = c1
	goto aX
bK:
	az = f
	aA = e
	af = 7
	aB = d
	aC = L
	aD = I
	goto e
bL:
	c1 = 165
	goto bM
aY:
	c2 = 0
	m.StepsLeft = c - 1
	fo = Fn1632(m, bd, v, -1, be, c2, N, c2)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = f
		j = e
		k = g
		l = bd
		n = v
		o = b
		p = d
		q = be
		r = I
		s = z
		t = N
		u = 12
		goto a
	}
	O = fo
	goto aZ
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = *(*int32)(unsafe.Add(a, uint32(c3)+108))
	c4 = fr - 1
	*(*int32)(unsafe.Add(a, uint32(c3)+108)) = c4
	fs = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = base.B2i32(fs == 0)
	P = c4
	goto a1
a2:
	if bf != 0 {
		c7 = bf
		goto a8
	}
	fu = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = fu
	goto a3
a4:
	m.StepsLeft = c - 1
	fw = m.T0[bg].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = bg
		r = P
		s = z
		t = N
		u = 13
		goto a
	}
	bV = fw
	goto a5
a6:
	fz = 18703064
	fA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = fA - bV
	fB = 18703100
	fC = *(*int32)(unsafe.Add(a, _consts[16]))
	c5 = fC - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = c5
	c6 = c5
	goto a7
a9:
	fE = *(*int32)(unsafe.Add(a, _consts[17]))
	Q = fE
	goto ba
bb:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 14
		goto a
	}
	goto bc
bd:
	if uint32(e) < 4 {
		bW = e
		goto f
	}
	if O != 1 {
		bW = e
		goto f
	}
	c8 = base.B2i32(11 <= uint32(e))
	if 11 <= uint32(e) {
		bW = c8
		goto f
	}
	az = f
	aA = c8
	af = 267
	aB = d
	aC = Q
	aD = P
	goto e
f:
	if O == 0 {
		goto bN
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	c9 = *(*int32)(unsafe.Add(a, uint32(fI)+164))
	fJ = base.B2i32(c9 == 0)
	if c9 == 0 {
		az = f
		aA = fJ
		af = O
		aB = d
		aC = Q
		aD = P
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = fK
	goto be
bN:
	az = f
	aA = bW
	af = 0
	aB = d
	aC = Q
	aD = P
	goto e
bf:
	m.StepsLeft = c - 1
	fM = Fn1654(m, bh)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = f
		j = bh
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 15
		goto a
	}
	bi = fM
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	goto bi
bj:
	m.StepsLeft = c - 1
	fQ = Fn1608(m, 16819180, b)
	a = m.M
	c = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = f
		j = bi
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 16
		goto a
	}
	bX = fQ
	goto bk
bl:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+164))
	*(*int32)(unsafe.Add(a, uint32(da))) = bX
	db = da
	goto bm
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	fV = base.B2i32(bj == 0)
	if bj == 0 {
		b3 = af
		b4 = b
		goto h
	}
	dc = fV
	dd = bj
	goto bo
bq:
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	gW = *(*int64)(unsafe.Add(a, uint32(y)+136))
	aE = base.B2i32(gW <= 0)
	Y = fX
	goto br
bs:
	dg = fY
	goto bt
bu:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 17) != 0 {
		goto bO
	}
bP:
	goto bv
bO:
	m.StepsLeft = c - 1
	Fn1641(m, Y, y)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 17
		goto a
	}
	goto bP
bw:
	m.StepsLeft = c - 1
	f2 = Fn1642(m, y)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 18
		goto a
	}
	bq = f2
	goto bx
by:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = bY
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+151)) = uint8(f5)
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = dp
	f6 = 65282
	*(*uint16)(unsafe.Add(a, uint32(y)+148)) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = dp
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = bY
	if bq == bY {
		goto bQ
	}
bR:
	goto bz
bQ:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if f7 == 0 {
		b3 = ag
		b4 = ah
		goto h
	}
	goto bR
bA:
	bZ = 0
	f9 = m.G1
	if f9 == 2 {
		goto bS
	}
	B = Y
	b0 = bq
bT:
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	di = bZ
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	br = bZ
	dj = bZ
bX:
	gq = m.G1
	if gq == 0 {
		goto bY
	}
	dm = b0
bZ:
	gu = m.G1
	dn = 0
	if base.B2i32(gu == dn)|base.B2i32(di == dn) != 0 {
		goto b0
	}
b1:
	gw = m.G1
	if gw == 0 {
		goto g
	}
b2:
	gx = m.G1
	if gx == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gH = m.G1
	if gH == 1 {
		i = bq
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 19
		goto a
	}
	goto bB
bS:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(dh)))
	gf = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	B = ge
	b0 = gf
	goto bT
b3:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(do))) = B
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	goto g
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	di = gm
	goto bV
bW:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	br = gp
	dj = base.B2i32(b0 == 3082)
	goto bX
bY:
	if dj|br&255 == 0 {
		goto b2
	}
	gr = base.B2i32(br&255 == 0)
	if br&255 == 0 {
		b2 = gr
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+220))
	if dk != 0 {
		b2 = dk
		goto j
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(B)+320)) = bs
	*(*uint8)(unsafe.Add(a, uint32(B)+83)) = uint8(bs)
	gs = *(*int32)(unsafe.Add(a, uint32(B)+328))
	dl = gs - 1
	*(*int32)(unsafe.Add(a, uint32(B)+328)) = dl
	if dl == bs {
		goto b4
	}
	b1 = bs
b5:
	*(*uint16)(unsafe.Add(a, uint32(B)+332)) = uint16(b1)
	b2 = b1
j:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = 7
	dm = b2
	goto bZ
b4:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(B)+334)))
	b1 = gt
	goto b5
b0:
	m.StepsLeft = c - 1
	Fn1651(m, B, 7)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto b3
	}
	goto b1
bC:
	m.G0 = b4 + 192
	m.StepsLeft = c
	return b3
}
func Fn3701(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eD, eE, eF, eG, eH, eI, eJ, be, eK, eL, eM, eN, eO, eP, eQ int32
	var cj, eR, ar, as, bf, eS, eT, eU, eV, ck, eW, f, eX, cl, cm, eY int32
	var eZ, e0, e1, e2, i, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, cn int32
	var co, V, cp, cq, cr, y, cs, z, A, fd, fe, ff, fg, fh, fi, fj int32
	var j, fk, fl, g, fm, fn, fo, ct, fp, fq, at, bg, cu, cv, cw, bh int32
	var cx, fr, cy, fs, bi, c, bj, W, O, au, B, C, ft, cz, fu, fv int32
	var h, fw, fx, fy, fz, fA, fB, fC, cA, fD, fE, d, cB, fF, fG, bk int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, cC, fP, cD, fQ, bl, fR, cE, fS int32
	var fT, fU, fV, fW, fX, fY, cF, fZ, f0, f1, cG, cH, f2, bm, f3, X int32
	var f4, f5, Y, f6, Z, f7, f8, f9, ga, gb, av, gc, gd, ge, gf, aw int32
	var cI, cJ, cK, gg, gh, gi, gj, gk, gl, gm, cL, gn, gp, cM, cN, cO int32
	var cP, gq, cQ, cR, cS, gr, gs, gt, bn, cT, bo, bp, bq, cU, cV, br int32
	var gu, cW, gv, gw, gx, gy, gz, gA, gB, gC, ax, gD, gE, gF, cX, gG int32
	var P, gH, gI, bs, gJ, cY, bt, bu, cZ, gK, aa, gL, gM, ay, gN, bv int32
	var gO, gP, Q, G, c0, gQ, bw, ab, az, c1, c2, gR, gS, c3, c4, gT int32
	var gU, bx, c5, c6, gV, c7, gW, gX, gY, gZ, g0, c8, by, c9, g1, aA int32
	var g2, da, g3, bz, g4, db, dc, g5, dd, g6, bA, g7, g8, g9, de, ha int32
	var ac, R, H, aB, aC, I, J, K, hb, df, dg, hc, dh, hd, aD, aE int32
	var he, hf, di, bB, hg, hh, hi, aF, hj, aG, hk, hl, hm, hn, ho, bC int32
	var hp, hq, hr, L, dj, dk, hs, ht, hu, hv, hw, hx, hy, bD, hz, dl int32
	var dm, hA, hB, bE, hC, bF, ad, dn, hD, hE, hF, aH, hG, do, bG, hH int32
	var dp, hI, hJ, hK, bH, hL, hM, dq, hN, aI, hO, hP, hQ, dr, hR, ds int32
	var dt, hS, du, dv, hT, hU, hV, hW, hX, hY, bI, hZ, h0, h1, dw, h2 int32
	var ae, h3, h4, h5, h6, aJ, af, h7, aK, h8, h9, ia, ib, ic, D, id int32
	var ie, ig, ih, ii, ij, ik, il, ag, S, aL, aM, aN, aO, bJ, dx, im int32
	var in, io, ip, iq, ir, is, bK, it, iu, aP, dy, iv, iw, ix, dz, iy int32
	var aQ, dA, dB, iz, dC, dD, iA, iB, bL, iC, aR, iD, iE, dE, iF, dF int32
	var iG, dG, dH, iH, iI, iJ, iK, iL, iM, E, iN, iO, iP, bM, iQ, bN int32
	var iR, dI, ah, iS, bO, iT, dJ, bP, bQ, dK, iU, ai, iV, iW, aS, iX int32
	var l, dL, dM, dN, aj, ak, al, am, an, iY, bR, dO, iZ, aT, bS, aU int32
	var i0, i1, i2, i3, i4, i5, bT, i6, i7, i8, aV, bU, dP, i9, ja, jb int32
	var jc, jd, je, jf, dQ, jg, jh, bV, ji, dR, jj, jk, jl, dS, jm, jn int32
	var jo, jp, jq, jr, js, jt, bW, ju, jv, jw, jx, jy, ao, bX, bY, aW int32
	var bZ, b0, b1, b2, b3, jz, T, jA, jB, jC, jD, jE, aX, jF, jG, jH int32
	var jI, aY, dT, dU, dV, jJ, jK, jL, jM, jN, jO, jP, dW, jQ, jR, dX int32
	var aZ, ap, b4, dY, dZ, jS, a0, d0, jT, jU, a1, a2, a3, b5, jV, d1 int32
	var jW, jX, d2, d3, jY, jZ, j0, j1, j2, j3, j4, a4, j5, j6, j7, d4 int32
	var j8, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, j9, ef, a5, aq, U int32
	var a6, a7, a8, a9, ba, bb, ka, kb, b6, kc, kd, ke, kf, kg, kh, b7 int32
	var ki, kj, kk, F, b8, eg, kl, km, kn, ko, kp, kq, kr, b9, ks, kt int32
	var eh, N, ku, kv, kw, ei, kx, ej, ca, ek, el, ky, kz, cb, em, cc int32
	var en, kA, kB, eo, ep, eq, er, cd, ce, cf, kC, es, bc, kD, kE, kF int32
	var et, kG, kH, kI, kJ, kK, kL, kM, bd, kN, kO, kP, kQ, kR, kS, kT int32
	var cg, kU, eu, kV, kW, ch, kX, ev, kY, kZ, ew, ex, k0, k1, k2, k3 int32
	var k4, ey, k5, k6, k7, k8, k9, ez, la, lb, eA, lc, ld, le, lf, lg int32
	var lh, ci, li, lj, lk, ll, lm, n, o, p, q, r, s, t, u, v int32
	var w, x, ln, lo, lp, lq, lr, ls, k, lt, lu, lv, eB, lw, lx, ly int32
	var lz, lA, lB, lC, eC, lD, lE, lF, lG, lH int32
	_, _ = jj, kD
	e = 0
	eD = m.G1
	if eD == 2 {
		goto y
	}
	be = l1
z:
	eK = m.G1
	if eK == 2 {
		goto A
	}
	cj = e
B:
	eR = m.G1
	if eR == 0 {
		goto C
	}
	f = be
D:
	eX = m.G1
	cl = 0
	if base.B2i32(eX == cl)|base.B2i32(cj == cl) != 0 {
		goto E
	}
F:
	lx = m.G1
	if lx == 0 {
		goto G
	}
	m.StepsLeft = b
	return
y:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	be = eJ
	goto z
H:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	eC = 4
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + eC
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = eB
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + eC
	m.StepsLeft = b
	return
A:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cj = eQ
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	as = *(*int32)(unsafe.Add(a, uint32(ar+76)))
	bf = ar + 48
	*(*int32)(unsafe.Add(a, uint32(as+24))) = bf
	eS = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, _consts[4])) = bf
	*(*int32)(unsafe.Add(a, uint32(eS+228))) = bf
	eT = *(*int32)(unsafe.Add(a, uint32(as+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+36)))
	if eU != as {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, _consts[31]))
	if eV <= 0 {
		goto k
	}
	ck = ar - -64
	eW = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = eW | 8
k:
	f = ar
	goto D
E:
	cm = 0
	eY = m.G1
	if eY == 2 {
		goto I
	}
	cn = e
	co = cm
	V = f
	cp = cm
	cq = e
	cr = e
	y = e
	cs = e
	z = e
	A = e
J:
	fd = m.G1
	if fd == 2 {
		goto K
	}
	j = e
L:
	fk = m.G1
	if fk == 0 {
		goto M
	}
	c = cn
	bj = co
	W = V
	O = cp
	au = cq
	B = cr
	C = cs
N:
	ft = m.G1
	cz = 0
	if base.B2i32(ft == cz)|base.B2i32(j == cz) != 0 {
		goto O
	}
	h = bj
P:
	fw = m.G1
	if fw == 0 {
		goto Q
	}
R:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(j == 1) != 0 {
		goto S
	}
	bm = au
T:
	f3 = m.G1
	if f3 != 0 {
		goto U
	}
	X = base.B2i32(bm == 0)
V:
	f4 = m.G1
	if f4 == 0 {
		goto W
	}
	Y = W
X:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 2) != 0 {
		goto Y
	}
	P = X
Z:
	gH = m.G1
	if gH == 0 {
		goto aa
	}
	G = Y
	c0 = P
ab:
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	ac = h
	R = O
	H = c0
	aB = B
	aC = y
	I = C
	J = z
	K = A
ad:
	hb = m.G1
	if hb == 0 {
		goto ae
	}
	aD = aB
	aE = aC
af:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(j == 3) != 0 {
		goto ag
	}
ah:
	di = aD
	bB = aE
ai:
	hg = m.G1
	if hg == 0 {
		goto aj
	}
	aF = di
ak:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 4) != 0 {
		goto al
	}
	ae = aF
am:
	h3 = m.G1
	if h3 == 0 {
		goto an
	}
	aJ = ac
	af = bB
ao:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	bN = aJ
aq:
	iR = m.G1
	if iR == 0 {
		goto ar
	}
	l = bN
	dL = G
	dM = R
	dN = H
	aj = ae
	ak = af
	al = I
	am = J
	an = K
as:
	iY = m.G1
	if iY == 0 {
		goto at
	}
	aT = dL
	bS = dM
	aU = dN
au:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(j == 6) != 0 {
		goto av
	}
aw:
	jy = m.G1
	if jy == 0 {
		goto ax
	}
	ao = l
	bX = aT
	bY = bS
	aW = aU
	bZ = aj
	b0 = ak
	b1 = al
	b2 = am
	b3 = an
ay:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(j == 7) != 0 {
		goto az
	}
	d5 = bY
aA:
	d6 = ao
	d7 = bX
	d8 = d5
	d9 = aW
	ea = bZ
	eb = b0
	ec = b1
	ed = b2
	ee = b3
aB:
	j9 = m.G1
	if j9 != 0 {
		goto aC
	}
	ef = 1
aD:
	a5 = d6
	aq = ef
	U = d8
	a6 = d9
	a7 = ea
	a8 = eb
	a9 = ec
	ba = ed
	bb = ee
d:
	ka = m.G1
	if ka == 0 {
		goto aE
	}
	b6 = a5
aF:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 8) != 0 {
		goto aG
	}
aH:
	lm = m.G1
	if lm == 0 {
		goto aI
	}
	eB = f
aJ:
	lw = m.G1
	if lw == 1 {
		goto H
	}
	goto F
I:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 40
	e2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = e4
	co = fc
	V = e3
	cp = e6
	cq = e5
	cr = e7
	y = e8
	cs = e9
	z = fa
	A = fb
	goto J
a:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = x
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = w
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 40
	eB = n
	goto aJ
K:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	j = fj
	goto L
M:
	fl = m.G0
	g = fl - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = V
	fm = *(*int32)(unsafe.Add(a, uint32(V+76)))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[32]))))
	if fn&8 != 0 {
		goto aK
	}
aL:
	fq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	at = *(*int32)(unsafe.Add(a, uint32(fq+24)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bg
	cu = 12
	cv = *(*int32)(unsafe.Add(a, uint32(at+cu)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(at+28)))
	bh = *(*int32)(unsafe.Add(a, uint32(cw+16)))
	cx = *(*int32)(unsafe.Add(a, uint32(bh+44)))
	fr = *(*int32)(unsafe.Add(a, uint32(cw+cu)))
	cy = base.B2i32(cx != fr)
	if cy == bg {
		goto aM
	}
	bi = bg
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bi
	c = g
	bj = bi
	W = at
	O = cv
	au = cy
	B = cx
	C = bh
	goto N
aK:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ct = fo + 248
	fp = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = fp + 1
	goto aL
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(bh+48)))
	bi = fs
	goto aN
O:
	m.StepsLeft = b - 1
	fu = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		n = f
		o = bj
		p = W
		q = O
		r = au
		s = B
		t = y
		u = C
		v = z
		w = A
		x = 0
		goto a
	}
	h = fu
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	goto R
S:
	fy = m.G1
	if fy == 2 {
		goto aO
	}
	d = h
	cB = 0
aP:
	fF = m.G0
	fG = m.G1
	if fG != 0 {
		goto aQ
	}
	bk = fF
aR:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto aS
	}
	cC = 0
aT:
	if base.B2i32(fH == 0)|base.B2i32(cC == 0) != 0 {
		goto aU
	}
	cE = d
aV:
	fS = m.G1
	if fS == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = 1
	f2 = m.G1
	if f2 == cH {
		n = f
		o = h
		p = W
		q = O
		r = au
		s = B
		t = y
		u = C
		v = z
		w = A
		x = cH
		goto a
	}
	bm = cG
	goto T
aX:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = d
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bk
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cG = 0
	goto l
aO:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(cA)))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	d = fD
	cB = fE
	goto aP
aQ:
	bk = cB
	goto aR
aS:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cC = fO
	goto aT
aU:
	fP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	switch fP {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	case 3:
		goto a0
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fR = m.G1
	if fR == 1 {
		goto aX
	}
	cE = bl
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	m.StepsLeft = b - 1
	Fn9765(m, d)
	a = m.M
	b = m.StepsLeft
	bl = -1
	goto e
a0:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = 2
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	bl = fQ
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = 2
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = cD
	bl = cD
	goto e
aW:
	m.G0 = bk
	cG = cE
	goto l
U:
	X = bm
	goto V
W:
	if X != 0 {
		G = W
		c0 = X
		goto ab
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = f5
	goto X
Y:
	Z = 0
	f7 = m.G1
	if f7 == 2 {
		goto a1
	}
	aw = Y
	cI = Z
	cJ = Z
	cK = Z
a2:
	gg = m.G1
	if gg == 2 {
		goto a3
	}
	cL = Z
a4:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto a5
	}
	cM = 12
	cN = *(*int32)(unsafe.Add(a, uint32(aw+cM)))
	cO = 16
	cP = cN + cO
	gq = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+cO)))
	gr = *(*int32)(unsafe.Add(a, uint32(cS+44)))
	gs = *(*int32)(unsafe.Add(a, uint32(cR+cM)))
	if gr == gs {
		goto a6
	}
	bn = cQ
a7:
	cT = *(*int32)(unsafe.Add(a, uint32(cN+20)))
	bo = gq
	bp = cT
	bq = bn
	cU = base.B2i32(bn == cT)
a8:
	if cU != 0 {
		goto a9
	}
	cV = 1
ba:
	br = 0
	gu = m.G1
	if base.B2i32(gu == br)|base.B2i32(cL == br) != 0 {
		goto bb
	}
	cW = br
bc:
	if cW != 0 {
		goto bd
	}
be:
	gw = m.G1
	if gw == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gG = m.G1
	if gG == 1 {
		n = f
		o = h
		p = Y
		q = O
		r = X
		s = B
		t = y
		u = C
		v = z
		w = A
		x = 2
		goto a
	}
	P = cX
	goto Z
a1:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 16
	gb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(av)))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = gc
	cI = gf
	cJ = gd
	cK = ge
	goto a2
bg:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bo
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	cX = 0
	goto m
a3:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cL = gm
	goto a4
a5:
	bo = cI
	bp = cJ
	bq = cK
	cU = Z
	goto a8
a6:
	gt = *(*int32)(unsafe.Add(a, uint32(cS+48)))
	bn = gt
	goto a7
a9:
	cV = gn
	goto ba
bb:
	cW = cV
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8982(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bg
	}
	goto be
bf:
	cX = bo
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = O
	gI = m.G0
	bs = gI - 16
	m.G0 = bs
	if h == 0 {
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if gJ != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn9752(m, h)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = bs + 16
	bv = 1
	gO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(gP+76)))
	switch P - 6 {
	case 0:
		a5 = Q
		aq = bv
		U = Q
		a6 = P
		a7 = B
		a8 = y
		a9 = C
		ba = z
		bb = A
		goto d
	default:
		ao = Q
		bX = bv
		bY = Q
		aW = P
		bZ = B
		b0 = y
		b1 = C
		b2 = z
		b3 = A
		goto ay
	case 2:
		l = Q
		dL = bv
		dM = Q
		dN = P
		aj = B
		ak = y
		al = C
		am = z
		an = A
		goto as
	}
bh:
	cY = *(*int32)(unsafe.Add(a, _consts[39]))
	if cY == 0 {
		goto bi
	}
	aa = cY
bj:
	if aa == 0 {
		ay = aa
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, _consts[40]))
	if gL != 0 {
		ay = aa
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aa+328)))
	m.StepsLeft = b - 1
	Fn4431(m, gM, h)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	gN = Fn4342(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, gN, h)
	a = m.M
	b = m.StepsLeft
	goto f
bi:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bt
	bu = 0
	if bt == bu {
		ay = bu
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if cZ == 0 {
		ay = bu
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aa = gK
	goto bj
ac:
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c + bw
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	az = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[41])))
	c2 = c1 + 20
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c1+bw))))
	if gR&1 == 0 {
		goto bk
	}
	c3 = c2
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if c4 < 2 {
		bx = c + 12
		goto n
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if gT&32 != 0 {
		bx = az + 12
		goto n
	}
	gU = *(*int32)(unsafe.Add(a, uint32(az+20)))
	bx = gU
n:
	c5 = ab + 16
	c6 = 2
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	gV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c7 = 24
	gW = *(*int32)(unsafe.Add(a, uint32(gV+c7)))
	*(*int32)(unsafe.Add(a, uint32(gW+76))) = c6
	gX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+c7)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[41])))
	c8 = g0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if c9 != 3 {
		goto bn
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(by+4)))
	c8 = g1
	goto bm
bk:
	gS = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = gS
	goto bl
o:
	*(*int32)(unsafe.Add(a, uint32(gY - -64))) = dc
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dd = 24
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+dd)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g6+68))) = bA
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+dd)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+28)))
	de = *(*int32)(unsafe.Add(a, uint32(g9+12)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(de+22))))
	ac = ab
	R = bA
	H = c3
	aB = de
	aC = base.B2i32(ha&8 == bA)
	I = bx
	J = c4
	K = c5
	goto ad
p:
	dc = 0
	goto o
bo:
	aA = *(*int32)(unsafe.Add(a, uint32(by+8)))
	if aA == 0 {
		goto p
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if g2&2 == 0 {
		goto bp
	}
	db = aA
bq:
	dc = db
	goto o
bn:
	if c9 == 2 {
		goto p
	}
	goto bo
bp:
	da = aA
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(da-4)))
	bz = g3 & -4
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if g4&2 == 0 {
		da = bz
		goto br
	}
	db = bz
	goto bq
ae:
	if aC != 0 {
		di = aB
		bB = aC
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dg = 8
	hc = *(*int32)(unsafe.Add(a, uint32(df+dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(df+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 524288
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(dh+dg)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hd
	aD = aB + 16
	aE = c + 52
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8990(m, aE, aD, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		n = f
		o = ac
		p = G
		q = R
		r = H
		s = aD
		t = aE
		u = I
		v = J
		w = K
		x = 3
		goto a
	}
	goto ah
aj:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[41])))
	aF = hi
	goto ak
al:
	aG = 0
	hk = m.G1
	if hk == 2 {
		goto bs
	}
	L = aF
	dj = aG
	dk = aG
bt:
	hs = m.G1
	if hs == 2 {
		goto bu
	}
	bD = aG
bv:
	hz = m.G1
	if hz == 0 {
		goto bw
	}
	bF = dj
	ad = dk
	dn = aG
bx:
	hD = m.G1
	if hD == 0 {
		goto by
	}
	aH = bF
bz:
	hG = m.G1
	if aH != 0 {
		goto bA
	}
	do = 1
bB:
	bG = 0
	hH = m.G1
	if base.B2i32(hH == bG)|base.B2i32(bD == bG) != 0 {
		goto bC
	}
	dp = bG
bD:
	if dp != 0 {
		goto bE
	}
bF:
	hJ = m.G1
	if hJ == 0 {
		goto bG
	}
	bH = ad
bH:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bD == 1) != 0 {
		goto bI
	}
	aI = L
bJ:
	hO = m.G1
	if hO == 0 {
		goto bK
	}
	ds = aH
bL:
	dt = ds
bM:
	hS = m.G1
	if hS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h2 = m.G1
	if h2 == 1 {
		n = f
		o = ac
		p = G
		q = R
		r = H
		s = aF
		t = bB
		u = I
		v = J
		w = K
		x = 4
		goto a
	}
	ae = dw
	goto am
bs:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	hq = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	L = hp
	dj = hr
	dk = hq
	goto bt
r:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = dv
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aH
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	dw = 0
	goto q
bu:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bD = hy
	goto bv
bw:
	dl = L + 20
	dm = 0
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if hA&1 == dm {
		goto bO
	}
	bE = dl
bP:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	bF = dm
	ad = bE
	dn = base.B2i32(hC&8 == 0)
	goto bx
bO:
	hB = *(*int32)(unsafe.Add(a, uint32(dl)))
	bE = hB
	goto bP
by:
	if dn != 0 {
		dt = bF
		goto bM
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+2)))
	aH = hF & 64
	goto bz
bA:
	do = hG
	goto bB
bC:
	dp = do
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn6298(m, L, ad)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		du = ad
		dv = 0
		goto r
	}
	goto bF
bG:
	hK = *(*int32)(unsafe.Add(a, _consts[42]))
	bH = hK
	goto bH
bI:
	m.StepsLeft = b - 1
	hM = Fn8378(m, L, bH)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hN = m.G1
	if hN == dq {
		du = bH
		dv = dq
		goto r
	}
	aI = hM
	goto bJ
bK:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if hP&32 != 0 {
		goto bQ
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	dr = hQ
bR:
	hR = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	ds = hR
	goto bL
bQ:
	dr = aI + 12
	goto bR
bN:
	dw = dt
	goto q
an:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+24)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	aJ = h6
	af = h5
	goto ao
ap:
	aK = 0
	h8 = m.G1
	if h8 == 2 {
		goto bS
	}
	ag = af
	S = H
	aL = J
	aM = I
	aN = aJ
	aO = aK
	bJ = ae
	dx = aK
bT:
	im = m.G1
	if im == 2 {
		goto bU
	}
	bK = aK
bV:
	it = m.G1
	iu = m.G1
	if iu != 0 {
		goto bW
	}
	aP = S
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dy != 3 {
		goto bY
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+20)))
	aP = ix
	goto bX
g:
	iQ = m.G1
	if iQ == 1 {
		n = f
		o = aJ
		p = G
		q = R
		r = H
		s = ae
		t = af
		u = I
		v = J
		w = K
		x = 5
		goto a
	}
	bN = bM
	goto aq
bS:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 32
	ic = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	ie = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(D)+24))
	il = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ag = id
	S = ie
	aL = ig
	aM = ih
	aN = ii
	aO = ij
	bJ = ik
	dx = il
	goto bT
s:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dH
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = aQ
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 32
	bM = 0
	goto g
bU:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bK = is
	goto bV
bW:
	aQ = dx
	dA = aK
bZ:
	if dA != 0 {
		goto b0
	}
	dB = 1
b1:
	if dB != 0 {
		goto b2
	}
	aR = ag
b3:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bK == 1) != 0 {
		goto b4
	}
	dF = aR
b5:
	iG = m.G1
	if iG == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aQ = dz
	dA = base.B2i32(iy&1 == 0)
	goto bZ
b7:
	dz = 10
	goto t
bY:
	if dy == 2 {
		goto b7
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dz = iv
	goto t
b0:
	dB = it
	goto b1
b2:
	iz = m.G1
	dC = 0
	if base.B2i32(iz == dC)|base.B2i32(bK == dC) != 0 {
		goto b8
	}
	bL = ag
b9:
	iC = m.G1
	if iC == 0 {
		goto ca
	}
	aR = bL
	goto b3
b8:
	dD = 0
	m.StepsLeft = b - 1
	iA = Fn8731(m, ag, S, aQ, aL, aM, aN, aO, dD)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		dG = ag
		dH = dD
		goto s
	}
	bL = iA
	goto b9
ca:
	bM = bL
	goto g
b4:
	m.StepsLeft = b - 1
	iE = Fn8732(m, aR, S, aQ, aL, aM, aN, aO, bJ)
	a = m.M
	b = m.StepsLeft
	dE = 1
	iF = m.G1
	if iF == dE {
		dG = aR
		dH = dE
		goto s
	}
	dF = iE
	goto b5
b6:
	bM = dF
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dI
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iS = m.G0
	bO = iS - 16
	m.G0 = bO
	if ah == 0 {
		goto h
	}
	iT = *(*int32)(unsafe.Add(a, _consts[38]))
	if iT != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn9752(m, ah)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = bO + 16
	d6 = dI
	d7 = ah
	d8 = R
	d9 = H
	ea = ae
	eb = af
	ec = I
	ed = J
	ee = K
	goto aB
cb:
	dJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if dJ == 0 {
		goto cc
	}
	ai = dJ
cd:
	if ai == 0 {
		aS = ai
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, _consts[40]))
	if iV != 0 {
		aS = ai
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ai+328)))
	m.StepsLeft = b - 1
	Fn4431(m, iW, ah)
	a = m.M
	b = m.StepsLeft
	goto h
c:
	m.StepsLeft = b - 1
	iX = Fn4342(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, iX, ah)
	a = m.M
	b = m.StepsLeft
	goto h
cc:
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	bQ = 0
	if bP == bQ {
		aS = bQ
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if dK == 0 {
		aS = bQ
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	ai = iU
	goto cd
at:
	bR = 0
	dO = base.B2i32(l == 5)
	if l == 5 {
		a5 = l
		aq = bR
		U = bR
		a6 = dO
		a7 = aj
		a8 = ak
		a9 = al
		ba = am
		bb = an
		goto d
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = iZ
	bS = bR
	aU = dO
	goto au
av:
	i1 = m.G1
	if i1 == 2 {
		goto ce
	}
	aV = aT
	bU = l
	dP = e
cf:
	i9 = m.G1
	if i9 == 2 {
		goto cg
	}
	dQ = e
ch:
	jg = m.G1
	if jg == 0 {
		goto ci
	}
	bV = dP
cj:
	ji = m.G1
	dR = 0
	if base.B2i32(ji == dR)|base.B2i32(dQ == dR) != 0 {
		goto ck
	}
cl:
	jl = m.G1
	if jl == 0 {
		goto cm
	}
u:
	jx = m.G1
	if jx == 1 {
		n = f
		o = l
		p = aT
		q = bS
		r = aU
		s = aj
		t = ak
		u = al
		v = am
		w = an
		x = 6
		goto a
	}
	goto aw
ce:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 12
	i5 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aV = i6
	bU = i7
	dP = i8
	goto cf
cn:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bV
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	goto u
cg:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dQ = jf
	goto ch
ci:
	jh = *(*int32)(unsafe.Add(a, uint32(aV+180)))
	bV = jh
	goto cj
ck:
	m.StepsLeft = b - 1
	jj = Fn2972(m, bV, bU)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cn
	}
	goto cl
cm:
	dS = aV + 160
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jn = jm & 127
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(jn)
	goto u
ax:
	a5 = l
	aq = 1
	U = l
	a6 = aU
	a7 = aj
	a8 = ak
	a9 = al
	ba = am
	bb = an
	goto d
az:
	T = 0
	jA = m.G1
	if jA == 2 {
		goto co
	}
	aY = aW
	dT = T
	dU = T
	dV = T
cp:
	jJ = m.G1
	if jJ == 2 {
		goto cq
	}
	dW = T
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	aZ = dT
	ap = dU
	b4 = dV
	dY = T
	dZ = T
ct:
	jS = m.G1
	if jS == 0 {
		goto cu
	}
	a3 = ap
	b5 = b4
cv:
	jV = m.G1
	d1 = 0
	if base.B2i32(jV == d1)|base.B2i32(dW == d1) != 0 {
		goto cw
	}
	d2 = a3
cx:
	d3 = d2
cy:
	jY = m.G1
	if jY == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j8 = m.G1
	if j8 == 1 {
		n = f
		o = ao
		p = bX
		q = bY
		r = aW
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = 7
		goto a
	}
	d5 = d4
	goto aA
co:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 16
	jE = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = jF
	dT = jI
	dU = jG
	dV = jH
	goto cp
cA:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = 0
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aY
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aZ
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 16
	d4 = 0
	goto v
cq:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	dW = jP
	goto cr
cs:
	jR = m.G0
	dX = jR - 16
	m.G0 = dX
	aZ = dX
	ap = 2
	b4 = 16836277
	dY = 16836671
	dZ = aY - 1
	goto ct
cu:
	switch dZ {
	case 0:
		a0 = dY
		goto i
	case 1:
		goto cB
	case 2:
		goto cC
	case 3:
		goto cD
	case 4:
		a1 = ap
		a2 = b4
	default:
		d3 = ap
		goto cy
	}
j:
	a3 = a1
	b5 = a2
	goto cv
i:
	if ao != 10 {
		goto cE
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d0
	jT = *(*int32)(unsafe.Add(a, uint32(d0+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+4)))
	a1 = jU
	a2 = a0
	goto j
cB:
	a0 = 16854501
	goto i
cD:
	a1 = ap
	a2 = 16870274
	goto j
cC:
	a0 = 16785547
	goto i
cE:
	a1 = ao
	a2 = a0
	goto j
cw:
	m.StepsLeft = b - 1
	jW = Fn8744(m, b5, a3, aY)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		goto cA
	}
	d2 = jW
	goto cx
cz:
	m.G0 = aZ + 16
	d4 = d3
	goto v
aC:
	ef = d7
	goto aD
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kb
	goto aF
aG:
	kd = m.G1
	if kd == 2 {
		goto cF
	}
	F = b6
	b8 = aq
	eg = 0
cG:
	kl = m.G1
	if kl == 2 {
		goto cH
	}
	b9 = e
cI:
	ks = m.G1
	if ks == 0 {
		goto cJ
	}
	cd = F
	ce = b8
	cf = eg
cK:
	kC = m.G1
	es = 0
	if base.B2i32(kC == es)|base.B2i32(b9 == es) != 0 {
		goto cL
	}
cM:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(b9 == 1) != 0 {
		goto cN
	}
cO:
	lb = m.G1
	if lb == 0 {
		goto cP
	}
cQ:
	ll = m.G1
	if ll == 1 {
		n = f
		o = b6
		p = aq
		q = U
		r = a6
		s = a7
		t = a8
		u = a9
		v = ba
		w = bb
		x = 8
		goto a
	}
	goto aH
cF:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 12
	kh = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(b7)))
	kj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	F = ki
	b8 = kj
	eg = kk
	goto cG
w:
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = eA
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 4
	lh = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cd
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = cf
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 12
	goto cQ
cH:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	b9 = kr
	goto cI
cJ:
	kt = m.G0
	eh = 16
	N = kt - eh
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = U
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))))
	kv = ku | 3
	*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))) = uint8(kv)
	kw = *(*int32)(unsafe.Add(a, uint32(F+eh)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(F+108))) = 2
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(F+44))) = ei
	*(*int32)(unsafe.Add(a, uint32(F+36))) = ei
	kx = *(*int32)(unsafe.Add(a, _consts[4]))
	ej = *(*int32)(unsafe.Add(a, uint32(kx+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[43])))
	if ca != 0 {
		goto cR
	}
	el = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = el
	ky = *(*int32)(unsafe.Add(a, uint32(el+28)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky+240)))
	cb = kz
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[44])))
	if em != 0 {
		cb = em
		goto cS
	}
	cc = cb
cT:
	if b8 != 0 {
		goto cU
	}
	eo = U
cV:
	ep = eo & -3
	if ep != 0 {
		goto cW
	}
	eq = 1
cX:
	if ep != 0 {
		goto cY
	}
	er = N + 4
cZ:
	cd = er
	ce = eq
	cf = cc
	goto cK
cR:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[44]))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[43]))) = ek
	cc = ca
	goto cT
cU:
	en = cc - -64
	kA = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = kA | 2
	kB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eo = kB
	goto cV
cW:
	eq = -1
	goto cX
cY:
	er = N + 8
	goto cZ
cL:
	bc = 0
	m.StepsLeft = b - 1
	kD = Fn3696(m, cf, ce, cd, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		eA = bc
		goto w
	}
	goto cM
cN:
	et = 0
	kG = m.G1
	if kG == 2 {
		goto c0
	}
	bd = et
c1:
	kN = m.G1
	if kN == 2 {
		goto c2
	}
	cg = et
c3:
	kU = m.G1
	eu = 0
	if base.B2i32(kU == eu)|base.B2i32(cg == eu) != 0 {
		goto c4
	}
	ch = bd
c5:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(cg == 1) != 0 {
		goto c6
	}
c7:
	kZ = m.G1
	if kZ == 0 {
		goto c8
	}
c9:
	ez = 1
	la = m.G1
	if la == ez {
		eA = ez
		goto w
	}
	goto cO
c0:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bd = kM
	goto c1
x:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = ex
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	ey = 4
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + ey
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = ew
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + ey
	goto c9
c2:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cg = kT
	goto c3
c4:
	m.StepsLeft = b - 1
	kV = Fn4023(m, bd)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		ew = bd
		ex = 0
		goto x
	}
	ch = kV
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn9641(m, ch)
	a = m.M
	b = m.StepsLeft
	ev = 1
	kY = m.G1
	if kY == ev {
		ew = ch
		ex = ev
		goto x
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3819(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, jd, je, jf, jg, jh, K, ji, jj, jk, jl, jm, jn, jo, jp, L int32
	var fy, aS, aT, aU, aV, fz, au, jq, jr, js, jt, ju, jv, jw, g, jx int32
	var jy, fA, bK, ae, jz, fB, fC, jA, fD, ds, dt, bL, c, ah, jB, aW int32
	var fE, du, dv, dw, jC, fF, jD, jE, fG, fH, jF, dx, fI, jG, fJ, jH int32
	var N, dy, C, e, jI, aX, fK, dz, dA, dB, jJ, fL, jK, jL, fM, fN int32
	var jM, jN, fO, jO, dC, d, jP, bM, dD, dE, jQ, jR, jS, fP, jT, jU int32
	var fQ, jV, f, jW, bN, dF, dG, jX, jY, jZ, fR, j0, j1, fS, j2, dH int32
	var t, j3, j4, j5, j6, fT, fU, j7, bO, j8, bP, j9, ka, bQ, kb, fV int32
	var kc, kd, ke, kf, kg, dI, kh, ki, kj, aY, dJ, fW, kk, kl, km, kn int32
	var ko, kp, kq, fX, kr, aZ, ks, fY, fZ, kt, ku, bR, kv, f0, kw, kx int32
	var bS, ky, kz, kA, kB, kC, kD, dK, kE, kF, kG, dL, kH, bT, kI, kJ int32
	var f1, kK, kL, f2, f3, kM, kN, bU, kO, f4, kP, kQ, kR, kS, kT, dM int32
	var kU, kV, kW, a0, dN, f5, kX, kY, kZ, k0, k1, k2, k3, f6, k4, a1 int32
	var k5, f7, f8, k6, k7, bV, k8, f9, k9, la, bW, lb, lc, ld, le, lf int32
	var lg, dO, lh, li, lj, dP, lk, bX, ll, lm, ln, av, lo, bY, lp, lq int32
	var lr, ls, lt, lu, bZ, lv, lw, lx, ly, b0, dQ, dR, dS, lz, lA, lB int32
	var lC, lD, lE, lF, lG, ga, gb, lH, lI, gc, lJ, lK, lL, lM, lN, lO int32
	var lP, b1, lQ, lR, lS, gd, lT, aw, lU, ge, gf, gg, b2, a2, lV, dT int32
	var dU, lW, gh, lX, lY, lZ, l1, l2, dV, l3, l4, F, gi, l5, l6, l7 int32
	var l8, l9, ma, mb, ax, mc, dW, md, me, gj, gk, dX, mf, gl, mg, mh int32
	var gm, mi, mj, ay, mk, ml, gn, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var gp, mv, mw, gq, mx, a3, a4, my, mz, mA, mB, mC, mD, dY, mE, mF int32
	var mG, mH, b3, af, mI, gr, mJ, mK, mL, mM, mN, dZ, mO, mP, G, gs int32
	var mQ, mR, mS, mT, mU, mV, mW, az, mX, d0, mY, mZ, gt, gu, d1, m0 int32
	var gv, m1, m2, gw, m3, m4, aA, m5, m6, gx, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, gy, ng, nh, gz, ni, a5, a6, nj, nk, nl, nm, nn, no int32
	var d2, np, nq, nr, ns, nt, gA, nu, nv, nw, nx, ny, d3, nz, nA, H int32
	var gB, nB, nC, nD, nE, nF, nG, nH, aB, nI, d4, nJ, nK, gC, gD, d5 int32
	var nL, gE, nM, nN, gF, nO, nP, aC, nQ, nR, gG, nS, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gH, n1, n2, gI, n3, a7, a8, n4, n5, n6, n7, n8 int32
	var n9, d6, oa, ob, oc, od, oe, gJ, a9, of, gK, og, b4, oh, oi, oj int32
	var ok, ol, b5, om, on, oo, gL, gM, gN, op, oq, or, os, ot, ou, ov int32
	var d7, ow, ox, d8, gO, oy, b6, b7, d9, oz, gP, oA, oB, ai, oC, ea int32
	var oD, oE, oF, gQ, oG, oH, gR, gS, gT, oI, oJ, oK, oL, oM, oN, b8 int32
	var oO, oP, oQ, gU, oR, eb, oS, gV, oT, gW, gX, gY, ec, oU, gZ, oV int32
	var oW, oX, oY, oZ, g0, o0, ed, o1, o2, o3, o4, o5, o6, o7, ee, o8 int32
	var g1, o9, pa, b9, pb, pc, g2, pd, g3, pe, g4, g5, pf, pg, ph, pi int32
	var pj, pk, g6, pl, pm, pn, g7, po, ef, pp, ca, J, pq, pr, ba, g8 int32
	var ps, cb, pt, pu, pv, pw, px, cc, py, pz, pA, g9, ha, hb, pB, pC int32
	var pD, pE, pF, pG, pH, eg, pI, pJ, eh, hc, pK, cd, ce, ei, pL, hd int32
	var pM, pN, aj, pO, ej, pP, pQ, pR, he, pS, pT, hf, hg, hh, pU, pV int32
	var pW, pX, pY, pZ, cf, p0, p1, p2, hi, p3, ek, p4, hj, p5, p6, cg int32
	var p7, p8, p9, ch, qa, hk, qb, qc, qd, hl, y, qe, ci, qf, qg, hm int32
	var qh, hn, bb, ho, qi, cj, hp, el, em, en, ck, qj, cl, qk, ql, qm int32
	var qn, qo, bc, qp, qq, qr, qs, qt, aD, cm, hq, hr, hs, qu, qv, qw int32
	var qx, qy, qz, qA, eo, qB, qC, am, ht, bd, cn, co, qD, hu, qE, qF int32
	var be, qG, ep, qH, eq, cp, qI, qJ, hv, cq, hw, qK, er, qL, qM, es int32
	var qN, hx, hy, hz, qO, hA, hB, hC, qP, qQ, qR, qS, qT, qU, bf, qV int32
	var qW, qX, hD, qY, cr, qZ, hE, hF, et, cs, q0, ct, q1, q2, q3, q4 int32
	var q5, cu, q6, q7, q8, hG, hH, hI, q9, ra, rb, rc, rd, re, rf, eu int32
	var rg, rh, ev, hJ, ri, cv, cw, ew, rj, hK, rk, rl, ak, rm, ex, rn int32
	var ro, rp, hL, rq, rr, hM, hN, hO, rs, rt, ru, rv, rw, rx, cx, ry int32
	var rz, rA, hP, rB, ey, rC, aE, an, rD, ez, rE, rF, rG, rH, rI, cy int32
	var rJ, rK, rL, rM, aF, ao, hQ, hR, rN, rO, rP, rQ, rR, rS, rT, bg int32
	var rU, rV, hS, O, cz, rW, hT, rX, hU, rY, rZ, eA, r0, U, r1, bh int32
	var r2, r3, r4, r5, hV, r6, eB, r7, bi, r8, cA, cB, r9, sa, sb, sc int32
	var sd, cC, se, hW, sf, sg, hX, eC, sh, cD, cE, cF, cG, si, sj, sk int32
	var sl, sm, sn, cH, so, sp, sq, hY, sr, cI, ss, hZ, st, su, sv, sw int32
	var sx, eD, sy, sz, sA, aG, bj, h0, sB, sC, sD, sE, sF, sG, sH, cJ int32
	var sI, h1, sJ, cK, h2, sK, h3, sL, sM, eE, sN, V, sO, cL, sP, sQ int32
	var sR, sS, h4, sT, eF, sU, aH, sV, sW, sX, h5, sY, eG, eH, eI, sZ int32
	var s0, s1, s2, s3, s4, eJ, s5, s6, s7, cM, s8, u, s9, cN, ta, tb int32
	var cO, tc, h6, td, te, tf, tg, th, eK, ti, tj, tk, bk, eL, h7, tl int32
	var tm, tn, to, tp, tq, tr, h8, ts, bl, tt, h9, ia, tu, tv, cP, tw int32
	var ib, tx, ty, cQ, tz, tA, tB, tC, tD, tE, eM, tF, tG, tH, eN, tI int32
	var cR, tJ, tK, tL, ic, tM, tN, id, ie, tO, tP, cS, tQ, ig, tR, tS int32
	var tT, tU, tV, eO, tW, tX, tY, bm, eP, ih, tZ, t0, t1, t2, t3, t4 int32
	var t5, ii, t6, bn, t7, ij, ik, t8, t9, cT, ua, il, ub, uc, cU, ud int32
	var ue, uf, ug, uh, ui, eQ, uj, uk, ul, eR, um, cV, un, uo, up, im int32
	var aI, uq, in, bo, cW, ur, us, ut, uu, uv, uw, cX, ux, uy, uz, uA int32
	var cY, eS, eT, eU, uB, uC, uD, uE, uF, uG, uH, uI, io, ip, uJ, uK int32
	var iq, uL, uM, uN, uO, uP, uQ, uR, cZ, uS, uT, uU, ir, uV, aJ, uW int32
	var c0, al, uX, uY, uZ, c1, u0, eV, u1, u2, u3, u4, u5, c2, u6, u7 int32
	var u8, u9, aK, ap, is, it, va, vb, vc, vd, ve, vf, vg, bp, vh, vi int32
	var iu, P, c3, vj, iv, vk, iw, vl, vm, eW, vn, W, vo, bq, vp, vq int32
	var vr, vs, ix, vt, eX, vu, br, vv, c4, c5, vw, vx, vy, vz, vA, c6 int32
	var vB, iy, vC, vD, iz, eY, vE, c7, c8, c9, da, vF, vG, vH, vI, vJ int32
	var vK, db, vL, vM, vN, iA, vO, bs, vP, vQ, aL, iB, vR, vS, vT, dc int32
	var vU, vV, dd, vW, eZ, vX, vY, vZ, v0, v1, de, v2, v3, v4, v5, aM int32
	var aq, iC, iD, v6, v7, v8, v9, wa, wb, wc, bt, wd, we, iE, Q, df int32
	var wf, iF, wg, iG, wh, wi, e0, wj, X, wk, bu, wl, wm, wn, wo, iH int32
	var wp, e1, wq, bv, wr, dg, dh, ws, wt, wu, wv, ww, di, wx, iI, wy int32
	var wz, iJ, e2, wA, dj, dk, dl, dm, wB, wC, wD, wE, wF, wG, dn, wH int32
	var wI, wJ, iK, wK, iL, R, Y, Z, aa, wL, aN, bw, bx, by, bz, bA int32
	var bB, wM, wN, wO, iM, do, e3, e4, e5, e6, e7, wP, wQ, dp, wR, wS int32
	var wT, iN, iO, e8, iP, iQ, iR, iS, wU, wV, e9, wW, wX, wY, h, i int32
	var j, k, l, n, o, p, wZ, w0, w1, w2, w3, w4, S, w5, w6, w7 int32
	var fa, w8, w9, xa, D, A, z, iT, xb, ar, xc, xd, fb, fc, xe, fd float64
	var fe, iU, xf, bC, aO, iV, E, xg, as, xh, xi, ff, fg, xj, fh, fi float64
	var iW, xk, bD, aP, B, xl, at, xm, xn, fj, fk, xo, fl, fm, iX, xp float64
	var bE, aQ, I, iY, iZ, i0, i1, fn, bF, i2, bG, fo, i3, i4, i5, i6 float64
	var dq, fp, i7, i8, i9, aR, dr, fq, T, xq, fr, xr, fs, v, w, x float64
	var xs, ft, xt, fu, ab, ac, ad, bH, bI, bJ, fv, fw, fx, ja, jb, jc float64
	var q, r, s float64
	ag = 0
	fa = float64(0)
	jd = m.G1
	if jd == 2 {
		goto aj
	}
	L = l0
	fy = ag
	aS = ag
	aT = ag
	aU = ag
	aV = ag
	fz = ag
	au = ag
	D = fa
	A = fa
	z = fa
ak:
	jq = m.G1
	if jq == 2 {
		goto al
	}
	g = ag
am:
	jx = m.G1
	if jx == 0 {
		goto an
	}
	bK = fy
	ae = fz
ao:
	jz = m.G1
	if jz == 0 {
		goto ap
	}
	dt = bK
	bL = aT
	c = aU
	ah = aV
aq:
	jB = m.G1
	if jB == 0 {
		goto ar
	}
	dv = dt
	dw = aS
as:
	jC = m.G1
	fF = 0
	if base.B2i32(jC == fF)|base.B2i32(g == fF) != 0 {
		goto at
	}
au:
	jE = m.G1
	if jE == 0 {
		goto av
	}
	fG = dv
	fH = dw
aw:
	jF = m.G1
	if jF == 0 {
		goto ax
	}
	N = L
	dy = fG
	C = fH
	e = au
ay:
	jI = m.G1
	if jI == 0 {
		goto az
	}
	dA = dy
	dB = bL
aA:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 1) != 0 {
		goto aB
	}
aC:
	jL = m.G1
	if jL == 0 {
		goto aD
	}
	fM = dA
	fN = dB
aE:
	jM = m.G1
	if jM == 0 {
		goto aF
	}
	dC = fM
	d = fN
aG:
	jP = m.G1
	if jP == 0 {
		goto aH
	}
	dE = dC
aI:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 2) != 0 {
		goto aJ
	}
aK:
	jS = m.G1
	if jS == 0 {
		goto aL
	}
	fP = dE
aM:
	jT = m.G1
	if jT == 0 {
		goto aN
	}
	f = fP
aO:
	jW = m.G1
	if jW == 0 {
		goto aP
	}
	dG = ah
aQ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(g == 3) != 0 {
		goto aR
	}
aS:
	jZ = m.G1
	if jZ == 0 {
		goto aT
	}
	fR = dG
aU:
	j0 = m.G1
	if j0 == 0 {
		goto aV
	}
	dH = N
	t = fR
aW:
	j3 = m.G1
	if j3 == 0 {
		goto aX
	}
	bO = dH
aY:
	j8 = m.G1
	if j8 == 0 {
		goto aZ
	}
	bP = bO
a0:
	j9 = m.G1
	if j9 == 0 {
		goto a1
	}
	bQ = bP
a2:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 4) != 0 {
		goto a3
	}
	bT = bQ
a4:
	kI = m.G1
	if kI == 0 {
		goto a5
	}
	f1 = bT
a6:
	kK = m.G1
	if kK == 0 {
		goto a7
	}
	bU = f1
a8:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(g == 5) != 0 {
		goto a9
	}
	bX = bU
ba:
	ll = m.G1
	if ll == 0 {
		goto bb
	}
	av = bX
f:
	lo = m.G1
	if lo == 0 {
		goto bc
	}
	bY = av
bd:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(g == 6) != 0 {
		goto be
	}
	aw = bY
bf:
	lU = m.G1
	if lU != 0 {
		goto bg
	}
	ge = base.B2i32(aw == 10)
	if aw == 10 {
		iM = aw
		do = f
		e3 = ge
		e4 = d
		e5 = c
		e6 = t
		e7 = e
		fv = D
		fw = A
		fx = z
		goto bh
	}
	gf = ge
	gg = base.B2i32(aw&-3 != 0)
bi:
	b2 = gf
	a2 = gg
K:
	if a2 != 0 {
		goto bj
	}
	iT = math.Float64frombits(uint64(0x7ff0000000000000))
bk:
	lV = m.G1
	if lV == 0 {
		b3 = a2
		af = b2
		E = iT
		goto bl
	}
	dT = a2
	dU = b2
bm:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(g == 7) != 0 {
		goto bn
	}
	iV = D
bo:
	b3 = dT
	af = dU
	E = iV
bl:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(g == 8) != 0 {
		goto bp
	}
	B = A
bq:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(g == 9) != 0 {
		goto br
	}
	I = z
bs:
	oe = m.G1
	if oe == 0 {
		goto bt
	}
	a9 = b3
	T = E
bu:
	of = m.G1
	if a9 != 0 {
		goto bv
	}
	gK = 1
bw:
	if gK != 0 {
		goto bx
	}
	gV = a9
by:
	oT = m.G1
	if oT == 0 {
		goto bz
	}
	ec = gV
bA:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(g == 11) != 0 {
		goto bB
	}
	ef = ec
bC:
	pp = m.G1
	if pp == 0 {
		R = ef
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	ca = ef
	J = af
	v = T
	w = B
	x = I
u:
	pq = m.G1
	pr = m.G1
	if pr != 0 {
		goto bD
	}
	ba = base.B2i32(d != 2)
bE:
	if ba != 0 {
		goto bF
	}
	g8 = 1
bG:
	if g8 != 0 {
		goto bH
	}
	hj = ba
bI:
	p5 = m.G1
	if p5 == 0 {
		goto bJ
	}
	cg = hj
bK:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 13) != 0 {
		goto bL
	}
	ch = cg
bM:
	qa = m.G1
	if ch != 0 {
		goto bN
	}
	hk = 1
bO:
	if hk != 0 {
		goto bP
	}
	y = f
bQ:
	qe = m.G1
	if qe != 0 {
		goto bR
	}
	ci = base.B2i32(y == 1)
bS:
	qf = m.G1
	if qf == 0 {
		goto bT
	}
	en = ci
	ck = J
bU:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(g == 15) != 0 {
		goto bV
	}
	cr = en
bW:
	qZ = m.G1
	if qZ == 0 {
		goto bX
	}
	hF = cr
bY:
	et = hF
	cs = ck
bZ:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(g == 16) != 0 {
		goto b0
	}
	ey = et
b1:
	rC = m.G1
	if rC == 0 {
		R = ey
		Y = y
		Z = cs
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	aE = ey
	an = cs
l:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(g == 17) != 0 {
		goto b2
	}
	cI = aE
b3:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(g == 18) != 0 {
		goto b4
	}
	u = an
b5:
	s9 = m.G1
	if s9 != 0 {
		goto b6
	}
	cN = base.B2i32(u&1 == 0)
b7:
	ta = m.G1
	if ta == 0 {
		goto b8
	}
	cO = cN
b9:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(g == 19) != 0 {
		goto ca
	}
	cR = cO
cb:
	tJ = m.G1
	if tJ == 0 {
		goto cc
	}
	ic = cR
cd:
	tM = m.G1
	if tM == 0 {
		goto ce
	}
	cS = ic
cf:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(g == 20) != 0 {
		goto cg
	}
	cV = cS
ch:
	un = m.G1
	if un == 0 {
		goto ci
	}
	aI = cV
g:
	uq = m.G1
	if uq == 0 {
		goto cj
	}
	bo = aI
	cW = c
ck:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(g == 21) != 0 {
		goto cl
	}
	aJ = cW
cm:
	uW = m.G1
	if uW == 0 {
		goto cn
	}
co:
	c0 = bo
	al = aJ
L:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(g == 22) != 0 {
		goto cp
	}
	c1 = c0
cq:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(g == 23) != 0 {
		goto cr
	}
	bs = c1
cs:
	vP = m.G1
	vQ = m.G1
	if vQ != 0 {
		goto ct
	}
	aL = base.B2i32(t == 0)
cu:
	if aL != 0 {
		goto cv
	}
	iB = 1
cw:
	if iB == 0 {
		dd = bs
		goto M
	}
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	dc = bs
cy:
	vU = m.G1
	if vU == 0 {
		goto cz
	}
	dd = dc
M:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(g == 25) != 0 {
		goto cA
	}
	iL = dd
cB:
	R = iL
	Y = aL
	Z = u
	aa = al
	ab = v
	ac = w
	ad = x
b:
	wL = m.G1
	if wL == 0 {
		goto cC
	}
	aN = R
	bw = Y
	bx = Z
	by = d
	bz = aa
	bA = t
	bB = e
	bH = ab
	bI = ac
	bJ = ad
v:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(g == 26) != 0 {
		goto cD
	}
cE:
	wO = m.G1
	if wO == 0 {
		goto cF
	}
	iM = aN
	do = bw
	e3 = bx
	e4 = by
	e5 = bz
	e6 = bA
	e7 = bB
	fv = bH
	fw = bI
	fx = bJ
bh:
	wP = m.G1
	if wP == 0 {
		goto cG
	}
	dp = iM
cH:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(g == 27) != 0 {
		goto cI
	}
cJ:
	wT = m.G1
	if wT == 0 {
		goto cK
	}
	iN = dp
	iO = do
	e8 = e3
	iP = e4
	iQ = e5
	iR = e6
	iS = e7
	ja = fv
	jb = fw
	jc = fx
cL:
	wU = m.G1
	if wU == 0 {
		goto cM
	}
	e9 = iN
cN:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(g == 28) != 0 {
		goto cO
	}
cP:
	wY = m.G1
	if wY == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 56
	jh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(K)))
	jj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(K)+24))
	w8 = *(*float64)(unsafe.Add(a, uint32(K)+28))
	jo = *(*int32)(unsafe.Add(a, uint32(K)+36))
	w9 = *(*float64)(unsafe.Add(a, uint32(K)+40))
	xa = *(*float64)(unsafe.Add(a, uint32(K)+48))
	jp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = ji
	fy = jp
	aS = jj
	aT = jk
	aU = jm
	aV = jl
	fz = jn
	au = jo
	D = w8
	A = w9
	z = xa
	goto ak
a:
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = p
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + 4
	w4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = ae
	*(*float64)(unsafe.Add(a, uint32(S)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = o
	*(*float64)(unsafe.Add(a, uint32(S)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(S)+48)) = s
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + 56
	m.StepsLeft = b
	return 0
al:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	g = jw
	goto am
an:
	jy = m.G0
	fA = jy - 16
	m.G0 = fA
	bK = base.B2i32(L == 0)
	ae = fA
	goto ao
ap:
	if bK != 0 {
		aN = L
		bw = bK
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fB = L & 3
	if fB != 0 {
		aN = L
		bw = fB
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	jA = base.B2i32(fC&31 != 12)
	if fC&31 != 12 {
		aN = L
		bw = jA
		bx = aS
		by = aT
		bz = aU
		bA = aV
		bB = au
		bH = D
		bI = A
		bJ = z
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ds = fD & -2
	dt = ds
	bL = fD
	c = ds
	ah = ds
	goto aq
ar:
	aW = dt
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(aW == 17957248)
	if aW == 17957248 {
		fG = aW
		fH = fE
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(aW+52)))
	if du != 0 {
		aW = du
		goto cR
	}
	dv = du
	dw = fE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3913(m, c, 17957248)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		h = L
		i = dv
		j = dw
		k = bL
		l = c
		n = ah
		o = au
		q = D
		r = A
		s = z
		p = 0
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dx = L + 20
	fI = bL & 1
	if fI != 0 {
		goto cS
	}
	jG = *(*int32)(unsafe.Add(a, uint32(dx)))
	fJ = jG
cT:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ+48)))
	N = dx
	dy = ah
	C = fI
	e = jH
	goto ay
cS:
	fJ = dx
	goto cT
az:
	aX = dy
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = base.B2i32(aX == 17957248)
	if aX == 17957248 {
		fM = aX
		fN = fK
		goto aE
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if dz != 0 {
		aX = dz
		goto cU
	}
	dA = dz
	dB = fK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3913(m, c, 17957248)
	a = m.M
	b = m.StepsLeft
	fL = 1
	jK = m.G1
	if jK == fL {
		h = N
		i = dA
		j = C
		k = dB
		l = c
		n = ah
		o = e
		q = D
		r = A
		s = z
		p = fL
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if C != 0 {
		goto cV
	}
	jN = *(*int32)(unsafe.Add(a, uint32(N)))
	fO = jN
cW:
	jO = *(*int32)(unsafe.Add(a, uint32(fO+52)))
	dC = ah
	d = jO
	goto aG
cV:
	fO = N
	goto cW
aH:
	bM = dC
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 17957248 {
		fP = bM
		goto aM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bM+52)))
	if dD != 0 {
		bM = dD
		goto cX
	}
	dE = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3913(m, c, 17957248)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		h = N
		i = dE
		j = C
		k = d
		l = c
		n = ah
		o = e
		q = D
		r = A
		s = z
		p = 2
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if C != 0 {
		goto cY
	}
	jU = *(*int32)(unsafe.Add(a, uint32(N)))
	fQ = jU
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(fQ+56)))
	f = jV
	goto aO
cY:
	fQ = N
	goto cZ
aP:
	bN = ah
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 17957248 {
		fR = bN
		goto aU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bN+52)))
	if dF != 0 {
		bN = dF
		goto c0
	}
	dG = dF
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3913(m, c, 17957248)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		h = N
		i = f
		j = C
		k = d
		l = c
		n = dG
		o = e
		q = D
		r = A
		s = z
		p = 3
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if C != 0 {
		goto c1
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(N)))
	fS = j1
c2:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+60))))
	dH = base.B2i32(e == 0)
	t = j2
	goto aW
c1:
	fS = N
	goto c2
aX:
	if dH != 0 {
		goto N
	}
	if e&3 != 0 {
		goto N
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if j4&31 == 4 {
		goto O
	}
N:
	if d == 0 {
		goto P
	}
	if d&3 != 0 {
		goto P
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if j5&31 == 4 {
		goto O
	}
P:
	j6 = base.B2i32(f == 0)
	if f == 0 {
		ca = j6
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	fT = f & 3
	if fT != 0 {
		ca = fT
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)))
	j7 = base.B2i32(fU&31 != 4)
	if fU&31 != 4 {
		ca = j7
		J = C
		v = D
		w = A
		x = z
		goto u
	}
O:
	bO = base.B2i32(d != 2)
	goto aY
aZ:
	if bO != 0 {
		dT = bO
		dU = C
		goto bm
	}
	bP = base.B2i32(f&1 == 0)
	goto a0
a1:
	if bP != 0 {
		f1 = bP
		goto a6
	}
	ka = *(*int32)(unsafe.Add(a, _consts[45]))
	bQ = ka
	goto a2
a3:
	fV = 0
	kc = m.G1
	if kc == 2 {
		goto c3
	}
	aY = bQ
	dJ = 60
	fW = fV
c4:
	kk = m.G1
	if kk == 2 {
		goto c5
	}
	fX = fV
c6:
	kr = m.G1
	if kr == 0 {
		goto c7
	}
	aZ = fW
c8:
	ks = m.G1
	fY = 0
	if base.B2i32(ks == fY)|base.B2i32(fX == fY) != 0 {
		goto c9
	}
	bR = aY
da:
	kv = m.G1
	if kv == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kH = m.G1
	if kH == 1 {
		h = bQ
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 4
		goto a
	}
	bT = dL
	goto a4
c3:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(dI)))
	ki = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	aY = kh
	dJ = ki
	fW = kj
	goto c4
dc:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = fZ
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aY
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = aZ
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	dL = 0
	goto w
c5:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	fX = kq
	goto c6
c7:
	if aY != 0 {
		aZ = 0
		goto c8
	}
	dL = 1
	goto w
c9:
	fZ = 0
	m.StepsLeft = b - 1
	kt = Fn8509(m, aY, dJ, fZ)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dc
	}
	bR = kt
	goto da
db:
	if bR == 0 {
		bS = aZ
		goto x
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	if f0 == 0 {
		bS = aZ
		goto x
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if kw&15 == 7 {
		bS = aZ
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = int32(uint32(kx)>>20) & 1
x:
	dL = bS
	goto w
a5:
	kJ = base.B2i32(bT == 0)
	if bT == 0 {
		av = kJ
		goto f
	}
	b2 = C
	a2 = int32(uint32(f) >> 31)
	goto K
a7:
	kL = base.B2i32(f == 0)
	if f == 0 {
		av = kL
		goto f
	}
	f2 = f & 2
	if f2 != 0 {
		av = f2
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	kM = base.B2i32(f3&31 != 10)
	if f3&31 != 10 {
		av = kM
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, _consts[45]))
	bU = kN
	goto a8
a9:
	f4 = 0
	kP = m.G1
	if kP == 2 {
		goto dd
	}
	a0 = bU
	dN = 60
	f5 = f4
de:
	kX = m.G1
	if kX == 2 {
		goto df
	}
	f6 = f4
dg:
	k4 = m.G1
	if k4 == 0 {
		goto dh
	}
	a1 = f5
di:
	k5 = m.G1
	f7 = 0
	if base.B2i32(k5 == f7)|base.B2i32(f6 == f7) != 0 {
		goto dj
	}
	bV = a0
dk:
	k8 = m.G1
	if k8 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lk = m.G1
	if lk == 1 {
		h = bU
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 5
		goto a
	}
	bX = dP
	goto ba
dd:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 12
	kT = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(dM)))
	kV = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	a0 = kU
	dN = kV
	f5 = kW
	goto de
dm:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = f8
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = a0
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = a1
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 12
	dP = 0
	goto y
df:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	f6 = k3
	goto dg
dh:
	if a0 != 0 {
		a1 = 0
		goto di
	}
	dP = 1
	goto y
dj:
	f8 = 0
	m.StepsLeft = b - 1
	k6 = Fn8509(m, a0, dN, f8)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto dm
	}
	bV = k6
	goto dk
dl:
	if bV == 0 {
		bW = a1
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	if f9 == 0 {
		bW = a1
		goto z
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if k9&15 == 7 {
		bW = a1
		goto z
	}
	la = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = int32(uint32(la)>>20) & 1
z:
	dP = bW
	goto y
bb:
	lm = base.B2i32(bX == 0)
	if bX == 0 {
		av = lm
		goto f
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b2 = C
	a2 = base.B2i32(ln&32 == 0)
	goto K
bc:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 1
	bY = ae + 8
	goto bd
be:
	lq = m.G1
	if lq == 2 {
		goto dn
	}
	b0 = f
	dQ = 60
	dR = 1
	dS = bY
do:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto dp
	}
	ga = 0
dq:
	if base.B2i32(lz == 0)|base.B2i32(ga == 0) != 0 {
		goto dr
	}
	gc = b0
ds:
	lJ = m.G1
	if lJ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	lT = m.G1
	if lT == 1 {
		h = bY
		i = f
		j = C
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 6
		goto a
	}
	aw = gd
	goto bf
dn:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	lw = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = lv
	dQ = lw
	dR = lx
	dS = ly
	goto do
du:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = gb
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dS
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	gd = 0
	goto Q
dp:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	ga = lG
	goto dq
dr:
	gb = 0
	m.StepsLeft = b - 1
	lH = Fn8528(m, b0, dQ, dR, dS, 10, gb)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto du
	}
	gc = lH
	goto ds
dt:
	gd = gc
	goto Q
bg:
	gf = C
	gg = aw
	goto bi
bj:
	iT = math.Float64frombits(uint64(0xfff0000000000000))
	goto bk
bn:
	gh = 0
	lX = m.G1
	if lX == 2 {
		goto dv
	}
	F = d
	gi = gh
	ar = float64(0)
dw:
	l5 = m.G1
	if l5 == 2 {
		goto dx
	}
	ax = gh
dy:
	mc = m.G1
	if mc != 0 {
		goto dz
	}
	dW = base.B2i32(F == 0)
dA:
	md = m.G1
	if md == 0 {
		goto dB
	}
	dX = dW
dC:
	mf = m.G1
	gl = 0
	if base.B2i32(mf == gl)|base.B2i32(ax == gl) != 0 {
		goto dD
	}
dE:
	mh = m.G1
	if mh == 0 {
		goto dF
	}
	gm = dX
dG:
	mi = m.G1
	if mi == 0 {
		goto dH
	}
	ay = gm
dI:
	mk = m.G1
	if mk == 0 {
		goto dJ
	}
dK:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(ax == 1) != 0 {
		goto dL
	}
	fb = ar
dM:
	mn = m.G1
	if mn == 0 {
		goto dN
	}
	fc = fb
dO:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(ax == 2) != 0 {
		goto dP
	}
	fd = fc
dQ:
	mq = m.G1
	if mq == 0 {
		goto dR
	}
	fe = fd
dS:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(ax == 3) != 0 {
		goto dT
	}
dU:
	mt = m.G1
	if mt == 0 {
		goto dV
	}
	iU = fe
dW:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(ax == 4) != 0 {
		goto dX
	}
	gq = F
dY:
	mx = m.G1
	if mx == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	mH = m.G1
	if mH == 1 {
		h = dT
		i = f
		j = dU
		k = d
		l = c
		n = t
		o = e
		q = D
		r = A
		s = z
		p = 7
		goto a
	}
	iV = aO
	goto bo
dv:
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 - 16
	l2 = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	l4 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	xb = *(*float64)(unsafe.Add(a, uint32(dV)+8))
	F = l3
	gi = l4
	ar = xb
	goto dw
h:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = a4
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = F
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = a3
	*(*float64)(unsafe.Add(a, uint32(dY)+8)) = bC
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 16
	aO = float64(0)
	goto c
dx:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	ax = mb
	goto dy
dz:
	dW = gi
	goto dA
dB:
	if dW == 0 {
		goto d0
	}
d1:
	gj = 0
	gk = base.B2i32(F&1 == gj)
	if gk == gj {
		goto d2
	}
	dX = gk
	goto dC
d0:
	me = base.B2i32(F&3 == 0)
	if F&3 == 0 {
		gm = me
		goto dG
	}
	goto d1
d2:
	aO = base.F64_convert_i32_s(F >> 1)
	goto c
dD:
	m.StepsLeft = b - 1
	Fn3930(m, F, 16798671)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		a3 = dX
		bC = ar
		a4 = 0
		goto h
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = mj&31 - 4
	goto dI
dJ:
	switch ay {
	case 0:
		goto d3
	case 1:
		fe = ar
		goto dS
	default:
		iU = ar
		goto dW
	case 6:
	case 11:
		fc = ar
		goto dO
	}
	goto dK
d3:
	xc = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aO = xc
	goto c
dL:
	m.StepsLeft = b - 1
	xd = Fn3195(m, F)
	a = m.M
	b = m.StepsLeft
	gn = 1
	mm = m.G1
	if mm == gn {
		a3 = ay
		bC = ar
		a4 = gn
		goto h
	}
	fb = xd
	goto dM
dN:
	aO = fb
	goto c
dP:
	m.StepsLeft = b - 1
	xe = Fn6006(m, F)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		a3 = ay
		bC = fc
		a4 = 2
		goto h
	}
	fd = xe
	goto dQ
dR:
	aO = fd
	goto c
dT:
	m.StepsLeft = b - 1
	Fn3930(m, F, 16798671)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		a3 = ay
		bC = fe
		a4 = 3
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	gp = 4
	m.StepsLeft = b - 1
	mv = Fn5985(m, F, gp, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		a3 = ay
		bC = iU
		a4 = gp
		goto h
	}
	gq = mv
	goto dY
dZ:
	xf = *(*float64)(unsafe.Add(a, uint32(gq+12)))
	aO = xf
	goto c
bp:
	gr = 0
	mJ = m.G1
	if mJ == 2 {
		goto d4
	}
	G = e
	gs = gr
	as = float64(0)
d5:
	mQ = m.G1
	if mQ == 2 {
		goto d6
	}
	az = gr
d7:
	mX = m.G1
	if mX != 0 {
		goto d8
	}
	d0 = base.B2i32(G == 0)
d9:
	mY = m.G1
	if mY == 0 {
		goto ea
	}
	d1 = d0
eb:
	m0 = m.G1
	gv = 0
	if base.B2i32(m0 == gv)|base.B2i32(az == gv) != 0 {
		goto ec
	}
ed:
	m2 = m.G1
	if m2 == 0 {
		goto ee
	}
	gw = d1
ef:
	m3 = m.G1
	if m3 == 0 {
		goto eg
	}
	aA = gw
eh:
	m5 = m.G1
	if m5 == 0 {
		goto ei
	}
ej:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(az == 1) != 0 {
		goto ek
	}
	ff = as
el:
	m8 = m.G1
	if m8 == 0 {
		goto em
	}
	fg = ff
en:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(az == 2) != 0 {
		goto eo
	}
	fh = fg
ep:
	nb = m.G1
	if nb == 0 {
		goto eq
	}
	fi = fh
er:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(az == 3) != 0 {
		goto es
	}
et:
	ne = m.G1
	if ne == 0 {
		goto eu
	}
	iW = fi
ev:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(az == 4) != 0 {
		goto ew
	}
	gz = G
ex:
	ni = m.G1
	if ni == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ns = m.G1
	if ns == 1 {
		h = b3
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = E
		r = A
		s = z
		p = 8
		goto a
	}
	B = aP
	goto bq
d4:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 16
	mN = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(dZ)))
	mP = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	xg = *(*float64)(unsafe.Add(a, uint32(dZ)+8))
	G = mO
	gs = mP
	as = xg
	goto d5
i:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = a6
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = G
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = a5
	*(*float64)(unsafe.Add(a, uint32(d2)+8)) = bD
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	aP = float64(0)
	goto d
d6:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	az = mW
	goto d7
d8:
	d0 = gs
	goto d9
ea:
	if d0 == 0 {
		goto ez
	}
eA:
	gt = 0
	gu = base.B2i32(G&1 == gt)
	if gu == gt {
		goto eB
	}
	d1 = gu
	goto eb
ez:
	mZ = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		gw = mZ
		goto ef
	}
	goto eA
eB:
	aP = base.F64_convert_i32_s(G >> 1)
	goto d
ec:
	m.StepsLeft = b - 1
	Fn3930(m, G, 16798671)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		a5 = d1
		bD = as
		a6 = 0
		goto i
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = m4&31 - 4
	goto eh
ei:
	switch aA {
	case 0:
		goto eC
	case 1:
		fi = as
		goto er
	default:
		iW = as
		goto ev
	case 6:
	case 11:
		fg = as
		goto en
	}
	goto ej
eC:
	xh = *(*float64)(unsafe.Add(a, uint32(G+12)))
	aP = xh
	goto d
ek:
	m.StepsLeft = b - 1
	xi = Fn3195(m, G)
	a = m.M
	b = m.StepsLeft
	gx = 1
	m7 = m.G1
	if m7 == gx {
		a5 = aA
		bD = as
		a6 = gx
		goto i
	}
	ff = xi
	goto el
em:
	aP = ff
	goto d
eo:
	m.StepsLeft = b - 1
	xj = Fn6006(m, G)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		a5 = aA
		bD = fg
		a6 = 2
		goto i
	}
	fh = xj
	goto ep
eq:
	aP = fh
	goto d
es:
	m.StepsLeft = b - 1
	Fn3930(m, G, 16798671)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		a5 = aA
		bD = fi
		a6 = 3
		goto i
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	gy = 4
	m.StepsLeft = b - 1
	ng = Fn5985(m, G, gy, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		a5 = aA
		bD = iW
		a6 = gy
		goto i
	}
	gz = ng
	goto ex
ey:
	xk = *(*float64)(unsafe.Add(a, uint32(gz+12)))
	aP = xk
	goto d
br:
	gA = 0
	nu = m.G1
	if nu == 2 {
		goto eD
	}
	H = f
	gB = gA
	at = float64(0)
eE:
	nB = m.G1
	if nB == 2 {
		goto eF
	}
	aB = gA
eG:
	nI = m.G1
	if nI != 0 {
		goto eH
	}
	d4 = base.B2i32(H == 0)
eI:
	nJ = m.G1
	if nJ == 0 {
		goto eJ
	}
	d5 = d4
eK:
	nL = m.G1
	gE = 0
	if base.B2i32(nL == gE)|base.B2i32(aB == gE) != 0 {
		goto eL
	}
eM:
	nN = m.G1
	if nN == 0 {
		goto eN
	}
	gF = d5
eO:
	nO = m.G1
	if nO == 0 {
		goto eP
	}
	aC = gF
eQ:
	nQ = m.G1
	if nQ == 0 {
		goto eR
	}
eS:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(aB == 1) != 0 {
		goto eT
	}
	fj = at
eU:
	nT = m.G1
	if nT == 0 {
		goto eV
	}
	fk = fj
eW:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(aB == 2) != 0 {
		goto eX
	}
	fl = fk
eY:
	nW = m.G1
	if nW == 0 {
		goto eZ
	}
	fm = fl
e0:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(aB == 3) != 0 {
		goto e1
	}
e2:
	nZ = m.G1
	if nZ == 0 {
		goto e3
	}
	iX = fm
e4:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(aB == 4) != 0 {
		goto e5
	}
	gI = H
e6:
	n3 = m.G1
	if n3 == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	od = m.G1
	if od == 1 {
		h = b3
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = E
		r = B
		s = z
		p = 9
		goto a
	}
	I = aQ
	goto bs
eD:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 16
	ny = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = *(*int32)(unsafe.Add(a, uint32(d3)))
	nA = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	xl = *(*float64)(unsafe.Add(a, uint32(d3)+8))
	H = nz
	gB = nA
	at = xl
	goto eE
j:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = a8
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = H
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = a7
	*(*float64)(unsafe.Add(a, uint32(d6)+8)) = bE
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 16
	aQ = float64(0)
	goto e
eF:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	aB = nH
	goto eG
eH:
	d4 = gB
	goto eI
eJ:
	if d4 == 0 {
		goto e8
	}
e9:
	gC = 0
	gD = base.B2i32(H&1 == gC)
	if gD == gC {
		goto fa
	}
	d5 = gD
	goto eK
e8:
	nK = base.B2i32(H&3 == 0)
	if H&3 == 0 {
		gF = nK
		goto eO
	}
	goto e9
fa:
	aQ = base.F64_convert_i32_s(H >> 1)
	goto e
eL:
	m.StepsLeft = b - 1
	Fn3930(m, H, 16798671)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		a7 = d5
		bE = at
		a8 = 0
		goto j
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	nP = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = nP&31 - 4
	goto eQ
eR:
	switch aC {
	case 0:
		goto fb
	case 1:
		fm = at
		goto e0
	default:
		iX = at
		goto e4
	case 6:
	case 11:
		fk = at
		goto eW
	}
	goto eS
fb:
	xm = *(*float64)(unsafe.Add(a, uint32(H+12)))
	aQ = xm
	goto e
eT:
	m.StepsLeft = b - 1
	xn = Fn3195(m, H)
	a = m.M
	b = m.StepsLeft
	gG = 1
	nS = m.G1
	if nS == gG {
		a7 = aC
		bE = at
		a8 = gG
		goto j
	}
	fj = xn
	goto eU
eV:
	aQ = fj
	goto e
eX:
	m.StepsLeft = b - 1
	xo = Fn6006(m, H)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		a7 = aC
		bE = fk
		a8 = 2
		goto j
	}
	fl = xo
	goto eY
eZ:
	aQ = fl
	goto e
e1:
	m.StepsLeft = b - 1
	Fn3930(m, H, 16798671)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		a7 = aC
		bE = fm
		a8 = 3
		goto j
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	gH = 4
	m.StepsLeft = b - 1
	n1 = Fn5985(m, H, gH, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		a7 = aC
		bE = iX
		a8 = gH
		goto j
	}
	gI = n1
	goto e6
e7:
	xp = *(*float64)(unsafe.Add(a, uint32(gI+12)))
	aQ = xp
	goto e
bt:
	if base.F64_eq(I, float64(0)) != 0 {
		dr = math.Float64frombits(uint64(0x7ff0000000000000))
		goto A
	}
	iY = base.F64_abs(I)
	if base.F64_eq(iY, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto fc
	}
	iZ = float64(0.5)
	i0 = base.F64_sub(E, B)
	i1 = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(B), base.F64_abs(E)), base.F64_abs(i0)), iY), float64(2.220446049250313e-16))
	if base.F64_gt(i1, iZ) != 0 {
		goto fd
	}
	fn = i1
fe:
	bF = base.F64_div(i0, I)
	if t != 0 {
		goto ff
	}
	i6 = float64(0)
	if base.F64_lt(bF, i6) != 0 {
		dr = i6
		goto A
	}
	dq = base.F64_floor(base.F64_add(bF, fn))
	fp = base.F64_add(dq, float64(1))
	i7 = base.F64_add(base.F64_mul(fp, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fg
	}
	if base.F64_le(E, i7) != 0 {
		goto fh
	}
	i8 = dq
fi:
	if base.F64_gt(B, E) != 0 {
		goto fj
	}
	i9 = dq
fk:
	aR = i9
k:
	dr = base.F64_add(aR, float64(1))
A:
	fq = dr
fl:
	a9 = base.F64_ne(base.F64_abs(fq), math.Float64frombits(uint64(0x7ff0000000000000)))
	T = fq
	goto bu
fc:
	if base.F64_gt(I, float64(0)) != 0 {
		goto fm
	}
	gJ = base.F64_ge(B, E)
fn:
	fq = base.F64_convert_i32_u(gJ)
	goto fl
fm:
	gJ = base.F64_le(B, E)
	goto fn
fd:
	fn = iZ
	goto fe
ff:
	i2 = float64(0)
	if base.F64_le(bF, i2) != 0 {
		dr = i2
		goto A
	}
	if base.F64_lt(bF, float64(1)) != 0 {
		goto fo
	}
	bG = base.F64_floor(base.F64_sub(bF, fn))
fp:
	fo = base.F64_add(bG, float64(1))
	i3 = base.F64_add(base.F64_mul(fo, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fq
	}
	if base.F64_lt(E, i3) != 0 {
		goto fr
	}
	i4 = bG
fs:
	if base.F64_gt(B, E) != 0 {
		goto ft
	}
	i5 = bG
fu:
	aR = i5
	goto k
fo:
	bG = float64(0)
	goto fp
fq:
	if base.F64_gt(E, i3) == 0 {
		aR = bG
		goto k
	}
	aR = fo
	goto k
fr:
	i4 = fo
	goto fs
ft:
	i5 = i4
	goto fu
fg:
	if base.F64_ge(E, i7) == 0 {
		aR = dq
		goto k
	}
	aR = fp
	goto k
fh:
	i8 = fp
	goto fi
fj:
	i9 = i8
	goto fk
bv:
	gK = of
	goto bw
bx:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(g == 10) != 0 {
		goto fv
	}
	eb = a9
fw:
	oS = m.G1
	if oS == 0 {
		R = eb
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	gV = eb
	goto by
fv:
	b4 = 0
	oh = m.G1
	if oh == 2 {
		goto fx
	}
	fr = T
	gL = b4
	gM = b4
	gN = b4
fy:
	op = m.G1
	if op == 2 {
		goto fz
	}
	d7 = b4
fA:
	ow = m.G1
	if ow == 0 {
		goto fB
	}
	b6 = gL
	b7 = gM
	d9 = gN
fC:
	oz = m.G1
	gP = 0
	if base.B2i32(oz == gP)|base.B2i32(d7 == gP) != 0 {
		goto fD
	}
	ai = b6
fE:
	oC = m.G1
	if oC == 0 {
		goto fF
	}
	ea = b7
fG:
	oD = m.G1
	if oD == 0 {
		goto fH
	}
fI:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(d7 == 1) != 0 {
		goto fJ
	}
m:
	oH = m.G1
	if oH == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oR = m.G1
	if oR == 1 {
		h = a9
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = T
		r = B
		s = I
		p = 10
		goto a
	}
	eb = gU
	goto fw
fx:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 20
	ol = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ol)))
	xq = *(*float64)(unsafe.Add(a, uint32(b5)))
	om = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	on = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	fr = xq
	gL = oo
	gM = om
	gN = on
	goto fy
S:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = gT
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*float64)(unsafe.Add(a, uint32(b8))) = fr
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = d9
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 20
	gU = 0
	goto R
fz:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	d7 = ov
	goto fA
fB:
	ox = m.G0
	d8 = ox - 16
	m.G0 = d8
	gO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = gO
	oy = *(*int32)(unsafe.Add(a, _consts[46]))
	b6 = gO
	b7 = oy
	d9 = d8
	goto fC
fD:
	m.StepsLeft = b - 1
	oA = Fn4356(m, b6, b7, 4, 20)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		gR = b6
		gS = b7
		gT = 0
		goto S
	}
	ai = oA
	goto fE
fF:
	*(*float64)(unsafe.Add(a, uint32(ai+12))) = fr
	ea = base.B2i32(ai == 0)
	goto fG
fH:
	if ea != 0 {
		goto m
	}
	if ai&3 != 0 {
		goto m
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if oE&8 != 0 {
		goto m
	}
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn8322(m, ai)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	oG = m.G1
	if oG == gQ {
		gR = ai
		gS = ea
		gT = gQ
		goto S
	}
	goto m
fK:
	m.G0 = d9 + 16
	gU = ai
	goto R
bz:
	gW = 0
	gX = base.B2i32(base.F64_lt(T, float64(1.073741824e+09)) == gW)
	if gX != gW {
		ec = gX
		goto bA
	}
	gY = 1
	R = base.I32_trunc_sat_f64_s(T)<<(uint(gY)%32) | gY
	Y = f
	Z = af
	aa = c
	ab = T
	ac = B
	ad = I
	goto b
bB:
	gZ = 0
	oV = m.G1
	if oV == 2 {
		goto fL
	}
	fs = T
	ed = gZ
fM:
	o1 = m.G1
	if o1 == 2 {
		goto fN
	}
	ee = gZ
fO:
	o8 = m.G1
	g1 = 0
	if base.B2i32(o8 == g1)|base.B2i32(ee == g1) != 0 {
		goto fP
	}
	b9 = ed
fQ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(ee == 1) != 0 {
		goto fR
	}
	g3 = b9
fS:
	pe = m.G1
	if pe == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	po = m.G1
	if po == 1 {
		h = ec
		i = f
		j = af
		k = d
		l = c
		n = t
		o = e
		q = T
		r = B
		s = I
		p = 11
		goto a
	}
	ef = g7
	goto bC
fL:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 12
	oZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	xr = *(*float64)(unsafe.Add(a, uint32(g0)))
	o0 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	fs = xr
	ed = o0
	goto fM
U:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = g5
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*float64)(unsafe.Add(a, uint32(g6))) = fs
	*(*int32)(unsafe.Add(a, uint32(g6)+8)) = g4
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 12
	g7 = 0
	goto T
fN:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	ee = o7
	goto fO
fP:
	m.StepsLeft = b - 1
	o9 = Fn3194(m, fs)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g4 = ed
		g5 = 0
		goto U
	}
	b9 = o9
	goto fQ
fR:
	m.StepsLeft = b - 1
	pc = Fn3162(m, b9)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	pd = m.G1
	if pd == g2 {
		g4 = b9
		g5 = g2
		goto U
	}
	g3 = pc
	goto fS
fT:
	g7 = g3
	goto T
bD:
	ba = ca
	goto bE
bF:
	g8 = pq
	goto bG
bH:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(g == 12) != 0 {
		goto fU
	}
	ek = ba
fV:
	p4 = m.G1
	if p4 == 0 {
		R = ek
		Y = f
		Z = J
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	hj = ek
	goto bI
fU:
	cb = 0
	pt = m.G1
	if pt == 2 {
		goto fW
	}
	ft = math.Float64frombits(uint64(0x7ff0000000000000))
	g9 = cb
	ha = cb
	hb = cb
fX:
	pB = m.G1
	if pB == 2 {
		goto fY
	}
	eg = cb
fZ:
	pI = m.G1
	if pI == 0 {
		goto f0
	}
	cd = g9
	ce = ha
	ei = hb
f1:
	pL = m.G1
	hd = 0
	if base.B2i32(pL == hd)|base.B2i32(eg == hd) != 0 {
		goto f2
	}
	aj = cd
f3:
	pO = m.G1
	if pO == 0 {
		goto f4
	}
	ej = ce
f5:
	pP = m.G1
	if pP == 0 {
		goto f6
	}
f7:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(eg == 1) != 0 {
		goto f8
	}
n:
	pT = m.G1
	if pT == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	p3 = m.G1
	if p3 == 1 {
		h = ba
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 12
		goto a
	}
	ek = hi
	goto fV
fW:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 20
	px = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(px)))
	xs = *(*float64)(unsafe.Add(a, uint32(cc)))
	py = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ft = xs
	g9 = pA
	ha = py
	hb = pz
	goto fX
W:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = hh
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*float64)(unsafe.Add(a, uint32(cf))) = ft
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = ei
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 20
	hi = 0
	goto V
fY:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	eg = pH
	goto fZ
f0:
	pJ = m.G0
	eh = pJ - 16
	m.G0 = eh
	hc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = hc
	pK = *(*int32)(unsafe.Add(a, _consts[46]))
	cd = hc
	ce = pK
	ei = eh
	goto f1
f2:
	m.StepsLeft = b - 1
	pM = Fn4356(m, cd, ce, 4, 20)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		hf = cd
		hg = ce
		hh = 0
		goto W
	}
	aj = pM
	goto f3
f4:
	*(*float64)(unsafe.Add(a, uint32(aj+12))) = ft
	ej = base.B2i32(aj == 0)
	goto f5
f6:
	if ej != 0 {
		goto n
	}
	if aj&3 != 0 {
		goto n
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if pQ&8 != 0 {
		goto n
	}
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn8322(m, aj)
	a = m.M
	b = m.StepsLeft
	he = 1
	pS = m.G1
	if pS == he {
		hf = aj
		hg = ej
		hh = he
		goto W
	}
	goto n
f9:
	m.G0 = ei + 16
	hi = aj
	goto V
bJ:
	p6 = *(*int32)(unsafe.Add(a, _consts[47]))
	cg = p6
	goto bK
bL:
	m.StepsLeft = b - 1
	p8 = Fn5966(m, f, cg)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		h = cg
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 13
		goto a
	}
	ch = p8
	goto bM
bN:
	hk = qa
	goto bO
bP:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(g == 14) != 0 {
		goto ga
	}
	hl = f
gb:
	y = hl
	goto bQ
ga:
	m.StepsLeft = b - 1
	qc = Fn5989(m, f)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		h = ch
		i = f
		j = J
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 14
		goto a
	}
	hl = qc
	goto gb
bR:
	ci = ch
	goto bS
bT:
	if ci != 0 {
		et = ci
		cs = J
		goto bZ
	}
	qg = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	hm = qg & 32
	if hm != 0 {
		el = hm
		em = J
		goto X
	}
	qh = base.B2i32(y == 0)
	if y == 0 {
		aE = qh
		an = J
		goto l
	}
	hn = y & 3
	if hn != 0 {
		aE = hn
		an = J
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ho = *(*int32)(unsafe.Add(a, _consts[49]))
	qi = base.B2i32(bb == ho)
	if bb == ho {
		el = bb
		em = qi
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, _consts[50]))
	hp = base.B2i32(cj == bb)
	if cj == bb {
		aE = hp
		an = cj
		goto l
	}
	el = hp
	em = cj
X:
	en = el
	ck = em
	goto bU
bV:
	cl = 0
	qk = m.G1
	if qk == 2 {
		goto gc
	}
	aD = y
	cm = 1
	hq = cl
	hr = cl
	hs = cl
gd:
	qu = m.G1
	if qu == 2 {
		goto ge
	}
	eo = cl
gf:
	qB = m.G1
	if qB == 0 {
		goto gg
	}
	bd = hq
	cn = hr
	co = hs
gh:
	qD = m.G1
	hu = 0
	if base.B2i32(qD == hu)|base.B2i32(eo == hu) != 0 {
		goto gi
	}
	be = cn
gj:
	qG = m.G1
	if qG != 0 {
		goto gk
	}
	ep = base.B2i32(be == 0)
gl:
	qH = m.G1
	if qH == 0 {
		goto gm
	}
	hw = be
gn:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(eo == 1) != 0 {
		goto gp
	}
	es = aD
gq:
	qN = m.G1
	if qN != 0 {
		goto gr
	}
	if es&-3 != 0 {
		goto gs
	}
	hx = 0
gt:
	hy = hx
gu:
	hz = hy
gv:
	qO = m.G1
	if qO == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qY = m.G1
	if qY == 1 {
		h = en
		i = y
		j = ck
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 15
		goto a
	}
	cr = hD
	goto bW
gc:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 20
	qo = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(qo)))
	qp = *(*int32)(unsafe.Add(a, uint32(bc)))
	qq = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	qt = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aD = qp
	cm = qt
	hq = qq
	hr = qr
	hs = qs
	goto gd
Z:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = hC
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aD
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = hB
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 20
	hD = 0
	goto Y
ge:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	eo = qA
	goto gf
gg:
	qC = m.G0
	am = qC - 32
	m.G0 = am
	ht = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = ht
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 303130
	bd = am
	cn = ht
	co = am + 8
	goto gh
gi:
	m.StepsLeft = b - 1
	qE = Fn8515(m, cn, aD, 140, co)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		hA = cn
		hB = co
		hC = 0
		goto Z
	}
	be = qE
	goto gj
gk:
	ep = co
	goto gl
gm:
	if ep != 0 {
		cq = be
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if eq == 0 {
		cq = eq
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if qI&15 != 1 {
		cq = cp
		goto o
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if qJ != 3323 {
		cq = cp
		goto o
	}
	if aD == cm {
		goto gx
	}
	hv = 0
gy:
	hz = hv
	goto gv
o:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm
	hw = cq
	goto gn
gx:
	hv = 6
	goto gy
gp:
	er = 1
	m.StepsLeft = b - 1
	qL = Fn8516(m, aD, 140, er, bd)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == er {
		hA = hw
		hB = ep
		hC = er
		goto Z
	}
	es = qL
	goto gq
gr:
	hy = es
	goto gu
gs:
	hx = 6
	goto gt
gw:
	m.G0 = bd + 32
	hD = hz
	goto Y
bX:
	hE = base.B2i32(cr == 0)
	if cr == 0 {
		aE = hE
		an = ck
		goto l
	}
	hF = hE
	goto bY
b0:
	ct = 0
	q1 = m.G1
	if q1 == 2 {
		goto gz
	}
	fu = math.Float64frombits(uint64(0x7ff0000000000000))
	hG = ct
	hH = ct
	hI = ct
gA:
	q9 = m.G1
	if q9 == 2 {
		goto gB
	}
	eu = ct
gC:
	rg = m.G1
	if rg == 0 {
		goto gD
	}
	cv = hG
	cw = hH
	ew = hI
gE:
	rj = m.G1
	hK = 0
	if base.B2i32(rj == hK)|base.B2i32(eu == hK) != 0 {
		goto gF
	}
	ak = cv
gG:
	rm = m.G1
	if rm == 0 {
		goto gH
	}
	ex = cw
gI:
	rn = m.G1
	if rn == 0 {
		goto gJ
	}
gK:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(eu == 1) != 0 {
		goto gL
	}
p:
	rr = m.G1
	if rr == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rB = m.G1
	if rB == 1 {
		h = et
		i = y
		j = cs
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 16
		goto a
	}
	ey = hP
	goto b1
gz:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 20
	q5 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(q5)))
	xt = *(*float64)(unsafe.Add(a, uint32(cu)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	q8 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	fu = xt
	hG = q8
	hH = q6
	hI = q7
	goto gA
ab:
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = hO
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 4
	rx = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*float64)(unsafe.Add(a, uint32(cx))) = fu
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = ew
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 20
	hP = 0
	goto aa
gB:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	eu = rf
	goto gC
gD:
	rh = m.G0
	ev = rh - 16
	m.G0 = ev
	hJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = hJ
	ri = *(*int32)(unsafe.Add(a, _consts[46]))
	cv = hJ
	cw = ri
	ew = ev
	goto gE
gF:
	m.StepsLeft = b - 1
	rk = Fn4356(m, cv, cw, 4, 20)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		hM = cv
		hN = cw
		hO = 0
		goto ab
	}
	ak = rk
	goto gG
gH:
	*(*float64)(unsafe.Add(a, uint32(ak+12))) = fu
	ex = base.B2i32(ak == 0)
	goto gI
gJ:
	if ex != 0 {
		goto p
	}
	if ak&3 != 0 {
		goto p
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if ro&8 != 0 {
		goto p
	}
	goto gK
gL:
	m.StepsLeft = b - 1
	Fn8322(m, ak)
	a = m.M
	b = m.StepsLeft
	hL = 1
	rq = m.G1
	if rq == hL {
		hM = ak
		hN = ex
		hO = hL
		goto ab
	}
	goto p
gM:
	m.G0 = ew + 16
	hP = ak
	goto aa
b2:
	ez = 0
	rE = m.G1
	if rE == 2 {
		goto gN
	}
	aF = d
	ao = e
	hQ = ez
	hR = ez
gO:
	rN = m.G1
	if rN == 2 {
		goto gP
	}
	bg = ez
gQ:
	rU = m.G1
	if rU == 0 {
		goto gR
	}
	O = hQ
	cz = hR
gS:
	rW = m.G1
	if cz != 0 {
		goto gT
	}
	hT = 1
gU:
	if hT != 0 {
		goto gV
	}
	U = aF
gW:
	r1 = m.G1
	if r1 != 0 {
		goto gX
	}
	bh = base.B2i32(U == 0)
gY:
	r2 = m.G1
	if r2 == 0 {
		goto gZ
	}
g0:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(bg == 1) != 0 {
		goto g1
	}
	eB = U
g2:
	r7 = m.G1
	if r7 == 0 {
		eC = eB
		goto ac
	}
	bi = eB
B:
	r8 = m.G1
	if r8 == 0 {
		goto g3
	}
	cA = bi
	cB = ao
g4:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(bg == 2) != 0 {
		goto g5
	}
g6:
	sb = m.G1
	if sb == 0 {
		goto g7
	}
	cC = cA
g8:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(bg == 3) != 0 {
		goto g9
	}
	hX = cC
ha:
	eC = hX
ac:
	sh = m.G1
	if sh == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	sr = m.G1
	if sr == 1 {
		h = aE
		i = y
		j = an
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 17
		goto a
	}
	cI = hY
	goto b3
gN:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 16
	rI = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	rK = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aF = rJ
	ao = rM
	hQ = rK
	hR = rL
	goto gO
q:
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = cG
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 4
	sn = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cD
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = cF
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 16
	hY = 0
	goto ad
gP:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	bg = rT
	goto gQ
gR:
	rV = m.G0
	hS = rV - 16
	m.G0 = hS
	O = hS
	cz = base.B2i32(aF&1 == 0)
	goto gS
gT:
	hT = rW
	goto gU
gV:
	rX = m.G1
	hU = 0
	if base.B2i32(rX == hU)|base.B2i32(bg == hU) != 0 {
		goto hc
	}
	eA = aF
hd:
	r0 = m.G1
	if r0 == 0 {
		eC = eA
		goto ac
	}
	U = eA
	goto gW
hc:
	m.StepsLeft = b - 1
	rY = Fn5810(m, aF, ao)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		cD = aF
		cE = ao
		cF = cz
		cG = 0
		goto q
	}
	eA = rY
	goto hd
gX:
	bh = cz
	goto gY
gZ:
	if bh != 0 {
		bi = U
		goto B
	}
	if U&2 != 0 {
		bi = U
		goto B
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if r3&31 != 10 {
		bi = U
		goto B
	}
	goto g0
g1:
	m.StepsLeft = b - 1
	r5 = Fn3209(m, U, ao)
	a = m.M
	b = m.StepsLeft
	hV = 1
	r6 = m.G1
	if r6 == hV {
		cD = U
		cE = ao
		cF = bh
		cG = hV
		goto q
	}
	eB = r5
	goto g2
g3:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ao
	cA = O + 12
	cB = O + 8
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn5774(m, cA, cB)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		cD = cA
		cE = cB
		cF = bh
		cG = 2
		goto q
	}
	goto g6
g7:
	sc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cC = sd
	goto g8
g9:
	hW = 1
	m.StepsLeft = b - 1
	sf = Fn8516(m, cC, 45, hW, O)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == hW {
		cD = cC
		cE = cB
		cF = bh
		cG = 3
		goto q
	}
	hX = sf
	goto ha
hb:
	m.G0 = O + 16
	hY = eC
	goto ad
b4:
	hZ = 0
	st = m.G1
	if st == 2 {
		goto he
	}
	aG = cI
	bj = y
	h0 = hZ
hf:
	sB = m.G1
	if sB == 2 {
		goto hg
	}
	cJ = hZ
hh:
	sI = m.G1
	h1 = 1
	sJ = m.G1
	if sJ != 0 {
		goto hi
	}
	cK = base.B2i32(aG&h1 == 0)
hj:
	if cK != 0 {
		goto hk
	}
	h2 = h1
hl:
	if h2 != 0 {
		goto hm
	}
	V = aG
hn:
	sO = m.G1
	if sO != 0 {
		goto ho
	}
	cL = base.B2i32(V == 0)
hp:
	sP = m.G1
	if sP == 0 {
		goto hq
	}
hr:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(cJ == 1) != 0 {
		goto hs
	}
	eF = V
ht:
	sU = m.G1
	if sU == 0 {
		goto hu
	}
	aH = eF
C:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(cJ == 2) != 0 {
		goto hv
	}
	h5 = aH
hw:
	sY = m.G1
	if sY == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s8 = m.G1
	if s8 == 1 {
		h = cI
		i = y
		j = an
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 18
		goto a
	}
	u = cM
	goto b5
he:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 12
	sx = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(eD)))
	sz = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aG = sy
	bj = sA
	h0 = sz
	goto hf
D:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = eI
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eH
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 12
	cM = 0
	goto r
hg:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	cJ = sH
	goto hh
hi:
	cK = h0
	goto hj
hk:
	h2 = sI
	goto hl
hm:
	sK = m.G1
	h3 = 0
	if base.B2i32(sK == h3)|base.B2i32(cJ == h3) != 0 {
		goto hy
	}
	eE = aG
hz:
	sN = m.G1
	if sN == 0 {
		goto hA
	}
	V = eE
	goto hn
hy:
	m.StepsLeft = b - 1
	sL = Fn5803(m, aG, bj, 3697)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		eG = aG
		eH = cK
		eI = 0
		goto D
	}
	eE = sL
	goto hz
hA:
	cM = eE
	goto r
ho:
	cL = cK
	goto hp
hq:
	if cL != 0 {
		aH = V
		goto C
	}
	if V&2 != 0 {
		aH = V
		goto C
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if sQ&31 != 10 {
		aH = V
		goto C
	}
	goto hr
hs:
	m.StepsLeft = b - 1
	sS = Fn3216(m, V, bj)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	sT = m.G1
	if sT == h4 {
		eG = V
		eH = cL
		eI = h4
		goto D
	}
	eF = sS
	goto ht
hu:
	cM = eF
	goto r
hv:
	m.StepsLeft = b - 1
	sW = Fn5834(m, aH, bj)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		eG = aH
		eH = cL
		eI = 2
		goto D
	}
	h5 = sW
	goto hw
hx:
	cM = h5
	goto r
b6:
	cN = cI
	goto b7
b8:
	if cN != 0 {
		ic = cN
		goto cd
	}
	tb = *(*int32)(unsafe.Add(a, _consts[45]))
	cO = tb
	goto b9
ca:
	h6 = 0
	td = m.G1
	if td == 2 {
		goto hB
	}
	bk = cO
	eL = 60
	h7 = h6
hC:
	tl = m.G1
	if tl == 2 {
		goto hD
	}
	h8 = h6
hE:
	ts = m.G1
	if ts == 0 {
		goto hF
	}
	bl = h7
hG:
	tt = m.G1
	h9 = 0
	if base.B2i32(tt == h9)|base.B2i32(h8 == h9) != 0 {
		goto hH
	}
	cP = bk
hI:
	tw = m.G1
	if tw == 0 {
		goto hJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tI = m.G1
	if tI == 1 {
		h = cO
		i = y
		j = u
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 19
		goto a
	}
	cR = eN
	goto cb
hB:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 12
	th = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(eK)))
	tj = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	bk = ti
	eL = tj
	h7 = tk
	goto hC
hK:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = ia
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bk
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = bl
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 12
	eN = 0
	goto E
hD:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 4
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	h8 = tr
	goto hE
hF:
	if bk != 0 {
		bl = 0
		goto hG
	}
	eN = 1
	goto E
hH:
	ia = 0
	m.StepsLeft = b - 1
	tu = Fn8509(m, bk, eL, ia)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto hK
	}
	cP = tu
	goto hI
hJ:
	if cP == 0 {
		cQ = bl
		goto F
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cP+8)))
	if ib == 0 {
		cQ = bl
		goto F
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if tx&15 == 7 {
		cQ = bl
		goto F
	}
	ty = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = int32(uint32(ty)>>20) & 1
F:
	eN = cQ
	goto E
cc:
	tK = base.B2i32(cR == 0)
	if cR == 0 {
		aI = tK
		goto g
	}
	tL = base.B2i32(0 <= u)
	if 0 <= u {
		c0 = tL
		al = c
		goto L
	}
	R = 1
	Y = y
	Z = u
	aa = c
	ab = v
	ac = w
	ad = x
	goto b
ce:
	tN = base.B2i32(u == 0)
	if u == 0 {
		aI = tN
		goto g
	}
	id = u & 2
	if id != 0 {
		aI = id
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(u)))
	tO = base.B2i32(ie&31 != 10)
	if ie&31 != 10 {
		aI = tO
		goto g
	}
	tP = *(*int32)(unsafe.Add(a, _consts[45]))
	cS = tP
	goto cf
cg:
	ig = 0
	tR = m.G1
	if tR == 2 {
		goto hL
	}
	bm = cS
	eP = 60
	ih = ig
hM:
	tZ = m.G1
	if tZ == 2 {
		goto hN
	}
	ii = ig
hO:
	t6 = m.G1
	if t6 == 0 {
		goto hP
	}
	bn = ih
hQ:
	t7 = m.G1
	ij = 0
	if base.B2i32(t7 == ij)|base.B2i32(ii == ij) != 0 {
		goto hR
	}
	cT = bm
hS:
	ua = m.G1
	if ua == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	um = m.G1
	if um == 1 {
		h = cS
		i = y
		j = u
		k = d
		l = c
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 20
		goto a
	}
	cV = eR
	goto ch
hL:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 12
	tV = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(eO)))
	tX = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bm = tW
	eP = tX
	ih = tY
	goto hM
hU:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ik
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 4
	ui = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bm
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = bn
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 12
	eR = 0
	goto G
hN:
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 - 4
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	ii = t5
	goto hO
hP:
	if bm != 0 {
		bn = 0
		goto hQ
	}
	eR = 1
	goto G
hR:
	ik = 0
	m.StepsLeft = b - 1
	t8 = Fn8509(m, bm, eP, ik)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		goto hU
	}
	cT = t8
	goto hS
hT:
	if cT == 0 {
		cU = bn
		goto H
	}
	il = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	if il == 0 {
		cU = bn
		goto H
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	if ub&15 == 7 {
		cU = bn
		goto H
	}
	uc = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = int32(uint32(uc)>>20) & 1
H:
	eR = cU
	goto G
ci:
	uo = base.B2i32(cV == 0)
	if cV == 0 {
		aI = uo
		goto g
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	im = up & 32
	if im != 0 {
		c0 = im
		al = c
		goto L
	}
	R = 1
	Y = y
	Z = u
	aa = c
	ab = v
	ac = w
	ad = x
	goto b
cj:
	in = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = in
	bo = in
	cW = ae + 12
	goto ck
cl:
	us = m.G1
	if us == 2 {
		goto hV
	}
	cY = u
	eS = 60
	eT = 1
	eU = cW
hW:
	uB = m.G1
	uC = m.G1
	if uC == 2 {
		goto hX
	}
	io = 0
hY:
	if base.B2i32(uB == 0)|base.B2i32(io == 0) != 0 {
		goto hZ
	}
	iq = cY
h0:
	uL = m.G1
	if uL == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	uV = m.G1
	if uV == 1 {
		h = bo
		i = y
		j = u
		k = d
		l = cW
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 21
		goto a
	}
	aJ = ir
	goto cm
hV:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 16
	uw = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(uw)))
	ux = *(*int32)(unsafe.Add(a, uint32(cX)))
	uy = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = ux
	eS = uy
	eT = uz
	eU = uA
	goto hW
h2:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = ip
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 4
	uR = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = eU
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 16
	ir = 0
	goto ae
hX:
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF - 4
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	io = uI
	goto hY
hZ:
	ip = 0
	m.StepsLeft = b - 1
	uJ = Fn8528(m, cY, eS, eT, eU, 10, ip)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		goto h2
	}
	iq = uJ
	goto h0
h1:
	ir = iq
	goto ae
cn:
	if aJ == 10 {
		iN = bo
		iO = y
		e8 = u
		iP = d
		iQ = aJ
		iR = t
		iS = e
		ja = v
		jb = w
		jc = x
		goto cL
	}
	if aJ&-3 != 0 {
		R = bo
		Y = y
		Z = u
		aa = aJ
		ab = v
		ac = w
		ad = x
		goto b
	}
	goto co
cp:
	m.StepsLeft = b - 1
	uY = Fn5804(m, y, u)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		h = c0
		i = y
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 22
		goto a
	}
	c1 = uY
	goto cq
cr:
	eV = 0
	u1 = m.G1
	if u1 == 2 {
		goto h3
	}
	aK = e
	ap = c1
	is = eV
	it = eV
h4:
	va = m.G1
	if va == 2 {
		goto h5
	}
	bp = eV
h6:
	vh = m.G1
	if vh == 0 {
		goto h7
	}
	P = is
	c3 = it
h8:
	vj = m.G1
	if c3 != 0 {
		goto h9
	}
	iv = 1
ia:
	if iv != 0 {
		goto ib
	}
	W = aK
ic:
	vo = m.G1
	if vo != 0 {
		goto id
	}
	bq = base.B2i32(W == 0)
ie:
	vp = m.G1
	if vp == 0 {
		goto ig
	}
ih:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(bp == 1) != 0 {
		goto ii
	}
	eX = W
ij:
	vu = m.G1
	if vu == 0 {
		eY = eX
		goto af
	}
	br = eX
I:
	vv = m.G1
	if vv == 0 {
		goto ik
	}
	c4 = br
	c5 = ap
il:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(bp == 2) != 0 {
		goto im
	}
in:
	vy = m.G1
	if vy == 0 {
		goto io
	}
	c6 = c4
ip:
	vB = m.G1
	if base.B2i32(vB == 0)|base.B2i32(bp == 3) != 0 {
		goto iq
	}
	iz = c6
ir:
	eY = iz
af:
	vE = m.G1
	if vE == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	vO = m.G1
	if vO == 1 {
		h = c1
		i = y
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 23
		goto a
	}
	bs = iA
	goto cs
h3:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 16
	u5 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	u7 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	u8 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	u9 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aK = u6
	ap = u9
	is = u7
	it = u8
	goto h4
s:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = da
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(db))) = c7
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = c9
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 16
	iA = 0
	goto ag
h5:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	bp = vg
	goto h6
h7:
	vi = m.G0
	iu = vi - 16
	m.G0 = iu
	P = iu
	c3 = base.B2i32(aK&1 == 0)
	goto h8
h9:
	iv = vj
	goto ia
ib:
	vk = m.G1
	iw = 0
	if base.B2i32(vk == iw)|base.B2i32(bp == iw) != 0 {
		goto it
	}
	eW = aK
iu:
	vn = m.G1
	if vn == 0 {
		eY = eW
		goto af
	}
	W = eW
	goto ic
it:
	m.StepsLeft = b - 1
	vl = Fn5809(m, aK, ap)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		c7 = aK
		c8 = ap
		c9 = c3
		da = 0
		goto s
	}
	eW = vl
	goto iu
id:
	bq = c3
	goto ie
ig:
	if bq != 0 {
		br = W
		goto I
	}
	if W&2 != 0 {
		br = W
		goto I
	}
	vq = *(*int32)(unsafe.Add(a, uint32(W)))
	if vq&31 != 10 {
		br = W
		goto I
	}
	goto ih
ii:
	m.StepsLeft = b - 1
	vs = Fn3204(m, W, ap)
	a = m.M
	b = m.StepsLeft
	ix = 1
	vt = m.G1
	if vt == ix {
		c7 = W
		c8 = ap
		c9 = bq
		da = ix
		goto s
	}
	eX = vs
	goto ij
ik:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	c4 = P + 12
	c5 = P + 8
	goto il
im:
	m.StepsLeft = b - 1
	Fn5774(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		c7 = c4
		c8 = c5
		c9 = bq
		da = 2
		goto s
	}
	goto in
io:
	vz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c6 = vA
	goto ip
iq:
	iy = 1
	m.StepsLeft = b - 1
	vC = Fn8516(m, c6, 43, iy, P)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == iy {
		c7 = c6
		c8 = c5
		c9 = bq
		da = 3
		goto s
	}
	iz = vC
	goto ir
is:
	m.G0 = P + 16
	iA = eY
	goto ag
ct:
	aL = y
	goto cu
cv:
	iB = vP
	goto cw
cx:
	m.StepsLeft = b - 1
	vS = Fn3018(m, bs, d)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = bs
		i = aL
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 24
		goto a
	}
	dc = vS
	goto cy
cz:
	vV = base.B2i32(dc == 0)
	if dc == 0 {
		dd = vV
		goto M
	}
	R = u
	Y = aL
	Z = u
	aa = al
	ab = v
	ac = w
	ad = x
	goto b
cA:
	eZ = 0
	vX = m.G1
	if vX == 2 {
		goto iv
	}
	aM = u
	aq = 3
	iC = eZ
	iD = eZ
iw:
	v6 = m.G1
	if v6 == 2 {
		goto ix
	}
	bt = eZ
iy:
	wd = m.G1
	if wd == 0 {
		goto iz
	}
	Q = iC
	df = iD
iA:
	wf = m.G1
	if df != 0 {
		goto iB
	}
	iF = 1
iC:
	if iF != 0 {
		goto iD
	}
	X = aM
iE:
	wk = m.G1
	if wk != 0 {
		goto iF
	}
	bu = base.B2i32(X == 0)
iG:
	wl = m.G1
	if wl == 0 {
		goto iH
	}
iI:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(bt == 1) != 0 {
		goto iJ
	}
	e1 = X
iK:
	wq = m.G1
	if wq == 0 {
		e2 = e1
		goto ah
	}
	bv = e1
J:
	wr = m.G1
	if wr == 0 {
		goto iL
	}
	dg = bv
	dh = aq
iM:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(bt == 2) != 0 {
		goto iN
	}
iO:
	wu = m.G1
	if wu == 0 {
		goto iP
	}
	di = dg
iQ:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(bt == 3) != 0 {
		goto iR
	}
	iJ = di
iS:
	e2 = iJ
ah:
	wA = m.G1
	if wA == 0 {
		goto iT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	wK = m.G1
	if wK == 1 {
		h = dd
		i = aL
		j = u
		k = d
		l = al
		n = t
		o = e
		q = v
		r = w
		s = x
		p = 25
		goto a
	}
	iL = iK
	goto cB
iv:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 16
	v1 = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = *(*int32)(unsafe.Add(a, uint32(de)))
	v3 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	v5 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aM = v2
	aq = v5
	iC = v3
	iD = v4
	goto iw
t:
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = dm
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF + 4
	wG = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dj
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = dl
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 16
	iK = 0
	goto ai
ix:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 4
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	bt = wc
	goto iy
iz:
	we = m.G0
	iE = we - 16
	m.G0 = iE
	Q = iE
	df = base.B2i32(aM&1 == 0)
	goto iA
iB:
	iF = wf
	goto iC
iD:
	wg = m.G1
	iG = 0
	if base.B2i32(wg == iG)|base.B2i32(bt == iG) != 0 {
		goto iU
	}
	e0 = aM
iV:
	wj = m.G1
	if wj == 0 {
		e2 = e0
		goto ah
	}
	X = e0
	goto iE
iU:
	m.StepsLeft = b - 1
	wh = Fn5809(m, aM, aq)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		dj = aM
		dk = aq
		dl = df
		dm = 0
		goto t
	}
	e0 = wh
	goto iV
iF:
	bu = df
	goto iG
iH:
	if bu != 0 {
		bv = X
		goto J
	}
	if X&2 != 0 {
		bv = X
		goto J
	}
	wm = *(*int32)(unsafe.Add(a, uint32(X)))
	if wm&31 != 10 {
		bv = X
		goto J
	}
	goto iI
iJ:
	m.StepsLeft = b - 1
	wo = Fn3204(m, X, aq)
	a = m.M
	b = m.StepsLeft
	iH = 1
	wp = m.G1
	if wp == iH {
		dj = X
		dk = aq
		dl = bu
		dm = iH
		goto t
	}
	e1 = wo
	goto iK
iL:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	dg = Q + 12
	dh = Q + 8
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn5774(m, dg, dh)
	a = m.M
	b = m.StepsLeft
	wt = m.G1
	if wt == 1 {
		dj = dg
		dk = dh
		dl = bu
		dm = 2
		goto t
	}
	goto iO
iP:
	wv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	di = ww
	goto iQ
iR:
	iI = 1
	m.StepsLeft = b - 1
	wy = Fn8516(m, di, 43, iI, Q)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == iI {
		dj = di
		dk = dh
		dl = bu
		dm = 3
		goto t
	}
	iJ = wy
	goto iS
iT:
	m.G0 = Q + 16
	iK = e2
	goto ai
cC:
	m.G0 = ae + 16
	m.StepsLeft = b
	return R
cD:
	m.StepsLeft = b - 1
	Fn3914(m, aN, 16823119)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		h = aN
		i = bw
		j = bx
		k = by
		l = bz
		n = bA
		o = bB
		q = bH
		r = bI
		s = bJ
		p = 26
		goto a
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	wQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dp = wQ
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3373(m, do, dp, 16835669)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		h = dp
		i = do
		j = e3
		k = e4
		l = e5
		n = e6
		o = e7
		q = fv
		r = fw
		s = fx
		p = 27
		goto a
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	wV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e9 = wV
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3373(m, e8, e9, 16835669)
	a = m.M
	b = m.StepsLeft
	wX = m.G1
	if wX == 1 {
		h = e9
		i = iO
		j = e8
		k = iP
		l = iQ
		n = iR
		o = iS
		q = ja
		r = jb
		s = jc
		p = 28
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, hS, hT, hU, hV, hW, E, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, ag, eF, cU, cV, eG, eH, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, id, ie, ig, ih, ii, ij, ik, c6, il int32
	var im, eI, c7, in, eJ, bS, c8, c9, io, eK, eL, eM, eN, eO, eP, e int32
	var eQ, ab, au, ah, h, c, eR, av, aO, bT, aP, f, aQ, aR, aS, aT int32
	var ip, da, iq, db, ir, bU, eS, dc, eT, bV, dd, de, is, eU, aU, it int32
	var iu, iv, iw, ix, aV, iy, iz, iA, iB, iC, bW, eV, eW, eX, eY, iD int32
	var iE, iF, iG, iH, iI, iJ, bX, iK, iL, eZ, e0, e1, df, iM, iN, aW int32
	var aX, aY, bY, iO, e2, bZ, iP, e3, iQ, iR, aZ, iS, e4, aw, e5, iT int32
	var e6, b0, iU, iV, e7, iW, ax, iX, dg, iY, e8, iZ, i0, dh, i1, i2 int32
	var e9, i3, di, dj, dk, dl, i4, i5, i6, i7, i8, i9, a0, ja, jb, jc int32
	var fa, jd, d, je, fb, fc, fd, A, fe, ff, B, C, fg, fh, fi, F int32
	var H, I, g, O, J, jf, dm, jg, jh, ji, fj, dn, P, b1, b2, jj int32
	var fk, fl, aa, ay, jk, jl, fm, do, jm, fn, jn, jo, jp, jq, jr, fo int32
	var js, jt, b3, dp, ju, jv, jw, jx, jy, jz, jA, fp, jB, jC, jD, fq int32
	var fr, dq, fs, ft, dr, jE, fu, jF, jG, fv, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, fw, jP, jQ, jR, fx, fy, jS, az, jT, fz, jU, jV, ds, fA int32
	var a1, a2, jW, b4, jX, b5, jY, jZ, j0, j1, j2, dt, j3, j4, j5, a3 int32
	var fB, fC, j6, j7, j8, j9, ka, kb, kc, a4, kd, ke, fD, fE, ai, fF int32
	var a5, kf, kg, kh, fG, ki, kj, du, kk, b6, kl, a6, km, kn, fH, ko int32
	var b7, kp, fI, kq, b8, kr, ks, kt, dv, ku, dw, kv, kw, kx, b9, ca int32
	var cb, ky, kz, kA, kB, kC, kD, dx, kE, kF, kG, fJ, kH, dy, kI, aj int32
	var a7, fK, kJ, fL, cc, kK, fM, kL, kM, kN, kO, kP, cd, kQ, kR, kS int32
	var kT, ce, dz, dA, fN, kU, kV, kW, kX, kY, kZ, k0, fO, k1, k2, dB int32
	var k3, fP, dC, k4, k5, fQ, k6, k7, k8, k9, la, lb, lc, cf, ld, le int32
	var lf, fR, lg, cg, lh, ac, ch, ad, li, lj, a8, lk, fS, ll, lm, ln int32
	var dD, lo, aA, lp, a9, lq, dE, lr, ls, lt, lu, lv, ba, lw, lx, ly int32
	var lz, lA, ci, dF, dG, dH, dI, lB, lC, lD, lE, lF, lG, lH, lI, fT int32
	var fU, lJ, lK, fV, lL, lM, lN, lO, lP, lQ, lR, bb, lS, lT, lU, fW int32
	var lV, dJ, lW, cj, lX, dK, lY, lZ, l1, l2, l3, fX, l4, l5, ck, fY int32
	var l6, l7, l8, l9, ma, mb, mc, fZ, md, f0, ak, f1, me, mf, mg, f2 int32
	var mh, mi, dL, mj, f3, mk, ml, mm, mn, mo, mp, mq, f4, mr, ms, mt int32
	var f5, mu, f6, mv, mw, cl, mx, cm, my, mz, mA, mB, mC, cn, mD, mE int32
	var mF, mG, N, f7, f8, bc, mH, mI, mJ, mK, mL, mM, mN, aB, mO, mP int32
	var f9, ga, co, dM, mQ, gb, dN, mR, gc, mS, mT, S, mU, cp, mV, cq int32
	var gd, ge, bd, dO, mW, mX, gf, mY, be, mZ, m0, m1, cr, cs, m2, m3 int32
	var m4, gg, al, aC, aD, aE, m5, m6, m7, ct, m8, m9, na, gh, nb, bf int32
	var bg, bh, bi, bj, nc, nd, ne, nf, ng, nh, cu, ni, nj, nk, gi, nl int32
	var dP, nm, dQ, am, dR, K, nn, gj, no, np, gk, dS, Q, nq, nr, bk int32
	var ns, nt, nu, nv, nw, nx, gl, ny, nz, dT, cv, nA, nB, nC, nD, nE int32
	var nF, nG, dU, nH, gm, nI, nJ, dV, nK, nL, gn, nM, gp, gq, nN, nO int32
	var nP, nQ, nR, nS, gr, nT, nU, nV, nW, nX, gs, nY, nZ, cw, n0, gt int32
	var n1, n2, n3, n4, n5, gu, n6, n7, cx, gv, n8, dW, n9, oa, ob, oc int32
	var od, oe, of, og, gw, oh, oi, dX, oj, gx, ok, ol, dY, om, on, oo int32
	var op, oq, or, gy, os, ot, ou, gz, ov, ae, ow, gA, cy, dZ, L, ox int32
	var gB, gC, cz, d0, af, oy, oz, cA, oA, aF, gD, oB, cB, d1, oC, oD int32
	var oE, oF, d2, oG, gE, gF, d3, d4, bl, oH, gG, gH, d5, cC, d6, T int32
	var oI, gI, oJ, bm, an, oK, gJ, oL, oM, cD, gK, oN, bn, cE, oO, oP int32
	var oQ, d7, bo, oR, gL, d8, oS, gM, oT, oU, gN, bp, cF, U, V, W int32
	var X, oV, oW, Y, oX, oY, oZ, aG, o0, o1, gO, bq, o2, gP, o3, o4 int32
	var o5, br, o6, o7, cG, gQ, o8, o9, pa, gR, cH, pb, gS, gT, pc, pd int32
	var d9, gU, bs, gV, pe, pf, cI, pg, ph, pi, cJ, pj, pk, pl, pm, pn int32
	var po, gW, pp, pq, bt, bu, pr, ps, pt, pu, pv, pw, px, ea, py, gX int32
	var pz, gY, gZ, pA, pB, eb, pC, cK, pD, pE, ec, pF, pG, g0, pH, g1 int32
	var pI, g2, g3, g4, pJ, pK, pL, pM, pN, pO, g5, pP, pQ, pR, ed, pS int32
	var ee, pT, ef, eg, eh, ei, ej, ek, el, em, pU, pV, cL, pW, pX, pY int32
	var en, aH, cM, bv, bw, bx, eo, by, bz, pZ, p0, g6, p1, ep, bA, bB int32
	var p2, p3, p4, eq, p5, cN, p6, p7, p8, aI, cO, bC, ao, Z, er, ap int32
	var aJ, es, bD, aq, ar, as, at, p9, et, R, bE, cP, qa, g7, bF, g8 int32
	var bG, bH, bI, qb, g9, qc, ha, qd, qe, qf, qg, qh, hb, qi, qj, cQ int32
	var eu, qk, ql, qm, qn, qo, qp, qq, hc, qr, qs, qt, hd, he, ev, hf int32
	var hg, ew, qu, hh, qv, qw, hi, qx, qy, qz, qA, qB, qC, qD, qE, hj int32
	var qF, qG, qH, hk, qI, aK, qJ, qK, qL, ex, qM, hl, hm, hn, ho, hp int32
	var qN, hq, qO, hr, hs, bJ, bK, aL, bL, bM, qP, aM, bN, aN, bO, bP int32
	var qQ, qR, ht, qS, ey, bQ, bR, qT, qU, qV, cR, qW, qX, qY, qZ, hu int32
	var hv, hw, hx, ez, hy, eA, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var q0, cS, q1, q2, q3, q4, q5, eB, q6, q7, q8, cT, eC, hJ, q9, ra int32
	var rb, rc, rd, re, rf, hK, rg, rh, eD, ri, hL, hM, rj, rk, hN, rl int32
	var rm, rn, ro, rp, rq, rr, eE, rs, rt, ru, hO, rv, hP, hQ, hR, rw int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, rx, ry, rz, rA, rB, rC, G, rD, rE, rF int32
	_ = nL
	D = 0
	hS = m.G1
	if hS == 2 {
		goto I
	}
	ag = l0
	eF = D
	cU = D
	cV = D
	eG = D
	eH = D
	cW = D
	cX = D
	cY = D
	cZ = D
	c0 = D
	c1 = D
	c2 = D
	c3 = D
	c4 = D
	c5 = D
J:
	id = m.G1
	if id == 2 {
		goto K
	}
	c6 = D
L:
	il = m.G1
	if il == 0 {
		goto M
	}
	bS = eF
	c8 = eG
	c9 = eH
N:
	io = m.G1
	if io == 0 {
		goto O
	}
	eL = cU
	eM = cV
	eN = cX
	eO = cY
	eP = c1
P:
	e = ag
	eQ = bS
	ab = eL
	au = eM
	ah = c8
	h = c6
	c = c9
	eR = cW
	av = eN
	aO = eO
	bT = cZ
	aP = c0
	f = eP
	aQ = c2
	aR = c3
	aS = c4
	aT = c5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip != 0 {
		goto R
	}
	da = ah & 8192
S:
	iq = m.G1
	if iq == 0 {
		goto T
	}
	bV = da
	dd = eR
	de = bT
U:
	is = m.G1
	eU = 0
	if base.B2i32(is == eU)|base.B2i32(h == eU) != 0 {
		goto V
	}
	d = ah
W:
	je = m.G1
	if je == 0 {
		goto X
	}
	fd = bV
	A = de
	fe = aP
	ff = aQ
	B = aS
	C = aT
Y:
	fg = fd
	fh = ab
	fi = au
	F = dd
	H = av
	I = aO
	g = fe
	O = ff
	J = aR
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	P = fg
	b1 = fh
	b2 = fi
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	aa = b1
	ay = b2
ad:
	jk = m.G1
	if jk == 0 {
		goto ae
	}
af:
	jl = m.G1
	if jl == 0 {
		goto ag
	}
	do = ay
ah:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	az = aa
aj:
	jT = m.G1
	if jT == 0 {
		goto ak
	}
	fA = do
al:
	a1 = az
	a2 = fA
j:
	jW = m.G1
	if jW != 0 {
		goto am
	}
	b4 = c + 24
an:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 2) != 0 {
		goto ao
	}
	dy = b4
ap:
	kI = m.G1
	if kI == 0 {
		dQ = dy
		am = a1
		dR = a2
		K = O
		goto k
	}
	aj = dy
	a7 = a1
	fK = a2
aq:
	kJ = m.G1
	if kJ == 0 {
		goto ar
	}
	cc = fK
as:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 3) != 0 {
		goto at
	}
	cg = aj
au:
	lh = m.G1
	if lh == 0 {
		goto av
	}
	ac = cg
	ch = a7
	ad = cc
e:
	li = m.G1
	if li == 0 {
		goto aw
	}
	a8 = ch
ax:
	lk = m.G1
	if a8 != 0 {
		goto ay
	}
	fS = 1
az:
	if fS != 0 {
		goto aA
	}
	aA = a8
aB:
	lp = m.G1
	if lp != 0 {
		goto aC
	}
	a9 = 0
aD:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(h == 5) != 0 {
		goto aE
	}
	dJ = ac
aF:
	lW = m.G1
	if lW == 0 {
		goto aG
	}
	cj = dJ
aH:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 6) != 0 {
		goto aI
	}
	f6 = cj
aJ:
	mv = m.G1
	if mv == 0 {
		goto aK
	}
	cl = f6
aL:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(h == 7) != 0 {
		goto aM
	}
	dP = cl
aN:
	nm = m.G1
	if nm == 0 {
		goto aO
	}
aP:
	dQ = dP
	am = aA
	dR = ad
	K = a9
k:
	nn = m.G1
	if nn == 0 {
		goto aQ
	}
	dS = dQ
	Q = dR
aR:
	nq = m.G1
	if nq == 0 {
		goto aS
	}
	bk = dS
aT:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
aV:
	nX = m.G1
	if nX == 0 {
		bp = bk
		cF = am
		U = F
		V = H
		W = I
		X = J
		goto f
	}
	gs = bk
aW:
	nY = m.G1
	if nY == 0 {
		goto aX
	}
	cw = gs
aY:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(h == 9) != 0 {
		goto aZ
	}
	ae = J
a0:
	ow = m.G1
	if ow == 0 {
		goto a1
	}
	cy = cw
	dZ = H
	L = I
a2:
	ox = m.G1
	if cy != 0 {
		goto a3
	}
	gB = 1
a4:
	if gB == 0 {
		d5 = cy
		cC = am
		d6 = F
		T = dZ
		goto l
	}
	gC = cy
	cz = am
	d0 = F
	af = dZ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = m.G1
	if oy == 0 {
		goto a6
	}
	cA = gC
a7:
	oA = m.G1
	if oA|cA == 0 {
		goto a8
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 10) != 0 {
		goto a9
	}
	d2 = cA
ba:
	oG = m.G1
	if oG != 0 {
		goto bb
	}
	gE = d2 + af
bc:
	gF = d2
	d3 = cz
	d4 = d0
	bl = gE
bd:
	oH = m.G1
	if oH == 0 {
		goto be
	}
	gH = gF
bf:
	d5 = gH
	cC = d3
	d6 = d4
	T = bl
l:
	oI = m.G1
	if oI == 0 {
		goto bg
	}
	bm = d5
	an = d6
bh:
	oK = m.G1
	if oK == 0 {
		goto bi
	}
	bn = bm
	cE = cC
bj:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(h == 11) != 0 {
		goto bk
	}
bl:
	oQ = m.G1
	if oQ == 0 {
		bp = bn
		cF = cE
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d7 = bn
	bo = cE
m:
	oR = m.G1
	if oR == 0 {
		goto bm
	}
	d8 = d7
bn:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(h == 12) != 0 {
		goto bo
	}
	gN = d8
bp:
	bp = gN
	cF = bo
	U = an
	V = T
	W = L
	X = ae
f:
	oV = m.G1
	if oV == 0 {
		goto bq
	}
	Y = cF
br:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(h == 13) != 0 {
		goto bs
	}
	aG = bp
bt:
	o0 = m.G1
	if o0 == 0 {
		goto bu
	}
	bq = Q
bv:
	o2 = m.G1
	if bq != 0 {
		goto bw
	}
	gP = 1
bx:
	if gP != 0 {
		goto by
	}
	bs = aG
	gV = bq
bz:
	pe = m.G1
	if pe == 0 {
		goto bA
	}
	cI = gV
bB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(h == 16) != 0 {
		goto bC
	}
	cJ = cI
bD:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(h == 17) != 0 {
		goto bE
	}
	ee = bs
bF:
	pT = m.G1
	if pT == 0 {
		goto bG
	}
	ef = ee
	eg = Y
	eh = cJ
	ei = U
	ej = V
	ek = W
	el = K
	em = X
bH:
	pU = m.G1
	if pU == 0 {
		goto bI
	}
	cL = e
bJ:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(h == 18) != 0 {
		goto bK
	}
bL:
	pY = m.G1
	if pY == 0 {
		goto bM
	}
	en = cL
	aH = ef
	cM = eg
	bv = eh
	bw = ei
	bx = ej
	eo = ek
	by = el
	bz = em
n:
	pZ = m.G1
	if pZ == 0 {
		goto bN
	}
	ep = en
	bA = cM
	bB = eo
bO:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(h == 19) != 0 {
		goto bP
	}
	eq = ep
bQ:
	p5 = m.G1
	if p5 == 0 {
		goto bR
	}
	cN = eq
bS:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(h == 20) != 0 {
		goto bT
	}
bU:
	p8 = m.G1
	if p8 == 0 {
		goto bV
	}
	aI = cN
	cO = aH
	bC = bA
	ao = bv
	Z = d
	er = bw
	ap = bx
	aJ = bB
	es = A
	bD = g
	aq = by
	ar = bz
	as = B
	at = C
o:
	p9 = m.G1
	if p9 == 0 {
		goto bW
	}
	R = cO
	bE = er
	cP = es
bX:
	qa = m.G1
	if qa == 0 {
		goto bY
	}
	bG = bE
	bH = cP
	bI = bD
bZ:
	qb = m.G1
	if bG != 0 {
		goto b0
	}
	g9 = 1
b1:
	if g9 != 0 {
		goto b2
	}
	hn = Z
	ho = bG
	hp = bH
b3:
	qN = m.G1
	if qN == 0 {
		goto b4
	}
	hr = R
	hs = ho
b5:
	bJ = hr
	bK = hn
	aL = hs
	bL = hp
	bM = bI
g:
	qP = m.G1
	if qP == 0 {
		goto b6
	}
	aM = bJ
	bN = bK
	aN = aL
	bO = bL
	bP = bM
p:
	qQ = m.G1
	if qQ == 0 {
		goto b7
	}
	ey = aI
	bQ = bC
	bR = aJ
b8:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(h == 22) != 0 {
		goto b9
	}
	cR = ey
ca:
	qW = m.G1
	if qW == 0 {
		goto cb
	}
cc:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 23) != 0 {
		goto cd
	}
ce:
	qZ = m.G1
	if qZ == 0 {
		goto cf
	}
	hu = cR
	hv = aM
	hw = bQ
	hx = ao
	ez = bN
	hy = h
	eA = c
	hz = aN
	hA = ap
	hB = bR
	hC = bO
	hD = bP
	hE = f
	hF = aq
	hG = ar
	hH = as
	hI = at
cg:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(hy == 24) != 0 {
		goto ch
	}
	hP = ez
ci:
	hQ = hP
	hR = eA
cj:
	rw = m.G1
	if rw == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + -64
	hW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	h8 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	h9 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(E)+56))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+60))
	ic = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = hX
	eF = ic
	cU = hY
	cV = hZ
	eG = h0
	eH = h1
	cW = h2
	cX = h4
	cY = h3
	cZ = h5
	c0 = h6
	c1 = h7
	c2 = h8
	c3 = ib
	c4 = h9
	c5 = ia
	goto J
a:
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = z
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 4
	rC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = w
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - -64
	m.StepsLeft = b
	return 0
K:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	c6 = ik
	goto L
M:
	im = m.G0
	eI = im - 32
	m.G0 = eI
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c7&8192 != 0 {
		goto cl
	}
	in = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	eJ = in
cm:
	bS = base.B2i32(eJ == 0)
	c8 = c7
	c9 = eI
	goto N
cl:
	eJ = int32(uint32(c7)>>15) & 127
	goto cm
O:
	if bS != 0 {
		hu = ag
		hv = bS
		hw = cU
		hx = cV
		ez = c8
		hy = c6
		eA = c9
		hz = cW
		hA = cX
		hB = cY
		hC = cZ
		hD = c0
		hE = c1
		hF = c2
		hG = c3
		hH = c4
		hI = c5
		goto cg
	}
	eK = 0
	eL = eK
	eM = ag + 20
	eN = 1
	eO = eK
	eP = ag + 12
	goto P
R:
	da = eQ
	goto S
T:
	if da == 0 {
		goto cn
	}
	bU = int32(uint32(ah)>>15) & 127
	eS = base.B2i32(uint32(ab) < uint32(bU))
	if uint32(ab) < uint32(bU) {
		aI = e
		cO = f
		bC = ab
		ao = au
		Z = ah
		er = bU
		ap = av
		aJ = aO
		es = eS
		bD = aP
		aq = aQ
		ar = aR
		as = aS
		at = aT
		goto o
	}
	dc = bU
	eT = eS
co:
	bV = dc + av - 1
	dd = dc
	de = eT
	goto U
cn:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if db <= ab {
		dc = db
		eT = bT
		goto co
	}
	ir = *(*int32)(unsafe.Add(a, uint32(au)))
	aI = e
	cO = ir
	bC = ab
	ao = au
	Z = ah
	er = db
	ap = av
	aJ = aO
	es = bT
	bD = aP
	aq = aQ
	ar = aR
	as = aS
	at = aT
	goto o
V:
	aU = 0
	it = m.G1
	if it == 2 {
		goto cp
	}
	bW = bV
	eV = aU
	eW = aU
	eX = aU
	eY = aU
cq:
	iD = m.G1
	if iD == 2 {
		goto cr
	}
	bX = aU
cs:
	iK = m.G1
	if iK == 0 {
		goto ct
	}
	aW = eV
	aX = eW
	aY = eX
	bY = eY
cu:
	iO = m.G1
	if iO == 0 {
		goto cv
	}
	bZ = bW
cw:
	iP = m.G1
	e3 = 0
	if base.B2i32(iP == e3)|base.B2i32(bX == e3) != 0 {
		goto cx
	}
	aZ = aW
cy:
	iS = m.G1
	if iS == 0 {
		goto cz
	}
	aw = bZ
	e5 = aZ
cA:
	iT = m.G1
	if iT == 0 {
		goto cB
	}
	b0 = e5
cC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(bX == 1) != 0 {
		goto cD
	}
	ax = b0
cE:
	iX = m.G1
	if iX == 0 {
		goto cF
	}
	dg = aX
cG:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(bX == 2) != 0 {
		goto cH
	}
	dh = aw
cI:
	i1 = m.G1
	if i1 == 0 {
		goto cJ
	}
cK:
	e9 = ax
cL:
	i3 = m.G1
	if i3 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jd = m.G1
	if jd == 1 {
		i = e
		j = bV
		k = ab
		l = au
		n = ah
		o = c
		p = dd
		q = av
		r = aO
		s = de
		t = aP
		u = f
		v = aQ
		w = aR
		x = aS
		y = aT
		z = 0
		goto a
	}
	d = fa
	goto W
cp:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 20
	ix = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(aV)))
	iz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bW = iy
	eV = iC
	eW = iz
	eX = iA
	eY = iB
	goto cq
h:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dl
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = di
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = bY
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 20
	fa = 0
	goto q
cr:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	bX = iJ
	goto cs
ct:
	iL = m.G0
	eZ = iL - 16
	m.G0 = eZ
	e0 = bW + 17
	e1 = 24
	if uint32(e1) < uint32(e0) {
		goto cN
	}
	df = e1
cO:
	m.StepsLeft = b - 1
	iM = Fn4472(m, df)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, _consts[49]))
	aW = base.B2i32(iM == 0)
	aX = df
	aY = eZ
	bY = iN
	goto cu
cN:
	df = e0
	goto cO
cv:
	if aW != 0 {
		aw = bW
		e5 = aW
		goto cA
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e2
	bZ = e2
	goto cw
cx:
	m.StepsLeft = b - 1
	iQ = Fn4356(m, bZ, bY, 5, aX)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		di = bZ
		dj = aW
		dk = aX
		dl = 0
		goto h
	}
	aZ = iQ
	goto cy
cz:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+16))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(aZ+12))) = e4
	e9 = aZ
	goto cL
cB:
	e6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = e6
	b0 = e6
	goto cC
cD:
	m.StepsLeft = b - 1
	iV = Fn4356(m, b0, bY, 8197, 24)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	iW = m.G1
	if iW == e7 {
		di = aw
		dj = b0
		dk = aX
		dl = e7
		goto h
	}
	ax = iV
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	dg = ax + 16
	goto cG
cH:
	e8 = 1
	m.StepsLeft = b - 1
	iZ = Fn4508(m, aw, e8)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == e8 {
		di = aw
		dj = ax
		dk = dg
		dl = 2
		goto h
	}
	dh = iZ
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(i2)
	goto cK
cM:
	m.G0 = aY + 16
	fa = e9
	goto q
X:
	fb = d + 4
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = fb
	A = d + 16
	fe = fc
	ff = 1
	B = e + 20
	C = d + 12
	goto Y
aa:
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	if dm&8192 == 0 {
		goto cP
	}
	if g < int32(uint32(dm)>>15)&127 {
		fj = f
		goto r
	}
cQ:
	ji = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ji
	hQ = d
	hR = c
	goto cj
r:
	dn = *(*int32)(unsafe.Add(a, uint32(g<<2+fj)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dn
	P = dn
	b1 = dm
	b2 = base.B2i32(dn == 0)
	goto ab
cP:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	if jg <= g {
		goto cQ
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)))
	fj = jh
	goto r
ac:
	if b2 != 0 {
		ac = P
		ch = b1
		ad = b2
		goto e
	}
	fk = P & 3
	if fk != 0 {
		ac = P
		ch = b1
		ad = fk
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	aa = fl
	ay = fl&31 - 5
	goto ad
ae:
	switch ay {
	case 0:
	default:
		ac = P
		ch = aa
		ad = ay
		goto e
	case 2:
		aj = P
		a7 = aa
		fK = ay
		goto aq
	}
	goto af
ag:
	if O != 0 {
		a1 = aa
		a2 = ay
		goto j
	}
	fm = base.B2i32(uint32(aa&532676608) < 12582912)
	if uint32(aa&532676608) < 12582912 {
		a1 = aa
		a2 = fm
		goto j
	}
	do = fm
	goto ah
ai:
	fn = 0
	jn = m.G1
	if jn == 2 {
		goto cR
	}
	b3 = P
	dp = fn
cS:
	ju = m.G1
	if ju == 2 {
		goto cT
	}
	fp = fn
cU:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto cV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b3)))
	fq = 127
	fr = int32(uint32(jD)>>22) & fq
	dq = fr
	fs = base.B2i32(fr != fq)
cW:
	if fs != 0 {
		goto cX
	}
	ft = 1
cY:
	dr = 0
	jE = m.G1
	if base.B2i32(jE == dr)|base.B2i32(fp == dr) != 0 {
		goto cZ
	}
	fu = dr
c0:
	if fu != 0 {
		goto c1
	}
	fv = dq
c2:
	jH = m.G1
	if jH == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fy = 1
	jS = m.G1
	if jS == fy {
		i = e
		j = P
		k = aa
		l = do
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = fy
		goto a
	}
	az = fx
	goto aj
cR:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 8
	jr = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	jt = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	b3 = js
	dp = jt
	goto cS
c4:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = b3
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dq
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 8
	fx = 0
	goto s
cT:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	fp = jA
	goto cU
cV:
	dq = dp
	fs = dp
	goto cW
cX:
	ft = jB
	goto cY
cZ:
	fu = ft
	goto c0
c1:
	m.StepsLeft = b - 1
	jF = Fn3462(m, b3)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto c4
	}
	fv = jF
	goto c2
c3:
	m.StepsLeft = b - 1
	jI = Fn3469(m, fv)
	a = m.M
	b = m.StepsLeft
	fx = jI
	goto s
ak:
	fz = *(*int32)(unsafe.Add(a, uint32(az+12)))
	jU = base.B2i32(fz != 1)
	if fz != 1 {
		en = e
		aH = P
		cM = az
		bv = jU
		bw = F
		bx = H
		eo = I
		by = O
		bz = J
		goto n
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(az+71))))
	ds = jV & 1
	if ds != 0 {
		en = e
		aH = P
		cM = az
		bv = ds
		bw = F
		bx = H
		eo = I
		by = O
		bz = J
		goto n
	}
	fA = ds
	goto al
am:
	b4 = P
	goto an
ao:
	b5 = 0
	jY = m.G1
	if jY == 2 {
		goto c5
	}
	a3 = b4
	fB = b5
	fC = b5
c6:
	j6 = m.G1
	if j6 == 2 {
		goto c7
	}
	a4 = b5
c8:
	kd = m.G1
	if kd == 0 {
		goto c9
	}
	ai = fB
	fF = b5
	a5 = fC
da:
	kf = m.G1
	if kf == 0 {
		goto db
	}
dc:
	kh = m.G1
	fG = 0
	if base.B2i32(kh == fG)|base.B2i32(a4 == fG) != 0 {
		goto dd
	}
	du = ai
de:
	kk = m.G1
	if kk == 0 {
		goto df
	}
dg:
	b6 = du
dh:
	kl = m.G1
	if kl != 0 {
		goto di
	}
	a6 = a5 + 12
dj:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(a4 == 1) != 0 {
		goto dk
	}
	b7 = b6
dl:
	kp = m.G1
	if kp == 0 {
		goto dm
	}
	b8 = b7
dn:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(a4 == 2) != 0 {
		goto do
	}
dp:
	kt = m.G1
	if kt == 0 {
		goto dq
	}
	dv = b8
dr:
	ku = m.G1
	if ku == 0 {
		goto ds
	}
	dw = dv
dt:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(a4 == 3) != 0 {
		goto du
	}
dv:
	kx = m.G1
	if kx == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kH = m.G1
	if kH == 1 {
		i = e
		j = b4
		k = a1
		l = a2
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 2
		goto a
	}
	dy = fJ
	goto ap
c5:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 12
	j2 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	j4 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	a3 = j3
	fB = j4
	fC = j5
	goto c6
c:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = cb
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = b9
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = a5
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	fJ = 0
	goto t
c7:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	a4 = kc
	goto c8
c9:
	ke = m.G0
	fD = ke - 16
	m.G0 = fD
	fE = *(*int32)(unsafe.Add(a, uint32(a3)))
	ai = fE
	fF = base.B2i32(fE == 0)
	a5 = fD
	goto da
db:
	if fF != 0 {
		goto u
	}
	if ai&3 != 0 {
		goto u
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kg&31 == 5 {
		b6 = ai
		goto dh
	}
u:
	goto dc
dd:
	m.StepsLeft = b - 1
	ki = Fn5985(m, ai, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		b9 = a3
		ca = ai
		cb = 0
		goto c
	}
	du = ki
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(a3))) = du
	goto dg
di:
	a6 = a3
	goto dj
dk:
	m.StepsLeft = b - 1
	kn = Fn7504(m, b6, a6)
	a = m.M
	b = m.StepsLeft
	fH = 1
	ko = m.G1
	if ko == fH {
		b9 = a6
		ca = b6
		cb = fH
		goto c
	}
	b7 = kn
	goto dl
dm:
	if b7 != 0 {
		dv = b7
		goto dr
	}
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	kq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if kq != 0 {
		dw = fI
		goto dt
	}
	b8 = fI
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3887(m, b8, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		b9 = a6
		ca = b8
		cb = 2
		goto c
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	m.G0 = a5 + 16
	fJ = dv
	goto t
du:
	m.StepsLeft = b - 1
	Fn3887(m, dw, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		b9 = a6
		ca = dw
		cb = 3
		goto c
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fL = base.B2i32(e == aj)
	if e == aj {
		ef = aj
		eg = a7
		eh = fL
		ei = F
		ej = H
		ek = I
		el = O
		em = J
		goto bH
	}
	cc = fL
	goto as
at:
	fM = 0
	kL = m.G1
	if kL == 2 {
		goto dx
	}
	ce = 2437
	dz = e
	dA = aj
	fN = fM
dy:
	kU = m.G1
	if kU == 2 {
		goto dz
	}
	fO = fM
dA:
	k1 = m.G1
	if k1 == 0 {
		goto dB
	}
	dB = fN
dC:
	k3 = m.G1
	fP = 0
	if base.B2i32(k3 == fP)|base.B2i32(fO == fP) != 0 {
		goto dD
	}
	fQ = ce
dE:
	k6 = m.G1
	if k6 == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lg = m.G1
	if lg == 1 {
		i = e
		j = aj
		k = a7
		l = cc
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 3
		goto a
	}
	cg = fR
	goto au
dx:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	kR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = kQ
	dz = kR
	dA = kS
	fN = kT
	goto dy
dG:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dC
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dB
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 16
	fR = 0
	goto v
dz:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	fO = k0
	goto dA
dB:
	m.StepsLeft = b - 1
	k2 = Fn4047(m)
	a = m.M
	b = m.StepsLeft
	dB = k2
	goto dC
dD:
	dC = 0
	m.StepsLeft = b - 1
	k4 = Fn8017(m, ce, dz, dC, dA, dC, dB)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto dG
	}
	fQ = k4
	goto dE
dF:
	fR = fQ
	goto v
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	dQ = cg
	am = a7
	dR = cc
	K = O
	goto k
aw:
	lj = *(*int32)(unsafe.Add(a, _consts[51]))
	a8 = lj
	goto ax
ay:
	fS = lk
	goto az
aA:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(h == 4) != 0 {
		goto dH
	}
	dD = a8
dI:
	lo = m.G1
	if lo == 0 {
		goto dJ
	}
dK:
	aA = dD
	goto aB
dH:
	m.StepsLeft = b - 1
	lm = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		i = e
		j = ac
		k = a8
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 4
		goto a
	}
	dD = lm
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, _consts[51])) = dD
	goto dK
aC:
	a9 = O
	goto aD
aE:
	dE = 0
	lr = m.G1
	if lr == 2 {
		goto dL
	}
	ci = ac
	dF = aA
	dG = dE
	dH = dE
	dI = ac
dM:
	lB = m.G1
	lC = m.G1
	if lC == 2 {
		goto dN
	}
	fT = dE
dO:
	if base.B2i32(lB == 0)|base.B2i32(fT == 0) != 0 {
		goto dP
	}
	fV = ci
dQ:
	lL = m.G1
	if lL == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lV = m.G1
	if lV == 1 {
		i = e
		j = ac
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 5
		goto a
	}
	dJ = fW
	goto aF
dL:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 20
	lv = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	ci = lw
	dF = lx
	dG = ly
	dH = lz
	dI = lA
	goto dM
dS:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = fU
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ci
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = dI
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 20
	fW = 0
	goto w
dN:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fT = lI
	goto dO
dP:
	fU = 0
	m.StepsLeft = b - 1
	lJ = Fn8528(m, ci, dF, dG, dH, dI, fU)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto dS
	}
	fV = lJ
	goto dQ
dR:
	fW = fV
	goto w
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dJ
	cj = c + 28
	goto aH
aI:
	dK = 0
	lY = m.G1
	if lY == 2 {
		goto dT
	}
	ck = cj
	fY = dK
dU:
	l6 = m.G1
	if l6 == 2 {
		goto dV
	}
	fZ = dK
dW:
	md = m.G1
	if md == 0 {
		goto dX
	}
	ak = fY
	f1 = dK
dY:
	me = m.G1
	if me == 0 {
		goto dZ
	}
d0:
	mg = m.G1
	f2 = 0
	if base.B2i32(mg == f2)|base.B2i32(fZ == f2) != 0 {
		goto d1
	}
	dL = ak
d2:
	mj = m.G1
	if mj == 0 {
		goto d3
	}
d4:
	f3 = dL
d5:
	mk = m.G1
	if mk == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mu = m.G1
	if mu == 1 {
		i = e
		j = cj
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 6
		goto a
	}
	f6 = f5
	goto aJ
dT:
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 - 8
	l3 = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(fX)))
	l5 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	ck = l4
	fY = l5
	goto dU
d7:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = ck
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = ak
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 8
	f5 = 0
	goto x
dV:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	fZ = mc
	goto dW
dX:
	f0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	ak = f0
	f1 = base.B2i32(f0 == 0)
	goto dY
dZ:
	if f1 != 0 {
		goto y
	}
	if ak&3 != 0 {
		goto y
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if mf&31 == 5 {
		f3 = ak
		goto d5
	}
y:
	goto d0
d1:
	m.StepsLeft = b - 1
	mh = Fn5985(m, ak, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto d7
	}
	dL = mh
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dL
	goto d4
d6:
	f5 = f3
	goto x
aK:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = mw
	goto aL
aM:
	cm = 0
	my = m.G1
	if my == 2 {
		goto d8
	}
	N = cl
	f7 = cm
	f8 = cm
	bc = cm
d9:
	mH = m.G1
	if mH == 2 {
		goto ea
	}
	aB = cm
eb:
	mO = m.G1
	if mO == 0 {
		goto ec
	}
	co = f7
	dM = f8
ed:
	mQ = m.G1
	if co != 0 {
		goto ee
	}
	gb = 1
ef:
	dN = 0
	mR = m.G1
	if base.B2i32(mR == dN)|base.B2i32(aB == dN) != 0 {
		goto eg
	}
	gc = dN
eh:
	if gc != 0 {
		goto ei
	}
	S = dM
ej:
	mU = m.G1
	if mU != 0 {
		goto ek
	}
	cp = base.B2i32(S&-3 == 0)
el:
	mV = m.G1
	if mV == 0 {
		goto em
	}
	bd = cp
	dO = bc
en:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aB == 1) != 0 {
		goto eo
	}
	be = dO
ep:
	mZ = m.G1
	if mZ == 0 {
		goto eq
	}
	cr = bd
	cs = S
er:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(aB == 2) != 0 {
		goto es
	}
	gg = N
et:
	al = gg
	aC = cr
	aD = cs
	aE = be
d:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(aB == 3) != 0 {
		goto eu
	}
	ct = al
ev:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(aB == 4) != 0 {
		goto ew
	}
	gh = ct
ex:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nl = m.G1
	if nl == 1 {
		i = e
		j = cl
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 7
		goto a
	}
	dP = gi
	goto aN
d8:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 16
	mC = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(cn)))
	mE = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	N = mD
	f7 = mE
	f8 = mG
	bc = mF
	goto d9
b:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = bj
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bf
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = bi
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	gi = 0
	goto z
ea:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aB = mN
	goto eb
ec:
	mP = *(*int32)(unsafe.Add(a, uint32(N)))
	f9 = 127
	ga = int32(uint32(mP)>>22) & f9
	co = base.B2i32(ga != f9)
	dM = ga
	goto ed
ee:
	gb = mQ
	goto ef
eg:
	gc = gb
	goto eh
ei:
	m.StepsLeft = b - 1
	mS = Fn3462(m, N)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		bf = N
		bg = co
		bh = dM
		bi = bc
		bj = 0
		goto b
	}
	S = mS
	goto ej
ek:
	cp = co
	goto el
em:
	if cp != 0 {
		al = N
		aC = cp
		aD = S
		aE = bc
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, _consts[52]))
	if cq == S {
		al = N
		aC = cq
		aD = S
		aE = bc
		goto d
	}
	m.StepsLeft = b - 1
	gd = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	ge = base.B2i32(gd == 0)
	if gd == 0 {
		al = N
		aC = cq
		aD = S
		aE = ge
		goto d
	}
	bd = cq
	dO = ge
	goto en
eo:
	m.StepsLeft = b - 1
	mX = Fn7432(m, N)
	a = m.M
	b = m.StepsLeft
	gf = 1
	mY = m.G1
	if mY == gf {
		bf = N
		bg = bd
		bh = S
		bi = dO
		bj = gf
		goto b
	}
	be = mX
	goto ep
eq:
	if be != 0 {
		al = N
		aC = bd
		aD = S
		aE = be
		goto d
	}
	m.StepsLeft = b - 1
	m0 = Fn3469(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m1 = Fn3469(m, bd)
	a = m.M
	b = m.StepsLeft
	cr = m1
	cs = m0
	goto er
es:
	m.StepsLeft = b - 1
	m3 = Fn7456(m, N, cs, cr)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		bf = N
		bg = cr
		bh = cs
		bi = be
		bj = 2
		goto b
	}
	gg = m3
	goto et
eu:
	m.StepsLeft = b - 1
	m6 = Fn4178(m, al)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		bf = al
		bg = aC
		bh = aD
		bi = aE
		bj = 3
		goto b
	}
	ct = m6
	goto ev
ew:
	m.StepsLeft = b - 1
	m9 = Fn7462(m, ct)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		bf = ct
		bg = aC
		bh = aD
		bi = aE
		bj = 4
		goto b
	}
	gh = m9
	goto ex
ey:
	gi = gh
	goto z
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dP
	goto aP
aQ:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	no = base.B2i32(gj&32 == 0)
	if gj&32 == 0 {
		goto ez
	}
	np = *(*int32)(unsafe.Add(a, uint32(A)))
	gk = np
eA:
	dS = no
	Q = gk
	goto aR
ez:
	gk = A
	goto eA
aS:
	if g != 0 {
		gs = dS
		goto aW
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = nr
	goto aT
aU:
	nt = m.G1
	if nt == 2 {
		goto eB
	}
	dT = d
	cv = bk
eC:
	nA = m.G1
	if nA == 2 {
		goto eD
	}
	dU = 0
eE:
	nH = m.G1
	gm = 0
	if base.B2i32(nH == gm)|base.B2i32(dU == gm) != 0 {
		goto eF
	}
	dV = cv
eG:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(dU == 1) != 0 {
		goto eH
	}
A:
	nW = m.G1
	if nW == 1 {
		i = e
		j = bk
		k = am
		l = Q
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = K
		w = J
		x = B
		y = C
		z = 8
		goto a
	}
	goto aV
eB:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 8
	nx = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = *(*int32)(unsafe.Add(a, uint32(gl)))
	nz = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	dT = ny
	cv = nz
	goto eC
B:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = gq
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dT
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = gp
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 8
	goto A
eD:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	dU = nG
	goto eE
eF:
	m.StepsLeft = b - 1
	nI = Fn3462(m, cv)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		gp = cv
		gq = 0
		goto B
	}
	dV = nI
	goto eG
eH:
	m.StepsLeft = b - 1
	nL = Fn3491(m, dT, dV)
	a = m.M
	b = m.StepsLeft
	gn = 1
	nM = m.G1
	if nM == gn {
		gp = dV
		gq = gn
		goto B
	}
	goto A
aX:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = nZ
	goto aY
aZ:
	gt = 0
	n1 = m.G1
	if n1 == 2 {
		goto eI
	}
	cx = d
	gv = gt
eJ:
	n8 = m.G1
	if n8 != 0 {
		goto eK
	}
	dW = 0
eL:
	n9 = m.G1
	oa = m.G1
	if oa == 2 {
		goto eM
	}
	gw = gt
eN:
	if base.B2i32(n9 == 0)|base.B2i32(gw == 0) != 0 {
		goto eO
	}
	dX = cx
eP:
	oj = m.G1
	if oj == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ov = m.G1
	if ov == 1 {
		i = e
		j = cw
		k = am
		l = Q
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = K
		w = J
		x = B
		y = C
		z = 9
		goto a
	}
	ae = gz
	goto a0
eR:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = 0
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 4
	or = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cx
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = dW
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 8
	gz = 0
	goto C
eI:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 8
	n5 = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(gu)))
	n7 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	cx = n6
	gv = n7
	goto eJ
eK:
	dW = gv
	goto eL
eM:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	gw = og
	goto eN
eO:
	m.StepsLeft = b - 1
	oh = Fn3462(m, cx)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto eR
	}
	dX = oh
	goto eP
eQ:
	if dX < 0 {
		dY = dW
		goto D
	}
	gx = dX & 16777215
	ok = *(*int32)(unsafe.Add(a, _consts[53]))
	if ok <= gx {
		dY = 0
		goto D
	}
	ol = *(*int32)(unsafe.Add(a, uint32(gx<<4)+uint32(_consts[54])))
	dY = ol
D:
	gz = dY
	goto C
a1:
	gA = cw + Q
	cy = base.B2i32(uint32(gA) <= uint32(Q))
	dZ = Q
	L = gA
	goto a2
a3:
	gB = ox
	goto a4
a6:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cA = base.B2i32(oz != 47)
	goto a7
a8:
	aF = af + 1
	gD = cz
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = base.B2i32(uint32(L) <= uint32(aF))
	if uint32(L) <= uint32(aF) {
		d5 = aF
		cC = gD
		d6 = oB
		T = af
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	d1 = aF + 1
	oC = base.B2i32(cB == 47)
	if cB == 47 {
		aF = d1
		gD = cB
		goto eS
	}
	gF = d1
	d3 = cB
	d4 = oC
	bl = d1 - 1
	goto bd
a9:
	m.StepsLeft = b - 1
	oE = Fn3502(m, af, L, ae)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		i = e
		j = cA
		k = cz
		l = Q
		n = d
		o = c
		p = d0
		q = af
		r = L
		s = A
		t = g
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 10
		goto a
	}
	d2 = oE
	goto ba
bb:
	gE = af
	goto bc
be:
	gG = base.B2i32(uint32(bl) < uint32(L))
	if uint32(bl) < uint32(L) {
		gC = gG
		cz = d3
		d0 = d4
		af = bl
		goto a5
	}
	gH = gG
	goto bf
bg:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	oJ = *(*int32)(unsafe.Add(a, uint32(gI+12)))
	bm = gI
	an = base.B2i32(oJ <= 0)
	goto bh
bi:
	if an != 0 {
		d7 = bm
		bo = cC
		goto m
	}
	gJ = bm + 16
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if oL&32 != 0 {
		goto eT
	}
	cD = gJ
eU:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	oN = base.B2i32(gK != 47)
	if gK != 47 {
		d7 = oN
		bo = cD
		goto m
	}
	bn = T - Q
	cE = cD
	goto bj
eT:
	oM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cD = oM
	goto eU
bk:
	m.StepsLeft = b - 1
	Fn7451(m, d, bn)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		i = e
		j = bn
		k = cE
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = A
		t = g
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 11
		goto a
	}
	goto bl
bm:
	gL = base.B2i32(T != L)
	if T != L {
		bp = gL
		cF = bo
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d8 = gL
	goto bn
bo:
	gM = 1
	m.StepsLeft = b - 1
	oT = Fn7455(m, d, 16949661, gM)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == gM {
		i = e
		j = d8
		k = bo
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = A
		t = g
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 12
		goto a
	}
	gN = oT
	goto bp
bq:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = oW
	goto br
bs:
	m.StepsLeft = b - 1
	oY = Fn3494(m, d, Y)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		i = e
		j = bp
		k = Y
		l = Q
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 13
		goto a
	}
	aG = oY
	goto bt
bu:
	if aG == 0 {
		goto eV
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	gO = o1 & 16777215
eW:
	bq = base.B2i32(gO != 2)
	goto bv
eV:
	gO = 0
	goto eW
bw:
	gP = o2
	goto bx
by:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(h == 14) != 0 {
		goto eX
	}
	br = aG
eY:
	o6 = m.G1
	o7 = m.G1
	if o7 != 0 {
		goto eZ
	}
	cG = base.B2i32(br != 2)
e0:
	if cG != 0 {
		goto e1
	}
	gQ = 1
e2:
	if gQ != 0 {
		goto e3
	}
	cH = br
e4:
	pb = m.G1
	if pb != 0 {
		goto e5
	}
	gS = 0
	if cH < gS {
		d9 = gS
		goto E
	}
	gT = cH & 16777215
	pc = *(*int32)(unsafe.Add(a, _consts[53]))
	if pc <= gT {
		d9 = 0
		goto E
	}
	pd = *(*int32)(unsafe.Add(a, uint32(gT<<4)+uint32(_consts[54])))
	d9 = pd
E:
	gU = d9
e6:
	bs = gU
	gV = cG
	goto bz
eX:
	m.StepsLeft = b - 1
	o4 = Fn3462(m, d)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		i = e
		j = aG
		k = Y
		l = bq
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 14
		goto a
	}
	br = o4
	goto eY
eZ:
	cG = bq
	goto e0
e1:
	gQ = o6
	goto e2
e3:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(h == 15) != 0 {
		goto e7
	}
	gR = br
e8:
	cH = gR
	goto e4
e7:
	m.StepsLeft = b - 1
	o9 = Fn3462(m, Y)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		i = e
		j = br
		k = Y
		l = cG
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 15
		goto a
	}
	gR = o9
	goto e8
e5:
	gU = cH
	goto e6
bA:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cI = pf
	goto bB
bC:
	m.StepsLeft = b - 1
	ph = Fn7523(m, d, cI)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		i = e
		j = bs
		k = Y
		l = cI
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 16
		goto a
	}
	cJ = ph
	goto bD
bE:
	pk = m.G1
	if pk == 2 {
		goto e9
	}
	bt = d
	bu = bs
fa:
	pr = m.G1
	if pr == 2 {
		goto fb
	}
	ea = 0
fc:
	py = m.G1
	if bu != 0 {
		goto fd
	}
	gX = 1
fe:
	if gX != 0 {
		goto ff
	}
	cK = bt
fg:
	pD = m.G1
	if pD == 0 {
		goto fh
	}
	ec = bu
fi:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(ea == 1) != 0 {
		goto fj
	}
	g1 = cK
fk:
	pI = m.G1
	if pI == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pS = m.G1
	if pS == 1 {
		i = e
		j = bs
		k = Y
		l = cJ
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 17
		goto a
	}
	ee = ed
	goto bF
e9:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 8
	po = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(gW)))
	pq = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bt = pp
	bu = pq
	goto fa
F:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = g4
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g2
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = g3
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 8
	ed = 0
	goto i
fb:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ea = px
	goto fc
fd:
	gX = py
	goto fe
ff:
	pz = m.G1
	gY = 0
	if base.B2i32(pz == gY)|base.B2i32(ea == gY) != 0 {
		goto fm
	}
	eb = bt
fn:
	pC = m.G1
	if pC == 0 {
		goto fo
	}
	cK = eb
	goto fg
fm:
	gZ = 0
	m.StepsLeft = b - 1
	pA = Fn3491(m, bt, gZ)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g2 = bt
		g3 = bu
		g4 = gZ
		goto F
	}
	eb = pA
	goto fn
fo:
	ed = eb
	goto i
fh:
	pE = *(*int32)(unsafe.Add(a, uint32(bu+68)))
	ec = pE & 16777215
	goto fi
fj:
	m.StepsLeft = b - 1
	pG = Fn3491(m, cK, ec)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	pH = m.G1
	if pH == g0 {
		g2 = cK
		g3 = ec
		g4 = g0
		goto F
	}
	g1 = pG
	goto fk
fl:
	ed = g1
	goto i
bG:
	fg = ee
	fh = Y
	fi = cJ
	F = U
	H = V
	I = W
	g = g + 1
	O = K
	J = X
	goto Z
bI:
	pV = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = pV
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3887(m, cL, 16781194, 0)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		i = cL
		j = ef
		k = eg
		l = eh
		n = d
		o = c
		p = ei
		q = ej
		r = ek
		s = A
		t = g
		u = f
		v = el
		w = em
		x = B
		y = C
		z = 18
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	p0 = *(*int32)(unsafe.Add(a, _consts[55]))
	g6 = cM + 4
	p1 = *(*int32)(unsafe.Add(a, uint32(g6)))
	ep = g6
	bA = p1
	bB = p0
	goto bO
bP:
	m.StepsLeft = b - 1
	p3 = Fn7550(m, aH)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		i = ep
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = A
		t = g
		u = f
		v = by
		w = bz
		x = B
		y = C
		z = 19
		goto a
	}
	eq = p3
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	cN = c + 16
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3887(m, bB, 16993623, cN)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		i = cN
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = A
		t = g
		u = f
		v = by
		w = bz
		x = B
		y = C
		z = 20
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	et = *(*int32)(unsafe.Add(a, uint32(cO+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	R = et
	bE = 10
	cP = base.B2i32(et == 0)
	goto bX
bY:
	if cP != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = cP
		bM = bD
		goto g
	}
	g7 = R & 3
	if g7 != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = g7
		bM = bD
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	g8 = base.B2i32(bF&31 != 5)
	if bF&31 != 5 {
		bJ = R
		bK = Z
		aL = bE
		bL = g8
		bM = bF
		goto g
	}
	bG = base.B2i32(uint32(bF&532676608) < 12582912)
	bH = g8
	bI = bF
	goto bZ
b0:
	g9 = qb
	goto b1
b2:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(h == 21) != 0 {
		goto fp
	}
	aK = bG
fq:
	qJ = m.G1
	if qJ != 0 {
		goto fr
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if qK != 1 {
		aM = R
		bN = Z
		aN = aK
		bO = bH
		bP = bI
		goto p
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+71))))
	ex = qL & 1
	if ex != 0 {
		aM = R
		bN = Z
		aN = aK
		bO = ex
		bP = bI
		goto p
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aI)))
	hl = ex
	hm = qM
fs:
	hn = hm
	ho = aK
	hp = hl
	goto b3
fp:
	ha = 0
	qd = m.G1
	if qd == 2 {
		goto ft
	}
	cQ = R
	eu = ha
fu:
	qk = m.G1
	if qk == 2 {
		goto fv
	}
	hc = ha
fw:
	qr = m.G1
	qs = m.G1
	if qs != 0 {
		goto fx
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hd = 127
	he = int32(uint32(qt)>>22) & hd
	ev = he
	hf = base.B2i32(he != hd)
fy:
	if hf != 0 {
		goto fz
	}
	hg = 1
fA:
	ew = 0
	qu = m.G1
	if base.B2i32(qu == ew)|base.B2i32(hc == ew) != 0 {
		goto fB
	}
	hh = ew
fC:
	if hh != 0 {
		goto fD
	}
	hi = ev
fE:
	qx = m.G1
	if qx == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qI = m.G1
	if qI == 1 {
		i = aI
		j = R
		k = bC
		l = ao
		n = Z
		o = c
		p = bG
		q = ap
		r = aJ
		s = bH
		t = bI
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 21
		goto a
	}
	aK = hk
	goto fq
ft:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 8
	qh = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(hb)))
	qj = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	cQ = qi
	eu = qj
	goto fu
fG:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = 0
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = ev
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 8
	hk = 0
	goto G
fv:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hc = qq
	goto fw
fx:
	ev = eu
	hf = eu
	goto fy
fz:
	hg = qr
	goto fA
fB:
	hh = hg
	goto fC
fD:
	m.StepsLeft = b - 1
	qv = Fn3462(m, cQ)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto fG
	}
	hi = qv
	goto fE
fF:
	m.StepsLeft = b - 1
	qy = Fn3469(m, hi)
	a = m.M
	b = m.StepsLeft
	hk = qy
	goto G
fr:
	hl = bH
	hm = Z
	goto fs
b4:
	hq = R + 12
	qO = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = hq
	hs = qO
	goto b5
b6:
	e = aI
	eQ = bJ
	ab = bC + 1
	au = ao
	ah = bK
	eR = aL
	av = aL + ap
	aO = aJ + 4
	bT = bL
	aP = bM
	aQ = aq
	aR = ar
	aS = as
	aT = at
	goto Q
b7:
	qR = *(*int32)(unsafe.Add(a, _consts[55]))
	ht = aN + 4
	qS = *(*int32)(unsafe.Add(a, uint32(ht)))
	ey = ht
	bQ = qS
	bR = qR
	goto b8
b9:
	m.StepsLeft = b - 1
	qU = Fn7550(m, aM)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		i = ey
		j = aM
		k = bQ
		l = ao
		n = bN
		o = c
		p = aN
		q = ap
		r = bR
		s = bO
		t = bP
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 22
		goto a
	}
	cR = qU
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn3887(m, bR, 16993623, c)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		i = cR
		j = aM
		k = bQ
		l = ao
		n = bN
		o = c
		p = aN
		q = ap
		r = bR
		s = bO
		t = bP
		u = f
		v = aq
		w = ar
		x = as
		y = at
		z = 23
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	cS = 0
	q1 = m.G1
	if q1 == 2 {
		goto fH
	}
	cT = cS
	eC = cS
	hJ = cS
fI:
	q9 = m.G1
	if q9 == 2 {
		goto fJ
	}
	hK = cS
fK:
	rg = m.G1
	if rg == 0 {
		goto fL
	}
	eD = hJ
fM:
	ri = m.G1
	hL = 0
	if base.B2i32(ri == hL)|base.B2i32(hK == hL) != 0 {
		goto fN
	}
	hN = cT
fO:
	rl = m.G1
	if rl == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	rv = m.G1
	if rv == 1 {
		i = hu
		j = hv
		k = hw
		l = hx
		n = ez
		o = eA
		p = hz
		q = hA
		r = hB
		s = hC
		t = hD
		u = hE
		v = hF
		w = hG
		x = hH
		y = hI
		z = 24
		goto a
	}
	hP = hO
	goto ci
fH:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 12
	q5 = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	q7 = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	cT = q6
	eC = q7
	hJ = q8
	goto fI
fQ:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = hM
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 4
	rr = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = cT
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = eD
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 12
	hO = 0
	goto H
fJ:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hK = rf
	goto fK
fL:
	rh = *(*int32)(unsafe.Add(a, _consts[49]))
	eD = rh
	goto fM
fN:
	hM = 0
	m.StepsLeft = b - 1
	rj = Fn7442(m, eD, cT, eC, hM)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		goto fQ
	}
	hN = rj
	goto fO
fP:
	hO = hN
	goto H
ck:
	m.G0 = hR + 32
	m.StepsLeft = b
	return hQ
}
func Fn4556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cZ, c0, c1, c2, c3, D, c4, c5, c6, c7, c8, c9, da, c, d int32
	var by, bz, J, bA, o, db, dc, dd, de, df, dg, dh, e, di, dj, bB int32
	var bC, dk, ak, aU, t, dl, dm, dn, al, do, bD, bE, dp, dq, S, dr int32
	var ds, am, dt, du, an, dv, bF, dw, ao, dx, bG, dy, dz, aV, dA, dB int32
	var ap, dC, aq, dD, dE, dF, dG, dH, dI, bH, dJ, w, dK, dL, dM, dN int32
	var dO, dP, dQ, bI, dR, bJ, dS, dT, bK, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, bL, d5, d6, d7, ar, d8, as, d9, ea, bM, bN, aW int32
	var bO, bP, bQ, bR, bS, x, eb, aX, ec, at, T, ed, ee, au, ef, eg int32
	var eh, U, ei, bT, ej, ek, el, bU, em, ab, bV, en, bW, bX, eo, av int32
	var ac, ep, bY, aY, eq, er, es, aw, et, bZ, aZ, eu, a0, ev, ew, V int32
	var W, ex, ey, ez, eA, eB, eC, a1, E, F, eD, eE, ad, eF, eG, eH int32
	var ax, eI, b0, b1, a2, eJ, eK, eL, b2, b3, a3, eM, eN, ay, eO, az int32
	var eP, eQ, eR, eS, eT, eU, b4, eV, y, eW, eX, eY, eZ, e0, e1, e2 int32
	var b5, e3, b6, e4, e5, b7, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, b8, fh, fi, fj, aA, fk, aB, fl, fm, b9, ca, a4, cb, cc, cd int32
	var ce, cf, a5, fn, a6, p, a7, fo, fp, fq, ae, fr, X, fs, cg, ch int32
	var ci, cj, a8, ft, fu, fv, ck, a9, fw, z, fx, fy, fz, af, fA, Y int32
	var fB, cl, cm, cn, co, ba, fC, fD, fE, cp, bb, aC, fF, A, fG, fH int32
	var fI, ag, fJ, Z, fK, cq, cr, cs, ct, bc, fL, fM, fN, cu, bd, aD int32
	var fO, B, fP, fQ, fR, ah, fS, v, fT, cv, cw, cx, cy, be, fU, fV int32
	var fW, cz, bf, aE, fX, u, fY, fZ, f0, G, f1, cA, cB, cC, cD, cE int32
	var bg, f2, f3, f4, bh, f5, aa, q, r, s, f6, f7, cF, f8, aF, cG int32
	var cH, f9, ga, gb, gc, gd, ge, cI, gf, aG, aH, gg, aI, gh, gi, gj int32
	var gk, gl, cJ, gm, cK, gn, aJ, aK, gp, aL, gq, gr, gs, gt, gu, cL int32
	var gv, cM, gw, aM, aN, gx, aO, gy, gz, gA, gB, gC, cN, gD, cO, gE int32
	var aP, aQ, gF, aR, gG, gH, gI, gJ, gK, ai, gL, cP, gM, bi, bj, gN int32
	var gO, K, L, N, O, P, gP, gQ, bk, bl, bm, bn, bo, gR, bp, gS int32
	var cQ, gT, gU, f, g, h, i, j, k, gV, gW, gX, gY, gZ, g0, H int32
	var g1, g2, g3 int32
	var g4, Q, g5, bq, aj, g6, br, g7, bs, cR, cS, cT, aS, g8, bt, cU int64
	var C, I, g9, bu, n, ha, bv, hb, bw, cV, cW, cX, aT, hc, cY, bx int64
	var l int64
	_, _, _, _, _ = ga, gi, gr, gz, gH
	R = 0
	cZ = m.G1
	if cZ == 2 {
		goto u
	}
	c = l0
	d = l1
	by = R
	bz = R
	J = R
	bA = R
	o = R
	Q = 0
v:
	db = m.G1
	if db == 2 {
		goto w
	}
	e = R
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	ak = by
	aU = bz
	t = bA
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	al = aU
B:
	do = m.G1
	bD = 0
	if base.B2i32(do == bD)|base.B2i32(e == bD) != 0 {
		goto C
	}
	S = al
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	am = ak
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	an = am
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	ao = an
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
	bq = Q
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
N:
	aV = ao
	aj = bq
g:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	ap = aV
P:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	aq = ap
R:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	as = aq
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	bO = as
	bP = S
	bQ = J
	cU = aj
V:
	bR = bO
	bS = bP
	x = bQ
	C = cU
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	at = bR
	T = bS
Y:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	au = at
aa:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
	U = au
ac:
	ei = m.G1
	if U != 0 {
		goto ad
	}
	bT = 1
ae:
	if bT == 0 {
		V = U
		W = T
		goto h
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	el = m.G1
	if el == 0 {
		a1 = U
		E = T
		F = x
		I = C
		goto i
	}
	bU = U
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	av = bU
	ac = T
aj:
	ep = m.G1
	if av != 0 {
		goto ak
	}
	bY = 1
al:
	if bY != 0 {
		goto am
	}
	a0 = av
an:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	V = a0
	W = ac
h:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
ar:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
at:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
av:
	a1 = V
	E = W
	F = x
	I = C
i:
	eD = m.G1
	if eD == 0 {
		goto aw
	}
	ad = a1
ax:
	eF = m.G1
	if eF == 0 {
		goto ay
	}
	ax = ad
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	a2 = ax
aB:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
	bu = I
aD:
	eL = m.G1
	if eL == 0 {
		goto aE
	}
	b3 = a2
aF:
	a3 = b3
	n = bu
j:
	eM = m.G1
	if eM == 0 {
		goto aG
	}
	ay = a3
aH:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	az = ay
aJ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
	aB = az
aL:
	fl = m.G1
	if fl == 0 {
		goto aM
	}
	cb = aB
	cc = E
	cd = F
aN:
	ce = cb
	cf = cc
	a5 = cd
aO:
	fn = m.G1
	if fn == 0 {
		goto aP
	}
	p = ce
	a7 = cf
aQ:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 12) != 0 {
		goto aR
	}
	ae = a7
aS:
	fr = m.G1
	if fr != 0 {
		goto aT
	}
	X = base.B2i32(d != p)
aU:
	fs = m.G1
	if fs == 0 {
		goto aV
	}
	a8 = ae
aW:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
	ck = a8
aY:
	a9 = ck
k:
	fw = m.G1
	if fw != 0 {
		goto aZ
	}
	z = c + 112
a0:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 14) != 0 {
		goto a1
	}
	af = X
a2:
	fA = m.G1
	if fA != 0 {
		goto a3
	}
	Y = base.B2i32(d != z)
a4:
	fB = m.G1
	if fB == 0 {
		goto a5
	}
	ba = af
a6:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 15) != 0 {
		goto a7
	}
	cp = z
a8:
	bb = cp
	aC = ba
l:
	fF = m.G1
	if fF != 0 {
		goto a9
	}
	A = c + 200
ba:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 16) != 0 {
		goto bb
	}
	ag = aC
bc:
	fJ = m.G1
	if fJ != 0 {
		goto bd
	}
	Z = base.B2i32(d != A)
be:
	fK = m.G1
	if fK == 0 {
		goto bf
	}
	bc = ag
bg:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(e == 17) != 0 {
		goto bh
	}
	cu = A
bi:
	bd = cu
	aD = bc
m:
	fO = m.G1
	if fO != 0 {
		goto bj
	}
	B = c + 288
bk:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 18) != 0 {
		goto bl
	}
	ah = aD
bm:
	fS = m.G1
	if fS != 0 {
		goto bn
	}
	v = base.B2i32(d != B)
bo:
	fT = m.G1
	if fT == 0 {
		goto bp
	}
	be = ah
bq:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 19) != 0 {
		goto br
	}
	cz = B
bs:
	bf = cz
	aE = be
n:
	fX = m.G1
	if fX != 0 {
		goto bt
	}
	u = c + 376
bu:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 20) != 0 {
		goto bv
	}
	G = aE
bw:
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	bg = d
by:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 21) != 0 {
		goto bz
	}
	bh = bg
bA:
	f5 = m.G1
	if f5 == 0 {
		K = bh
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	aa = bh
	q = u
	r = G
	s = v
c:
	f6 = m.G1
	f7 = m.G1
	if f7 != 0 {
		goto bB
	}
	cF = c + 88
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	aF = cF
	cG = base.B2i32(f8 == 0)
bC:
	if cG != 0 {
		goto bD
	}
	cH = 1
bE:
	if cH != 0 {
		goto o
	}
bF:
	ge = m.G1
	if ge == 0 {
		goto bG
	}
	aG = aF
	aH = p
bH:
	gg = m.G1
	if gg == 0 {
		goto bI
	}
	aI = aH
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 23) != 0 {
		goto bJ
	}
bK:
	gk = m.G1
	if gk == 0 {
		goto bL
	}
bM:
	cJ = aI
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	aJ = aG
	aK = cJ
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	aL = aK
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 24) != 0 {
		goto bR
	}
bS:
	gt = m.G1
	if gt == 0 {
		goto bT
	}
bU:
	cL = aL
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aM = aJ
	aN = cL
bX:
	gx = m.G1
	if gx == 0 {
		goto bY
	}
	aO = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 25) != 0 {
		goto bZ
	}
b0:
	gB = m.G1
	if gB == 0 {
		goto b1
	}
b2:
	cN = aO
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	aP = aM
	aQ = cN
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	aR = aQ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 26) != 0 {
		goto b7
	}
b8:
	gJ = m.G1
	if gJ == 0 {
		goto b9
	}
ca:
	ai = aR
cb:
	gL = m.G1
	if gL == 0 {
		goto cc
	}
	bj = aP
cd:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 27) != 0 {
		goto ce
	}
cf:
	K = bj
	L = ai
	N = q
	O = r
	P = s
b:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 28) != 0 {
		goto cg
	}
ch:
	bk = K
	bl = L
	bm = N
	bn = O
	bo = P
	bx = n
t:
	gR = m.G1
	if gR != 0 {
		goto ci
	}
	bp = t + 12
cj:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 29) != 0 {
		goto ck
	}
f:
	gU = m.G1
	if gU == 0 {
		goto cl
	}
cm:
	m.StepsLeft = b
	return
u:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	g4 = *(*int64)(unsafe.Add(a, uint32(D)+28))
	da = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = c4
	d = da
	by = c5
	bz = c6
	J = c7
	bA = c8
	o = c9
	Q = g4
	goto v
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = k
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = l
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 36
	m.StepsLeft = b
	return
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	e = dh
	goto x
y:
	dj = m.G0
	bB = dj - 48
	m.G0 = bB
	bC = c + 1400
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ak = bC
	aU = dk
	t = bB
	goto z
A:
	if aU == 0 {
		goto cn
	}
co:
	al = t + 12
	goto B
cn:
	dm = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if dm != 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if dn == 0 {
		goto f
	}
	goto co
C:
	bE = 1
	m.StepsLeft = b - 1
	dp = Fn4558(m, c, bE, al)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bE {
		f = d
		g = ak
		h = al
		i = J
		j = o
		l = Q
		k = 0
		goto a
	}
	S = dp
	goto D
E:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	am = base.B2i32(ds != 1)
	goto F
G:
	if am != 0 {
		a1 = am
		E = S
		F = J
		I = Q
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+560)))
	an = base.B2i32(du == 0)
	goto H
I:
	if an != 0 {
		aV = an
		aj = Q
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+572)))
	dw = base.B2i32(bF == 0)
	if bF == 0 {
		aV = dw
		aj = Q
		goto g
	}
	ao = c + 696
	goto J
K:
	m.StepsLeft = b - 1
	g5 = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dy = m.G1
	if dy == bG {
		f = d
		g = ao
		h = S
		i = J
		j = o
		l = Q
		k = bG
		goto a
	}
	bq = g5
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(ao))) = bq
	goto N
O:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ap = base.B2i32(dB&64 == 0)
	goto P
Q:
	if ap != 0 {
		bR = ap
		bS = S
		x = J
		C = aj
		goto W
	}
	aq = t + 16
	goto R
S:
	dE = m.G1
	if dE == 2 {
		goto cp
	}
	w = aq
	br = 0
cq:
	dK = m.G1
	if dK == 2 {
		goto cr
	}
	bI = 0
cs:
	dR = m.G1
	if dR != 0 {
		goto ct
	}
	bJ = 0
cu:
	dS = m.G1
	if dS == 0 {
		goto cv
	}
cw:
	dT = m.G1
	bK = 0
	if base.B2i32(dT == bK)|base.B2i32(bI == bK) != 0 {
		goto cx
	}
	bs = br
cy:
	dV = m.G1
	if dV == 0 {
		goto cz
	}
cA:
	dX = m.G1
	if dX == 0 {
		goto cB
	}
cC:
	dY = m.G1
	if dY == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d8 = m.G1
	if d8 == 1 {
		f = d
		g = aq
		h = S
		i = J
		j = o
		l = aj
		k = 2
		goto a
	}
	as = ar
	goto T
cp:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	g6 = *(*int64)(unsafe.Add(a, uint32(bH)+4))
	w = dJ
	br = g6
	goto cq
cE:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = w
	*(*int64)(unsafe.Add(a, uint32(bL)+4)) = br
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	ar = 0
	goto d
cr:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bI = dQ
	goto cs
ct:
	bJ = 1
	goto cu
cv:
	switch bJ {
	case 0:
	case 1:
		goto cA
	default:
		goto cC
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	g7 = Fn9561(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto cE
	}
	bs = g7
	goto cy
cz:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cR
	cS = 1000000000
	cT = base.I64_div_u_s(bs, cS)
	*(*int64)(unsafe.Add(a, uint32(w))) = cT
	dW = base.I32_div_u_s(base.I32_wrap_i64(bs-cT*cS), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(dW)
	ar = 0
	goto d
cB:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(w))) = aS
	ar = 0
	goto d
cD:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	ar = -1
	goto d
U:
	ea = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g8 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if as != 0 {
		goto cF
	}
	bt = g8
cG:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = bt
	bM = c + 736
	bN = ea * 1000
	if as != 0 {
		goto cH
	}
	aW = bN
cI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = aW
	bO = aW
	bP = bN
	bQ = bM
	cU = bt
	goto V
cF:
	bt = 0
	goto cG
cH:
	aW = 0
	goto cI
X:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = aX
	ec = *(*int32)(unsafe.Add(a, uint32(d+52)))
	at = base.B2i32(ec == 0)
	T = aX
	goto Y
Z:
	if at != 0 {
		bU = at
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+1324)))
	au = ee
	goto aa
ab:
	m.StepsLeft = b - 1
	eg = Fn4559(m, c, au)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		f = d
		g = au
		h = T
		i = x
		j = o
		l = C
		k = 3
		goto a
	}
	U = eg
	goto ac
ad:
	bT = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = d
		g = U
		h = T
		i = x
		j = o
		l = C
		k = 4
		goto a
	}
	goto ag
ai:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+364))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+276))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+188))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ab
	bV = d + 12
	en = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = 1
	bX = en + bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	av = base.B2i32(eo != bW)
	ac = bX
	goto aj
ak:
	bY = ep
	goto al
am:
	aY = av
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 5) != 0 {
		goto cK
	}
	aw = aY
cL:
	et = m.G1
	if et == 0 {
		goto cM
	}
	aZ = aw
cN:
	eu = m.G1
	if eu == 0 {
		V = aZ
		W = ac
		goto h
	}
	a0 = aZ
	goto an
cK:
	m.StepsLeft = b - 1
	er = Fn4559(m, c, 2147483647)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = d
		g = aY
		h = ac
		i = x
		j = o
		l = C
		k = 5
		goto a
	}
	aw = er
	goto cL
cM:
	bZ = base.B2i32(aw == 0)
	if aw == 0 {
		aY = bZ
		goto cJ
	}
	aZ = bZ
	goto cN
ao:
	m.StepsLeft = b - 1
	Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = d
		g = a0
		h = ac
		i = x
		j = o
		l = C
		k = 6
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4562(m, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 7
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 8
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4563(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 9
		goto a
	}
	goto av
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(d+52)))
	ad = eE
	goto ax
ay:
	if ad != 0 {
		bk = d
		bl = ad
		bm = E
		bn = F
		bo = o
		bx = I
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if eG == 0 {
		bk = d
		bl = ad
		bm = E
		bn = F
		bo = o
		bx = I
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+560)))
	ax = base.B2i32(eH == 0)
	goto az
aA:
	if ax != 0 {
		a3 = ax
		n = I
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		a3 = b1
		n = I
		goto j
	}
	a2 = b1
	goto aB
aC:
	m.StepsLeft = b - 1
	g9 = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		f = d
		g = a2
		h = E
		i = F
		j = o
		l = I
		k = 10
		goto a
	}
	bu = g9
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	b2 = c + 704
	*(*int64)(unsafe.Add(a, uint32(b2))) = bu
	b3 = b2
	goto aF
aG:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ay = base.B2i32(eN&64 == 0)
	goto aH
aI:
	if ay != 0 {
		ce = ay
		cf = E
		a5 = F
		goto aO
	}
	az = t + 16
	goto aJ
aK:
	eQ = m.G1
	if eQ == 2 {
		goto cO
	}
	y = az
	bv = 0
cP:
	eW = m.G1
	if eW == 2 {
		goto cQ
	}
	b5 = 0
cR:
	e3 = m.G1
	if e3 != 0 {
		goto cS
	}
	b6 = 0
cT:
	e4 = m.G1
	if e4 == 0 {
		goto cU
	}
cV:
	e5 = m.G1
	b7 = 0
	if base.B2i32(e5 == b7)|base.B2i32(b5 == b7) != 0 {
		goto cW
	}
	bw = bv
cX:
	e7 = m.G1
	if e7 == 0 {
		goto cY
	}
cZ:
	e9 = m.G1
	if e9 == 0 {
		goto c0
	}
c1:
	fa = m.G1
	if fa == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fk = m.G1
	if fk == 1 {
		f = d
		g = az
		h = E
		i = F
		j = o
		l = n
		k = 11
		goto a
	}
	aB = aA
	goto aL
cO:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(b4)))
	ha = *(*int64)(unsafe.Add(a, uint32(b4)+4))
	y = eV
	bv = ha
	goto cP
c3:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = y
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = bv
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	aA = 0
	goto e
cQ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b5 = e2
	goto cR
cS:
	b6 = 1
	goto cT
cU:
	switch b6 {
	case 0:
	case 1:
		goto cZ
	default:
		goto c1
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	hb = Fn9561(m)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto c3
	}
	bw = hb
	goto cX
cY:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cV
	cW = 1000000000
	cX = base.I64_div_u_s(bw, cW)
	*(*int64)(unsafe.Add(a, uint32(y))) = cX
	e8 = base.I32_div_u_s(base.I32_wrap_i64(bw-cX*cW), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(e8)
	aA = 0
	goto e
c0:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(y))) = aT
	aA = 0
	goto e
c2:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	aA = -1
	goto e
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	hc = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aB != 0 {
		goto c4
	}
	cY = hc
c5:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = cY
	b9 = c + 760
	ca = fm * 1000
	if aB != 0 {
		goto c6
	}
	a4 = ca
c7:
	*(*int32)(unsafe.Add(a, uint32(b9))) = a4
	cb = a4
	cc = ca
	cd = b9
	goto aN
c4:
	cY = 0
	goto c5
c6:
	a4 = 0
	goto c7
aP:
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = a6
	p = c + 24
	a7 = a6
	goto aQ
aR:
	m.StepsLeft = b - 1
	fp = Fn4564(m, c, p)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = d
		g = p
		h = a7
		i = a5
		j = o
		l = n
		k = 12
		goto a
	}
	ae = fp
	goto aS
aT:
	X = a5
	goto aU
aV:
	if X != 0 {
		a9 = ae
		goto k
	}
	if ae != 0 {
		a9 = ae
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cg == 0 {
		goto c8
	}
	cj = cg
c9:
	a8 = cj
	goto aW
c8:
	ch = *(*int32)(unsafe.Add(a, uint32(c+548)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		aa = d
		q = ci
		r = X
		s = o
		goto c
	}
	cj = ci
	goto c9
aX:
	m.StepsLeft = b - 1
	fu = Fn4557(m, c, p)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		f = d
		g = p
		h = a8
		i = X
		j = o
		l = n
		k = 13
		goto a
	}
	ck = fu
	goto aY
aZ:
	z = a9
	goto a0
a1:
	m.StepsLeft = b - 1
	fy = Fn4564(m, c, z)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = d
		g = p
		h = z
		i = X
		j = o
		l = n
		k = 14
		goto a
	}
	af = fy
	goto a2
a3:
	Y = o
	goto a4
a5:
	if Y != 0 {
		bb = z
		aC = af
		goto l
	}
	if af != 0 {
		bb = z
		aC = af
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cl == 0 {
		goto da
	}
	co = cl
db:
	ba = co
	goto a6
da:
	cm = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cn = base.B2i32(cm == 0)
	if cm == 0 {
		aa = d
		q = z
		r = cn
		s = Y
		goto c
	}
	co = cn
	goto db
a7:
	m.StepsLeft = b - 1
	fD = Fn4557(m, c, z)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = d
		g = p
		h = z
		i = ba
		j = Y
		l = n
		k = 15
		goto a
	}
	cp = fD
	goto a8
a9:
	A = bb
	goto ba
bb:
	m.StepsLeft = b - 1
	fH = Fn4564(m, c, A)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		f = d
		g = p
		h = A
		i = aC
		j = Y
		l = n
		k = 16
		goto a
	}
	ag = fH
	goto bc
bd:
	Z = Y
	goto be
bf:
	if Z != 0 {
		bd = A
		aD = ag
		goto m
	}
	if ag != 0 {
		bd = A
		aD = ag
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cq == 0 {
		goto dc
	}
	ct = cq
dd:
	bc = ct
	goto bg
dc:
	cr = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		aa = d
		q = A
		r = cs
		s = Z
		goto c
	}
	ct = cs
	goto dd
bh:
	m.StepsLeft = b - 1
	fM = Fn4557(m, c, A)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = d
		g = p
		h = A
		i = bc
		j = Z
		l = n
		k = 17
		goto a
	}
	cu = fM
	goto bi
bj:
	B = bd
	goto bk
bl:
	m.StepsLeft = b - 1
	fQ = Fn4564(m, c, B)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = p
		h = B
		i = aD
		j = Z
		l = n
		k = 18
		goto a
	}
	ah = fQ
	goto bm
bn:
	v = Z
	goto bo
bp:
	if v != 0 {
		bf = B
		aE = ah
		goto n
	}
	if ah != 0 {
		bf = B
		aE = ah
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cv == 0 {
		goto de
	}
	cy = cv
df:
	be = cy
	goto bq
de:
	cw = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cx = base.B2i32(cw == 0)
	if cw == 0 {
		aa = d
		q = B
		r = cx
		s = v
		goto c
	}
	cy = cx
	goto df
br:
	m.StepsLeft = b - 1
	fV = Fn4557(m, c, B)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = d
		g = p
		h = B
		i = be
		j = v
		l = n
		k = 19
		goto a
	}
	cz = fV
	goto bs
bt:
	u = bf
	goto bu
bv:
	m.StepsLeft = b - 1
	fZ = Fn4564(m, c, u)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = d
		g = p
		h = u
		i = aE
		j = v
		l = n
		k = 20
		goto a
	}
	G = fZ
	goto bw
bx:
	cA = base.B2i32(d != u)
	if d != u {
		K = cA
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	if G != 0 {
		K = cA
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cB == 0 {
		goto dg
	}
	cE = cB
dh:
	bg = cE
	goto by
dg:
	cC = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cD = base.B2i32(cC == 0)
	if cC == 0 {
		aa = cD
		q = u
		r = G
		s = v
		goto c
	}
	cE = cD
	goto dh
bz:
	m.StepsLeft = b - 1
	f3 = Fn4557(m, c, u)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = bg
		g = p
		h = u
		i = G
		j = v
		l = n
		k = 21
		goto a
	}
	bh = f3
	goto bA
bB:
	aF = aa
	cG = q
	goto bC
bD:
	cH = f6
	goto bE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 22) != 0 {
		goto di
	}
dj:
	gc = m.G1
	if gc == 0 {
		goto dk
	}
dl:
	goto bF
di:
	m.StepsLeft = b - 1
	ga = Fn4564(m, c, p)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = aF
		g = p
		h = q
		i = r
		j = s
		l = n
		k = 22
		goto a
	}
	goto dj
dk:
	gd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gd != 0 {
		goto o
	}
	goto dl
bG:
	cI = c + 176
	gf = *(*int32)(unsafe.Add(a, uint32(cI)))
	aG = cI
	aH = base.B2i32(gf == 0)
	goto bH
bI:
	if aH != 0 {
		cJ = aH
		goto bN
	}
	aI = c + 112
	goto p
bJ:
	m.StepsLeft = b - 1
	gi = Fn4564(m, c, aI)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = aG
		g = aI
		h = q
		i = r
		j = s
		l = n
		k = 23
		goto a
	}
	goto bK
bL:
	gl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gl != 0 {
		goto p
	}
	goto bM
bO:
	cK = c + 264
	gn = *(*int32)(unsafe.Add(a, uint32(cK)))
	aJ = cK
	aK = base.B2i32(gn == 0)
	goto bP
bQ:
	if aK != 0 {
		cL = aK
		goto bV
	}
	aL = c + 200
	goto q
bR:
	m.StepsLeft = b - 1
	gr = Fn4564(m, c, aL)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = aJ
		g = aL
		h = q
		i = r
		j = s
		l = n
		k = 24
		goto a
	}
	goto bS
bT:
	gu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gu != 0 {
		goto q
	}
	goto bU
bW:
	cM = c + 352
	gw = *(*int32)(unsafe.Add(a, uint32(cM)))
	aM = cM
	aN = base.B2i32(gw == 0)
	goto bX
bY:
	if aN != 0 {
		cN = aN
		goto b3
	}
	aO = c + 288
	goto r
bZ:
	m.StepsLeft = b - 1
	gz = Fn4564(m, c, aO)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		f = aM
		g = aO
		h = q
		i = r
		j = s
		l = n
		k = 25
		goto a
	}
	goto b0
b1:
	gC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if gC != 0 {
		goto r
	}
	goto b2
b4:
	cO = c + 440
	gE = *(*int32)(unsafe.Add(a, uint32(cO)))
	aP = cO
	aQ = base.B2i32(gE == 0)
	goto b5
b6:
	if aQ != 0 {
		ai = aQ
		goto cb
	}
	aR = c + 376
	goto s
b7:
	m.StepsLeft = b - 1
	gH = Fn4564(m, c, aR)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		f = aP
		g = aR
		h = q
		i = r
		j = s
		l = n
		k = 26
		goto a
	}
	goto b8
b9:
	gK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if gK != 0 {
		goto s
	}
	goto ca
cc:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	gM = base.B2i32(cP&3 == 0)
	if cP&3 == 0 {
		K = gM
		L = ai
		N = q
		O = r
		P = s
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if bi != 0 {
		K = bi
		L = ai
		N = q
		O = r
		P = s
		goto b
	}
	bj = bi
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		f = bj
		g = ai
		h = q
		i = r
		j = s
		l = n
		k = 27
		goto a
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		f = K
		g = L
		h = N
		i = O
		j = P
		l = n
		k = 28
		goto a
	}
	goto ch
ci:
	bp = bk
	goto cj
ck:
	cQ = 1
	m.StepsLeft = b - 1
	Fn4382(m, c, cQ, bp)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == cQ {
		f = bp
		g = bl
		h = bm
		i = bn
		j = bo
		l = bx
		k = 29
		goto a
	}
	goto f
cl:
	m.G0 = t + 48
	goto cm
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d2, d3, d4, d5, d6, E, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var A, F, d, P, cA, cB, aR, cC, V, eg, eh, ei, ej, ek, el, em int32
	var f, en, eo, cD, cE, W, bg, e, ep, w, eq, cF, er, G, es, et int32
	var cG, cH, cI, cJ, eu, bh, aS, aT, ai, aj, ev, ew, cK, ex, ey, cL int32
	var ak, ez, bi, eA, eB, aU, bj, eC, cM, eD, eE, X, Y, Z, aa, ab int32
	var eF, cN, cO, s, r, cP, al, cQ, t, u, eG, cR, aV, c, eH, eI int32
	var cS, cT, cU, cV, eJ, bk, am, eK, cW, eL, cX, eM, eN, bl, eO, an int32
	var eP, eQ, cY, aW, Q, eR, eS, ao, eT, cZ, eU, eV, eW, bm, eX, ap int32
	var eY, eZ, bn, e0, e1, aq, e2, c0, e3, e4, e5, bo, e6, ar, e7, e8 int32
	var bp, c1, e9, bq, as, fa, c2, fb, c3, fc, fd, br, fe, at, ff, fg int32
	var bs, c4, fh, fi, au, ac, fj, c5, fk, fl, fm, bt, fn, av, fo, fp int32
	var bu, fq, fr, aw, fs, c6, ft, fu, fv, bv, fw, ax, fx, fy, bw, c7 int32
	var fz, bx, ay, fA, c8, fB, fC, fD, by, fE, az, fF, fG, bz, c9, fH int32
	var fI, aA, ad, fJ, da, fK, fL, fM, bA, fN, aB, fO, fP, bB, fQ, fR int32
	var aC, fS, db, fT, fU, fV, bC, fW, aD, fX, fY, bD, dc, dd, B, x int32
	var fZ, ae, af, f0, aX, f1, de, f2, f3, f4, f5, f6, bE, f7, f8, f9 int32
	var aY, bF, df, ga, gb, gc, gd, ge, gf, gg, dg, gh, gi, dh, ag, gj int32
	var di, dj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bG, gv, gw, gx int32
	var gy, gz, dk, bH, bI, aE, aF, gA, dl, bJ, dm, dn, gB, do, bK, dp int32
	var dq, dr, ds, dt, du, bL, bM, aG, bN, bO, bP, gC, dv, dw, C, aZ int32
	var v, y, H, a0, z, gD, bQ, bR, a1, ah, gE, dx, gF, gG, gH, R int32
	var gI, dy, gJ, aH, dz, dA, bS, dB, K, bT, S, L, D, N, T, gK int32
	var a2, gL, gM, bU, gN, gO, gP, gQ, gR, bV, gS, gT, gU, aI, dC, dD int32
	var gV, gW, gX, gY, gZ, g0, g1, dE, g2, dF, g3, a3, a4, g4, dG, bW int32
	var g5, g6, U, g7, bX, dH, g8, dI, dJ, g9, ha, hb, hc, hd, he, bY int32
	var hf, hg, hh, dK, hi, dL, dM, a5, hj, hk, hl, I, hm, dN, hn, ho int32
	var hp, hq, dO, bZ, hr, b0, dP, dQ, dR, a6, a7, a8, a9, ba, bb, aJ int32
	var hs, dS, b1, b2, b3, bc, b4, b5, ht, hu, bd, hv, hw, hx, dT, b6 int32
	var b7, b8, b9, ca, cb, hy, hz, be, hA, hB, hC, aK, aL, aM, aN, aO int32
	var aP, aQ, hD, hE, hF, dU, cc, cd, ce, cf, cg, ch, ci, cj, ck, hG int32
	var hH, bf, hI, hJ, hK, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, hL int32
	var cv, hM, hN, hO, hP, hQ, dV, hR, hS, dW, dX, hT, hU, hV, hW, hX int32
	var hY, hZ, dY, h0, h1, cw, dZ, cx, cy, h2, d0, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, d1, ib, ic, id, ie, ig, ih, cz, ii, ij, ik, g, h int32
	var i, j, k, l, n, o, p, q, il, im, in, io, ip, iq, J, ir int32
	var is, it int32
	var iu int64
	O = 0
	d2 = m.G1
	if d2 == 2 {
		goto m
	}
	A = l0
	F = l1
	d = l2
	P = O
	cA = O
	cB = O
	aR = O
	cC = O
	V = O
n:
	eg = m.G1
	if eg == 2 {
		goto o
	}
	f = O
p:
	en = m.G1
	if en == 0 {
		goto q
	}
	W = cA
	bg = cB
	e = cC
r:
	ep = m.G1
	if ep == 0 {
		goto s
	}
	aS = A
	aT = W
	ai = bg
	aj = aR
t:
	ev = m.G1
	if ev|aS == 0 {
		ak = ai >> 1
		goto u
	}
	ew = m.G1
	cK = 0
	if base.B2i32(ew == cK)|base.B2i32(f == cK) != 0 {
		goto v
	}
	cL = ai
w:
	ak = cL
u:
	ez = m.G1
	if ez == 0 {
		goto x
	}
	aU = aS
	bj = P
y:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
	X = aU
	Y = bj
	Z = aT
	aa = ak
	ab = aj
c:
	eF = m.G1
	if eF == 0 {
		goto C
	}
	cN = ab
	cO = V
D:
	s = X
	r = F
	cP = Y
	al = Z
	cQ = aa
	t = cN
	u = cO
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto F
	}
	aV = cP
	c = cQ
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	bk = aV
	am = al
I:
	eK = m.G1
	if am != 0 {
		goto J
	}
	cW = 1
K:
	if cW != 0 {
		goto L
	}
	an = am
M:
	eP = m.G1
	if eP == 0 {
		goto N
	}
	aW = bk
	Q = an
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ao = aW
Q:
	eT = m.G1
	if ao != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	ap = ao
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	aq = ap
W:
	e2 = m.G1
	if aq != 0 {
		goto X
	}
	c0 = 1
Y:
	if c0 != 0 {
		goto Z
	}
	ar = aq
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	bq = ar
	as = Q
ac:
	fa = m.G1
	if as != 0 {
		goto ad
	}
	c2 = 1
ae:
	if c2 != 0 {
		goto af
	}
	at = as
ag:
	ff = m.G1
	if ff == 0 {
		goto ah
	}
	au = bq
	ac = at
ai:
	fj = m.G1
	if au != 0 {
		goto aj
	}
	c5 = 1
ak:
	if c5 != 0 {
		goto al
	}
	av = au
am:
	fo = m.G1
	if fo == 0 {
		goto an
	}
	aw = av
ao:
	fs = m.G1
	if aw != 0 {
		goto ap
	}
	c6 = 1
aq:
	if c6 != 0 {
		goto ar
	}
	ax = aw
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	bx = ax
	ay = ac
au:
	fA = m.G1
	if ay != 0 {
		goto av
	}
	c8 = 1
aw:
	if c8 != 0 {
		goto ax
	}
	az = ay
ay:
	fF = m.G1
	if fF == 0 {
		goto az
	}
	aA = bx
	ad = az
aA:
	fJ = m.G1
	if aA != 0 {
		goto aB
	}
	da = 1
aC:
	if da != 0 {
		goto aD
	}
	aB = aA
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	aC = aB
aG:
	fS = m.G1
	if aC != 0 {
		goto aH
	}
	db = 1
aI:
	if db != 0 {
		goto aJ
	}
	aD = aC
aK:
	fX = m.G1
	if fX == 0 {
		goto aL
	}
	dd = aD
aM:
	B = dd
	x = ad
b:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	ae = B
	af = x
d:
	f0 = m.G1
	if f0 == 0 {
		goto aO
	}
	aX = t
aP:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 11) != 0 {
		goto aQ
	}
aR:
	gz = m.G1
	if gz != 0 {
		goto aS
	}
	dk = c
aT:
	bH = ae
	bI = af
	aE = dk
	aF = u
aU:
	gA = m.G1
	if gA == 0 {
		goto aV
	}
	dm = s
	dn = r
aW:
	gB = m.G1
	if gB != 0 {
		goto aX
	}
	if aE == 10 {
		goto aY
	}
	do = aE
aZ:
	bK = 1
	if uint32(aF) <= uint32(bK) {
		goto a0
	}
	dp = aF
a1:
	dq = bK
	dr = do
	ds = dp
	dt = 0
a2:
	du = dn
	bL = dq
	bM = dr
	aG = ds
	bN = aE
	bO = aF
	bP = dt
a3:
	gC = m.G1
	if gC == 0 {
		goto a4
	}
	dw = du
a5:
	C = bP
	aZ = dw
	v = bL
	y = bM
	H = aG
	a0 = bN
	z = bO
a6:
	gD = m.G1
	if gD == 0 {
		goto a7
	}
	a1 = aZ
	ah = a0
a8:
	gE = m.G1
	if a1 != 0 {
		goto a9
	}
	dx = 1
ba:
	if dx != 0 {
		goto bb
	}
bc:
	gH = m.G1
	if gH == 0 {
		goto bd
	}
	K = C
	bT = a1
	S = v
	L = y
	D = H
	N = ah
	T = z
h:
	gK = m.G1
	if gK != 0 {
		goto be
	}
	a2 = base.B2i32(1073741823 < uint32(D))
bf:
	gL = m.G1
	if a2|gL != 0 {
		goto bg
	}
	dM = 1
	a5 = D<<(uint(dM)%32) | dM
bh:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	I = a5
bj:
	hm = m.G1
	if hm != 0 {
		goto bk
	}
	if I&-3 == 0 {
		a6 = K
		a7 = I
		a8 = S
		a9 = L
		ba = N
		bb = T
		aJ = 2
		goto e
	}
	dN = base.B2i32(I&1 == 0)
bl:
	hn = m.G1
	if dN|hn != 0 {
		goto bm
	}
	bZ = I >> 1
bn:
	hr = m.G1
	if hr != 0 {
		goto bo
	}
	if K != 0 {
		goto bp
	}
	b0 = d
bq:
	if bZ&D != 0 {
		goto br
	}
	dP = 0
bs:
	dQ = b0
	dR = dP
bt:
	a6 = dQ
	a7 = I
	a8 = S
	a9 = bZ
	ba = N
	bb = T
	aJ = dR
e:
	hs = m.G1
	if hs == 0 {
		goto bu
	}
	dS = a6
	b1 = a7
	b2 = a8
	b3 = a9
	bc = aJ
	b4 = ba
	b5 = bb
bv:
	ht = m.G1
	if ht == 0 {
		goto bw
	}
	bd = dS
bx:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 16) != 0 {
		goto by
	}
bz:
	hx = m.G1
	if hx == 0 {
		goto bA
	}
	dT = bd
	b6 = b1
	b7 = b2
	b8 = b3
	b9 = bc
	ca = b4
	cb = b5
bB:
	hy = m.G1
	if hy == 0 {
		goto bC
	}
	be = dT
bD:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 17) != 0 {
		goto bE
	}
bF:
	hC = m.G1
	if hC == 0 {
		goto bG
	}
	aK = be
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
f:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 18) != 0 {
		goto bH
	}
bI:
	hF = m.G1
	if hF == 0 {
		goto bJ
	}
	dU = aK
	cc = aL
	cd = d
	ce = aM
	cf = aN
	cg = aO
	ch = f
	ci = aP
	cj = e
	ck = aQ
bK:
	hG = m.G1
	if hG == 0 {
		goto bL
	}
	bf = dU
bM:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ch == 19) != 0 {
		goto bN
	}
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cl = bf
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
bQ:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(cr == 20) != 0 {
		goto bR
	}
bS:
	ig = m.G1
	if ig == 0 {
		goto bT
	}
	cz = cl
bU:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(cr == 21) != 0 {
		goto bV
	}
bW:
	ik = m.G1
	if ik == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 36
	d6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(E)+4))
	A = d7
	F = ef
	d = d8
	P = d9
	cA = eb
	cB = ea
	aR = ec
	cC = ed
	V = ee
	goto n
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = q
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 36
	m.StepsLeft = b
	return 0
o:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	f = em
	goto p
q:
	eo = m.G0
	cD = eo - 32
	m.G0 = cD
	cE = 2
	W = cE
	bg = base.B2i32(A != cE)
	e = cD
	goto r
s:
	if bg == 0 {
		goto bY
	}
	cJ = 1
	eu = base.B2i32(0 < A)
	if 0 < A {
		X = A
		Y = cJ
		Z = W
		aa = eu
		ab = aR
		goto c
	}
	C = 0
	aZ = F
	v = cJ
	y = W
	H = 1
	a0 = aR
	z = V
	goto a6
g:
	aS = base.B2i32(w&1 == 0)
	aT = G
	ai = w
	aj = bh
	goto t
bY:
	w = *(*int32)(unsafe.Add(a, uint32(F)))
	eq = base.B2i32(w&255 == 14)
	if w&255 == 14 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = eq
		goto c
	}
	if w == 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	er = base.B2i32(cF&31 == 20)
	if cF&31 == 20 {
		X = A
		Y = P
		Z = W
		aa = w
		ab = er
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	es = base.B2i32(G&255 == 14)
	if G&255 == 14 {
		X = A
		Y = P
		Z = G
		aa = w
		ab = es
		goto c
	}
	et = base.B2i32(G == 0)
	if G == 0 {
		bh = et
		goto g
	}
	cG = G & 3
	if cG != 0 {
		bh = cG
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	cI = base.B2i32(cH&31 != 20)
	if cH&31 != 20 {
		bh = cI
		goto g
	}
	X = A
	Y = P
	Z = G
	aa = w
	ab = cI
	goto c
v:
	m.StepsLeft = b - 1
	ex = Fn5792(m, ai)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		g = aS
		h = F
		i = d
		j = P
		k = aT
		l = ai
		n = aj
		o = e
		p = V
		q = 0
		goto a
	}
	cL = ex
	goto w
x:
	bi = 0
	if !(bi < ak) {
		eB = *(*int32)(unsafe.Add(a, _consts[5]))
		aU = eB
		bj = bi
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F+4)))
	du = F
	bL = bi
	bM = eA
	aG = ak
	bN = aj
	bO = V
	bP = 1
	goto a3
z:
	m.StepsLeft = b - 1
	Fn3887(m, aU, 16981090, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	eD = m.G1
	if eD == cM {
		g = aU
		h = F
		i = d
		j = bj
		k = aT
		l = ak
		n = aj
		o = e
		p = V
		q = cM
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cN = 10
	cO = 0
	goto D
F:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = base.B2i32(cR&255 == 14)
	c = cR
	goto G
H:
	if aV == 0 {
		goto bZ
	}
	cV = aV
b0:
	eJ = *(*int32)(unsafe.Add(a, _consts[57]))
	bk = cV
	am = eJ
	goto I
bZ:
	eI = base.B2i32(c == 0)
	if c == 0 {
		ae = eI
		af = al
		goto d
	}
	cS = c & 3
	if cS != 0 {
		ae = cS
		af = al
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = base.B2i32(cT&31 != 20)
	if cT&31 != 20 {
		ae = cU
		af = al
		goto d
	}
	cV = cU
	goto b0
J:
	cW = eK
	goto K
L:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 2) != 0 {
		goto b1
	}
	bl = am
b2:
	eO = m.G1
	if eO == 0 {
		goto b3
	}
b4:
	an = bl
	goto M
b1:
	cX = 1
	m.StepsLeft = b - 1
	eM = Fn7829(m, 16831444, cX)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cX {
		g = s
		h = r
		i = d
		j = bk
		k = am
		l = c
		n = t
		o = e
		p = u
		q = 2
		goto a
	}
	bl = eM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[57])) = bl
	goto b4
N:
	if an&1 != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	eQ = Fn7835(m, an)
	a = m.M
	b = m.StepsLeft
	cY = eQ
b6:
	aW = base.B2i32(cY == c)
	Q = 1
	goto O
b5:
	cY = an<<8 | 14
	goto b6
P:
	if aW != 0 {
		B = aW
		x = Q
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, _consts[58]))
	ao = eS
	goto Q
R:
	cZ = eT
	goto S
T:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 3) != 0 {
		goto b7
	}
	bm = ao
b8:
	eX = m.G1
	if eX == 0 {
		goto b9
	}
ca:
	ap = bm
	goto U
b7:
	m.StepsLeft = b - 1
	eV = Fn7829(m, 16902110, 4)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		g = s
		h = r
		i = d
		j = ao
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 3
		goto a
	}
	bm = eV
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[58])) = bm
	goto ca
V:
	if ap&1 != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	eZ = Fn7835(m, ap)
	a = m.M
	b = m.StepsLeft
	bn = eZ
cc:
	e0 = base.B2i32(bn == c)
	if bn == c {
		B = e0
		x = Q
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[59]))
	aq = e1
	goto W
cb:
	bn = ap<<8 | 14
	goto cc
X:
	c0 = e2
	goto Y
Z:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 4) != 0 {
		goto cd
	}
	bo = aq
ce:
	e6 = m.G1
	if e6 == 0 {
		goto cf
	}
cg:
	ar = bo
	goto aa
cd:
	m.StepsLeft = b - 1
	e4 = Fn7829(m, 16881356, 8)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = s
		h = r
		i = d
		j = aq
		k = Q
		l = c
		n = t
		o = e
		p = u
		q = 4
		goto a
	}
	bo = e4
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[59])) = bo
	goto cg
ab:
	if ar&1 != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	e8 = Fn7835(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = e8
ci:
	c1 = base.B2i32(bp == c)
	if bp == c {
		B = c1
		x = Q
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[60]))
	bq = c1
	as = e9
	goto ac
ch:
	bp = ar<<8 | 14
	goto ci
ad:
	c2 = fa
	goto ae
af:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto cj
	}
	br = as
ck:
	fe = m.G1
	if fe == 0 {
		goto cl
	}
cm:
	at = br
	goto ag
cj:
	c3 = 1
	m.StepsLeft = b - 1
	fc = Fn7829(m, 16783853, c3)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == c3 {
		g = s
		h = r
		i = d
		j = bq
		k = as
		l = c
		n = t
		o = e
		p = u
		q = 5
		goto a
	}
	br = fc
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[60])) = br
	goto cm
ah:
	if at&1 != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	fg = Fn7835(m, at)
	a = m.M
	b = m.StepsLeft
	bs = fg
co:
	c4 = 2
	fh = base.B2i32(bs == c)
	if bs == c {
		B = fh
		x = c4
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, _consts[61]))
	au = fi
	ac = c4
	goto ai
cn:
	bs = at<<8 | 14
	goto co
aj:
	c5 = fj
	goto ak
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto cp
	}
	bt = au
cq:
	fn = m.G1
	if fn == 0 {
		goto cr
	}
cs:
	av = bt
	goto am
cp:
	m.StepsLeft = b - 1
	fl = Fn7829(m, 16867064, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = s
		h = r
		i = d
		j = au
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 6
		goto a
	}
	bt = fl
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[61])) = bt
	goto cs
an:
	if av&1 != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	fp = Fn7835(m, av)
	a = m.M
	b = m.StepsLeft
	bu = fp
cu:
	fq = base.B2i32(bu == c)
	if bu == c {
		B = fq
		x = ac
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[62]))
	aw = fr
	goto ao
ct:
	bu = av<<8 | 14
	goto cu
ap:
	c6 = fs
	goto aq
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 7) != 0 {
		goto cv
	}
	bv = aw
cw:
	fw = m.G1
	if fw == 0 {
		goto cx
	}
cy:
	ax = bv
	goto as
cv:
	m.StepsLeft = b - 1
	fu = Fn7829(m, 16878814, 8)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		g = s
		h = r
		i = d
		j = aw
		k = ac
		l = c
		n = t
		o = e
		p = u
		q = 7
		goto a
	}
	bv = fu
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[62])) = bv
	goto cy
at:
	if ax&1 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	fy = Fn7835(m, ax)
	a = m.M
	b = m.StepsLeft
	bw = fy
cA:
	c7 = base.B2i32(bw == c)
	if bw == c {
		B = c7
		x = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, _consts[63]))
	bx = c7
	ay = fz
	goto au
cz:
	bw = ax<<8 | 14
	goto cA
av:
	c8 = fA
	goto aw
ax:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 8) != 0 {
		goto cB
	}
	by = ay
cC:
	fE = m.G1
	if fE == 0 {
		goto cD
	}
cE:
	az = by
	goto ay
cB:
	m.StepsLeft = b - 1
	fC = Fn7829(m, 16783126, 2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = s
		h = r
		i = d
		j = bx
		k = ay
		l = c
		n = t
		o = e
		p = u
		q = 8
		goto a
	}
	by = fC
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[63])) = by
	goto cE
az:
	if az&1 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	fG = Fn7835(m, az)
	a = m.M
	b = m.StepsLeft
	bz = fG
cG:
	c9 = 3
	fH = base.B2i32(bz == c)
	if bz == c {
		B = fH
		x = c9
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, _consts[64]))
	aA = fI
	ad = c9
	goto aA
cF:
	bz = az<<8 | 14
	goto cG
aB:
	da = fJ
	goto aC
aD:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 9) != 0 {
		goto cH
	}
	bA = aA
cI:
	fN = m.G1
	if fN == 0 {
		goto cJ
	}
cK:
	aB = bA
	goto aE
cH:
	m.StepsLeft = b - 1
	fL = Fn7829(m, 16867030, 10)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = s
		h = r
		i = d
		j = aA
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 9
		goto a
	}
	bA = fL
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, _consts[64])) = bA
	goto cK
aF:
	if aB&1 != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	fP = Fn7835(m, aB)
	a = m.M
	b = m.StepsLeft
	bB = fP
cM:
	fQ = base.B2i32(bB == c)
	if bB == c {
		B = fQ
		x = ad
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, _consts[65]))
	aC = fR
	goto aG
cL:
	bB = aB<<8 | 14
	goto cM
aH:
	db = fS
	goto aI
aJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 10) != 0 {
		goto cN
	}
	bC = aC
cO:
	fW = m.G1
	if fW == 0 {
		goto cP
	}
cQ:
	aD = bC
	goto aK
cN:
	m.StepsLeft = b - 1
	fU = Fn7829(m, 16878788, 17)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = s
		h = r
		i = d
		j = aC
		k = ad
		l = c
		n = t
		o = e
		p = u
		q = 10
		goto a
	}
	bC = fU
	goto cO
cP:
	*(*int32)(unsafe.Add(a, _consts[65])) = bC
	goto cQ
aL:
	if aD&1 != 0 {
		goto cR
	}
	m.StepsLeft = b - 1
	fY = Fn7835(m, aD)
	a = m.M
	b = m.StepsLeft
	bD = fY
cS:
	dc = base.B2i32(bD != c)
	if bD != c {
		dS = s
		b1 = r
		b2 = dc
		b3 = ad
		bc = c
		b4 = t
		b5 = u
		goto bv
	}
	dd = dc
	goto aM
cR:
	bD = aD<<8 | 14
	goto cS
aN:
	bH = B
	bI = x
	aE = t
	aF = x | u
	goto aU
aO:
	if t != 10 {
		dT = s
		b6 = r
		b7 = ae
		b8 = af
		b9 = c
		ca = t
		cb = u
		goto bB
	}
	aX = e + 16
	goto aP
aQ:
	de = 0
	f2 = m.G1
	if f2 == 2 {
		goto cT
	}
	aY = aX
	bF = c
	df = de
cU:
	ga = m.G1
	if ga == 2 {
		goto cV
	}
	dg = de
cW:
	gh = m.G1
	if gh == 0 {
		goto cX
	}
	ag = df
cY:
	gj = m.G1
	di = 0
	if base.B2i32(gj == di)|base.B2i32(dg == di) != 0 {
		goto cZ
	}
c0:
	gl = m.G1
	if gl == 0 {
		goto c1
	}
j:
	gy = m.G1
	if gy == 1 {
		g = s
		h = r
		i = d
		j = ae
		k = af
		l = c
		n = aX
		o = e
		p = u
		q = 11
		goto a
	}
	goto aR
cT:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aY = f7
	bF = f8
	df = f9
	goto cU
c2:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aY
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ag
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	goto j
cV:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	dg = gg
	goto cW
cX:
	gi = m.G0
	dh = gi - 16
	m.G0 = dh
	ag = dh
	goto cY
cZ:
	dj = 1
	m.StepsLeft = b - 1
	Fn8119(m, ag, bF, dj)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == dj {
		goto c2
	}
	goto c0
c1:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = iu
	gn = base.I32_div_s(gm, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = base.I64_extend_i32_s(gn)
	m.G0 = ag + 16
	goto j
aS:
	dk = aX
	goto aT
aV:
	dl = r + 4
	bJ = s - 1
	if bJ != 0 {
		s = bJ
		r = dl
		cP = bH
		al = bI
		cQ = c
		t = aE
		u = aF
		goto E
	}
	dm = bJ
	dn = dl
	goto aW
aX:
	dq = bH
	dr = bI
	ds = c
	dt = dm
	goto a2
aY:
	do = 2
	goto aZ
a0:
	dp = bK
	goto a1
a4:
	dv = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		K = bP
		bT = dv
		S = bL
		L = bM
		D = aG
		N = bN
		T = bO
		goto h
	}
	dw = dv
	goto a5
a7:
	if d == 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	if d&3 != 0 {
		aK = C
		aL = aZ
		aM = v
		aN = y
		aO = H
		aP = a0
		aQ = z
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = bQ & 2048
	if bR != 0 {
		aK = C
		aL = bQ
		aM = v
		aN = y
		aO = H
		aP = bR
		aQ = z
		goto f
	}
	a1 = base.B2i32(bQ&16415 != 16389)
	ah = bR
	goto a8
a9:
	dx = gE
	goto ba
bb:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 12) != 0 {
		goto c3
	}
c4:
	goto bc
c3:
	m.StepsLeft = b - 1
	Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = C
		h = a1
		i = d
		j = v
		k = y
		l = H
		n = ah
		o = e
		p = z
		q = 12
		goto a
	}
	goto c4
bd:
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if R == 0 {
		dU = C
		cc = R
		cd = d
		ce = v
		cf = y
		cg = H
		ch = f
		ci = ah
		cj = e
		ck = z
		goto bK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if gI < 0 {
		cl = C
		cm = R
		cn = d
		co = v
		cp = y
		cq = H
		cr = f
		cs = ah
		ct = e
		cu = z
		goto bQ
	}
	if v != 0 {
		goto c5
	}
	dy = 3
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(R+96)))
	if gJ != 0 {
		a6 = C
		a7 = R
		a8 = v
		a9 = y
		ba = ah
		bb = z
		aJ = dy
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R+56)))
	dz = base.B2i32(aH == 0)
	if aH == 0 {
		K = C
		bT = aH
		S = v
		L = y
		D = H
		N = dz
		T = z
		goto h
	}
	dA = 6
	if aH != 0 {
		goto c7
	}
	bS = dA
c8:
	if v != 0 {
		goto c9
	}
	dB = bS
da:
	a6 = bS
	a7 = aH
	a8 = v
	a9 = y
	ba = dz
	bb = z
	aJ = dB
	goto e
c5:
	dy = 6
	goto c6
c7:
	bS = 3
	goto c8
c9:
	dB = dA
	goto da
be:
	a2 = bT
	goto bf
bg:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 13) != 0 {
		goto db
	}
	dL = a2
dc:
	a5 = dL
	goto bh
db:
	bU = 0
	gN = m.G1
	if gN == 2 {
		goto dd
	}
	aI = D
	dC = bU
	dD = bU
de:
	gV = m.G1
	if gV == 2 {
		goto df
	}
	dE = bU
dg:
	g2 = m.G1
	if g2 == 0 {
		goto dh
	}
	a3 = dC
	a4 = dD
di:
	g4 = m.G1
	dG = 0
	if base.B2i32(g4 == dG)|base.B2i32(dE == dG) != 0 {
		goto dj
	}
	U = a3
dk:
	g7 = m.G1
	if g7 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hi = m.G1
	if hi == 1 {
		g = K
		h = a2
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 13
		goto a
	}
	dL = dK
	goto dc
dd:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bV)))
	gT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aI = gS
	dC = gT
	dD = gU
	goto de
dm:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aI
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = a4
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	dK = 0
	goto k
df:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dE = g1
	goto dg
dh:
	dF = aI >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[45]))
	a3 = g3
	a4 = dF ^ aI - dF
	goto di
dj:
	bW = 1
	m.StepsLeft = b - 1
	g5 = Fn3147(m, a3, bW, bW)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bW {
		goto dm
	}
	U = g5
	goto dk
dl:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if bX&16384 != 0 {
		goto dn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = a4
	dI = bX
	dJ = 1
do:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dJ
	if aI < 0 {
		goto dp
	}
dq:
	dK = U
	goto k
dn:
	dH = bX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	dI = dH
	dJ = a4
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(U))) = dI & -8193
	goto dq
bi:
	m.StepsLeft = b - 1
	hk = Fn4915(m, d, a5, L)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = K
		h = a5
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 14
		goto a
	}
	I = hk
	goto bj
bk:
	dN = N
	goto bl
bm:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 15) != 0 {
		goto dr
	}
	dO = L
ds:
	bZ = dO
	goto bn
dr:
	m.StepsLeft = b - 1
	hp = Fn5792(m, I)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		g = K
		h = I
		i = d
		j = S
		k = L
		l = D
		n = N
		o = e
		p = T
		q = 15
		goto a
	}
	dO = hp
	goto ds
bo:
	dQ = K
	dR = D
	goto bt
bp:
	b0 = I
	goto bq
br:
	dP = b0
	goto bs
bu:
	m.G0 = e + 32
	m.StepsLeft = b
	return aJ
bw:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	hu = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = hu
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3887(m, bd, 16993558, e)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bd
		h = b1
		i = d
		j = b2
		k = b3
		l = bc
		n = b4
		o = e
		p = b5
		q = 16
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hz = *(*int32)(unsafe.Add(a, _consts[5]))
	be = hz
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3887(m, be, 16887373, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		g = be
		h = b6
		i = d
		j = b7
		k = b8
		l = b9
		n = ca
		o = e
		p = cb
		q = 17
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn3997(m, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = aK
		h = aL
		i = d
		j = aM
		k = aN
		l = aO
		n = aP
		o = e
		p = aQ
		q = 18
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	hH = *(*int32)(unsafe.Add(a, _consts[66]))
	bf = hH
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3887(m, bf, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = bf
		h = cc
		i = cd
		j = ce
		k = cf
		l = cg
		n = ci
		o = cj
		p = ck
		q = 19
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cv = 0
	hM = m.G1
	if hM == 2 {
		goto dt
	}
	dW = cv
	dX = cv
du:
	hT = m.G1
	if hT == 2 {
		goto dv
	}
	dY = cv
dw:
	h0 = m.G1
	if h0 == 0 {
		goto dx
	}
	cx = dW
	cy = dX
dy:
	h2 = m.G1
	d0 = 0
	if base.B2i32(h2 == d0)|base.B2i32(dY == d0) != 0 {
		goto dz
	}
dA:
	h4 = m.G1
	if h4 == 0 {
		goto dB
	}
l:
	ie = m.G1
	if ie == 1 {
		g = cl
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 20
		goto a
	}
	goto bS
dt:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(dV)))
	hS = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = hS
	dX = hR
	goto du
dC:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = cy
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = cx
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	goto l
dv:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dY = hZ
	goto dw
dx:
	h1 = m.G0
	cw = h1 - 16
	m.G0 = cw
	dZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dZ
	cx = dZ
	cy = cw
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn7977(m, cx)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto dC
	}
	goto dA
dB:
	m.G0 = cy + 16
	goto l
bT:
	ih = *(*int32)(unsafe.Add(a, _consts[66]))
	cz = ih
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3887(m, cz, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		g = cz
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cs
		o = ct
		p = cu
		q = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fB, fC, fD, fE, fF, D, fG, fH, fI, fJ, fK, fL, fM, J, Y int32
	var an, dm, dn, bA, bB, fN, fO, fP, fQ, fR, fS, fT, ao, fU, fV, do int32
	var E, ap, fW, dp, fX, dq, dr, fY, fZ, f0, f1, aq, ar, as, at, au int32
	var f2, f3, ds, f4, dt, f5, f6, f7, av, bC, f8, f9, ga, gb, gc, gd int32
	var y, ge, gf, gg, gh, gi, gj, gk, gl, gm, q, Z, du, aw, c, ax int32
	var bD, K, z, gn, gp, gq, gr, gs, gt, gu, e, gv, gw, dv, f, gx int32
	var dw, gy, gz, gA, gB, gC, gD, gE, ay, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, dx, gN, gO, dy, gP, gQ, gR, gS, gT, gU, dz, gV, gW, gX, gY int32
	var gZ, dA, g0, d, g1, g2, dB, g3, v, g4, az, L, g5, g6, g7, bE int32
	var g8, aA, g9, N, dC, dD, t, bF, ha, hb, bG, dE, dF, hc, hd, bH int32
	var aa, p, he, dG, hf, hg, hh, hi, hj, hk, F, hl, hm, hn, ho, hp int32
	var hq, hr, ab, dH, dI, ac, ad, aB, bI, hs, ht, hu, hv, hw, hx, hy int32
	var ae, hz, hA, dJ, hB, A, aC, hC, dK, bJ, hD, hE, hF, hG, hH, aD int32
	var hI, hJ, hK, hL, bK, aE, dL, dM, hM, hN, hO, hP, hQ, hR, hS, dN int32
	var hT, hU, bL, dO, bM, bN, hV, dP, dQ, hW, hX, dR, hY, hZ, h0, h1 int32
	var h2, h3, h4, aF, h5, h6, h7, dS, h8, af, h9, aG, ia, ib, dT, ic int32
	var id, ie, ig, ih, dU, ii, ij, aH, dV, ik, il, im, in, io, ip, iq int32
	var dW, ir, is, aI, it, dX, bO, iu, iv, O, iw, dY, ix, dZ, iy, iz int32
	var iA, iB, iC, iD, d0, iE, iF, iG, d1, d2, iH, d3, d4, bP, iI, aJ int32
	var iJ, iK, d5, iL, iM, iN, iO, iP, d6, iQ, iR, aK, d7, iS, iT, iU int32
	var iV, iW, iX, iY, d8, iZ, i0, aL, i1, d9, bQ, i2, i3, P, i4, ea int32
	var i5, eb, i6, i7, i8, i9, ja, jb, ec, jc, jd, je, ed, jf, ee, ef int32
	var aM, jg, jh, eg, ji, jj, eh, ei, jk, aN, aO, aP, jl, jm, jn, jo int32
	var jp, jq, G, jr, js, jt, ej, ju, Q, jv, ek, bR, jw, jx, jy, H int32
	var jz, aQ, R, jA, jB, jC, aR, jD, jE, el, em, en, bS, r, u, jF int32
	var aS, jG, jH, jI, jJ, jK, aT, jL, jM, jN, jO, bT, eo, ep, eq, jP int32
	var jQ, jR, jS, jT, jU, jV, bU, jW, jX, bV, bW, jY, er, bX, es, et int32
	var eu, jZ, ev, ag, bY, ah, aU, bZ, aV, j0, j1, ew, j2, j3, j4, ex int32
	var ey, b0, aW, b1, j5, aX, b2, b3, j6, ez, j7, j8, eA, j9, eB, b4 int32
	var ka, b5, eC, kb, eD, aY, kc, eE, eF, eG, eH, kd, ke, kf, kg, kh int32
	var ki, aZ, kj, kk, kl, ai, km, a0, kn, a1, aj, ko, kp, kq, a2, kr int32
	var ks, a3, w, kt, ku, kv, b6, kw, kx, ky, b7, kz, kA, eI, b8, kB int32
	var eJ, kC, kD, kE, kF, kG, kH, kI, C, kJ, kK, kL, kM, kN, kO, kP int32
	var b9, kQ, ca, kR, kS, eK, eL, eM, cb, kT, eN, kU, kV, kW, eO, kX int32
	var kY, eP, kZ, k0, k1, k2, k3, eQ, k4, k5, k6, k7, k8, eR, k9, cc int32
	var la, eS, lb, cd, S, lc, eT, ld, le, lf, lg, lh, li, lj, a4, lk int32
	var ll, lm, ln, lo, lp, lq, a5, lr, eU, ls, eV, lt, lu, a6, lv, eW int32
	var eX, lw, lx, ce, ly, eY, lz, lA, lB, cf, lC, lD, lE, cg, ch, lF int32
	var lG, lH, lI, lJ, eZ, lK, lL, lM, lN, lO, lP, lQ, e0, ci, lR, a7 int32
	var lS, lT, lU, lV, lW, a8, lX, lY, lZ, l3, a9, cj, e1, ck, l4, l5 int32
	var l6, l7, l8, l9, ma, ba, mb, mc, bb, md, e2, cl, T, U, V, me int32
	var x, mf, e3, e4, bc, ak, bd, cm, mg, be, cn, co, mh, e5, mi, mj int32
	var cp, mk, e6, ml, bf, mm, cq, e7, e8, cr, e9, fa, fb, mn, fc, cs int32
	var ct, cu, mo, mp, bg, mq, fd, mr, ms, al, bh, bi, bj, mt, mu, mv int32
	var cv, cw, cx, cy, cz, mw, mx, my, mz, mA, mB, bk, mC, mD, mE, fe int32
	var mF, cA, mG, cB, am, mH, ff, bl, bm, cC, mI, cD, mJ, mK, mL, mM int32
	var mN, W, mO, mP, mQ, mR, mS, mT, cE, cF, cG, bn, fg, fh, mU, mV int32
	var mW, mX, mY, mZ, m0, fi, m1, m2, cH, fj, cI, cJ, m3, fk, m4, m5 int32
	var fl, m6, m7, m8, m9, na, nb, nc, X, nd, ne, nf, fm, ng, fn, cK int32
	var bo, cL, cM, cN, cO, nh, fo, cP, cQ, cR, cS, cT, ni, nj, bp, nk int32
	var nl, nm, cU, bq, br, bs, bt, bu, nn, no, bv, np, nq, nr, fp, cV int32
	var cW, cX, cY, cZ, ns, nt, bw, nu, nv, nw, fq, c0, c1, c2, c3, c4 int32
	var nx, ny, bx, nz, nA, nB, fr, c5, c6, c7, c8, c9, nC, nD, by, nE int32
	var nF, nG, fs, da, db, dc, dd, de, nH, nI, bz, nJ, nK, nL, ft, fu int32
	var fv, fw, fx, fy, nM, nN, df, nO, nP, nQ, g, h, i, j, k, l int32
	var n, o, nR, nS, nT, nU, nV, nW, B, nX, nY, nZ, fz, n0, fA, n1 int32
	var dg, dh, di, dj, dk, dl, n2, n3, n4, n5, n6, n7, I, n8, n9, oa int32
	s = 0
	fB = m.G1
	if fB == 2 {
		goto x
	}
	J = l0
	Y = l1
	an = l2
	dm = s
	dn = s
	bA = s
	bB = s
y:
	fN = m.G1
	if fN == 2 {
		goto z
	}
	ao = s
A:
	fU = m.G1
	if fU == 0 {
		goto B
	}
	E = dm
	ap = dn
C:
	fW = m.G1
	if ap != 0 {
		goto D
	}
	dp = 1
E:
	if dp != 0 {
		goto F
	}
G:
	f0 = m.G1
	if f0 == 0 {
		goto H
	}
	aq = J
	ar = Y
	as = ap
	at = bA
	au = bB
I:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(ao == 1) != 0 {
		goto J
	}
	dt = aq
K:
	f5 = m.G1
	if f5 == 0 {
		goto L
	}
	av = dt
	bC = ar
M:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(ao == 2) != 0 {
		goto N
	}
	fA = av
O:
	n1 = m.G1
	if n1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 28
	fF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	J = fG
	Y = fM
	an = fH
	dm = fI
	dn = fJ
	bA = fK
	bB = fL
	goto y
d:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = dl
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = dk
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 28
	m.StepsLeft = b
	return 0
z:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ao = fT
	goto A
B:
	fV = m.G0
	do = fV - 16
	m.G0 = do
	E = do
	ap = base.B2i32(4294967292 < uint32(J-4))
	goto C
D:
	dp = fW
	goto E
F:
	fX = m.G1
	dq = 0
	if base.B2i32(fX == dq)|base.B2i32(ao == dq) != 0 {
		goto Q
	}
R:
	fZ = m.G1
	if fZ == 0 {
		goto S
	}
	goto G
Q:
	dr = 1
	m.StepsLeft = b - 1
	Fn8492(m, J, dr, 3)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == dr {
		dg = J
		dh = Y
		di = ap
		dj = bA
		dk = bB
		dl = 0
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	aq = J - 1
	ar = Y + 4
	as = f1
	at = E + 12
	au = E + 8
	goto I
J:
	m.StepsLeft = b - 1
	f3 = Fn5286(m, an, aq, ar, at, au)
	a = m.M
	b = m.StepsLeft
	ds = 1
	f4 = m.G1
	if f4 == ds {
		dg = aq
		dh = ar
		di = as
		dj = at
		dk = au
		dl = ds
		goto d
	}
	dt = f3
	goto K
L:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = f7
	bC = f6
	goto M
N:
	f9 = m.G1
	if f9 == 2 {
		goto T
	}
	q = an
	Z = as
	du = s
	aw = s
	c = av
	ax = s
	bD = s
	K = bC
	z = s
U:
	gn = m.G1
	if gn == 2 {
		goto V
	}
	e = s
W:
	gv = m.G1
	if gv == 0 {
		goto X
	}
	f = du
Y:
	gx = m.G1
	dw = 0
	if base.B2i32(gx == dw)|base.B2i32(e == dw) != 0 {
		goto Z
	}
	d = bD
aa:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
	v = Z
ac:
	g4 = m.G1
	if g4 == 0 {
		goto ad
	}
	az = aw
	L = ax
ae:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 2) != 0 {
		goto af
	}
	bE = az
ag:
	g8 = m.G1
	if g8 != 0 {
		goto ah
	}
	aA = base.B2i32(bE == 0)
ai:
	g9 = m.G1
	if g9 == 0 {
		goto aj
	}
	t = aA
	bF = L
ak:
	ha = m.G1
	if ha == 0 {
		goto al
	}
	aa = bF
	p = z
am:
	he = m.G1
	dG = 0
	if p&base.B2i32(he == dG) == dG {
		goto an
	}
	bS = q
	r = v
	u = aa
ao:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	a0 = bS
aq:
	kn = m.G1
	if kn == 0 {
		goto ar
	}
	a1 = a0
	aj = t
as:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	a2 = a1
au:
	kr = m.G1
	if kr == 0 {
		goto av
	}
	a3 = a2
	w = aj
aw:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	b6 = a3
ay:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	b7 = b6
aA:
	kz = m.G1
	if kz == 0 {
		goto aB
	}
	b8 = b7
aC:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
	cc = b8
aE:
	la = m.G1
	if la == 0 {
		goto aF
	}
	cd = cc
	S = c
aG:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	lQ = m.G1
	if lQ == 0 {
		goto aJ
	}
	ci = cd
aK:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(e == 12) != 0 {
		goto aL
	}
	cA = ci
aM:
	mG = m.G1
	if mG == 0 {
		goto aN
	}
	bl = cA
	bm = r
	cC = S
aO:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
	fn = bm
aQ:
	cK = bl
	bo = fn
	cL = w
	cM = cC
	cN = u
	cO = p
j:
	nh = m.G1
	if nh == 0 {
		goto aR
	}
	fo = cK
	cP = bo
	cQ = cL
	cR = cM
	cS = cN
	cT = cO
aS:
	ni = m.G1
	if ni == 0 {
		goto aT
	}
	bp = fo
aU:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	nm = m.G1
	if nm == 0 {
		goto aX
	}
	cU = bp
	bq = cP
	br = cQ
	bs = cR
	bt = cS
	bu = cT
k:
	nn = m.G1
	if nn == 0 {
		goto aY
	}
	bv = cU
aZ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 15) != 0 {
		goto a0
	}
a1:
	nr = m.G1
	if nr == 0 {
		goto a2
	}
	fp = bv
	cV = bq
	cW = br
	cX = bs
	cY = bt
	cZ = bu
a3:
	ns = m.G1
	if ns == 0 {
		goto a4
	}
	bw = fp
a5:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
a7:
	nw = m.G1
	if nw == 0 {
		goto a8
	}
	fq = bw
	c0 = cV
	c1 = cW
	c2 = cX
	c3 = cY
	c4 = cZ
a9:
	nx = m.G1
	if nx == 0 {
		goto ba
	}
	bx = fq
bb:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	nB = m.G1
	if nB == 0 {
		goto be
	}
	fr = bx
	c5 = c0
	c6 = c1
	c7 = c2
	c8 = c3
	c9 = c4
bf:
	nC = m.G1
	if nC == 0 {
		goto bg
	}
	by = fr
bh:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(e == 18) != 0 {
		goto bi
	}
bj:
	nG = m.G1
	if nG == 0 {
		goto bk
	}
	fs = by
	da = c5
	db = c6
	dc = c7
	dd = c8
	de = c9
bl:
	nH = m.G1
	if nH == 0 {
		goto bm
	}
	bz = fs
bn:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(e == 19) != 0 {
		goto bo
	}
bp:
	nL = m.G1
	if nL == 0 {
		goto bq
	}
	ft = bz
	fu = da
	fv = db
	fw = dc
	fx = dd
	fy = de
br:
	nM = m.G1
	if nM == 0 {
		goto bs
	}
	df = ft
bt:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 20) != 0 {
		goto bu
	}
bv:
	nQ = m.G1
	if nQ == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n0 = m.G1
	if n0 == 1 {
		dg = av
		dh = bC
		di = as
		dj = at
		dk = au
		dl = 2
		goto d
	}
	fA = fz
	goto O
T:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 36
	gd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(y)))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = ge
	Z = gm
	du = gh
	aw = gi
	c = gf
	ax = gj
	bD = gk
	K = gg
	z = gl
	goto U
a:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = o
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = n
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 36
	fz = 0
	goto l
V:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	e = gu
	goto W
X:
	gw = m.G0
	dv = gw - 48
	m.G0 = dv
	f = dv
	goto Y
Z:
	gy = m.G1
	if gy == 2 {
		goto bx
	}
	ay = Z
by:
	gF = m.G1
	gG = m.G1
	if gG == 2 {
		goto bz
	}
	dx = 0
bA:
	if base.B2i32(gF == 0)|base.B2i32(dx == 0) != 0 {
		goto bB
	}
	dy = ay
bC:
	gP = m.G1
	if gP == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g0 = m.G1
	if g0 == 1 {
		g = q
		h = Z
		i = aw
		j = c
		k = ax
		l = bD
		n = z
		o = 0
		goto a
	}
	d = dA
	goto aa
bx:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ay = gE
	goto by
bE:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + dz
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = ay
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + dz
	dA = 0
	goto m
bz:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	dx = gM
	goto bA
bB:
	m.StepsLeft = b - 1
	gN = Fn5985(m, ay, 11, 16921057, 3441)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bE
	}
	dy = gN
	goto bC
bD:
	dA = dy
	goto m
ab:
	m.StepsLeft = b - 1
	g2 = Fn5224(m, q)
	a = m.M
	b = m.StepsLeft
	dB = 1
	g3 = m.G1
	if g3 == dB {
		g = q
		h = Z
		i = aw
		j = c
		k = ax
		l = d
		n = z
		o = dB
		goto a
	}
	v = g2
	goto ac
ad:
	az = f + 32
	L = f + 12
	goto ae
af:
	m.StepsLeft = b - 1
	g6 = Fn5215(m, v, az, L)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		g = q
		h = v
		i = az
		j = c
		k = L
		l = d
		n = z
		o = 2
		goto a
	}
	bE = g6
	goto ag
ah:
	aA = bE
	goto ai
aj:
	if aA != 0 {
		fo = q
		cP = v
		cQ = aA
		cR = c
		cS = L
		cT = z
		goto aS
	}
	N = c + K
	if uint32(N) < uint32(c) {
		cU = q
		bq = v
		br = N
		bs = c
		bt = L
		bu = z
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dD = base.B2i32(uint32(dC) < uint32(N))
	if uint32(dC) < uint32(N) {
		cU = q
		bq = v
		br = N
		bs = c
		bt = dD
		bu = z
		goto k
	}
	t = N
	bF = dD
	goto ak
al:
	if K == 0 {
		goto bF
	}
	hb = m.G0
	bG = hb - 16
	m.G0 = bG
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	hc = *(*int32)(unsafe.Add(a, uint32(dF+248)))
	if hc == 0 {
		goto bG
	}
	bH = 2
bH:
	m.G0 = bG + 16
	aa = bH
	p = base.B2i32(bH == 2)
	goto am
bF:
	cK = q
	bo = 1
	cL = t
	cM = c
	cN = bF
	cO = z
	goto j
bG:
	hd = *(*int32)(unsafe.Add(a, uint32(dF+244)))
	bH = hd
	goto bH
an:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 3) != 0 {
		goto bI
	}
	Q = v
bJ:
	jv = m.G1
	if jv == 0 {
		goto bK
	}
	bR = aa
bL:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(e == 4) != 0 {
		goto bM
	}
	H = Q
bN:
	jz = m.G1
	if jz == 0 {
		goto bO
	}
	aQ = q
	R = bR
bP:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 5) != 0 {
		goto bQ
	}
	aR = aQ
bR:
	jD = m.G1
	if jD == 0 {
		goto bS
	}
	en = aR
bT:
	bS = en
	r = H
	u = R
	goto ao
bI:
	hg = m.G1
	if hg == 2 {
		goto bU
	}
	ab = aa
	dH = s
	dI = s
	ac = c
	ad = K
	aB = d
	bI = q
bV:
	hs = m.G1
	if hs == 2 {
		goto bW
	}
	ae = s
bX:
	hz = m.G1
	if hz == 0 {
		goto bY
	}
	A = dH
	aC = dI
bZ:
	hC = m.G1
	dK = 0
	if base.B2i32(hC == dK)|base.B2i32(ae == dK) != 0 {
		goto b0
	}
	af = aC
b1:
	h9 = m.G1
	if h9 == 0 {
		goto b2
	}
	aG = ab
b3:
	ia = m.G1
	if ia|aG != 0 {
		goto b4
	}
	d4 = 1
	bP = ac<<(uint(d4)%32) | d4
b5:
	iI = m.G1
	if iI == 0 {
		goto b6
	}
	aJ = bP
b7:
	iJ = m.G1
	if iJ|aJ != 0 {
		goto b8
	}
	ef = 1
	aM = ad<<(uint(ef)%32) | ef
b9:
	jg = m.G1
	if jg == 0 {
		goto ca
	}
cb:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(ae == 3) != 0 {
		goto cc
	}
	eh = aM
cd:
	ei = eh
ce:
	jk = m.G1
	if jk == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ju = m.G1
	if ju == 1 {
		g = q
		h = v
		i = t
		j = c
		k = aa
		l = d
		n = p
		o = 3
		goto a
	}
	Q = ej
	goto bJ
bU:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 28
	hk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	hm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ab = hl
	dH = hp
	dI = hr
	ac = hn
	ad = ho
	aB = hq
	bI = hm
	goto bV
c:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = aP
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aO
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 28
	ej = 0
	goto n
bW:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	ae = hy
	goto bX
bY:
	hA = m.G0
	dJ = hA - 32
	m.G0 = dJ
	hB = *(*int32)(unsafe.Add(a, _consts[67]))
	A = dJ
	aC = hB
	goto bZ
b0:
	bJ = 0
	hD = m.G1
	if hD == 2 {
		goto cg
	}
	bK = ab
	aE = aC
	dL = bJ
	dM = bJ
ch:
	hM = m.G1
	if hM == 2 {
		goto ci
	}
	dN = bJ
cj:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
	bM = dL
	bN = dM
cl:
	hV = m.G1
	dP = 0
	if base.B2i32(hV == dP)|base.B2i32(dN == dP) != 0 {
		goto cm
	}
	dR = aE
cn:
	hY = m.G1
	if hY == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h8 = m.G1
	if h8 == 1 {
		aN = ab
		aO = aC
		aP = 0
		goto c
	}
	af = dS
	goto b1
cg:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bK = hI
	aE = hJ
	dL = hL
	dM = hK
	goto ch
cp:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dQ
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bM
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	dS = 0
	goto o
ci:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dN = hS
	goto cj
ck:
	hU = m.G0
	bL = hU - 16
	m.G0 = bL
	dO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dO
	bM = dO
	bN = bL
	goto cl
cm:
	dQ = 0
	m.StepsLeft = b - 1
	hW = Fn8526(m, bM, bK, aE, dQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cp
	}
	dR = hW
	goto cn
co:
	m.G0 = bN + 16
	dS = dR
	goto o
b2:
	if af == 0 {
		ei = 10
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	aG = base.B2i32(1073741823 < uint32(ac))
	goto b3
b4:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ae == 1) != 0 {
		goto cq
	}
	d3 = aG
cr:
	bP = d3
	goto b5
cq:
	dT = 0
	ic = m.G1
	if ic == 2 {
		goto cs
	}
	aH = ac
	dV = dT
ct:
	ik = m.G1
	if ik == 2 {
		goto cu
	}
	dW = dT
cv:
	ir = m.G1
	if ir == 0 {
		goto cw
	}
	aI = dV
cx:
	it = m.G1
	dX = 0
	if base.B2i32(it == dX)|base.B2i32(dW == dX) != 0 {
		goto cy
	}
	O = aI
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d2 = 1
	iH = m.G1
	if iH == d2 {
		aN = aG
		aO = af
		aP = d2
		goto c
	}
	d3 = d1
	goto cr
cs:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dU)))
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	aH = ii
	dV = ij
	goto ct
cB:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aH
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = aI
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 8
	d1 = 0
	goto p
cu:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dW = iq
	goto cv
cw:
	is = *(*int32)(unsafe.Add(a, _consts[45]))
	aI = is
	goto cx
cy:
	bO = 1
	m.StepsLeft = b - 1
	iu = Fn3147(m, aI, bO, bO)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == bO {
		goto cB
	}
	O = iu
	goto cz
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(O)))
	if dY&16384 != 0 {
		goto cC
	}
	ix = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = aH
	dZ = 1
cD:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dZ
	d1 = O
	goto p
cC:
	*(*int32)(unsafe.Add(a, uint32(O))) = dY&-16744449 | 32768
	dZ = aH
	goto cD
b6:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bP
	aJ = base.B2i32(1073741823 < uint32(ad))
	goto b7
b8:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(ae == 2) != 0 {
		goto cE
	}
	ee = aJ
cF:
	aM = ee
	goto b9
cE:
	d5 = 0
	iL = m.G1
	if iL == 2 {
		goto cG
	}
	aK = ad
	d7 = d5
cH:
	iS = m.G1
	if iS == 2 {
		goto cI
	}
	d8 = d5
cJ:
	iZ = m.G1
	if iZ == 0 {
		goto cK
	}
	aL = d7
cL:
	i1 = m.G1
	d9 = 0
	if base.B2i32(i1 == d9)|base.B2i32(d8 == d9) != 0 {
		goto cM
	}
	P = aL
cN:
	i4 = m.G1
	if i4 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jf = m.G1
	if jf == 1 {
		aN = aJ
		aO = af
		aP = 2
		goto c
	}
	ee = ed
	goto cF
cG:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	iR = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	aK = iQ
	d7 = iR
	goto cH
cP:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aK
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = aL
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	ed = 0
	goto q
cI:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d8 = iY
	goto cJ
cK:
	i0 = *(*int32)(unsafe.Add(a, _consts[45]))
	aL = i0
	goto cL
cM:
	bQ = 1
	m.StepsLeft = b - 1
	i2 = Fn3147(m, aL, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == bQ {
		goto cP
	}
	P = i2
	goto cN
cO:
	ea = *(*int32)(unsafe.Add(a, uint32(P)))
	if ea&16384 != 0 {
		goto cQ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = aK
	eb = 1
cR:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = eb
	ed = P
	goto q
cQ:
	*(*int32)(unsafe.Add(a, uint32(P))) = ea&-16744449 | 32768
	eb = aK
	goto cR
ca:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aM
	goto cb
cc:
	eg = 1
	m.StepsLeft = b - 1
	ji = Fn7987(m, aB, 3956, A, eg)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == eg {
		aN = aM
		aO = af
		aP = 3
		goto c
	}
	eh = ji
	goto cd
cf:
	m.G0 = A + 32
	ej = ei
	goto n
bK:
	ek = base.B2i32(Q != 10)
	if Q != 10 {
		cK = q
		bo = Q
		cL = t
		cM = c
		cN = ek
		cO = p
		goto j
	}
	bR = ek
	goto bL
bM:
	m.StepsLeft = b - 1
	jx = Fn5224(m, q)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		g = q
		h = Q
		i = t
		j = c
		k = bR
		l = d
		n = p
		o = 4
		goto a
	}
	H = jx
	goto bN
bO:
	aQ = f + 32
	R = f + 12
	goto bP
bQ:
	m.StepsLeft = b - 1
	jB = Fn5215(m, H, aQ, R)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		g = aQ
		h = H
		i = t
		j = c
		k = R
		l = d
		n = p
		o = 5
		goto a
	}
	aR = jB
	goto bR
bS:
	jE = base.B2i32(aR == 0)
	if aR == 0 {
		fp = jE
		cV = H
		cW = t
		cX = c
		cY = R
		cZ = p
		goto a3
	}
	el = *(*int32)(unsafe.Add(a, uint32(H+4)))
	em = base.B2i32(uint32(el) < uint32(t))
	if uint32(el) < uint32(t) {
		fq = em
		c0 = H
		c1 = t
		c2 = c
		c3 = R
		c4 = p
		goto a9
	}
	en = em
	goto bT
ap:
	aS = 0
	jG = m.G1
	if jG == 2 {
		goto cS
	}
	bT = r
	eo = aS
	ep = aS
	eq = aS
cT:
	jP = m.G1
	if jP == 2 {
		goto cU
	}
	bU = aS
cV:
	jW = m.G1
	if jW == 0 {
		goto cW
	}
	bV = eo
	bW = eq
cX:
	jY = m.G1
	if bW != 0 {
		goto cY
	}
	er = 1
cZ:
	if er == 0 {
		aY = bV
		goto e
	}
	bX = bT
	es = bV
	et = ep
	eu = bW
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	ah = bX
	aU = es
	bZ = et
	aV = eu
c2:
	j0 = m.G1
	if j0 == 0 {
		goto c3
	}
c4:
	j1 = m.G1
	ew = 0
	if base.B2i32(j1 == ew)|base.B2i32(bU == ew) != 0 {
		goto c5
	}
c6:
	j3 = m.G1
	if j3 == 0 {
		goto c7
	}
c8:
	j4 = m.G1
	if j4 == 0 {
		goto c9
	}
	b0 = aU
	aW = bZ
	b1 = aV
da:
	j5 = m.G1
	if j5 == 0 {
		goto db
	}
	b3 = b0
dc:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bU == 1) != 0 {
		goto dd
	}
de:
	j8 = m.G1
	if j8 == 0 {
		goto df
	}
	eA = b3
dg:
	j9 = m.G1
	if j9 == 0 {
		goto dh
	}
	eD = eA
di:
	aY = eD
e:
	kc = m.G1
	if kc == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	km = m.G1
	if km == 1 {
		g = bS
		h = r
		i = t
		j = c
		k = u
		l = d
		n = p
		o = 6
		goto a
	}
	a0 = ai
	goto aq
cS:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 16
	jK = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(aT)))
	jM = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bT = jL
	eo = jM
	ep = jO
	eq = jN
	goto cT
r:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = eH
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eF
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 16
	ai = 0
	goto b
cU:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	bU = jV
	goto cV
cW:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bT+8))))
	bV = 1
	bW = jX & 128
	goto cX
cY:
	er = jY
	goto cZ
c1:
	ev = 0
	ag = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	if ag == 2 {
		aY = ev
		goto e
	}
	if ag == 0 {
		goto dk
	}
	if ag&3 != 0 {
		goto dl
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bY&2048 != 0 {
		goto dm
	}
	ah = ag
	aU = ev
	bZ = bY
	aV = bY&31 - 5
	goto c2
dk:
	ai = 1
	goto b
dl:
	ai = 1
	goto b
dm:
	ai = 1
	goto b
c3:
	switch aV {
	case 0:
		aY = aU
		goto e
	default:
	case 7:
		goto c8
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3914(m, ah, 16829325)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		eE = aU
		eF = bZ
		eG = aV
		eH = 0
		goto r
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	ex = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	ey = ex & -2
	b0 = ey
	aW = ex
	b1 = ey
	goto da
db:
	aX = b0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 17960768 {
		eA = aX
		goto dg
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if b2 != 0 {
		aX = b2
		goto dn
	}
	b3 = b2
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn3913(m, b1, 17960768)
	a = m.M
	b = m.StepsLeft
	ez = 1
	j7 = m.G1
	if j7 == ez {
		eE = b3
		eF = aW
		eG = b1
		eH = ez
		goto r
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	eB = ah + 20
	b4 = 1
	if aW&b4 == 0 {
		goto do
	}
	b5 = eB
dp:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	kb = base.B2i32(eC&128 == 0)
	if eC&128 == 0 {
		bX = b5
		es = b4
		et = aW
		eu = kb
		goto c0
	}
	eD = b4
	goto di
do:
	ka = *(*int32)(unsafe.Add(a, uint32(eB)))
	b5 = ka
	goto dp
dj:
	ai = aY
	goto b
ar:
	if a0 != 0 {
		fr = a0
		c5 = r
		c6 = t
		c7 = c
		c8 = u
		c9 = p
		goto bf
	}
	a1 = f + 32
	aj = f + 12
	goto as
at:
	m.StepsLeft = b - 1
	kp = Fn5215(m, r, a1, aj)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = a1
		h = r
		i = aj
		j = c
		k = u
		l = d
		n = p
		o = 7
		goto a
	}
	a2 = kp
	goto au
av:
	ks = base.B2i32(a2 == 0)
	if a2 == 0 {
		fs = ks
		da = r
		db = aj
		dc = c
		dd = u
		de = p
		goto bl
	}
	a3 = f + 28
	w = f + 24
	goto aw
ax:
	m.StepsLeft = b - 1
	ku = Fn5215(m, r, a3, w)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		g = a3
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 8
		goto a
	}
	b6 = ku
	goto ay
az:
	m.StepsLeft = b - 1
	kx = Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		g = b6
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 9
		goto a
	}
	b7 = kx
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	kA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eI = c + kA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eI
	b8 = eI
	goto aC
aD:
	eJ = 0
	kC = m.G1
	if kC == 2 {
		goto dq
	}
	C = d
dr:
	kJ = m.G1
	if kJ == 2 {
		goto ds
	}
	b9 = eJ
dt:
	kQ = m.G1
	if kQ != 0 {
		goto du
	}
	ca = base.B2i32(C == 0)
dv:
	kR = m.G1
	kS = m.G1
	if kS != 0 {
		goto dw
	}
	if ca != 0 {
		goto f
	}
	if C&3 != 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if eK&2048 != 0 {
		goto f
	}
	eL = base.B2i32(eK&16415 != 16389)
dx:
	if eL != 0 {
		goto dy
	}
	eM = 1
dz:
	cb = 0
	kT = m.G1
	if base.B2i32(kT == cb)|base.B2i32(b9 == cb) != 0 {
		goto dA
	}
	eN = cb
dB:
	if eN != 0 {
		goto dC
	}
dD:
	kV = m.G1
	if kV == 0 {
		goto dE
	}
f:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(b9 == 1) != 0 {
		goto dF
	}
dG:
	kY = m.G1
	if kY == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k9 = m.G1
	if k9 == 1 {
		g = b8
		h = r
		i = w
		j = c
		k = u
		l = d
		n = p
		o = 10
		goto a
	}
	cc = eR
	goto aE
dq:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	C = kI
	goto dr
t:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = eP
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	eQ = 4
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + eQ
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = C
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + eQ
	eR = 0
	goto s
ds:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	b9 = kP
	goto dt
du:
	ca = eJ
	goto dv
dw:
	eL = ca
	goto dx
dy:
	eM = kR
	goto dz
dA:
	eN = eM
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn7454(m, C)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		eP = 0
		goto t
	}
	goto dD
dE:
	eR = C
	goto s
dF:
	m.StepsLeft = b - 1
	Fn3997(m, C)
	a = m.M
	b = m.StepsLeft
	eO = 1
	kX = m.G1
	if kX == eO {
		eP = eO
		goto t
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eS = cc + 12
	lb = *(*int32)(unsafe.Add(a, uint32(eS)))
	cd = eS
	S = lb
	goto aG
aH:
	eT = 0
	ld = m.G1
	if ld == 2 {
		goto dI
	}
	a4 = S
dJ:
	lk = m.G1
	if lk == 2 {
		goto dK
	}
	a5 = eT
dL:
	lr = m.G1
	if lr != 0 {
		goto dM
	}
	eU = base.B2i32(a4 == 0)
dN:
	ls = m.G1
	if ls == 0 {
		goto dO
	}
	a6 = a4
dP:
	lv = m.G1
	eW = 0
	if base.B2i32(lv == eW)|base.B2i32(a5 == eW) != 0 {
		goto dQ
	}
dR:
	lx = m.G1
	if lx == 0 {
		goto dS
	}
	ce = a6
dT:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(a5 == 1) != 0 {
		goto dU
	}
dV:
	lA = m.G1
	if lA == 0 {
		goto dW
	}
	cf = ce
dX:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(a5 == 2) != 0 {
		goto dY
	}
dZ:
	lE = m.G1
	if lE == 0 {
		goto d0
	}
u:
	lP = m.G1
	if lP == 1 {
		g = cd
		h = r
		i = w
		j = S
		k = u
		l = d
		n = p
		o = 11
		goto a
	}
	goto aI
dI:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	a4 = lj
	goto dJ
g:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = ch
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + eZ
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = cg
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + eZ
	goto u
dK:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	a5 = lq
	goto dL
dM:
	eU = eT
	goto dN
dO:
	if eU != 0 {
		lu = *(*int32)(unsafe.Add(a, _consts[66]))
		a6 = lu
		goto dP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	lt = base.B2i32(eV < 0)
	if eV < 0 {
		ce = lt
		goto dT
	}
	goto u
dQ:
	eX = 0
	m.StepsLeft = b - 1
	Fn3887(m, a6, 16847544, eX)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		cg = a6
		ch = eX
		goto g
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	Fn7978(m)
	a = m.M
	b = m.StepsLeft
	eY = 1
	lz = m.G1
	if lz == eY {
		cg = ce
		ch = eY
		goto g
	}
	goto dV
dW:
	lB = *(*int32)(unsafe.Add(a, _consts[66]))
	cf = lB
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3887(m, cf, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		cg = cf
		ch = 2
		goto g
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2953
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	e0 = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = e0
	ci = e0
	goto aK
aL:
	a7 = 0
	lS = m.G1
	if lS == 2 {
		goto d1
	}
	a9 = r
	cj = a7
	e1 = a7
	ck = a7
d2:
	l4 = m.G1
	if l4 == 2 {
		goto d3
	}
	ba = a7
d4:
	mb = m.G1
	if mb == 0 {
		goto d5
	}
	bb = e1
d6:
	md = m.G1
	if bb != 0 {
		goto d7
	}
	e2 = 1
d8:
	if e2 != 0 {
		goto d9
	}
	cr = a9
	e9 = cj
	fa = bb
	fb = ck
ea:
	mn = m.G1
	if mn == 0 {
		goto eb
	}
	fc = cr
	cs = e9
	ct = fa
	cu = fb
ec:
	mo = m.G1
	if mo == 0 {
		goto ed
	}
	bg = fc
ee:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(ba == 1) != 0 {
		goto ef
	}
eg:
	ms = m.G1
	if ms == 0 {
		goto eh
	}
	al = bg
	bh = cs
	bi = ct
	bj = cu
h:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(ba == 2) != 0 {
		goto ei
	}
ej:
	mv = m.G1
	if mv == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mF = m.G1
	if mF == 1 {
		g = ci
		h = r
		i = w
		j = S
		k = u
		l = d
		n = p
		o = 12
		goto a
	}
	cA = fe
	goto aM
d1:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 16
	lW = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(a8)))
	lY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = lX
	cj = l3
	e1 = lY
	ck = lZ
	goto d2
i:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = cz
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cv
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	fe = 0
	goto v
d3:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	ba = ma
	goto d4
d5:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(a9+9))))
	bb = base.B2i32(mc&2 == 0)
	goto d6
d7:
	e2 = md
	goto d8
d9:
	cl = a9
	T = cj
	U = bb
	V = ck
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = m.G1
	if me == 0 {
		goto em
	}
	bc = cl
	ak = T
	bd = U
	cm = V
en:
	mg = m.G1
	if mg == 0 {
		goto eo
	}
	co = cm
ep:
	mh = m.G1
	e5 = 0
	if base.B2i32(mh == e5)|base.B2i32(ba == e5) != 0 {
		goto eq
	}
er:
	mj = m.G1
	if mj == 0 {
		goto es
	}
	cp = co
et:
	mk = m.G1
	if mk == 0 {
		goto eu
	}
	e7 = bc
	e8 = bd
ev:
	cr = e7
	e9 = ak
	fa = e8
	fb = cp
	goto ea
em:
	x = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	if x == 2 {
		fc = x
		cs = T
		ct = U
		cu = V
		goto ec
	}
	if x == 0 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	if x&3 != 0 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	mf = *(*int32)(unsafe.Add(a, uint32(x)))
	if mf&31 != 12 {
		al = x
		bh = T
		bi = U
		bj = V
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	e4 = e3 & -2
	bc = x
	ak = e3
	bd = e4
	cm = e4
	goto en
eo:
	be = cm
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 17960768 {
		cp = be
		goto et
	}
	cn = *(*int32)(unsafe.Add(a, uint32(be+52)))
	if cn != 0 {
		be = cn
		goto ew
	}
	co = cn
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn3913(m, bd, 17960768)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		cv = bc
		cw = ak
		cx = bd
		cy = co
		cz = 0
		goto i
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	e6 = bc + 20
	if ak&1 == 0 {
		goto ex
	}
	bf = e6
ey:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(bf+9))))
	cq = mm & 2
	if cq != 0 {
		cl = bf
		T = ak
		U = cq
		V = cp
		goto el
	}
	e7 = bf
	e8 = cq
	goto ev
ex:
	ml = *(*int32)(unsafe.Add(a, uint32(e6)))
	bf = ml
	goto ey
eb:
	fe = cr
	goto v
ed:
	mp = *(*int32)(unsafe.Add(a, _consts[68]))
	bg = mp
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3887(m, bg, 16982714, 0)
	a = m.M
	b = m.StepsLeft
	fd = 1
	mr = m.G1
	if mr == fd {
		cv = bg
		cw = cs
		cx = ct
		cy = cu
		cz = fd
		goto i
	}
	goto eg
eh:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	m.StepsLeft = b - 1
	Fn3914(m, al, 16829325)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		cv = al
		cw = bh
		cx = bi
		cy = bj
		cz = 2
		goto i
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cB = cA + 16
	am = *(*int32)(unsafe.Add(a, uint32(cB)))
	mH = base.B2i32(am == -1)
	if am == -1 {
		ft = mH
		fu = cB
		fv = w
		fw = am
		fx = u
		fy = p
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = am + 1
	ff = f + 32
	bl = ff
	bm = ff
	cC = am
	goto aO
aP:
	cD = 0
	mJ = m.G1
	if mJ == 2 {
		goto ez
	}
	cE = 2954
	cF = bl
	cG = 2955
	bn = bm
	fg = cD
	fh = cD
eA:
	mU = m.G1
	if mU == 2 {
		goto eB
	}
	fi = cD
eC:
	m1 = m.G1
	if m1 == 0 {
		goto eD
	}
	cI = fg
	cJ = fh
eE:
	m3 = m.G1
	fk = 0
	if base.B2i32(m3 == fk)|base.B2i32(fi == fk) != 0 {
		goto eF
	}
	fl = bn
eG:
	m6 = m.G1
	if m6 == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ng = m.G1
	if ng == 1 {
		g = bl
		h = bm
		i = w
		j = cC
		k = u
		l = d
		n = p
		o = 13
		goto a
	}
	fn = fm
	goto aQ
ez:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 24
	mN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = *(*int32)(unsafe.Add(a, uint32(W)))
	mP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(W)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cE = mO
	cF = mP
	cG = mQ
	bn = mR
	fg = mT
	fh = mS
	goto eA
eI:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = 0
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = cI
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 24
	fm = 0
	goto w
eB:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	fi = m0
	goto eC
eD:
	m2 = m.G0
	cH = m2 - 16
	m.G0 = cH
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fj
	cI = fj
	cJ = cH
	goto eE
eF:
	m.StepsLeft = b - 1
	m4 = Fn4043(m, cI, cE, cF, cG, bn)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto eI
	}
	fl = m4
	goto eG
eH:
	m.G0 = cJ + 16
	fm = fl
	goto w
aR:
	m.G0 = f + 48
	fz = bo
	goto l
aT:
	nj = *(*int32)(unsafe.Add(a, _consts[68]))
	bp = nj
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3887(m, bp, 16982903, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = bp
		h = cP
		i = cQ
		j = cR
		k = cS
		l = d
		n = cT
		o = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	no = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = no
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3887(m, bv, 16981986, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = bv
		h = bq
		i = br
		j = bs
		k = bt
		l = d
		n = bu
		o = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	nt = *(*int32)(unsafe.Add(a, _consts[68]))
	bw = nt
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3887(m, bw, 16982903, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		g = bw
		h = cV
		i = cW
		j = cX
		k = cY
		l = d
		n = cZ
		o = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ny = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = ny
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3887(m, bx, 16981986, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		g = bx
		h = c0
		i = c1
		j = c2
		k = c3
		l = d
		n = c4
		o = 17
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	nD = *(*int32)(unsafe.Add(a, _consts[69]))
	by = nD
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3887(m, by, 16982512, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		g = by
		h = c5
		i = c6
		j = c7
		k = c8
		l = d
		n = c9
		o = 18
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	nI = *(*int32)(unsafe.Add(a, _consts[68]))
	bz = nI
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3887(m, bz, 16982808, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		g = bz
		h = da
		i = db
		j = dc
		k = dd
		l = d
		n = de
		o = 19
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	nN = *(*int32)(unsafe.Add(a, _consts[70]))
	df = nN
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3887(m, df, 16981622, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		g = df
		h = fu
		i = fv
		j = fw
		k = fx
		l = d
		n = fy
		o = 20
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = E + 16
	m.StepsLeft = b
	return fA
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, e, y, I, af, ay, V, P, ag int32
	var z, Q, f, bd, be, bf, bg, bh, bi, cN, cO, cP, cQ, cR, cS, cT int32
	var h, cU, cV, bj, ah, cW, cX, cY, bk, cZ, az, ai, aA, aj, aB, v int32
	var w, A, c0, bl, c1, c2, c, c3, aC, c4, bm, bn, bo, bp, c5, c6 int32
	var c7, c8, aD, ak, aE, al, c9, da, bq, db, d, dc, dd, br, bs, bt int32
	var de, df, dg, bu, dh, E, W, F, di, dj, dk, bv, aF, am, dl, aG int32
	var bw, dm, dn, bx, an, aH, do, dp, dq, B, dr, ds, by, bz, aI, dt int32
	var bA, aJ, aK, du, bB, dv, dw, X, dx, aL, bC, ao, Y, dy, bD, dz int32
	var dA, Z, dB, bE, aM, dC, bF, bG, bH, g, aN, aO, dD, bI, dE, dF int32
	var aa, dG, aP, bJ, dH, bK, aQ, C, x, dI, bL, bM, dJ, dK, J, dL int32
	var bN, bO, ap, dM, bP, dN, bQ, dO, dP, ab, dQ, bR, bS, bT, bU, aR int32
	var dR, bV, aq, ar, dS, bW, dT, dU, K, dV, aS, aT, dW, bX, as, at int32
	var au, dX, bY, dY, bZ, dZ, d0, L, d1, aU, aV, b0, av, aw, D, d2 int32
	var d3, d4, b1, d5, d6, R, d7, aW, ax, aX, d8, b2, d9, ea, S, eb int32
	var aY, b3, aZ, a0, a1, a2, ec, ed, b4, ac, a3, a4, ee, ef, eg, ad int32
	var eh, b5, ei, ej, T, ek, a5, a6, a7, G, el, b6, em, en, N, eo int32
	var b7, b8, b9, a8, ep, ca, a9, ba, eq, cb, er, cc, es, et, O, eu int32
	var cd, bb, ce, ae, ev, cf, bc, cg, ch, ew, ci, cj, ck, ex, cl, ey int32
	var ez, U, eA, cm, cn, i, j, k, l, n, o, p, q, r, s, eB int32
	var eC, eD, eE, eF, eG, u, eH, eI, eJ int32
	var co, cp, cq int64
	H = 0
	cr = m.G1
	if cr == 2 {
		goto c
	}
	e = l0
	y = l1
	I = l2
	af = l3
	ay = l4
	V = l5
	P = l6
	ag = l7
	z = l8
	Q = l9
	f = l10
	bd = H
	be = H
	bf = H
	bg = H
	bh = H
	bi = H
d:
	cN = m.G1
	if cN == 2 {
		goto e
	}
	h = H
f:
	cU = m.G1
	if cU == 0 {
		goto g
	}
	ai = ag
	aA = bd
	aj = be
	aB = bf
	v = bg
	w = bh
	A = bi
h:
	c0 = m.G1
	bl = 0
	if base.B2i32(c0 == bl)|base.B2i32(h == bl) != 0 {
		goto i
	}
	c = ai
j:
	c3 = m.G1
	if c3 == 0 {
		goto k
	}
	ak = aA
	aE = aj
	al = aB
l:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	d = aE
n:
	dc = m.G1
	if dc == 0 {
		goto o
	}
	E = V
	W = ak
	F = al
p:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	dk = m.G1
	if dk == 0 {
		goto s
	}
	aF = I
	am = P
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	an = aF
	aH = am
v:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	B = an
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	aJ = aH
	aK = W
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	X = aJ
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	ao = X
	Y = aK
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto E
	}
	Z = ao
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	bG = Z
	bH = Y
H:
	g = B
	aN = bG
	aO = bH
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto J
	}
	aa = aN
K:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	aQ = aa
	C = aO
	x = F
M:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto N
	}
	J = aQ
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	ap = E
Q:
	dM = m.G1
	if Q != 0 {
		goto R
	}
	bP = 1
S:
	if bP != 0 {
		goto T
	}
	bU = ap
	aR = J
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	aq = y
	ar = bU
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 9) != 0 {
		goto X
	}
	K = aR
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	as = aq
	at = ar
	au = C
aa:
	dX = m.G1
	if Q != 0 {
		goto ab
	}
	bY = 1
ac:
	if bY != 0 {
		goto ad
	}
	aZ = as
	a0 = at
	a1 = K
	a2 = au
ae:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 14) != 0 {
		goto af
	}
ag:
	b4 = aZ
	ac = a0
	a3 = a1
	a4 = a2
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	ad = b4
aj:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 15) != 0 {
		goto ak
	}
	T = f
al:
	ek = m.G1
	if ek == 0 {
		goto am
	}
	a7 = a3
	G = a4
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 16) != 0 {
		goto ao
	}
	N = T
ap:
	eo = m.G1
	if eo == 0 {
		goto aq
	}
	a9 = ad
	ba = a7
ar:
	eq = m.G1
	if Q != 0 {
		goto as
	}
	cb = 1
at:
	if cb != 0 {
		goto au
	}
	ae = d
av:
	ev = m.G1
	if ev == 0 {
		goto aw
	}
	cf = c
ax:
	bc = cf
	cg = G
	ch = ae
ay:
	ew = m.G1
	if ew == 0 {
		goto az
	}
aA:
	ci = bc
	cj = cg
	ck = ch
aB:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 18) != 0 {
		goto aC
	}
	U = e
aD:
	eA = m.G1
	if eA == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b
	return
c:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 68
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+64))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = cw
	y = cM
	I = cx
	af = cy
	ay = cz
	V = cA
	P = cB
	ag = cC
	z = cD
	Q = cE
	f = cF
	bd = cG
	be = cH
	bf = cI
	bg = cJ
	bh = cK
	bi = cL
	goto d
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = s
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = A
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 68
	m.StepsLeft = b
	return
e:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	h = cT
	goto f
g:
	cV = m.G0
	bj = cV + -64
	m.G0 = bj
	ah = 0
	cW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bk = base.B2i32(cY&16 == ah)
	if bk == ah {
		goto aG
	}
	az = ah
aH:
	ai = az + 44
	aA = az
	aj = ah
	aB = bk
	v = cW
	w = cX
	A = bj
	goto h
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = cZ
	goto aH
i:
	m.StepsLeft = b - 1
	c1 = Fn5309(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = y
		j = I
		k = V
		l = P
		n = ai
		o = f
		p = aA
		q = aj
		r = aB
		s = 0
		goto a
	}
	c = c1
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aC = e + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bm = c4 + 68
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn + 1
	co = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = co
	bo = 16
	*(*int64)(unsafe.Add(a, uint32(c+bo))) = co
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn
	bp = c + 32
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c6 = c5 & 192
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if c7&bo != 0 {
		goto aI
	}
	aD = aj
aJ:
	ak = aC
	aE = aD
	al = aD + 44
	goto l
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = c8
	goto aJ
m:
	m.StepsLeft = b - 1
	da = Fn5309(m, al, 36)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		i = y
		j = I
		k = V
		l = P
		n = c
		o = f
		p = ak
		q = aE
		r = al
		s = bq
		goto a
	}
	d = da
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = dd + 68
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs + 1
	bt = d + 32
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	df = de & 192
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(df)
	cp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = cp
	*(*int64)(unsafe.Add(a, uint32(d+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bs
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bu = *(*int32)(unsafe.Add(a, uint32(f+84)))
	dh = *(*int32)(unsafe.Add(a, uint32(bu+V<<2-4)))
	E = dh
	W = bu
	F = dg
	goto p
q:
	m.StepsLeft = b - 1
	Fn5335(m, e, I, z, 0, f)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = y
		j = I
		k = E
		l = P
		n = c
		o = f
		p = W
		q = d
		r = F
		s = 2
		goto a
	}
	goto r
s:
	bv = 0
	aF = bv
	am = base.B2i32(P == bv)
	goto t
u:
	if am != 0 {
		g = aF
		aN = am
		aO = W
		goto I
	}
	aG = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dm = base.B2i32(bw&16 == aG)
	if bw&16 == aG {
		goto aK
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bx = dn
aL:
	an = bx + 44
	aH = dm
	goto v
aK:
	bx = aG
	goto aL
w:
	m.StepsLeft = b - 1
	dp = Fn5309(m, an, 36)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = y
		j = an
		k = E
		l = aH
		n = c
		o = f
		p = W
		q = d
		r = F
		s = 3
		goto a
	}
	B = dp
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(e+8)))
	by = ds + 68
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	cq = 4294967295
	*(*int64)(unsafe.Add(a, uint32(B+24))) = cq
	*(*int64)(unsafe.Add(a, uint32(B+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bz
	aI = B + 32
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bA = dt & 192
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bA)
	aJ = bA
	aK = aI
	goto z
A:
	bB = 0
	m.StepsLeft = b - 1
	dv = Fn5305(m, e, w, v, 18, bB, bB)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = y
		j = B
		k = E
		l = aJ
		n = c
		o = f
		p = aK
		q = d
		r = F
		s = 4
		goto a
	}
	X = dv
	goto B
C:
	aL = z + 12
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bC
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(bC+4))) = X
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = B
	ao = A + 48
	Y = aL
	goto D
E:
	bD = 1
	m.StepsLeft = b - 1
	dz = Fn5308(m, e, w, v, 82, bD, ao)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bD {
		i = y
		j = B
		k = E
		l = ao
		n = c
		o = f
		p = Y
		q = d
		r = F
		s = 5
		goto a
	}
	Z = dz
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = bE
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(bE+4))) = Z
	aM = B + 28
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = dC + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF
	bG = bF
	bH = aM
	goto H
J:
	bI = 0
	m.StepsLeft = b - 1
	dE = Fn5305(m, e, w, v, 18, bI, bI)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = y
		j = g
		k = E
		l = aN
		n = c
		o = f
		p = aO
		q = d
		r = F
		s = 6
		goto a
	}
	aa = dE
	goto K
L:
	aP = z + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = aa
	dH = base.B2i32(F&65535 == 134)
	if F&65535 == 134 {
		goto aM
	}
	bK = 1
aN:
	aQ = dH
	C = aP
	x = bK
	goto M
aM:
	bK = 9
	goto aN
N:
	bL = 1
	bM = 0
	m.StepsLeft = b - 1
	dJ = Fn5346(m, e, w, v, E, bL, bM, x, bM)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bL {
		i = y
		j = g
		k = E
		l = aQ
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 7
		goto a
	}
	J = dJ
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(C))) = J
	bO = bN + 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	ap = bO
	goto Q
R:
	bP = dM
	goto S
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
	ab = J
aP:
	dQ = m.G1
	if dQ == 0 {
		goto aQ
	}
	bT = ap
aR:
	bU = bT
	aR = ab
	goto U
aO:
	bQ = 0
	m.StepsLeft = b - 1
	dO = Fn5305(m, e, w, v, 18, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = y
		j = g
		k = ap
		l = J
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 8
		goto a
	}
	ab = dO
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	bS = bR + 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = bS
	goto aR
V:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = d
	if y != 0 {
		goto aS
	}
	bV = 21
aT:
	aq = bV
	ar = A + 32
	goto W
aS:
	bV = 15
	goto aT
X:
	bW = 1
	m.StepsLeft = b - 1
	dT = Fn5308(m, e, w, v, aq, bW, ar)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bW {
		i = aq
		j = g
		k = ar
		l = aR
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 9
		goto a
	}
	K = dT
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(C))) = K
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = K
	aT = d + 28
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	bX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bX
	as = bX
	at = aS
	au = aT
	goto aa
ab:
	bY = dX
	goto ac
ad:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 10) != 0 {
		goto aU
	}
	L = K
aV:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	av = as
	aw = at
	D = au
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 11) != 0 {
		goto aY
	}
aZ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 12) != 0 {
		goto a0
	}
	R = L
a1:
	d7 = m.G1
	if d7 == 0 {
		goto a2
	}
	ax = av
	aX = aw
a3:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 13) != 0 {
		goto a4
	}
	S = R
a5:
	eb = m.G1
	if eb == 0 {
		goto a6
	}
	aZ = ax
	a0 = aX
	a1 = S
	a2 = D
	goto ae
aU:
	bZ = 0
	m.StepsLeft = b - 1
	dZ = Fn5305(m, e, w, v, 9, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		i = as
		j = g
		k = at
		l = K
		n = c
		o = f
		p = au
		q = d
		r = x
		s = 10
		goto a
	}
	L = dZ
	goto aV
aW:
	aU = z + 12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	b0 = aV + 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = L
	av = b0
	aw = aV
	D = aU
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5335(m, e, af, z, 0, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		i = av
		j = g
		k = aw
		l = L
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 11
		goto a
	}
	goto aZ
a0:
	b1 = 0
	m.StepsLeft = b - 1
	d5 = Fn5305(m, e, w, v, 57, b1, b1)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = av
		j = g
		k = aw
		l = L
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 12
		goto a
	}
	R = d5
	goto a1
a2:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 3
	ax = A + 16
	aX = aW
	goto a3
a4:
	b2 = 1
	m.StepsLeft = b - 1
	d9 = Fn5308(m, e, w, v, 59, b2, ax)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == b2 {
		i = ax
		j = g
		k = aX
		l = R
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 13
		goto a
	}
	S = d9
	goto a5
a6:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(D))) = S
	b3 = aY + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = S
	b4 = b3
	ac = aY
	a3 = S
	a4 = D
	goto ah
af:
	m.StepsLeft = b - 1
	Fn5335(m, e, af, z, 0, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = aZ
		j = g
		k = a0
		l = a1
		n = c
		o = f
		p = a2
		q = d
		r = x
		s = 14
		goto a
	}
	goto ag
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(f+84)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+ay<<2-4)))
	ad = eg
	goto aj
ak:
	b5 = 0
	m.StepsLeft = b - 1
	ei = Fn5346(m, e, w, v, ad, 3, b5, x, b5)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		i = ad
		j = g
		k = ac
		l = a3
		n = c
		o = f
		p = a4
		q = d
		r = x
		s = 15
		goto a
	}
	T = ei
	goto al
am:
	a5 = z + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = a6
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = T
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	a7 = a6
	G = a5
	goto an
ao:
	b6 = 1
	m.StepsLeft = b - 1
	em = Fn5308(m, e, w, v, 23, b6, A)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == b6 {
		i = ad
		j = g
		k = ac
		l = a7
		n = c
		o = T
		p = G
		q = d
		r = x
		s = 16
		goto a
	}
	N = em
	goto ap
aq:
	b7 = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(N+b7))) = b8
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(b8+b9))) = N
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = N
	a8 = c + 28
	ep = *(*int32)(unsafe.Add(a, uint32(a8)))
	ca = ep + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca
	*(*int32)(unsafe.Add(a, uint32(N+b9))) = d
	a9 = ca
	ba = a8
	goto ar
as:
	cb = eq
	goto at
au:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 17) != 0 {
		goto a7
	}
	O = d
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	ae = O
	goto av
a7:
	cc = 0
	m.StepsLeft = b - 1
	es = Fn5305(m, e, w, v, 57, cc, cc)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = a9
		j = g
		k = ac
		l = ba
		n = c
		o = N
		p = G
		q = d
		r = x
		s = 17
		goto a
	}
	O = es
	goto a8
a9:
	cd = 8
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(O+cd))) = bb
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(bb+ce))) = O
	*(*int32)(unsafe.Add(a, uint32(c+cd))) = O
	*(*int32)(unsafe.Add(a, uint32(O+ce))) = c
	bc = c
	cg = bb
	ch = O
	goto ay
aw:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	if g == 0 {
		ci = c
		cj = G
		ck = ae
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	cf = g
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = bc
	goto aA
aC:
	cl = 0
	m.StepsLeft = b - 1
	ey = Fn5305(m, e, w, v, 9, cl, cl)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = a9
		j = g
		k = ac
		l = ba
		n = ci
		o = N
		p = cj
		q = ck
		r = x
		s = 18
		goto a
	}
	U = ey
	goto aD
aE:
	cm = z + 12
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = cn
	*(*int32)(unsafe.Add(a, uint32(cm))) = U
	*(*int32)(unsafe.Add(a, uint32(cn+4))) = U
	if Q != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U+4))) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = U
	*(*int32)(unsafe.Add(a, uint32(z+12))) = g
b:
	m.G0 = A - -64
	goto aF
}
func Fn7390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, gN, gO, gP, gQ, gR, e, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, c, S, dO int32
	var cx, cy, cz, cA, dP, cB, cC, cD, cE, cF, cG, cH, cI, cJ, dQ, cK int32
	var cL, cM, cN, he, hf, hg, hh, hi, hj, hk, ap, hl, hm, dR, dS, hn int32
	var ho, bP, h, bn, hp, dT, hq, hr, bo, hs, ht, dU, dV, l, n, B int32
	var I, cO, cP, cQ, cR, K, cS, T, U, aq, V, W, i, X, Y, hu int32
	var dW, dX, dY, cT, ar, as, bQ, hv, cU, hw, dZ, bp, bR, hx, bq, cV int32
	var d0, d1, hy, hz, br, hA, d2, hB, d3, cW, cX, cY, d4, d5, d6, cZ int32
	var d7, hC, d8, bs, d9, bt, c0, bS, hD, ea, eb, ec, hE, hF, ed, ee int32
	var ef, hG, bu, L, hH, hI, hJ, hK, bT, eg, bU, hL, eh, ei, ej, hM int32
	var bv, hN, ek, el, bV, em, hO, at, bW, bX, bY, bZ, hP, hQ, en, au int32
	var N, hR, hS, eo, hT, b0, hU, c1, aF, hV, ep, c2, c3, c4, hW, hX int32
	var hY, c5, hZ, b1, b2, b3, b4, h0, eq, er, es, et, eu, h1, ev, h2 int32
	var ew, ex, ey, bw, ez, bx, c6, b5, h3, eA, eB, eC, h4, h5, eD, eE int32
	var eF, h6, by, O, h7, h8, h9, ia, b6, eG, b7, ib, eH, eI, eJ, ic int32
	var eK, id, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ie int32
	var eY, eZ, c7, ig, e0, e1, e2, e3, e4, aG, bz, e5, b8, c8, o, ih int32
	var b9, ii, ij, ca, J, ik, e6, e7, il, e8, e9, p, fa, av, Z, C int32
	var aa, fb, c9, fc, ab, im, in, da, aw, io, fd, db, fe, ff, ip, iq int32
	var cb, cc, ir, is, it, aH, iu, dc, fg, iv, fh, iw, cd, fi, fj, fk int32
	var fl, dd, bA, fm, fn, ix, bB, de, fo, ce, fp, bC, df, iy, fq, fr int32
	var fs, ft, fu, fv, fw, fx, iz, fy, aI, P, ac, ad, ae, iA, dg, fz int32
	var iB, fA, fB, dh, cf, cg, ch, bD, ci, cj, ck, cl, iC, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, iD, di, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, D, E, F, cm, d, fU, fV, j, af, aJ, fW, G, iE, bE, fX int32
	var iF, iG, iH, iI, cn, H, q, r, iJ, ax, iK, aK, iL, iM, fY, iN int32
	var dj, co, aL, iO, cp, dk, fZ, f0, iP, iQ, iR, f1, iS, cq, cr, cs int32
	var ay, az, iT, iU, iV, aM, iW, bF, iX, f2, iY, f3, iZ, dl, f4, f5 int32
	var f6, bG, f7, ct, bH, bI, i0, aN, f8, i1, i2, i3, f9, ga, gb, gc int32
	var gd, i4, i5, ge, gf, gg, dm, dn, gh, do, cu, dp, dq, i6, gi, gj int32
	var gk, bJ, dr, bK, aA, bL, bM, bN, i7, gl, ds, dt, du, dv, dw, dx int32
	var dy, i8, gm, ag, ah, Q, ai, aj, ak, al, R, am, i9, cv, gn, ja int32
	var gp, k, aB, aC, aD, s, t, u, v, w, x, y, z, A, jb, gq int32
	var cw, aO, dz, gr, bO, gs, an, jc, ao, jd, gt, gu, gv, gw, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, je, gx, aP, aQ, aE int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, jf, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, jg, jh, dN, ji int32
	var jj, jk, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, jl, jm, jn, jo, jp, jq, f, jr, js, jt int32
	var ju, jv int64
	g = 0
	gN = m.G1
	if gN == 2 {
		goto s
	}
	c = l0
	S = l1
	dO = g
	cx = g
	cy = g
	cz = g
	cA = g
	dP = g
	cB = g
	cC = g
	cD = g
	cE = g
	cF = g
	cG = g
	cH = g
	cI = g
	cJ = g
	dQ = g
	cK = g
	cL = g
	cM = g
	cN = g
t:
	he = m.G1
	if he == 2 {
		goto u
	}
	ap = g
v:
	hl = m.G1
	if hl == 0 {
		goto w
	}
	bP = dO
	h = dP
	bn = dQ
x:
	hp = m.G1
	dT = 0
	if base.B2i32(hp == dT)|base.B2i32(ap == dT) != 0 {
		goto y
	}
	bo = cx
z:
	hs = m.G1
	if hs == 0 {
		goto A
	}
	dV = bP
	l = cE
	n = cG
	B = cH
	I = cJ
B:
	cO = dV
	cP = bo
	cQ = cy
	cR = cz
	K = cA
	cS = cB
	T = cC
	U = cD
	aq = cF
	V = cI
	W = cK
	i = cL
	X = cM
	Y = cN
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto C
	}
	cT = cO
	ar = cP
	as = cR
	bQ = cS
D:
	hv = m.G1
	if hv == 0 {
		goto E
	}
	bp = cT
	bR = cQ
F:
	hx = m.G1
	if hx == 0 {
		goto G
	}
	at = bp
	bW = ar
	bX = bR
	bY = as
	bZ = bQ
H:
	hP = m.G1
	if hP == 0 {
		goto I
	}
	au = bX
	N = bY
J:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(ap == 1) != 0 {
		goto K
	}
	b0 = bW
L:
	hU = m.G1
	if hU == 0 {
		goto M
	}
	c2 = b0
	c3 = au
	c4 = N
N:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(ap == 2) != 0 {
		goto O
	}
	c5 = c2
P:
	hZ = m.G1
	if hZ == 0 {
		goto Q
	}
R:
	b1 = at
	b2 = c5
	b3 = c3
	b4 = c4
h:
	h0 = m.G1
	if h0 == 0 {
		goto S
	}
	eO = b1
	eP = b2
	eQ = b3
	eR = b4
T:
	eS = eO
	eT = eP
	eU = eQ
	eV = eR
	eW = K
	eX = bZ
U:
	ie = m.G1
	if ie == 0 {
		goto V
	}
	e1 = eS
	e2 = eU
	e3 = eV
	e4 = eX
W:
	aG = e1
	bz = eT
	e5 = e2
	b8 = e3
	c8 = eW
	o = e4
X:
	ih = m.G1
	if ih != 0 {
		goto Y
	}
	b9 = base.B2i32(4 < uint32(bz&255))
Z:
	ii = m.G1
	if ii == 0 {
		goto aa
	}
	ca = b9
	J = aq
ab:
	ik = m.G1
	if ik == 0 {
		goto ac
	}
	e9 = bz
	p = ca
	fa = c8
	av = U
	Z = V
ad:
	C = aG
	aa = e9
	fb = b8
	c9 = fa
	fc = T
	ab = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = m.G1
	if im == 0 {
		goto af
	}
	da = fb
	aw = fc
ag:
	io = m.G1
	if io == 0 {
		goto ah
	}
	cb = da
	cc = c9
ai:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(ap == 3) != 0 {
		goto aj
	}
	aH = aw
ak:
	iu = m.G1
	if iu == 0 {
		goto al
	}
	fj = cb
	fk = cc
	fl = ab
am:
	dd = fj
	bA = fk
	fm = aH
	fn = fl
an:
	ix = m.G1
	if ix == 0 {
		goto ao
	}
	bC = fm
	df = fn
ap:
	iy = m.G1
	if iy == 0 {
		goto aq
	}
	fr = C
	fs = dd
ar:
	ft = fr
	fu = fs
	fv = bA
	fw = bC
	fx = df
as:
	iz = m.G1
	if iz != 0 {
		goto at
	}
	fy = -2
au:
	aI = ft
	P = fy
	ac = fv
	ad = fw
	ae = fx
c:
	iA = m.G1
	if iA == 0 {
		goto av
	}
	fA = aI
	fB = ac
aw:
	dh = fA
	cf = aa
	cg = p
	ch = P
	bD = fB
	ci = ad
	cj = av
	ck = Z
	cl = ae
m:
	iC = m.G1
	if iC == 0 {
		goto ax
	}
	fC = dh
	fD = cf
	fE = cg
	fF = ch
	fG = bD
	fH = ci
	fI = cj
	fJ = J
	fK = ck
	fL = cl
ay:
	iD = m.G1
	if iD == 0 {
		goto az
	}
	fP = fC
	fQ = fE
	fR = fH
	fS = fI
	fT = fJ
	D = fL
	E = X
aA:
	F = fP
	cm = fD
	d = fQ
	fU = fF
	fV = fG
	j = fR
	af = fS
	aJ = fT
	fW = fK
	G = Y
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = m.G1
	if iE == 0 {
		goto aC
	}
	H = fU
	q = fV
	r = fW
aD:
	iJ = m.G1
	if iJ == 0 {
		goto aE
	}
	dj = cm
	co = q
	aL = af
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	cq = dj
	cr = co
	cs = aL
	ay = r
	az = G
aH:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(ap == 4) != 0 {
		goto aI
	}
	aM = cq
aJ:
	iW = m.G1
	if iW == 0 {
		goto aK
	}
	f4 = aM
	f5 = cr
	f6 = cs
aL:
	bG = f4
	f7 = f5
	ct = f6
	bH = ay
	bI = az
aM:
	i0 = m.G1
	if i0 == 0 {
		goto aN
	}
	f9 = bG
	ga = f7
	gb = ct
	gc = bH
	gd = bI
aO:
	i4 = m.G1
	if i4 == 0 {
		goto aP
	}
	gf = d
	gg = ga
aQ:
	dm = f9
	dn = gf
	gh = gg
	do = j
	cu = gb
	dp = gc
	dq = gd
aR:
	i6 = m.G1
	if i6 == 0 {
		goto aS
	}
	bJ = dm
	dr = dn
	bK = gh
	aA = do
	bL = cu
	bM = dp
	bN = dq
n:
	i7 = m.G1
	if i7 == 0 {
		goto aT
	}
	ds = bJ
	dt = dr
	du = bK
	dv = aA
	dw = bL
	dx = bM
	dy = bN
o:
	i8 = m.G1
	if i8 != 0 {
		goto aU
	}
	gm = F
aV:
	ag = ds
	ah = dt
	Q = H
	ai = du
	aj = dv
	ak = dw
	al = dx
	R = gm
	am = dy
d:
	i9 = m.G1
	if i9 == 0 {
		goto aW
	}
	gn = F
aX:
	ja = m.G1
	if ja != 0 {
		goto aY
	}
	gp = R
aZ:
	k = gp
	aB = ag
	aC = ah
	aD = Q
	s = ai
	t = aj
	u = ak
	v = aJ
	w = al
	x = D
	y = R
	z = E
	A = am
a:
	jb = m.G1
	if jb == 0 {
		goto a0
	}
	dA = k
	dB = aB
	dC = aC
	dD = aD
	dE = s
	dF = t
	dG = u
	dH = v
	dI = w
	dJ = x
	dK = y
	dL = z
	dM = A
p:
	je = m.G1
	if je != 0 {
		goto a1
	}
	gx = 1
a2:
	aP = c
	aQ = dA
	aE = gx
	aR = dC
	aS = dD
	aT = dE
	aU = o
	aV = dF
	aW = dG
	aX = dH
	aY = dI
	aZ = dJ
	a0 = dK
	a1 = dL
	a2 = dM
e:
	jf = m.G1
	if jf == 0 {
		goto a3
	}
	gy = aP
	gz = aQ
	gA = aE
	gB = aR
	gC = aS
	gD = aT
	gE = aU
	gF = aV
	gG = aW
	gH = aX
	gI = aY
	gJ = aZ
	gK = a0
	gL = a1
	gM = a2
a4:
	jg = m.G1
	if jg == 0 {
		goto a5
	}
	dN = gy
a6:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(ap == 5) != 0 {
		goto a7
	}
a8:
	jk = m.G1
	if jk == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 88
	gR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	gT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ha = *(*int32)(unsafe.Add(a, uint32(e)+76))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+84))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = gS
	S = hd
	dO = gT
	cx = gU
	cy = gV
	cz = gW
	cA = gX
	dP = gY
	cB = gZ
	cC = g0
	cD = g1
	cE = g2
	cF = g3
	cG = g4
	cH = g5
	cI = g6
	cJ = g7
	dQ = g8
	cK = g9
	cL = ha
	cM = hb
	cN = hc
	goto t
b:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bm
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bl
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 88
	m.StepsLeft = b
	return 0
u:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	ap = hk
	goto v
w:
	hm = m.G0
	dR = hm - 32
	m.G0 = dR
	dS = c + 8
	hn = *(*int32)(unsafe.Add(a, uint32(dS)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	bP = ho
	h = dR
	bn = dS
	goto x
y:
	m.StepsLeft = b - 1
	hq = m.T0[bP].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		a3 = c
		a4 = bP
		a5 = cx
		a6 = cy
		a7 = cz
		a8 = cA
		a9 = cB
		ba = cC
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cJ
		bi = cK
		bj = cL
		bk = cM
		bl = cN
		bm = 0
		goto b
	}
	bo = hq
	goto z
A:
	ht = base.B2i32(bo == -1)
	if bo == -1 {
		goto ba
	}
	dU = bo
bb:
	dV = ht
	l = c + 20
	n = c + 12
	B = dU
	I = c + 16
	goto B
ba:
	dU = 0
	goto bb
C:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dX = int32(1) << (uint(dW) % 32)
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	cT = base.B2i32(dX == dY)
	ar = dW
	as = dX
	bQ = dY
	goto D
E:
	if cT == 0 {
		goto bc
	}
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = dZ
	bR = base.B2i32(uint32(dZ) < 4)
	goto F
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hw = base.B2i32(cU != -1)
	if cU != -1 {
		aG = cU
		bz = ar
		e5 = hw
		b8 = as
		c8 = K
		o = bQ
		goto X
	}
	goto bd
G:
	if bR == 0 {
		goto be
	}
	d0 = bR
	d1 = bQ
bf:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	hy = base.B2i32(uint32(ar) < 5)
	if uint32(ar) < 5 {
		cW = hy
		cX = d0
		cY = K
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[71])))
	br = hz << 2
	hA = base.B2i32(br == 0)
	if br == 0 {
		cW = br
		cX = hA
		cY = K
		goto q
	}
	d2 = int32(8) << (uint(ar) % 32)
	hB = *(*int32)(unsafe.Add(a, uint32(l)))
	d3 = int32(int64(d2) + int64(hB))
	base.MemoryFill(m, d3, int32(0), br)
	cW = br
	cX = d3
	cY = d2
q:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(d4) < uint32(d5) {
		goto bg
	}
bh:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eS = cW
	eT = hM
	eU = cX
	eV = as
	eW = cY
	eX = d1
	goto U
bi:
	bv = bq - 1
	if 134217728 <= uint32(bv) {
		gy = c
		gz = bp
		gA = bv
		gB = cV
		gC = as
		gD = K
		gE = bq
		gF = T
		gG = U
		gH = aq
		gI = V
		gJ = W
		gK = i
		gL = X
		gM = Y
		goto a4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hN
	ek = 32 - base.I32_clz(bv)
	el = 2
	if uint32(el) < uint32(ek) {
		goto bj
	}
	bV = el
bk:
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bV)
	em = bV << 3
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(em)+uint32(_consts[72]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+9)) = uint16(hO)
	at = int32(8) << (uint(bV) % 32)
	bW = bv
	bX = base.B2i32(uint32(bv) < 16)
	bY = em
	bZ = bq
	goto H
be:
	bq = bp << 1
	cV = base.B2i32(uint32(bq) <= uint32(as))
	if cV&base.B2i32(uint32(as) < uint32(bp<<2)) == 0 {
		goto bi
	}
	d0 = cV
	d1 = bq
	goto bf
bg:
	d6 = c + 20
	cZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = c + 2
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bs = int32(int64(cZ) + int64(int32(8)<<(uint(d8)%32)))
	d9 = c + 12
	bt = 0
	c0 = d4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = cZ + c0<<3
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hD != -1 {
		goto bm
	}
	ei = bt
bn:
	ej = c0 + 1
	if ej != d5 {
		bt = ei
		c0 = ej
		goto bl
	}
	goto bh
bm:
	ea = cZ + bt<<3
	if bS != ea {
		goto bo
	}
bp:
	if base.B2i32(uint32(d8) < 5)|base.B2i32(bs == 0) != 0 {
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ec = -1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ed = *(*int32)(unsafe.Add(a, uint32(bS)))
	ee = ed
	ef = ed
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(eb) {
		goto br
	}
	bu = 0
bs:
	L = ee & int32(int64(ec<<(uint(hE)%32))^int64(ec))
	switch hF {
	case 0:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	default:
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hK
i:
	if 2 <= uint32(bT) {
		goto bw
	}
	bU = bt + 2
	switch hC {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
f:
	hL = *(*int32)(unsafe.Add(a, uint32(d9)))
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = hL + eh
	ei = bt + eh
	goto bn
bo:
	ju = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(ea))) = ju
	goto bp
br:
	hG = *(*int32)(unsafe.Add(a, uint32(d6)))
	bu = int32(int64(hG) + int64(int32(8)<<(uint(eb)%32)))
	goto bs
bv:
	hJ = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hJ
	goto i
bu:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(bu+L<<1))))
	bT = hI
	goto i
bt:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(L+bu))))
	bT = hH
	goto i
bw:
	eg = int32(uint32(ef) >> 11)
	ee = eg + L*5 + 1
	ef = eg
	goto bq
bz:
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
	goto f
by:
	*(*uint16)(unsafe.Add(a, uint32(bs+L<<1))) = uint16(bU)
	goto f
bx:
	*(*uint8)(unsafe.Add(a, uint32(L+bs))) = uint8(bU)
	goto f
bj:
	bV = ek
	goto bk
I:
	if bX != 0 {
		c2 = bW
		c3 = bX
		c4 = bY
		goto N
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[71])))
	en = hQ << 2
	au = en + at
	N = en
	goto J
K:
	m.StepsLeft = b - 1
	hS = Fn4485(m, au)
	a = m.M
	b = m.StepsLeft
	eo = 1
	hT = m.G1
	if hT == eo {
		a3 = c
		a4 = at
		a5 = bW
		a6 = au
		a7 = N
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = B
		bg = V
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = eo
		goto b
	}
	b0 = hS
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b0
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c1
	aF = at + b0
	hV = base.B2i32(aF == c1)
	if aF == c1 {
		b1 = hV
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	ep = base.B2i32(N == 0)
	if N == 0 {
		b1 = ep
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	base.MemoryFill(m, aF, int32(0), N)
	b1 = ep
	b2 = aF
	b3 = au
	b4 = N
	goto h
O:
	m.StepsLeft = b - 1
	hX = Fn4485(m, at)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a3 = c
		a4 = at
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = B
		bg = V
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = 2
		goto b
	}
	c5 = hX
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c5
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto R
S:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(eq)
	er = h + 8
	es = *(*int32)(unsafe.Add(a, uint32(c+4)))
	et = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(es) < uint32(et) {
		goto bA
	}
bB:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(5 <= uint32(ic)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, eK)
	a = m.M
	b = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eL)
	eM = c + 1
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+9)))
	*(*uint16)(unsafe.Add(a, uint32(eM))) = uint16(eN)
	eO = eM
	eP = eL
	eQ = eN
	eR = eK
	goto T
bA:
	eu = 20
	h1 = *(*int32)(unsafe.Add(a, uint32(c+eu)))
	ev = h + 10
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	ex = h + 28
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bw = int32(int64(ey) + int64(int32(8)<<(uint(ew)%32)))
	ez = h + eu
	bx = eq
	c6 = es
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = h1 + c6<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if h3 != -1 {
		goto bD
	}
	eI = bx
bE:
	eJ = c6 + 1
	if eJ != et {
		bx = eI
		c6 = eJ
		goto bC
	}
	goto bB
bD:
	eA = ey + bx<<3
	if b5 != eA {
		goto bF
	}
bG:
	if base.B2i32(uint32(ew) < 5)|base.B2i32(bw == 0) != 0 {
		goto g
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	eC = -1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	eE = eD
	eF = eD
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(eB) {
		goto bI
	}
	by = 0
bJ:
	O = eE & int32(int64(eC<<(uint(h4)%32))^int64(eC))
	switch h5 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	ia = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = ia
j:
	if 2 <= uint32(b6) {
		goto bN
	}
	b7 = bx + 2
	switch h2 {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
g:
	ib = *(*int32)(unsafe.Add(a, uint32(ez)))
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = ib + eH
	eI = bx + eH
	goto bE
bF:
	jv = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = jv
	goto bG
bI:
	h6 = *(*int32)(unsafe.Add(a, uint32(ex)))
	by = int32(int64(h6) + int64(int32(8)<<(uint(eB)%32)))
	goto bJ
bM:
	h9 = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = h9
	goto j
bL:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(by+O<<1))))
	b6 = h8
	goto j
bK:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+by))))
	b6 = h7
	goto j
bN:
	eG = int32(uint32(eF) >> 11)
	eE = eG + O*5 + 1
	eF = eG
	goto bH
bQ:
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
	goto g
bP:
	*(*uint16)(unsafe.Add(a, uint32(bw+O<<1))) = uint16(b7)
	goto g
bO:
	*(*uint8)(unsafe.Add(a, uint32(O+bw))) = uint8(b7)
	goto g
V:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eZ
	c7 = c + 3
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	e0 = ig + 1
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(e0)
	e1 = eY
	e2 = e0
	e3 = c7
	e4 = eZ
	goto W
Y:
	b9 = e5
	goto Z
aa:
	if b9 != 0 {
		fC = aG
		fD = bz
		fE = b9
		fF = b8
		fG = c8
		fH = T
		fI = U
		fJ = aq
		fK = V
		fL = W
		goto ay
	}
	ij = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = base.B2i32(uint32(aG) < uint32(o))
	J = ij
	goto ab
ac:
	if ca != 0 {
		e6 = 3
		e7 = c + e6
		il = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
		e8 = *(*int32)(unsafe.Add(a, uint32(l)))
		e9 = e8 + aG<<(uint(e6)%32)
		p = e8
		fa = J
		av = e7
		Z = il
		goto ad
	}
	dh = aG
	cf = bz
	cg = ca
	ch = b8
	bD = J
	ci = T
	cj = U
	ck = V
	cl = W
	goto m
af:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	da = 0
	aw = base.B2i32(B != in)
	goto ag
ah:
	if aw != 0 {
		dd = da
		bA = c9
		fm = aw
		fn = ab
		goto an
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	db = base.B2i32(fd != S)
	if db != 0 {
		ip = *(*int32)(unsafe.Add(a, uint32(bn)))
		iq = *(*int32)(unsafe.Add(a, uint32(ip)))
		cb = fd
		cc = iq
		goto ai
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	ff = base.B2i32(p != fe)
	if p != fe {
		ft = ff
		fu = C
		fv = db
		fw = aw
		fx = ab
		goto as
	}
	aI = ff
	P = C
	ac = db
	ad = aw
	ae = ab
	goto c
aj:
	m.StepsLeft = b - 1
	is = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, S, cb)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		a3 = c
		a4 = C
		a5 = aa
		a6 = p
		a7 = cb
		a8 = cc
		a9 = o
		ba = aw
		bb = av
		bc = l
		bd = J
		be = n
		bf = B
		bg = Z
		bh = I
		bi = ab
		bj = i
		bk = X
		bl = Y
		bm = 3
		goto b
	}
	aH = is
	goto ak
al:
	dc = -2
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	iv = base.B2i32(Z != fg)
	if Z != fg {
		aI = C
		P = dc
		ac = iv
		ad = aH
		ae = ab
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	iw = base.B2i32(o != fh)
	if o != fh {
		aI = C
		P = dc
		ac = iw
		ad = aH
		ae = ab
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = base.B2i32(J != cd)
	if J != cd {
		aI = C
		P = dc
		ac = cd
		ad = aH
		ae = fi
		goto c
	}
	fj = base.B2i32(aH == 0)
	fk = cd
	fl = fi
	goto am
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	de = base.B2i32(bB != p)
	if bB != p {
		goto r
	}
	if dd != 0 {
		goto r
	}
	fo = aa + 8
	ce = C + 1
	fp = base.B2i32(o != ce)
	if o != ce {
		C = ce
		aa = fo
		fb = fp
		c9 = bA
		fc = bB
		ab = de
		goto ae
	}
	dh = ce
	cf = fo
	cg = p
	ch = fp
	bD = bA
	ci = bB
	cj = av
	ck = Z
	cl = de
	goto m
r:
	bC = bB
	df = de
	goto ap
aq:
	fq = base.B2i32(p == bC)
	if p == bC {
		aI = fq
		P = C
		ac = bA
		ad = bC
		ae = df
		goto c
	}
	fr = fq
	fs = C
	goto ar
at:
	fy = fu
	goto au
av:
	dg = P + 2
	switch dg {
	case 0:
		cO = dg
		cP = aa
		cQ = p
		cR = P
		K = ac
		cS = o
		T = ad
		U = av
		aq = J
		V = Z
		W = ae
		goto l
	case 1:
	default:
		dA = dg
		dB = aa
		dC = p
		dD = P
		dE = ac
		dF = ad
		dG = av
		dH = J
		dI = Z
		dJ = ae
		dK = i
		dL = X
		dM = Y
		goto p
	}
	fz = c + 12
	iB = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = fz
	fB = iB
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bD + 1
	k = -1
	aB = cf
	aC = cg
	aD = ch
	s = bD
	t = ci
	u = cj
	v = J
	w = ck
	x = cl
	y = i
	z = X
	A = Y
	goto a
az:
	di = -1
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	fN = c + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fP = B & int32(int64(di<<(uint(fO)%32))^int64(di))
	fQ = di
	fR = fM
	fS = fO
	fT = B
	D = fM
	E = fN
	goto aA
aC:
	bE = int32(int64(j) + int64(int32(8)<<(uint(cm)%32)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch fX {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	iI = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iI
k:
	H = cn
	q = bE
	r = fX
	goto aD
bT:
	iH = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iH
	goto k
bS:
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+bE))))
	cn = iG
	goto k
bR:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(F+bE))))
	cn = iF
	goto k
aE:
	switch H {
	case 0:
		goto bU
	case 1:
		f9 = cm
		ga = q
		gb = af
		gc = r
		gd = G
		goto aO
	default:
	}
	fY = D + H<<3
	iN = *(*int32)(unsafe.Add(a, uint32(fY-16)))
	dj = 1
	co = fY
	aL = base.B2i32(B != iN)
	goto aF
bU:
	ax = c + 12
	iK = *(*int32)(unsafe.Add(a, uint32(ax)))
	aK = iK + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = aK
	if d == -1 {
		k = F
		aB = ax
		aC = d
		aD = H
		s = q
		t = j
		u = af
		v = aK
		w = r
		x = D
		y = i
		z = E
		A = G
		goto a
	}
	switch r {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bW:
	iM = 0
	*(*uint16)(unsafe.Add(a, uint32(q+d<<1))) = uint16(iM)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bV:
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(iL)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
aG:
	if aL != 0 {
		bG = dj
		f7 = co
		ct = aL
		bH = r
		bI = G
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co-12)))
	dk = base.B2i32(cp != S)
	if dk != 0 {
		iP = *(*int32)(unsafe.Add(a, uint32(n)))
		iQ = *(*int32)(unsafe.Add(a, uint32(bn)))
		iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
		f1 = c + 3
		iS = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
		cq = cp
		cr = f1
		cs = iS
		ay = iP
		az = iR
		goto aH
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	f0 = base.B2i32(j == fZ)
	if j == fZ {
		ds = cp
		dt = f0
		du = dk
		dv = j
		dw = aL
		dx = r
		dy = G
		goto o
	}
	ag = cp
	ah = f0
	Q = -2
	ai = dk
	aj = j
	ak = aL
	al = r
	R = i
	am = G
	goto d
aI:
	m.StepsLeft = b - 1
	iU = m.T0[az].(func(*base.Module, int32, int32) int32)(m, S, cq)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a3 = c
		a4 = F
		a5 = cq
		a6 = d
		a7 = H
		a8 = cr
		a9 = o
		ba = j
		bb = cs
		bc = l
		bd = aJ
		be = n
		bf = B
		bg = ay
		bh = I
		bi = D
		bj = i
		bk = E
		bl = az
		bm = 4
		goto b
	}
	aM = iU
	goto aJ
aK:
	bF = cs & 255
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	f2 = base.B2i32(bF == iX)
	if f2 == 0 {
		goto bY
	}
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	f3 = base.B2i32(o == iY)
	if f3 == 0 {
		goto bZ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = base.B2i32(ay == iZ)
	if dl == 0 {
		goto b0
	}
	f4 = base.B2i32(aM != 0)
	f5 = dl
	f6 = bF
	goto aL
bY:
	ag = aM
	ah = d
	Q = -2
	ai = f2
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
bZ:
	ag = aM
	ah = d
	Q = -2
	ai = f3
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
b0:
	ag = aM
	ah = d
	Q = -2
	ai = dl
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
aN:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	f8 = base.B2i32(j != aN)
	if j != aN {
		bJ = bG
		dr = d
		bK = aN
		aA = f8
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i1 = base.B2i32(bG == 0)
	if bG == 0 {
		bJ = i1
		dr = d
		bK = aN
		aA = f8
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dm = i3
	dn = d
	gh = aN
	do = aN
	cu = i2
	dp = bH
	dq = bI
	goto aR
aP:
	i5 = base.B2i32(d == -1)
	if d == -1 {
		goto b1
	}
	ge = d
b2:
	gf = ge
	gg = i5
	goto aQ
b1:
	ge = F
	goto b2
aS:
	gi = -1
	gj = int32(int64(gi<<(uint(cu)%32)) ^ int64(gi))
	gk = int32(uint32(aJ) >> 11)
	F = gj & (gk + F*5 + 1)
	cm = dm
	d = dn
	fU = H
	fV = gj
	j = do
	af = cu
	aJ = gk
	fW = dp
	G = dq
	goto aB
aT:
	gl = base.B2i32(aA == 0)
	if aA == 0 {
		ds = bJ
		dt = gl
		du = bK
		dv = aA
		dw = bL
		dx = bM
		dy = bN
		goto o
	}
	ag = bJ
	ah = gl
	Q = -2
	ai = bK
	aj = aA
	ak = bL
	al = bM
	R = i
	am = bN
	goto d
aU:
	gm = i
	goto aV
aW:
	cv = Q + 2
	switch cv {
	case 0:
		cO = cv
		cP = ag
		cQ = ah
		cR = Q
		K = ai
		cS = o
		T = aj
		U = ak
		aq = aJ
		V = al
		W = D
		i = R
		X = E
		Y = am
		goto l
	case 1:
	default:
		dA = cv
		dB = ag
		dC = ah
		dD = Q
		dE = ai
		dF = aj
		dG = ak
		dH = aJ
		dI = al
		dJ = D
		dK = R
		dL = E
		dM = am
		goto p
	}
	gn = cv
	goto aX
aY:
	gp = gn
	goto aZ
a0:
	gq = c + 16
	cw = *(*int32)(unsafe.Add(a, uint32(gq)))
	aO = cw + 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = aO
	dz = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gr = dz + cw<<3
	*(*int32)(unsafe.Add(a, uint32(gr))) = B
	*(*int32)(unsafe.Add(a, uint32(gr+4))) = S
	bO = 0
	if k == -1 {
		aP = c
		aQ = k
		aE = bO
		aR = aO
		aS = cw
		aT = s
		aU = dz
		aV = t
		aW = u
		aX = v
		aY = w
		aZ = x
		a0 = y
		a1 = z
		a2 = A
		goto e
	}
	gs = 2
	an = cw + gs
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(int64(dz) + int64(int32(8)<<(uint(jc)%32)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c+gs))))
	switch jd {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	default:
	}
	gw = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gw))) = an
	aP = gw
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b5:
	gv = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gv))) = an
	aP = gv
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b4:
	gu = ao + k<<1
	*(*uint16)(unsafe.Add(a, uint32(gu))) = uint16(an)
	aP = gu
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b3:
	gt = k + ao
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(an)
	aP = gt
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
a1:
	gx = dB
	goto a2
a3:
	m.G0 = h + 32
	m.StepsLeft = b
	return aE
a5:
	jh = *(*int32)(unsafe.Add(a, _consts[73]))
	dN = jh
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3887(m, dN, 16861563, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		a3 = dN
		a4 = gz
		a5 = gA
		a6 = gB
		a7 = gC
		a8 = gD
		a9 = gE
		ba = gF
		bb = gG
		bc = l
		bd = gH
		be = n
		bf = B
		bg = gI
		bh = I
		bi = gJ
		bj = gK
		bk = gL
		bl = gM
		bm = 5
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, fp, fq, fr, fs, ft, y, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, s, c, d, cG, cH, bS, aM, aN, X, cI, J, fF, fG, fH int32
	var fI, fJ, fK, fL, e, fM, fN, cJ, fO, S, aO, ao, fP, fQ, cK, cL int32
	var bT, aP, fR, cM, bU, fS, cN, fT, fU, aQ, fV, cO, cP, fW, fX, aR int32
	var ap, fY, cQ, cR, aS, aq, aT, aU, fZ, cS, f0, f1, cT, f2, cU, aV int32
	var f3, cV, cW, f4, f5, bV, f6, cX, cY, cZ, c0, f7, f8, c1, c2, bW int32
	var ar, G, aW, f9, ga, as, gb, at, gc, gd, ge, bX, gf, Y, aX, gg int32
	var c3, c4, c5, c6, gh, aY, u, au, gi, c7, gj, gk, c8, av, aZ, gl int32
	var gm, gn, bY, gp, c9, bZ, b0, gq, a0, gr, a1, da, db, dc, gs, dd int32
	var gt, de, b1, gu, a2, f, aw, z, w, H, gv, gw, df, gx, dg, dh int32
	var a3, a4, gy, di, gz, gA, gB, dj, gC, gD, dk, ax, b2, gE, dl, dm int32
	var ay, a5, gF, dn, gG, gH, gI, do, az, gJ, dp, dq, a6, Z, aa, gK int32
	var dr, a7, gL, b3, gM, gN, gO, gP, gQ, ab, gR, gS, gT, gU, gV, gW int32
	var b4, a8, a9, ba, ds, dt, gX, gY, gZ, g0, g1, g2, g3, b5, g4, g5 int32
	var b6, du, g6, g7, g8, bb, bc, b7, g9, dv, dw, ha, hb, L, hc, hd int32
	var dx, bd, be, b8, he, dy, dz, dA, hf, dB, dC, dD, dE, hg, dF, hh int32
	var hi, dG, dH, dI, dJ, hj, hk, hl, hm, hn, ho, ac, hp, hq, hr, dK int32
	var hs, v, ht, dL, b9, hu, hv, hw, ad, hx, hy, dM, dN, aA, bf, hz int32
	var dO, hA, hB, hC, dP, bg, hD, dQ, hE, hF, hG, hH, hI, dR, hJ, hK int32
	var N, bh, hL, hM, hN, hO, hP, hQ, hR, aB, hS, ca, hT, hU, dS, dT int32
	var dU, cb, hV, dV, hW, hX, hY, dW, hZ, h0, h1, h2, h3, h4, h5, bi int32
	var h6, h7, h8, h9, ia, ib, dX, ic, id, ie, ig, ih, ii, dY, ij, cc int32
	var ik, dZ, il, d0, d1, d2, d3, d4, im, in, d5, T, d6, bj, d7, O int32
	var bk, d8, ae, io, ip, cd, bl, U, iq, d9, ea, bm, bn, ir, eb, is int32
	var it, iu, ec, bo, iv, ed, ee, iw, ix, ce, iy, ef, cf, eg, iz, cg int32
	var ch, iA, eh, bp, ci, iB, ei, iC, cj, bq, br, aC, iD, ej, ek, bs int32
	var bt, iE, el, iF, iG, iH, em, bu, iI, en, eo, iJ, iK, ck, iL, ep int32
	var cl, eq, iM, er, cm, es, et, cn, bv, bw, iN, co, iO, iP, iQ, iR int32
	var iS, af, iT, iU, iV, iW, iX, iY, cp, bx, by, bz, eu, ev, iZ, i0 int32
	var i1, i2, i3, i4, i5, cq, i6, i7, cr, ew, i8, i9, ja, bA, bB, cs int32
	var jb, ex, ey, jc, jd, P, je, jf, ez, bC, bD, ct, jg, eA, eB, eC int32
	var jh, eD, eE, eF, eG, ji, eH, jj, jk, eI, eJ, eK, eL, jl, jm, jn int32
	var jo, jp, jq, ag, jr, js, jt, eM, ju, t, jv, aD, cu, cv, eN, bE int32
	var eO, jw, cw, eP, eQ, jx, eR, eS, aE, eT, jy, jz, eU, bF, bG, aF int32
	var jA, eV, cx, cy, jB, eW, eX, bH, Q, V, ah, ai, aj, ak, jC, eY int32
	var jD, jE, jF, eZ, bI, jG, e0, e1, jH, jI, cz, al, jJ, W, e2, cA int32
	var e3, aG, am, aH, aI, jK, e4, bJ, an, jL, e5, jM, e6, jN, bK, aJ int32
	var jO, jP, jQ, cB, jR, cC, bL, jS, jT, jU, e7, K, g, x, A, B int32
	var C, D, E, jV, bM, jW, jX, e8, e9, aK, bN, jY, fa, jZ, j0, j1 int32
	var fb, bO, j2, fc, j3, j4, j5, j6, j7, fd, j8, j9, R, bP, ka, kb int32
	var kc, kd, ke, kf, kg, aL, kh, cD, ki, kj, fe, ff, fg, cE, kk, fh int32
	var kl, km, kn, fi, ko, kp, kq, kr, ks, kt, ku, bQ, kv, kw, kx, ky int32
	var kz, kA, fj, kB, kC, kD, kE, kF, kG, kH, fk, fl, fm, fn, kI, cF int32
	var kJ, kK, kL, kM, kN, fo, bR, kO, h, i, j, k, l, n, o, p int32
	var q, r, kP, kQ, kR, kS, kT, kU, F, kV, kW, kX int32
	_, _ = hY, kn
	I = 0
	fp = m.G1
	if fp == 2 {
		goto y
	}
	s = l0
	c = l1
	d = l2
	cG = I
	cH = I
	bS = I
	aM = I
	aN = I
	X = I
	cI = I
	J = I
z:
	fF = m.G1
	if fF == 2 {
		goto A
	}
	e = I
B:
	fM = m.G1
	if fM == 0 {
		goto C
	}
	S = cG
	aO = cH
	ao = cI
D:
	fP = m.G1
	if fP == 0 {
		goto E
	}
	bT = aO
	aP = bS
F:
	fR = m.G1
	if aP != 0 {
		goto G
	}
	cM = 1
H:
	bU = 0
	fS = m.G1
	if base.B2i32(fS == bU)|base.B2i32(e == bU) != 0 {
		goto I
	}
	cN = bU
J:
	if cN != 0 {
		goto K
	}
	aQ = bT
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	aS = aQ
	aq = aP
	aT = aM
	aU = aN
N:
	fZ = m.G1
	if aq != 0 {
		goto O
	}
	cS = 1
P:
	if cS != 0 {
		goto Q
	}
	aV = aS
R:
	f3 = m.G1
	if f3 == 0 {
		goto S
	}
	cX = aV
	cY = aq
	cZ = aT
	c0 = aU
T:
	f7 = m.G1
	if f7 != 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[74]))
	c1 = f8
	c2 = 1
V:
	bW = cY
	ar = cZ
	G = c1
	aW = c2
l:
	f9 = m.G1
	if f9 == 0 {
		goto W
	}
	as = bW
X:
	gb = m.G1
	if gb == 0 {
		goto Y
	}
	at = aW
Z:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
	bX = S
ab:
	gf = m.G1
	if gf == 0 {
		K = s
		g = bX
		x = at
		A = as
		B = ar
		C = G
		D = X
		E = J
		goto b
	}
	Y = bX
	aX = at
ac:
	gg = m.G1
	if gg == 0 {
		goto ad
	}
	aY = as
	u = ar
	au = X
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	av = aX
	aZ = aY
ag:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
	bY = Y
ai:
	gp = m.G1
	if gp == 0 {
		K = s
		g = bY
		x = av
		A = aZ
		B = u
		C = G
		D = au
		E = J
		goto b
	}
	c9 = bY
	bZ = av
	b0 = aZ
aj:
	gq = m.G1
	if gq != 0 {
		goto ak
	}
	a0 = base.B2i32(u&4096 == 0)
al:
	gr = m.G1
	if gr == 0 {
		goto am
	}
	a2 = a0
	f = bZ
	aw = b0
	z = G
	w = au
	H = J
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	a3 = a2
	a4 = aw
ap:
	gy = m.G1
	if a4 != 0 {
		goto aq
	}
	di = 1
ar:
	if di != 0 {
		goto as
	}
	ax = a3
	b2 = u
at:
	gE = m.G1
	if gE == 0 {
		goto au
	}
	ay = a4
	a5 = b2
av:
	gF = m.G1
	if ay != 0 {
		goto aw
	}
	dn = 1
ax:
	if dn != 0 {
		goto ay
	}
	az = a5
az:
	gJ = m.G1
	if gJ == 0 {
		goto aA
	}
	dq = ax
aB:
	a6 = dq
	Z = ay
	aa = az
f:
	gK = m.G1
	if gK == 0 {
		goto aC
	}
	a7 = a6
aD:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
	v = s
aF:
	ht = m.G1
	if ht == 0 {
		goto aG
	}
	b9 = a7
aH:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 7) != 0 {
		goto aI
	}
	ad = b9
aJ:
	hx = m.G1
	if hx == 0 {
		goto aK
	}
	aA = Z
	bf = aa
aL:
	hz = m.G1
	if aA != 0 {
		goto aM
	}
	dO = 1
aN:
	if dO != 0 {
		goto aO
	}
	bg = bf
aP:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 9) != 0 {
		goto aQ
	}
aR:
	ih = m.G1
	if ih == 0 {
		goto aS
	}
	d1 = v
	d2 = ad
	d3 = aA
	d4 = bg
aT:
	im = m.G1
	if im == 0 {
		goto aU
	}
	T = d1
	d6 = d2
	bj = f
	d7 = d3
	O = d4
	bk = z
	d8 = w
	ae = H
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	cd = d6
	bl = d7
	U = d8
aX:
	iq = m.G1
	if iq == 0 {
		goto aY
	}
	bm = cd
	bn = bl
aZ:
	ir = m.G1
	if bn != 0 {
		goto a0
	}
	eb = 1
a1:
	if eb != 0 {
		goto a2
	}
	bo = bm
a3:
	iv = m.G1
	if iv == 0 {
		goto a4
	}
	ef = bo
a5:
	cf = ef
	eg = bn
a6:
	iz = m.G1
	if iz == 0 {
		goto a7
	}
	bp = cf
	ci = eg
a8:
	iB = m.G1
	if iB == 0 {
		goto a9
	}
	cj = bp
	bq = bj
	br = ci
	aC = bk
ba:
	iD = m.G1
	if iD == 0 {
		goto bb
	}
	bs = cj
	bt = br
bc:
	iE = m.G1
	if bt != 0 {
		goto bd
	}
	el = 1
be:
	if el != 0 {
		goto bf
	}
	bu = bs
bg:
	iI = m.G1
	if iI == 0 {
		goto bh
	}
	ep = bu
bi:
	cl = ep
	eq = bt
bj:
	iM = m.G1
	if iM == 0 {
		goto bk
	}
	cn = cl
	bv = bq
	bw = eq
bl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 12) != 0 {
		goto bm
	}
	t = cn
bn:
	jv = m.G1
	if jv == 0 {
		goto bo
	}
	bH = T
	Q = bv
	V = bw
	ah = O
	ai = aC
	aj = U
	ak = ae
bp:
	jC = m.G1
	if V != 0 {
		goto bq
	}
	eY = 1
br:
	if eY != 0 {
		goto bs
	}
	bI = bH
bt:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	W = bI
	e2 = t
	cA = Q
	e3 = V
	aG = ah
	am = ai
	aH = aj
	aI = ak
bv:
	jK = m.G1
	if jK == 0 {
		goto bw
	}
	bJ = e2
	an = e3
bx:
	jL = m.G1
	if jL == 0 {
		goto by
	}
	bK = bJ
	aJ = cA
bz:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 14) != 0 {
		goto bA
	}
	cB = bK
bB:
	jR = m.G1
	if jR == 0 {
		K = W
		g = cB
		x = aJ
		A = an
		B = aG
		C = am
		D = aH
		E = aI
		goto b
	}
	cC = cB
	bL = aJ
bC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 15) != 0 {
		goto bD
	}
	e7 = cC
bE:
	K = W
	g = e7
	x = bL
	A = an
	B = aG
	C = am
	D = aH
	E = aI
b:
	jV = m.G1
	if jV != 0 {
		goto bF
	}
	bM = base.B2i32(d == 0)
bG:
	jW = m.G1
	if jW == 0 {
		goto bH
	}
	aK = bM
	bN = d
bI:
	jY = m.G1
	if aK != 0 {
		goto bJ
	}
	fa = 1
bK:
	if fa != 0 {
		goto bL
	}
	bO = bN
bM:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 17) != 0 {
		goto bN
	}
bO:
	kF = m.G1
	if kF == 0 {
		goto bP
	}
	fl = aK
bQ:
	fm = fl
	fn = bO
bR:
	kI = m.G1
	if kI != 0 {
		goto bS
	}
	cF = base.B2i32(g == 0)
bT:
	kJ = m.G1
	if kJ == 0 {
		goto bU
	}
bV:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 18) != 0 {
		goto bW
	}
c:
	kN = m.G1
	if kN != 0 {
		goto bX
	}
	fo = g
bY:
	bR = fo
g:
	kO = m.G1
	if kO == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 44
	ft = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = fu
	c = fE
	d = fv
	cG = fw
	cH = fx
	bS = fy
	aM = fz
	aN = fA
	X = fB
	cI = fC
	J = fD
	goto z
a:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = r
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 44
	m.StepsLeft = b
	return 0
A:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	e = fL
	goto B
C:
	fN = m.G0
	cJ = fN - 16
	m.G0 = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = fO
	aO = base.B2i32(d == 0)
	ao = cJ
	goto D
E:
	if aO != 0 {
		cX = aO
		cY = bS
		cZ = aM
		c0 = aN
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = 127
	cL = int32(uint32(fQ)>>22) & cK
	bT = cL
	aP = base.B2i32(cL != cK)
	goto F
G:
	cM = fR
	goto H
I:
	cN = cM
	goto J
K:
	m.StepsLeft = b - 1
	fT = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = s
		i = d
		j = S
		k = bT
		l = aP
		n = aM
		o = aN
		p = X
		q = J
		r = 0
		goto a
	}
	aQ = fT
	goto L
M:
	cO = 0
	if aQ < cO {
		aR = cO
		goto m
	}
	cP = aQ & 16777215
	fW = *(*int32)(unsafe.Add(a, _consts[53]))
	if fW <= cP {
		aR = 0
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cP<<4)+uint32(_consts[54])))
	aR = fX
m:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = base.B2i32(uint32(ap&532676608) < 12582912)
	if uint32(ap&532676608) < 12582912 {
		bW = fY
		ar = ap
		G = aR
		aW = 1
		goto l
	}
	cQ = 127
	cR = int32(uint32(ap)>>22) & cQ
	aS = cR
	aq = base.B2i32(cR != cQ)
	aT = ap
	aU = aR
	goto N
O:
	cS = fZ
	goto P
Q:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 1) != 0 {
		goto b0
	}
	cU = aS
b1:
	aV = cU
	goto R
b0:
	m.StepsLeft = b - 1
	f1 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	cT = 1
	f2 = m.G1
	if f2 == cT {
		h = s
		i = d
		j = S
		k = aS
		l = aq
		n = aT
		o = aU
		p = X
		q = J
		r = cT
		goto a
	}
	cU = f1
	goto b1
S:
	cV = 0
	if aV < cV {
		bV = cV
		goto n
	}
	cW = aV & 16777215
	f4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if f4 <= cW {
		bV = 0
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cW<<4)+uint32(_consts[54])))
	bV = f5
n:
	f6 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bW = aq
	ar = aT
	G = aU
	aW = f6
	goto l
U:
	c1 = c0
	c2 = cX
	goto V
W:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = ga & 32
	goto X
Y:
	if as != 0 {
		Y = S
		aX = aW
		goto ac
	}
	at = c + 16
	goto Z
aa:
	m.StepsLeft = b - 1
	gd = Fn7417(m, s, at, S, G)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = s
		i = d
		j = S
		k = at
		l = as
		n = ar
		o = G
		p = X
		q = J
		r = 2
		goto a
	}
	bX = gd
	goto ab
ad:
	c3 = Y + aX + 16
	c4 = 24
	if uint32(c4) < uint32(c3) {
		goto b2
	}
	c5 = c4
b3:
	c6 = base.B2i32(uint32(c5) < 513)
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(c6 == 0)
	u = gh
	au = c6
	goto ae
b2:
	c5 = c3
	goto b3
af:
	if aY != 0 {
		c9 = Y
		bZ = aX
		b0 = aY
		goto aj
	}
	c7 = c + 16
	gj = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		goto b4
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = gk
b5:
	av = c8
	aZ = gj
	goto ag
b4:
	c8 = c7
	goto b5
ah:
	m.StepsLeft = b - 1
	gm = Fn7417(m, s, av, Y, G)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		h = s
		i = d
		j = Y
		k = av
		l = aZ
		n = u
		o = G
		p = au
		q = J
		r = 3
		goto a
	}
	bY = gm
	goto ai
ak:
	a0 = c9
	goto al
am:
	if a0 != 0 {
		T = s
		d6 = a0
		bj = bZ
		d7 = b0
		O = u
		bk = G
		d8 = au
		ae = J
		goto aV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	da = 16
	db = a1 + da
	dc = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+da)))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dd&8192 != 0 {
		goto b6
	}
	de = db
b7:
	b1 = gs - de
	gu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a2 = base.B2i32(0 < b1)
	f = a1
	aw = dc
	z = b1
	w = dc - (b1 + gu)
	H = dd
	goto an
b6:
	gt = *(*int32)(unsafe.Add(a, uint32(db)))
	de = gt
	goto b7
ao:
	if a2 != 0 {
		a6 = a2
		Z = aw
		aa = u
		goto f
	}
	gw = base.B2i32(0 < w)
	if 0 < w {
		a6 = gw
		Z = aw
		aa = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gx = base.B2i32(df != s)
	if df != s {
		a6 = gx
		Z = aw
		aa = u
		goto f
	}
	dg = 127
	dh = int32(uint32(H)>>22) & dg
	a3 = dh
	a4 = base.B2i32(dh != dg)
	goto ap
aq:
	di = gy
	goto ar
as:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 4) != 0 {
		goto b8
	}
	dj = a3
b9:
	gC = m.G1
	if gC != 0 {
		goto ca
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = gD
cb:
	ax = dj
	b2 = dk
	goto at
b8:
	m.StepsLeft = b - 1
	gA = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = s
		i = d
		j = a3
		k = f
		l = a4
		n = u
		o = z
		p = w
		q = H
		r = 4
		goto a
	}
	dj = gA
	goto b9
ca:
	dk = u
	goto cb
au:
	dl = 127
	dm = int32(uint32(b2)>>22) & dl
	ay = base.B2i32(dm != dl)
	a5 = dm
	goto av
aw:
	dn = gF
	goto ax
ay:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 5) != 0 {
		goto cc
	}
	do = a5
cd:
	az = do
	goto az
cc:
	m.StepsLeft = b - 1
	gH = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = s
		i = d
		j = ax
		k = f
		l = ay
		n = a5
		o = z
		p = w
		q = H
		r = 5
		goto a
	}
	do = gH
	goto cd
aA:
	dp = base.B2i32(ax == az)
	if ax == az {
		d1 = s
		d2 = dp
		d3 = ay
		d4 = az
		goto aT
	}
	dq = dp
	goto aB
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dr
	a7 = dr
	goto aD
aE:
	b3 = 0
	gM = m.G1
	if gM == 2 {
		goto ce
	}
	b4 = a7
	a8 = s
	a9 = 8197
	ba = 24
	ds = b3
	dt = b3
cf:
	gX = m.G1
	if gX == 2 {
		goto cg
	}
	b5 = b3
ch:
	g4 = m.G1
	if g4 == 0 {
		goto ci
	}
	bb = b4
	bc = ds
	b7 = dt
cj:
	g9 = m.G1
	dv = 0
	if base.B2i32(g9 == dv)|base.B2i32(b5 == dv) != 0 {
		goto ck
	}
	L = bb
cl:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto cm
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if L&3 != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd&31 != 26 {
		goto h
	}
	if bd&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd & -131078
	dz = bd
	dA = dx
cn:
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	dB = dz
	dC = dA
	dD = base.B2i32(hf&64 == 0)
co:
	if dD != 0 {
		goto cp
	}
	dE = 1
cq:
	if dE != 0 {
		goto cr
	}
cs:
	hi = m.G1
	if hi == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hs = m.G1
	if hs == 1 {
		h = s
		i = d
		j = a7
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 6
		goto a
	}
	v = dK
	goto aF
ce:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 24
	gQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	gS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b4 = gR
	a8 = gW
	a9 = gS
	ba = gT
	ds = gU
	dt = gV
	goto cf
p:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dJ
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = b7
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 24
	dK = 0
	goto o
cg:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	b5 = g3
	goto ch
ci:
	g5 = m.G0
	b6 = g5 - 16
	m.G0 = b6
	du = 12
	g6 = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+du)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+328)))
	bb = g8
	bc = b6
	b7 = b6 + du
	goto cj
ck:
	dw = 1
	m.StepsLeft = b - 1
	ha = Fn4354(m, bb, a8, a9, dw, ba, b7)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dw {
		dG = bb
		dH = a9
		dI = ba
		dJ = 0
		goto p
	}
	L = ha
	goto cl
cm:
	dB = a9
	dC = ba
	dD = a8
	goto co
h:
	be = int32(uint32(dx-12) >> 2)
	b8 = 127
	he = base.B2i32(uint32(be) < uint32(b8))
	if uint32(be) < uint32(b8) {
		goto cu
	}
	dy = b8
cv:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dy<<19 | 1610612736
	dz = he
	dA = be
	goto cn
cu:
	dy = be
	goto cv
cp:
	dE = hc
	goto cq
cr:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(b5 == 1) != 0 {
		goto cw
	}
cx:
	goto cs
cw:
	m.StepsLeft = b - 1
	Fn4355(m, L)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hh = m.G1
	if hh == dF {
		dG = L
		dH = dB
		dI = dC
		dJ = dF
		goto p
	}
	goto cx
ct:
	m.G0 = bc + 16
	dK = L
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	dL = v + 12
	*(*int64)(unsafe.Add(a, uint32(dL))) = 0
	b9 = dL
	goto aH
aI:
	m.StepsLeft = b - 1
	hv = Fn7420(m, v, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		h = v
		i = d
		j = b9
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 7
		goto a
	}
	ad = hv
	goto aJ
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(f)))
	dM = 127
	dN = int32(uint32(hy)>>22) & dM
	aA = base.B2i32(dN != dM)
	bf = dN
	goto aL
aM:
	dO = hz
	goto aN
aO:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 8) != 0 {
		goto cy
	}
	dP = bf
cz:
	bg = dP
	goto aP
cy:
	m.StepsLeft = b - 1
	hB = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bf
		o = z
		p = w
		q = H
		r = 8
		goto a
	}
	dP = hB
	goto cz
aQ:
	dQ = 0
	hE = m.G1
	if hE == 2 {
		goto cA
	}
	N = ad
	bh = bg
cB:
	hL = m.G1
	if hL == 2 {
		goto cC
	}
	aB = dQ
cD:
	hS = m.G1
	if hS != 0 {
		goto cE
	}
	ca = base.B2i32(N == 0)
cF:
	hT = m.G1
	hU = m.G1
	if hU != 0 {
		goto cG
	}
	if ca != 0 {
		goto i
	}
	if N&3 != 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if dS&2048 != 0 {
		goto i
	}
	dT = base.B2i32(dS&16415 != 16389)
cH:
	if dT != 0 {
		goto cI
	}
	dU = 1
cJ:
	cb = 0
	hV = m.G1
	if base.B2i32(hV == cb)|base.B2i32(aB == cb) != 0 {
		goto cK
	}
	dV = cb
cL:
	if dV != 0 {
		goto cM
	}
cN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(aB == 1) != 0 {
		goto cO
	}
cP:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aB == 2) != 0 {
		goto cQ
	}
cR:
	h2 = m.G1
	if h2 == 0 {
		goto q
	}
i:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(aB == 3) != 0 {
		goto cS
	}
cT:
	h5 = m.G1
	if h5 == 0 {
		goto cU
	}
q:
	ig = m.G1
	if ig == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bg
		o = z
		p = w
		q = H
		r = 9
		goto a
	}
	goto aR
cA:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 8
	hI = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	hK = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	N = hJ
	bh = hK
	goto cB
d:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = N
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bh
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 8
	goto q
cC:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aB = hR
	goto cD
cE:
	ca = dQ
	goto cF
cG:
	dT = ca
	goto cH
cI:
	dU = hT
	goto cJ
cK:
	dV = dU
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn7454(m, N)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bi = 0
		goto d
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	hY = Fn3484(m, bh)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hZ = m.G1
	if hZ == dW {
		bi = dW
		goto d
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3490(m, N, bh)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		bi = 2
		goto d
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn3997(m, N)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		bi = 3
		goto d
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ii = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = v + 16
	ij = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = z + ij
	cc = v + 12
	ik = *(*int32)(unsafe.Add(a, uint32(cc)))
	dZ = ik - (z + w)
	*(*int32)(unsafe.Add(a, uint32(cc))) = dZ
	il = *(*int32)(unsafe.Add(a, uint32(v)))
	d0 = il&-3145729 | ii&3145728
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	K = v
	g = ad
	x = d0
	A = dZ
	B = cc
	C = z
	D = w
	E = H
	goto b
aU:
	in = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if in != 0 {
		bR = f
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5&262144 != 0 {
		bR = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d5 | 262144
	bR = f
	goto g
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cd = 1
	bl = base.B2i32(uint32(O&532676608) < 12582912)
	U = ip
	goto aX
aY:
	if bl != 0 {
		cf = cd
		eg = bl
		goto a6
	}
	d9 = 127
	ea = int32(uint32(O)>>22) & d9
	bm = ea
	bn = base.B2i32(ea != d9)
	goto aZ
a0:
	eb = ir
	goto a1
a2:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 10) != 0 {
		goto cV
	}
	ec = bm
cW:
	bo = ec
	goto a3
cV:
	m.StepsLeft = b - 1
	it = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		h = T
		i = d
		j = bm
		k = bj
		l = bn
		n = O
		o = bk
		p = U
		q = ae
		r = 10
		goto a
	}
	ec = it
	goto cW
a4:
	ed = 0
	if bo < ed {
		ce = ed
		goto r
	}
	ee = bo & 16777215
	iw = *(*int32)(unsafe.Add(a, _consts[53]))
	if iw <= ee {
		ce = 0
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ee<<4)+uint32(_consts[54])))
	ce = ix
r:
	iy = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ef = iy
	goto a5
a7:
	cg = cf + U + 16
	ch = 24
	iA = base.B2i32(uint32(ch) < uint32(cg))
	if uint32(ch) < uint32(cg) {
		goto cX
	}
	eh = ch
cY:
	bp = base.B2i32(base.B2i32(uint32(eh) < 513) == 0)
	ci = iA
	goto a8
cX:
	eh = cg
	goto cY
a9:
	if bp != 0 {
		W = T
		e2 = bp
		cA = bj
		e3 = ci
		aG = O
		am = bk
		aH = U
		aI = ae
		goto bv
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	iC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cj = 1
	bq = iC
	br = base.B2i32(uint32(ei&532676608) < 12582912)
	aC = ei
	goto ba
bb:
	if br != 0 {
		cl = cj
		eq = br
		goto bj
	}
	ej = 127
	ek = int32(uint32(aC)>>22) & ej
	bs = ek
	bt = base.B2i32(ek != ej)
	goto bc
bd:
	el = iE
	goto be
bf:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 11) != 0 {
		goto cZ
	}
	em = bs
c0:
	bu = em
	goto bg
cZ:
	m.StepsLeft = b - 1
	iG = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		h = T
		i = d
		j = bs
		k = bq
		l = bt
		n = O
		o = aC
		p = U
		q = ae
		r = 11
		goto a
	}
	em = iG
	goto c0
bh:
	en = 0
	if bu < en {
		ck = en
		goto s
	}
	eo = bu & 16777215
	iJ = *(*int32)(unsafe.Add(a, _consts[53]))
	if iJ <= eo {
		ck = 0
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(eo<<4)+uint32(_consts[54])))
	ck = iK
s:
	iL = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ep = iL
	goto bi
bk:
	er = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = er
	cm = cl + bq + 16
	es = 24
	if uint32(es) < uint32(cm) {
		goto c1
	}
	et = es
c2:
	cn = cm
	bv = et
	bw = er
	goto bl
c1:
	et = cm
	goto c2
bm:
	co = 0
	iO = m.G1
	if iO == 2 {
		goto c3
	}
	cp = bw
	bx = T
	by = 5
	bz = bv
	eu = co
	ev = co
c4:
	iZ = m.G1
	if iZ == 2 {
		goto c5
	}
	cq = co
c6:
	i6 = m.G1
	if i6 == 0 {
		goto c7
	}
	bA = cp
	bB = eu
	cs = ev
c8:
	jb = m.G1
	ex = 0
	if base.B2i32(jb == ex)|base.B2i32(cq == ex) != 0 {
		goto c9
	}
	P = bA
da:
	je = m.G1
	jf = m.G1
	if jf != 0 {
		goto db
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if P&3 != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC&31 != 26 {
		goto j
	}
	if bC&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bC & -131078
	eB = bC
	eC = ez
dc:
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	eD = eB
	eE = eC
	eF = base.B2i32(jh&64 == 0)
dd:
	if eF != 0 {
		goto de
	}
	eG = 1
df:
	if eG != 0 {
		goto dg
	}
dh:
	jk = m.G1
	if jk == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ju = m.G1
	if ju == 1 {
		h = T
		i = d
		j = cn
		k = bv
		l = bw
		n = O
		o = aC
		p = U
		q = ae
		r = 12
		goto a
	}
	t = eM
	goto bn
c3:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 24
	iS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	iU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(af)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cp = iT
	bx = iY
	by = iU
	bz = iV
	eu = iW
	ev = iX
	goto c4
u:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eI
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = cs
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 24
	eM = 0
	goto t
c5:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	cq = i5
	goto c6
c7:
	i7 = m.G0
	cr = i7 - 16
	m.G0 = cr
	ew = 12
	i8 = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+ew)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+328)))
	bA = ja
	bB = cr
	cs = cr + ew
	goto c8
c9:
	ey = 1
	m.StepsLeft = b - 1
	jc = Fn4354(m, bA, bx, by, ey, bz, cs)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == ey {
		eI = bA
		eJ = by
		eK = bz
		eL = 0
		goto u
	}
	P = jc
	goto da
db:
	eD = by
	eE = bz
	eF = bx
	goto dd
j:
	bD = int32(uint32(ez-12) >> 2)
	ct = 127
	jg = base.B2i32(uint32(bD) < uint32(ct))
	if uint32(bD) < uint32(ct) {
		goto dj
	}
	eA = ct
dk:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = eA<<19 | 1610612736
	eB = jg
	eC = bD
	goto dc
dj:
	eA = bD
	goto dk
de:
	eG = je
	goto df
dg:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(cq == 1) != 0 {
		goto dl
	}
dm:
	goto dh
dl:
	m.StepsLeft = b - 1
	Fn4355(m, P)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jj = m.G1
	if jj == eH {
		eI = P
		eJ = eD
		eK = eE
		eL = eH
		goto u
	}
	goto dm
di:
	m.G0 = bB + 16
	eM = P
	goto t
bo:
	aD = t + 16
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(t+12))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == cu {
		bE = cv
		goto v
	}
	if t&3 != 0 {
		bE = cv
		goto v
	}
	eN = cv & -1073754113
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	bE = eN
v:
	eO = bE & 8192
	if eO != 0 {
		goto dn
	}
	cw = aD
do:
	eP = c + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eQ&8192 != 0 {
		goto dp
	}
	eR = eP
dq:
	eS = 12
	aE = *(*int32)(unsafe.Add(a, uint32(c+eS)))
	if aE != 0 {
		goto dr
	}
	eU = bE
	bF = eO
	bG = eQ
	aF = 0
ds:
	*(*int32)(unsafe.Add(a, uint32(t+eS))) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = eU&-3145729 | bG&3145728
	if bF != 0 {
		goto dt
	}
	eV = aD
du:
	cx = eV + aF
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cy&532676608) <= 12582911 {
		goto dv
	}
	eW = 127
	eX = int32(uint32(cy)>>22) & eW
	bH = eX
	Q = cx
	V = base.B2i32(eX != eW)
	ah = bF
	ai = aF
	aj = bG
	ak = aE
	goto bp
dn:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)))
	cw = jw
	goto do
dp:
	jx = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = jx
	goto dq
dr:
	if aE != 0 {
		goto dw
	}
dx:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	jz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eU = eT
	bF = eT & 8192
	bG = jy
	aF = jz
	goto ds
dw:
	base.MemoryCopy(m, cw, eR, aE)
	goto dx
dt:
	jA = *(*int32)(unsafe.Add(a, uint32(aD)))
	eV = jA
	goto du
dv:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(jB)
	K = cy
	g = t
	x = cx
	A = cw
	B = bF
	C = aF
	D = bG
	E = aE
	goto b
bq:
	eY = jC
	goto br
bs:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 13) != 0 {
		goto dy
	}
	eZ = bH
dz:
	bI = eZ
	goto bt
dy:
	m.StepsLeft = b - 1
	jE = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		h = bH
		i = d
		j = t
		k = Q
		l = V
		n = ah
		o = ai
		p = aj
		q = ak
		r = 13
		goto a
	}
	eZ = jE
	goto dz
bu:
	e0 = 0
	if bI < e0 {
		cz = e0
		goto w
	}
	e1 = bI & 16777215
	jH = *(*int32)(unsafe.Add(a, _consts[53]))
	if jH <= e1 {
		cz = 0
		goto w
	}
	jI = *(*int32)(unsafe.Add(a, uint32(e1<<4)+uint32(_consts[54])))
	cz = jI
w:
	al = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(jJ)
	if al < 2 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	if al == 0 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	base.MemoryFill(m, Q, int32(0), al)
	K = al
	g = t
	x = Q
	A = V
	B = ah
	C = ai
	D = aj
	E = ak
	goto b
bw:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = e4
	an = base.B2i32(e4&256 == 0)
	goto bx
by:
	if an != 0 {
		cC = bJ
		bL = cA
		goto bC
	}
	e5 = c + 16
	if bJ&8192 != 0 {
		goto dA
	}
	e6 = e5
dB:
	jN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bK = jN
	aJ = e6
	goto bz
dA:
	jM = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = jM
	goto dB
bA:
	m.StepsLeft = b - 1
	jP = Fn7417(m, W, aJ, bK, am)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		h = W
		i = d
		j = bK
		k = aJ
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 14
		goto a
	}
	cB = jP
	goto bB
bD:
	m.StepsLeft = b - 1
	jT = Fn7465(m, W, c, bL)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		h = W
		i = d
		j = cC
		k = bL
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 15
		goto a
	}
	e7 = jT
	goto bE
bF:
	bM = K
	goto bG
bH:
	if bM != 0 {
		fm = bM
		fn = d
		goto bR
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = 127
	e9 = int32(uint32(jX)>>22) & e8
	aK = base.B2i32(e9 != e8)
	bN = e9
	goto bI
bJ:
	fa = jY
	goto bK
bL:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 16) != 0 {
		goto dC
	}
	fb = bN
dD:
	bO = fb
	goto bM
dC:
	m.StepsLeft = b - 1
	j0 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		h = aK
		i = bN
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 16
		goto a
	}
	fb = j0
	goto dD
bN:
	fc = 0
	j3 = m.G1
	if j3 == 2 {
		goto dE
	}
	R = g
	bP = bO
dF:
	ka = m.G1
	if ka == 2 {
		goto dG
	}
	aL = fc
dH:
	kh = m.G1
	if kh != 0 {
		goto dI
	}
	cD = base.B2i32(R == 0)
dJ:
	ki = m.G1
	kj = m.G1
	if kj != 0 {
		goto dK
	}
	if cD != 0 {
		goto k
	}
	if R&3 != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if fe&2048 != 0 {
		goto k
	}
	ff = base.B2i32(fe&16415 != 16389)
dL:
	if ff != 0 {
		goto dM
	}
	fg = 1
dN:
	cE = 0
	kk = m.G1
	if base.B2i32(kk == cE)|base.B2i32(aL == cE) != 0 {
		goto dO
	}
	fh = cE
dP:
	if fh != 0 {
		goto dQ
	}
dR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(aL == 1) != 0 {
		goto dS
	}
dT:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(aL == 2) != 0 {
		goto dU
	}
dV:
	kr = m.G1
	if kr == 0 {
		goto x
	}
k:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(aL == 3) != 0 {
		goto dW
	}
dX:
	ku = m.G1
	if ku == 0 {
		goto dY
	}
x:
	kE = m.G1
	if kE == 1 {
		h = aK
		i = bO
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 17
		goto a
	}
	goto bO
dE:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 8
	j7 = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	R = j8
	bP = j9
	goto dF
e:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bQ
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = R
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = bP
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	goto x
dG:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	aL = kg
	goto dH
dI:
	cD = fc
	goto dJ
dK:
	ff = cD
	goto dL
dM:
	fg = ki
	goto dN
dO:
	fh = fg
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn7454(m, R)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		bQ = 0
		goto e
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kn = Fn3484(m, bP)
	a = m.M
	b = m.StepsLeft
	fi = 1
	ko = m.G1
	if ko == fi {
		bQ = fi
		goto e
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn3490(m, R, bP)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bQ = 2
		goto e
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn3997(m, R)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bQ = 3
		goto e
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = kG&-3145729 | kH&3145728
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	fl = fk
	goto bQ
bS:
	cF = fm
	goto bT
bU:
	if cF != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kK&8 != 0 {
		goto c
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn8322(m, g)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cF
		i = fn
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 18
		goto a
	}
	goto c
bX:
	fo = x
	goto bY
bZ:
	m.G0 = ao + 16
	m.StepsLeft = b
	return bR
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, eO, eP, eQ, eR, eS, g, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, am, f, e, j, aK, d, aL, cH int32
	var aM, aN, ac, W, aO, K, J, E, F, fa, fb, fc, fd, fe, ff, fg int32
	var k, fh, fi, an, cI, fj, cJ, fk, fl, cK, fm, b, fn, ao, fo, fp int32
	var fq, fr, fs, ap, ft, fu, fv, fw, fx, G, cL, cM, bT, bU, fy, fz int32
	var fA, fB, fC, fD, fE, aP, fF, cN, aQ, aR, fG, cO, fH, cP, fI, fJ int32
	var U, fK, aS, bV, aT, aU, fL, cQ, cR, aV, aW, fM, cS, fN, fO, cT int32
	var fP, cU, bW, fQ, fR, cV, fS, cW, cX, bX, bY, fT, fU, fV, fW, cY int32
	var X, fX, cZ, bZ, b0, b1, b2, b3, fY, fZ, f0, f1, f2, f3, aq, f4 int32
	var f5, f6, c0, f7, f8, b4, f9, c1, ga, c2, Y, H, ar, ad, h, gb int32
	var aX, aY, gc, c3, c4, aZ, a0, gd, c5, ge, gf, gg, c6, a1, gh, c7 int32
	var c8, gi, gj, b5, c9, gk, da, db, dc, L, dd, a2, gl, de, gm, b6 int32
	var df, gn, gp, gq, gr, gs, ae, Z, a3, gt, a4, a5, b7, a6, I, gu int32
	var dg, dh, a7, a8, gv, di, gw, gx, gy, dj, a9, gz, dk, dl, gA, gB int32
	var b8, gC, gD, dm, dn, aa, V, gE, ba, gF, do, b9, ca, dp, gG, cb int32
	var dq, gH, gI, cc, bb, dr, cd, ce, bc, as, gJ, bd, gK, gL, gM, gN int32
	var gO, be, gP, gQ, gR, gS, ab, ds, dt, du, gT, gU, gV, gW, gX, gY int32
	var gZ, bf, g0, g1, dv, g2, cf, O, g3, dw, bg, g4, dx, cg, g5, dy int32
	var g6, g7, bh, g8, g9, dz, ha, ch, hb, dA, dB, hc, hd, he, ci, cj int32
	var ck, hf, hg, hh, hi, hj, hk, bi, hl, hm, hn, dC, ho, bj, hp, bk int32
	var hq, dD, dE, dF, hr, cl, dG, dH, hs, ht, dI, bl, dJ, hu, dK, at int32
	var dL, bm, dM, dN, hv, dO, hw, dP, hx, au, cm, av, aw, ax, ay, hy int32
	var dQ, dR, bn, bo, hz, dS, hA, hB, hC, dT, bp, hD, dU, dV, hE, hF int32
	var cn, dW, hG, dX, dY, dZ, bq, hH, br, bs, hI, hJ, hK, co, hL, cp int32
	var bt, cq, bu, bv, bw, bx, by, hM, cr, hN, d0, d1, af, bz, l, ag int32
	var P, Q, R, S, T, hO, d2, cs, hP, d3, az, aA, aB, hQ, hR, d4 int32
	var aC, aD, N, hS, d5, d6, hT, d7, d8, d9, bA, aE, bB, hU, ea, hV int32
	var hW, hX, eb, ah, hY, ec, ed, hZ, h0, ct, aF, h1, h2, h3, cu, h4 int32
	var bC, bD, cv, h5, ee, ef, bE, bF, h6, eg, h7, h8, h9, eh, bG, ia int32
	var ei, ej, ek, ib, ic, cw, id, ie, ig, el, bH, bI, bJ, ih, ii, ij int32
	var cx, ik, il, cy, aG, cz, em, im, en, ai, aH, aI, aj, in, bK, cA int32
	var bL, cB, eo, bM, bN, ep, io, ip, bO, cC, eq, er, aJ, bP, ak, cD int32
	var cE, iq, ir, is, es, et, bQ, eu, ev, it, iu, iv, ew, bR, iw, ex int32
	var ey, ix, iy, cF, al, iz, ez, bS, iA, iB, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, iC, iD, cG, iE, iF, iG, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, iH, iI, iJ int32
	var iK, iL, iM, i, iN, iO, iP int32
	var eN int64
	D = 0
	eO = m.G1
	if eO == 2 {
		goto A
	}
	am = l0
	f = l1
	e = l2
	j = l3
	aK = l4
	d = l5
	aL = D
	cH = D
	aM = D
	aN = D
	ac = D
	W = D
	aO = D
	K = D
	J = D
	E = D
	F = D
B:
	fa = m.G1
	if fa == 2 {
		goto C
	}
	k = D
D:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto E
	}
	an = f | d
F:
	if an != 0 {
		goto G
	}
	cI = 1
H:
	if cI != 0 {
		goto I
	}
	b = am
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
L:
	f8 = m.G1
	if f8 == 0 {
		goto M
	}
	Y = aL
	H = an
	ar = aM
	ad = aN
	h = aO
N:
	gb = m.G1
	if gb == 0 {
		goto O
	}
	aX = ar
	aY = ac
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	aZ = Y
	a0 = aX
R:
	gd = m.G1
	if a0 != 0 {
		goto S
	}
	c5 = 1
T:
	if c5 != 0 {
		goto U
	}
	a1 = aZ
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	da = a1
	db = a0
	dc = aY
X:
	L = da
	dd = db
	a2 = dc
Y:
	gl = m.G1
	if gl == 0 {
		goto Z
	}
	a4 = L
	a5 = dd
	b7 = ad
	a6 = a2
	I = W
aa:
	gu = m.G1
	if gu == 0 {
		goto ab
	}
	a7 = a4
	a8 = b7
ac:
	gv = m.G1
	if a8 != 0 {
		goto ad
	}
	di = 1
ae:
	if di != 0 {
		goto af
	}
	a9 = a7
ag:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	dm = a9
	dn = a8
ai:
	aa = dm
	V = dn
aj:
	gE = m.G1
	if gE != 0 {
		goto ak
	}
	ba = aa & 8192
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	cd = aa
	ce = ba
	bc = a6
	as = K
an:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(k == 4) != 0 {
		goto ao
	}
	bj = V
ap:
	hp = m.G1
	if hp == 0 {
		goto aq
	}
	at = cd
	dL = ce
	bm = bj
	dM = bc
	dN = as
ar:
	hv = m.G1
	if hv == 0 {
		goto as
	}
	au = dL
	cm = dM
	av = dN
	aw = J
	ax = E
	ay = F
at:
	hy = m.G1
	if hy == 0 {
		goto au
	}
	bn = at
	bo = cm
av:
	hz = m.G1
	if bo != 0 {
		goto aw
	}
	dS = 1
ax:
	if dS != 0 {
		goto ay
	}
	bp = bn
az:
	hD = m.G1
	if hD == 0 {
		goto aA
	}
	dX = bp
	dY = bo
aB:
	dZ = dX
	bq = dY
aC:
	hH = m.G1
	if hH == 0 {
		goto aD
	}
	br = dZ
	bs = bm
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(k == 6) != 0 {
		goto aF
	}
	co = br
aG:
	hL = m.G1
	if hL == 0 {
		goto aH
	}
aI:
	cp = co
	bt = au
	cq = bs
	bu = bq
	bv = av
	bw = aw
	bx = ax
	by = ay
m:
	hM = m.G1
	if hM == 0 {
		goto aJ
	}
	d0 = cp
	d1 = cq
aK:
	af = d0
	bz = bt
	l = d1
	ag = bu
	P = I
	Q = bv
	R = bw
	S = bx
	T = by
d:
	hO = m.G1
	if hO == 0 {
		goto aL
	}
	az = af
	aA = H
	aB = bz
aM:
	hQ = m.G1
	if hQ == 0 {
		goto aN
	}
	aC = aA
	aD = aB
	N = ag
aO:
	hS = m.G1
	if hS == 0 {
		goto aP
	}
	bA = az
	aE = aC
	bB = aD
aQ:
	hU = m.G1
	if bB != 0 {
		goto aR
	}
	ea = 1
aS:
	if ea != 0 {
		goto aT
	}
	ah = bA
aU:
	hY = m.G1
	if hY == 0 {
		goto aV
	}
	aF = bB
aW:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(k == 8) != 0 {
		goto aX
	}
	cu = aE
aY:
	h4 = m.G1
	if h4 == 0 {
		cy = ah
		aG = cu
		cz = aF
		goto n
	}
	bC = ah
	bD = cu
	cv = aF
aZ:
	h5 = m.G1
	if h5 == 0 {
		goto a0
	}
	bE = bD
	bF = cv
a1:
	h6 = m.G1
	if bF != 0 {
		goto a2
	}
	eg = 1
a3:
	if eg != 0 {
		goto a4
	}
	bG = bE
a5:
	ia = m.G1
	if ia == 0 {
		goto a6
	}
	bH = bC
	bI = bG
	bJ = bF
a7:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(k == 10) != 0 {
		goto a8
	}
	cx = bI
a9:
	ik = m.G1
	if ik == 0 {
		goto ba
	}
bb:
	cy = bH
	aG = cx
	cz = bJ
n:
	if aG != 3145728 {
		goto bc
	}
	em = 0
bd:
	im = m.G1
	if im != 0 {
		goto be
	}
	en = em
bf:
	ai = en
	aH = aG
	aI = cz
	aj = N
e:
	in = m.G1
	if in == 0 {
		goto bg
	}
	aJ = f
	bP = e
	ak = d
	cD = aH
	cE = aj
bh:
	iq = m.G1
	ir = m.G1
	if ir != 0 {
		goto bi
	}
	if aJ == 0 {
		goto bj
	}
	es = 127
	et = int32(uint32(bP)>>22) & es
	bQ = et
	eu = base.B2i32(et != es)
bk:
	if eu != 0 {
		goto bl
	}
	ev = 1
bm:
	if ev != 0 {
		goto bn
	}
	bR = bQ
bo:
	iw = m.G1
	if iw == 0 {
		goto bp
	}
	ez = bR
bq:
	bS = ez
f:
	iA = m.G1
	if iA == 0 {
		goto br
	}
	eA = aJ
	eB = bS
	eC = ak
	eD = ai
	eE = cD
	eF = aI
	eG = l
	eH = cE
	eI = P
	eJ = Q
	eK = R
	eL = S
	eM = T
bs:
	iC = m.G1
	if iC == 0 {
		goto bt
	}
	cG = b
bu:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(k == 12) != 0 {
		goto bv
	}
bw:
	iG = m.G1
	if iG == 0 {
		goto bx
	}
	m.StepsLeft = c
	return
A:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 68
	eS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = eT
	f = e9
	e = eU
	j = eV
	aK = eW
	d = eX
	aL = eY
	cH = e0
	aM = eZ
	aN = e1
	ac = e2
	W = e3
	aO = e4
	K = e5
	J = e6
	E = e7
	F = e8
	goto B
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = C
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = B
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 68
	m.StepsLeft = c
	return
C:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	k = fg
	goto D
E:
	an = cH
	goto F
G:
	cI = fh
	goto H
I:
	fj = m.G1
	cJ = 0
	if base.B2i32(fj == cJ)|base.B2i32(k == cJ) != 0 {
		goto by
	}
	cK = am
bz:
	fm = m.G1
	if fm == 0 {
		goto bA
	}
	b = cK
	goto J
by:
	m.StepsLeft = c - 1
	fk = Fn7541(m, am, e)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		n = am
		o = f
		p = e
		q = d
		r = aL
		s = an
		t = aM
		u = aN
		v = ac
		w = W
		x = aO
		y = K
		z = J
		A = E
		B = F
		C = 0
		goto a
	}
	cK = fk
	goto bz
bA:
	m.StepsLeft = c
	return
K:
	ao = 0
	fo = m.G1
	if fo == 2 {
		goto bB
	}
	G = b
	cL = ao
	cM = ao
	bT = ao
	bU = ao
bC:
	fy = m.G1
	if fy == 2 {
		goto bD
	}
	aP = ao
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	aQ = cL
	aR = cM
bG:
	fG = m.G1
	if aR != 0 {
		goto bH
	}
	cO = 1
bI:
	if cO == 0 {
		X = aQ
		goto b
	}
	fH = m.G1
	cP = 0
	if base.B2i32(fH == cP)|base.B2i32(aP == cP) != 0 {
		goto bJ
	}
bK:
	fJ = m.G1
	if fJ == 0 {
		goto bL
	}
	aS = aQ
	bV = aR
	aT = bT
	aU = bU
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	aV = aS
	aW = bV
bO:
	fM = m.G1
	if aW != 0 {
		goto bP
	}
	cS = 1
bQ:
	if cS != 0 {
		goto bR
	}
	bW = aV
bS:
	fQ = m.G1
	if fQ == 0 {
		goto bT
	}
	cW = bW
	cX = aW
bU:
	bX = cW
	bY = cX
bV:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aP == 2) != 0 {
		goto bW
	}
bX:
	fV = m.G1
	if fV == 0 {
		goto bY
	}
	cY = bX
bZ:
	X = cY
b:
	fX = m.G1
	cZ = 3145728
	if base.B2i32(fX == 0)&base.B2i32(X&cZ == cZ) != 0 {
		goto b0
	}
o:
	c0 = 1
	f7 = m.G1
	if f7 == c0 {
		n = b
		o = f
		p = e
		q = d
		r = aL
		s = an
		t = aM
		u = aN
		v = ac
		w = W
		x = aO
		y = K
		z = J
		A = E
		B = F
		C = c0
		goto a
	}
	goto L
bB:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = ft
	cL = fx
	cM = fu
	bT = fw
	bU = fv
	goto bC
g:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = b3
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b1
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	goto o
bD:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aP = fE
	goto bE
bF:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = cN
	aR = base.B2i32(cN&1074288640 == 0)
	goto bG
bH:
	cO = fG
	goto bI
bJ:
	m.StepsLeft = c - 1
	Fn7421(m, G)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bZ = aQ
		b0 = aR
		b1 = bT
		b2 = bU
		b3 = 0
		goto g
	}
	goto bK
bL:
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if U&8192 == 0 {
		X = U
		goto b
	}
	if G == 0 {
		X = U
		goto b
	}
	if G&3 != 0 {
		X = U
		goto b
	}
	if U&1073745920 == 0 {
		X = U
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G+12)))
	aS = U
	bV = 1
	aT = base.B2i32(uint32(U&532676608) < 12582912)
	aU = fK
	goto bM
bN:
	if aT != 0 {
		bX = aS
		bY = bV
		goto bV
	}
	cQ = 127
	cR = int32(uint32(aS)>>22) & cQ
	aV = cR
	aW = base.B2i32(cR != cQ)
	goto bO
bP:
	cS = fM
	goto bQ
bR:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aP == 1) != 0 {
		goto b1
	}
	cU = aV
b2:
	bW = cU
	goto bS
b1:
	m.StepsLeft = c - 1
	fO = Fn3462(m, G)
	a = m.M
	c = m.StepsLeft
	cT = 1
	fP = m.G1
	if fP == cT {
		bZ = aV
		b0 = aW
		b1 = aT
		b2 = aU
		b3 = cT
		goto g
	}
	cU = fO
	goto b2
bT:
	m.StepsLeft = c - 1
	fR = Fn3469(m, bW)
	a = m.M
	c = m.StepsLeft
	cV = fR + 12
	fS = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = cV
	cX = fS
	goto bU
bW:
	m.StepsLeft = c - 1
	Fn7411(m, G, aU, 0, bY)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		bZ = bX
		b0 = bY
		b1 = aT
		b2 = aU
		b3 = 2
		goto g
	}
	goto bX
bY:
	fW = *(*int32)(unsafe.Add(a, uint32(G)))
	cY = fW
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(G))) = X & -3145729
	goto o
M:
	b4 = b + 16
	f9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c1&8192 != 0 {
		goto b3
	}
	c2 = b4
b4:
	Y = c1
	H = b4
	ar = base.B2i32(d <= e)
	ad = c2
	h = f9
	goto N
b3:
	ga = *(*int32)(unsafe.Add(a, uint32(b4)))
	c2 = ga
	goto b4
O:
	if ar != 0 {
		af = Y
		bz = ar
		l = ad
		ag = ac
		P = W
		Q = K
		R = J
		S = E
		T = F
		goto d
	}
	if e-d+2147483647 < h {
		eA = f
		eB = e
		eC = d
		eD = Y
		eE = H
		eF = ar
		eG = ad
		eH = ac
		eI = W
		eJ = K
		eK = J
		eL = E
		eM = F
		goto bs
	}
	aX = base.B2i32(uint32(Y&532676608) < 12582912)
	aY = -17
	goto P
Q:
	if aX != 0 {
		L = Y
		dd = aX
		a2 = aY
		goto Y
	}
	c3 = 127
	c4 = int32(uint32(Y)>>22) & c3
	aZ = c4
	a0 = base.B2i32(c4 != c3)
	goto R
S:
	c5 = gd
	goto T
U:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(k == 2) != 0 {
		goto b5
	}
	c6 = aZ
b6:
	a1 = c6
	goto V
b5:
	m.StepsLeft = c - 1
	gf = Fn3462(m, b)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = b
		o = f
		p = e
		q = d
		r = aZ
		s = H
		t = a0
		u = ad
		v = aY
		w = W
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 2
		goto a
	}
	c6 = gf
	goto b6
W:
	c7 = 0
	if a1 < c7 {
		b5 = c7
		goto p
	}
	c8 = a1 & 16777215
	gi = *(*int32)(unsafe.Add(a, _consts[53]))
	if gi <= c8 {
		b5 = 0
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c8<<4)+uint32(_consts[54])))
	b5 = gj
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	gk = *(*int32)(unsafe.Add(a, uint32(b)))
	da = gk
	db = c9
	dc = -16 - c9
	goto X
Z:
	if L&8192 == 0 {
		goto b7
	}
	if L&1073745920 != 0 {
		goto b8
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = L
	Z = gs
h:
	a3 = h + (d - e)
	gt = base.B2i32(a3 <= Z)
	if a3 <= Z {
		af = ae
		bz = gt
		l = ad
		ag = Z
		P = a3
		Q = K
		R = J
		S = E
		T = F
		goto d
	}
	a4 = ae
	a5 = base.B2i32(uint32(ae&532676608) < 12582912)
	b7 = 1
	a6 = Z
	I = a3
	goto aa
b7:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	if L&31 != 26 {
		goto c
	}
	if L&118810 == 53274 {
		goto c
	}
	if L&131072 != 0 {
		goto b9
	}
	de = 1610612736
ca:
	b6 = de
cb:
	df = 66584576
	if b6&df != df {
		goto cc
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(gn+16))))
	gq = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = gq
	Z = a2 + gp
	goto h
c:
	gm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	b6 = gm
	goto cb
b9:
	de = 1879048193
	goto ca
cc:
	ae = L
	Z = a2 + (int32(uint32(b6)>>17)&508 + 12)
	goto h
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ae = L
	Z = gr
	goto h
ab:
	if a5 != 0 {
		aa = a4
		V = b7
		goto aj
	}
	dg = 127
	dh = int32(uint32(a4)>>22) & dg
	a7 = dh
	a8 = base.B2i32(dh != dg)
	goto ac
ad:
	di = gv
	goto ae
af:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(k == 3) != 0 {
		goto cd
	}
	dj = a7
ce:
	a9 = dj
	goto ag
cd:
	m.StepsLeft = c - 1
	gx = Fn3462(m, b)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		n = b
		o = f
		p = e
		q = d
		r = a7
		s = H
		t = a5
		u = a8
		v = a6
		w = I
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 3
		goto a
	}
	dj = gx
	goto ce
ah:
	dk = 0
	if a9 < dk {
		b8 = dk
		goto q
	}
	dl = a9 & 16777215
	gA = *(*int32)(unsafe.Add(a, _consts[53]))
	if gA <= dl {
		b8 = 0
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dl<<4)+uint32(_consts[54])))
	b8 = gB
q:
	gC = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = gD
	dn = gC
	goto ai
ak:
	ba = a5
	goto al
am:
	if ba != 0 {
		at = aa
		dL = ba
		bm = V
		dM = a6
		dN = K
		goto ar
	}
	do = 0
	b9 = b & 3
	ca = base.B2i32(b == do) | base.B2i32(b9 != do)
	if ca != 0 {
		goto i
	}
	if aa&31 != 26 {
		goto i
	}
	if aa&118810 == 53274 {
		goto i
	}
	if aa&131072 != 0 {
		goto cf
	}
	dp = 1610612736
cg:
	cb = dp
ch:
	dq = 66584576
	if cb&dq != dq {
		goto ci
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+16))))
	cc = gI
cj:
	bb = V + I
	dr = base.B2i32(bb <= cc-16)
	if bb <= cc-16 {
		cp = bb
		bt = dr
		cq = V
		bu = ca
		bv = b9
		bw = J
		bx = E
		by = F
		goto m
	}
	cd = bb
	ce = dr
	bc = ca
	as = b9
	goto an
i:
	gG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cb = gG
	goto ch
cf:
	dp = 1879048193
	goto cg
ci:
	cc = int32(uint32(cb)>>17)&508 + 12
	goto cj
ao:
	bd = 0
	gK = m.G1
	if gK == 2 {
		goto ck
	}
	ab = I
	ds = bd
	dt = bd
	du = bd
cl:
	gT = m.G1
	if gT == 2 {
		goto cm
	}
	bf = bd
cn:
	g0 = m.G1
	if g0 == 0 {
		goto co
	}
	cf = ds
	O = dt
	eN = 0
cp:
	g3 = m.G1
	if g3 == 0 {
		goto cq
	}
	cg = du
cr:
	g5 = m.G1
	dy = 0
	if base.B2i32(g5 == dy)|base.B2i32(bf == dy) != 0 {
		goto cs
	}
ct:
	g7 = m.G1
	if g7 == 0 {
		goto cu
	}
	bh = cg
cv:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bf == 1) != 0 {
		goto cw
	}
	ch = ab
cx:
	hb = m.G1
	if hb == 0 {
		goto cy
	}
	dA = ch
	dB = bh
cz:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bf == 2) != 0 {
		goto cA
	}
cB:
	he = m.G1
	if he == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		n = b
		o = f
		p = e
		q = d
		r = cd
		s = H
		t = ce
		u = V
		v = bc
		w = I
		x = h
		y = as
		z = J
		A = E
		B = F
		C = 4
		goto a
	}
	bj = dC
	goto ap
ck:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(be)))
	gQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ab = gP
	ds = gS
	dt = gQ
	du = gR
	goto cl
j:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = ck
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cf
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dC = 0
	goto r
cm:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bf = gZ
	goto cn
co:
	g1 = m.G0
	dv = g1 - 32
	m.G0 = dv
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = g2
	O = dv
	eN = base.I64_extend_i32_u(ab)
	goto cp
cq:
	dw = base.I32_wrap_i64(eN)
	bg = V + dw
	if uint32(dw) <= uint32(bg) {
		bh = bg
		goto cv
	}
	m.StepsLeft = c - 1
	g4 = Fn4344(m)
	a = m.M
	c = m.StepsLeft
	if g4 != 0 {
		dA = ab
		dB = bg
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(O+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = V
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(O))) = dx
	cg = bg
	goto cr
cs:
	m.StepsLeft = c - 1
	Fn4345(m, cf, 16889450, O)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		ci = ab
		cj = cg
		ck = 0
		goto j
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = c - 1
	g9 = Fn4485(m, bh)
	a = m.M
	c = m.StepsLeft
	dz = 1
	ha = m.G1
	if ha == dz {
		ci = ab
		cj = bh
		ck = dz
		goto j
	}
	ch = g9
	goto cx
cy:
	m.G0 = O + 32
	dC = ch
	goto r
cA:
	m.StepsLeft = c - 1
	Fn4346(m)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		ci = dA
		cj = dB
		ck = 2
		goto j
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if bk&8192 != 0 {
		goto cD
	}
	dD = H
cE:
	dE = b + 12
	if bc != 0 {
		goto k
	}
	if bk&31 != 26 {
		goto k
	}
	if bk&127002 == 53274 {
		goto k
	}
	if bk&131072 != 0 {
		goto cF
	}
	dF = 1610612736
cG:
	cl = dF
cH:
	dG = *(*int32)(unsafe.Add(a, uint32(dE)))
	dH = 66584576
	if cl&dH != dH {
		goto cI
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs+16))))
	dI = ht
cJ:
	bl = dI - 16
	if bl == 0 {
		goto s
	}
	if bl == 0 {
		goto s
	}
	base.MemoryCopy(m, bj, dD, bl)
s:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = dG
	dJ = b + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bj
	if b == 0 {
		goto t
	}
	if as != 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hu&-405505 | 8192
t:
	dK = b + 20
	*(*int32)(unsafe.Add(a, uint32(dK))) = I
	cp = bl
	bt = dJ
	cq = dK
	bu = dG
	bv = as
	bw = dE
	bx = E
	by = F
	goto m
cD:
	hq = *(*int32)(unsafe.Add(a, uint32(H)))
	dD = hq
	goto cE
k:
	hr = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cl = hr
	goto cH
cF:
	dF = 1879048193
	goto cG
cI:
	dI = int32(uint32(cl)>>17)&508 + 12
	goto cJ
as:
	dO = b + 20
	hw = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = b + 16
	hx = *(*int32)(unsafe.Add(a, uint32(dP)))
	au = dP
	cm = 1
	av = dO
	aw = hw
	ax = hx
	ay = base.B2i32(uint32(at&532676608) < 12582912)
	goto at
au:
	if ay != 0 {
		dZ = at
		bq = cm
		goto aC
	}
	dQ = 127
	dR = int32(uint32(at)>>22) & dQ
	bn = dR
	bo = base.B2i32(dR != dQ)
	goto av
aw:
	dS = hz
	goto ax
ay:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(k == 5) != 0 {
		goto cK
	}
	dT = bn
cL:
	bp = dT
	goto az
cK:
	m.StepsLeft = c - 1
	hB = Fn3462(m, b)
	a = m.M
	c = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bn
		s = H
		t = au
		u = bm
		v = bo
		w = I
		x = h
		y = av
		z = aw
		A = ax
		B = ay
		C = 5
		goto a
	}
	dT = hB
	goto cL
aA:
	dU = 0
	if bp < dU {
		cn = dU
		goto u
	}
	dV = bp & 16777215
	hE = *(*int32)(unsafe.Add(a, _consts[53]))
	if hE <= dV {
		cn = 0
		goto u
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dV<<4)+uint32(_consts[54])))
	cn = hF
u:
	dW = cn + 12
	hG = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = dW
	dY = hG
	goto aB
aD:
	br = bq + aw
	bs = bm + I
	goto aE
aF:
	m.StepsLeft = c - 1
	hJ = Fn4501(m, ax, bs, br)
	a = m.M
	c = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		n = b
		o = f
		p = e
		q = d
		r = br
		s = H
		t = au
		u = bs
		v = bq
		w = I
		x = h
		y = av
		z = aw
		A = ax
		B = ay
		C = 6
		goto a
	}
	co = hJ
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	goto aI
aJ:
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if cr&8192 != 0 {
		hN = *(*int32)(unsafe.Add(a, uint32(H)))
		d0 = cr
		d1 = hN
		goto aK
	}
	af = cr
	bz = bt
	l = H
	ag = bu
	P = I
	Q = bv
	R = bw
	S = bx
	T = by
	goto d
aL:
	d2 = 0
	cs = 1048576
	hP = base.B2i32(af&3145728 != cs)
	if af&3145728 != cs {
		goto cM
	}
	d3 = cs
cN:
	az = d3
	aA = hP
	aB = base.B2i32(d == d2)
	goto aM
cM:
	d3 = d2
	goto cN
aN:
	if aB != 0 {
		ai = az
		aH = aA
		aI = aB
		aj = ag
		goto e
	}
	if aA != 0 {
		ai = az
		aH = aA
		aI = aB
		aj = ag
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = d4 & 3145728
	aD = base.B2i32(hR == d)
	N = d4
	goto aO
aP:
	if aD != 0 {
		bC = az
		bD = aC
		cv = aD
		goto aZ
	}
	d5 = 1048576
	if aC == d5 {
		ai = d5
		aH = aC
		aI = aD
		aj = N
		goto e
	}
	d6 = j + 16
	if N&8192 != 0 {
		goto cO
	}
	d7 = d6
cP:
	d8 = 127
	d9 = int32(uint32(N)>>22) & d8
	bA = d9
	aE = d7 + aK
	bB = base.B2i32(d9 != d8)
	goto aQ
cO:
	hT = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = hT
	goto cP
aR:
	ea = hU
	goto aS
aT:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(k == 7) != 0 {
		goto cQ
	}
	eb = bA
cR:
	ah = eb
	goto aU
cQ:
	m.StepsLeft = c - 1
	hW = Fn3462(m, j)
	a = m.M
	c = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bA
		s = aE
		t = bB
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 7
		goto a
	}
	eb = hW
	goto cR
aV:
	ec = 0
	if ah < ec {
		ct = ec
		goto v
	}
	ed = ah & 16777215
	hZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if hZ <= ed {
		ct = 0
		goto v
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ed<<4)+uint32(_consts[54])))
	ct = h0
v:
	aF = ct
	goto aW
aX:
	m.StepsLeft = c - 1
	h2 = Fn7430(m, aE, d, aF)
	a = m.M
	c = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = ah
		s = aE
		t = aF
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 8
		goto a
	}
	cu = h2
	goto aY
a0:
	if bD != 0 {
		cy = bC
		aG = bD
		cz = cv
		goto n
	}
	ee = 127
	ef = int32(uint32(N)>>22) & ee
	bE = ef
	bF = base.B2i32(ef != ee)
	goto a1
a2:
	eg = h6
	goto a3
a4:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 9) != 0 {
		goto cS
	}
	eh = bE
cT:
	bG = eh
	goto a5
cS:
	m.StepsLeft = c - 1
	h8 = Fn3462(m, j)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bC
		s = bE
		t = bF
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 9
		goto a
	}
	eh = h8
	goto cT
a6:
	ei = j + 16
	ej = 0
	if bG < ej {
		cw = ej
		goto w
	}
	ek = bG & 16777215
	ib = *(*int32)(unsafe.Add(a, _consts[53]))
	if ib <= ek {
		cw = 0
		goto w
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ek<<4)+uint32(_consts[54])))
	cw = ic
w:
	id = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ie&32 != 0 {
		goto cU
	}
	el = ei
cV:
	bH = el
	bI = cw
	bJ = id
	goto a7
cU:
	ig = *(*int32)(unsafe.Add(a, uint32(ei)))
	el = ig
	goto cV
a8:
	m.StepsLeft = c - 1
	ii = Fn7430(m, bH, bJ, bI)
	a = m.M
	c = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bH
		s = bI
		t = bJ
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 10
		goto a
	}
	cx = ii
	goto a9
ba:
	il = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cx | il&-3145729
	goto bb
bc:
	em = aG
	goto bd
be:
	en = cy
	goto bf
bg:
	if e == d {
		bL = aH
		cB = aj
		goto x
	}
	bK = h - (f + e)
	if bK == 0 {
		bL = bK
		cB = aj
		goto x
	}
	cA = f + l
	base.MemoryCopy(m, cA+d, e+cA, bK)
	bL = bK
	cB = cA
x:
	if 0 <= e {
		bN = bL
		goto l
	}
	if f <= d {
		bN = bL
		goto l
	}
	eo = 0
	bM = eo - e
	if bM == eo {
		bN = bM
		goto l
	}
	base.MemoryFill(m, l+h, int32(0), bM)
	bN = bM
l:
	if d <= 0 {
		cC = bN
		goto y
	}
	ep = j + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if io&32 != 0 {
		goto cW
	}
	bO = ep
cX:
	if d == 0 {
		cC = bO
		goto y
	}
	base.MemoryCopy(m, f+l, aK+bO, d)
	cC = bO
y:
	eq = h + (d - e)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = base.B2i32(12582911 < uint32(er&532676608))
	bP = er
	ak = eq + l
	cD = cC
	cE = cB
	goto bh
cW:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)))
	bO = ip
	goto cX
bi:
	bQ = bP
	eu = aJ
	goto bk
bj:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(is)
	bS = bP
	goto f
bl:
	ev = iq
	goto bm
bn:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(k == 11) != 0 {
		goto cY
	}
	ew = bQ
cZ:
	bR = ew
	goto bo
cY:
	m.StepsLeft = c - 1
	iu = Fn3462(m, b)
	a = m.M
	c = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = b
		o = aJ
		p = bQ
		q = ak
		r = ai
		s = cD
		t = aI
		u = l
		v = cE
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 11
		goto a
	}
	ew = iu
	goto cZ
bp:
	ex = 0
	if bR < ex {
		cF = ex
		goto z
	}
	ey = bR & 16777215
	ix = *(*int32)(unsafe.Add(a, _consts[53]))
	if ix <= ey {
		cF = 0
		goto z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ey<<4)+uint32(_consts[54])))
	cF = iy
z:
	al = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(iz)
	if al < 2 {
		bS = al
		goto f
	}
	if al == 0 {
		bS = al
		goto f
	}
	base.MemoryFill(m, ak, int32(0), al)
	ez = al
	goto bq
br:
	iB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai | iB&-3145729
	m.StepsLeft = c
	return
bt:
	iD = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = iD
	goto bu
bv:
	m.StepsLeft = c - 1
	Fn3887(m, cG, 16861403, 0)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		n = cG
		o = eA
		p = eB
		q = eC
		r = eD
		s = eE
		t = eF
		u = eG
		v = eH
		w = eI
		x = h
		y = eJ
		z = eK
		A = eL
		B = eM
		C = 12
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, eS, eT, eU, eV, eW, u, eX, eY, eZ, e0, e1, e2, e3, e4, L int32
	var C, D, cI, cJ, bB, bC, ak, e5, e6, e7, e8, e9, fa, fb, e, fc int32
	var fd, cK, aJ, c, fe, cL, ff, fg, cM, bD, cN, fh, fi, al, aK, am int32
	var fj, fk, cO, bE, fl, fm, fn, fo, fp, cP, fq, fr, Y, cQ, fs, ft int32
	var fu, fv, fw, fx, fy, bF, fz, cR, aL, cS, fA, aM, fB, cT, fC, fD int32
	var bG, fE, an, cU, fF, fG, bH, fH, fI, cV, fJ, cW, fK, cX, cY, cZ int32
	var fL, fM, fN, fO, fP, fQ, c0, fR, fS, fT, bI, fU, aN, fV, c1, d int32
	var P, fW, c2, fX, bJ, bK, fY, fZ, f0, q, ao, z, aO, f1, c3, f2 int32
	var f3, c4, f4, bL, f5, c5, f6, aP, f7, c6, f8, f9, c7, ga, c8, ap int32
	var aQ, E, gb, c9, gc, bM, gd, ge, gf, gg, gh, aR, gi, gj, gk, gl int32
	var Z, aS, da, db, gm, gn, gp, gq, gr, gs, gt, bN, gu, gv, dc, aq int32
	var Q, gw, gx, dd, gy, gz, de, aT, gA, df, gB, gC, bO, bP, gD, dg int32
	var gE, gF, dh, di, dj, dk, gG, gH, gI, gJ, gK, gL, aU, gM, gN, gO int32
	var dl, gP, bQ, gQ, dm, dn, R, gR, gS, aV, gT, gU, gV, S, gW, gX int32
	var gY, gZ, g0, aa, ar, as, at, au, av, g1, do, g2, g3, dp, dq, dr int32
	var aW, ds, dt, g4, aX, g5, du, g6, g7, dv, dw, bR, g8, g9, ha, dx int32
	var hb, dy, dz, ab, r, aY, A, aw, F, hc, ax, hd, he, aZ, a0, ay int32
	var hf, hg, hh, dA, hi, dB, a1, a2, hj, a3, hk, hl, hm, dC, hn, dD int32
	var dE, a4, T, a5, ho, a6, hp, hq, hr, dF, hs, ht, dG, dH, bS, bT int32
	var hu, hv, dI, ac, az, ad, hw, aA, hx, dJ, hy, hz, hA, hB, hC, hD int32
	var dK, bU, bV, bW, hE, hF, a7, hG, hH, hI, bX, bY, bZ, b0, hJ, dL int32
	var hK, hL, dM, a8, hM, hN, hO, hP, hQ, hR, G, hS, hT, hU, hV, hW int32
	var hX, dN, dO, b1, dP, b2, b3, hY, hZ, h0, h1, h2, h3, h4, a9, h5 int32
	var h6, ba, dQ, aB, b4, bb, aC, h7, dR, dS, H, h8, dT, bc, h9, dU int32
	var ae, ia, ib, ic, id, ie, U, ig, ih, ii, ij, ik, il, im, b5, aD int32
	var b6, dV, dW, bd, be, in, io, ip, iq, ir, is, it, bf, iu, iv, dX int32
	var bg, bh, iw, ix, bi, iy, dY, dZ, iz, iA, aE, iB, d0, bj, iC, d1 int32
	var iD, d2, iE, af, iF, d3, iG, d4, b7, b8, iH, iI, iJ, b9, iK, ca int32
	var cb, cc, cd, ce, iL, iM, iN, iO, iP, iQ, V, iR, iS, iT, d5, iU int32
	var d6, d7, aF, iV, d8, d9, cf, ea, iW, eb, ec, ed, ee, ef, ag, bk int32
	var iX, cg, eg, ah, eh, ei, ej, bl, ch, iY, ci, iZ, ek, i0, i1, i2 int32
	var el, em, en, eo, ep, i3, eq, cj, ck, cl, i4, i5, er, i6, cm, i7 int32
	var bm, bn, bo, i8, es, i9, ja, et, jb, cn, jc, eu, ev, ew, jd, co int32
	var je, cp, cq, cr, cs, jf, jg, jh, ji, jj, jk, I, jl, jm, jn, ex int32
	var jo, ey, W, jp, f, g, h, i, j, k, l, jq, jr, js, jt, ju int32
	var jv, v, jw, jx, jy int32
	var aG, jz, jA, jB, w, x, y, ct, ez, cu, bp, eA, eB, cv, ai, J int64
	var X, bq, jC, eC, B, br, eD, bs, eE, eF, eG, eH, cw, eI, bt, eJ int64
	var cx, bu, bv, jD, aj, jE, cy, eK, bw, cz, cA, cB, aH, bx, N, jF int64
	var jG, jH, eL, aI, K, s, eM, eN, eO, eP, O, cC, eQ, by, cD, bz int64
	var cE, eR, cF, bA, cG, cH, n, o, p int64
	t = 0
	aG = 0
	eS = m.G1
	if eS == 2 {
		goto t
	}
	L = l0
	C = l1
	D = l2
	cI = t
	cJ = t
	bB = t
	bC = t
	ak = t
	w = aG
	x = aG
	y = aG
u:
	e5 = m.G1
	if e5 == 2 {
		goto v
	}
	e = t
w:
	fc = m.G1
	if fc == 0 {
		goto x
	}
	aJ = cI
	c = cJ
y:
	fe = m.G1
	if fe == 0 {
		goto z
	}
	al = aJ
	aK = bB
	am = bC
A:
	fj = m.G1
	if fj|aK == 0 {
		goto B
	}
	fk = m.G1
	cO = 0
	if base.B2i32(fk == cO)|base.B2i32(e == cO) != 0 {
		goto C
	}
	aN = aK
D:
	fV = m.G1
	if fV == 0 {
		goto E
	}
	d = L
	P = aN
g:
	fW = m.G1
	if fW == 0 {
		goto F
	}
	q = C
	ao = al
	z = am
	aO = ak
G:
	f1 = m.G1
	if ao != 0 {
		goto H
	}
	c3 = 1
I:
	if c3 != 0 {
		goto J
	}
	c5 = ao
K:
	f6 = m.G1
	if f6 != 0 {
		goto L
	}
	aP = c + 16
M:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	c7 = aP
O:
	ga = m.G1
	if ga == 0 {
		goto P
	}
	ap = c7
	aQ = P
	E = aO
Q:
	gb = m.G1
	c9 = 0
	if E&base.B2i32(gb == c9) == c9 {
		goto R
	}
	dn = ap
	R = aQ
S:
	gR = m.G1
	if gR == 0 {
		goto T
	}
	aV = dn
U:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	S = aV
W:
	gW = m.G1
	if gW == 0 {
		goto X
	}
Y:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	gZ = m.G1
	if gZ == 0 {
		goto ab
	}
	aa = d
	ar = q
	as = S
	at = R
	au = z
	av = E
c:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	dp = aa
	dq = ar
	dr = as
	aW = at
	ds = au
	dt = av
	bp = w
	eA = x
	eB = y
af:
	g4 = m.G1
	if g4 == 0 {
		goto ag
	}
	ab = dp
	r = dq
	aY = dr
	A = aW
	aw = ds
	F = dt
	ai = bp
	J = eA
	X = eB
h:
	hc = m.G1
	if hc != 0 {
		goto ah
	}
	ax = base.B2i32(aY == 0)
ai:
	hd = m.G1
	if hd == 0 {
		goto aj
	}
	aZ = ab
	a0 = ax
	ay = aw
ak:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	dA = aZ
am:
	hi = m.G1
	if hi == 0 {
		goto an
	}
	a1 = dA
	a2 = a0
	bq = ai
ao:
	hj = m.G1
	if hj == 0 {
		goto ap
	}
	a3 = a2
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
	eC = bq
au:
	dC = a3
	B = eC
av:
	hn = m.G1
	if hn == 0 {
		goto aw
	}
	a4 = a1
	T = dC
	a5 = ay
	br = X
ax:
	ho = m.G1
	if ho == 0 {
		goto ay
	}
	a6 = a5
az:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
aB:
	hr = m.G1
	if hr == 0 {
		goto aC
	}
	dG = r
	dH = a6
	eF = J
	eG = br
aD:
	bS = dG
	bT = dH
	eH = eF
	cw = eG
aE:
	hu = m.G1
	if hu == 0 {
		goto aF
	}
	dI = a4
	ac = bS
	az = T
	ad = bT
	cx = B
	bu = eH
	bv = cw
aG:
	hw = m.G1
	if hw != 0 {
		goto aH
	}
	aA = c + 16
aI:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
aK:
	hz = m.G1
	if hz == 0 {
		goto aL
	}
	aj = cx
aM:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cy = bv
aO:
	hC = m.G1
	if hC == 0 {
		goto aP
	}
	dK = aA
	bU = ac
	bV = az
	bW = ad
	cz = aj
	cA = bu
	cB = cy
aQ:
	hE = m.G1
	if hE == 0 {
		goto aR
	}
	a7 = dK
aS:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	hI = m.G1
	if hI == 0 {
		goto aV
	}
	bX = a7
	bY = bU
	bZ = bV
	b0 = bW
	aH = cz
	bx = cA
	N = cB
i:
	hJ = m.G1
	if hJ == 0 {
		goto aW
	}
	a8 = bX
aX:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(e == 13) != 0 {
		goto aY
	}
	ey = a8
aZ:
	W = ey
b:
	jp = m.G1
	if jp == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 56
	eW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(u)))
	eY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	jz = *(*int64)(unsafe.Add(a, uint32(u)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jA = *(*int64)(unsafe.Add(a, uint32(u)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	jB = *(*int64)(unsafe.Add(a, uint32(u)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	L = eX
	C = e4
	D = eY
	cI = eZ
	cJ = e0
	bB = e1
	bC = e2
	ak = e3
	w = jz
	x = jA
	y = jB
	goto u
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = l
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = k
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 56
	m.StepsLeft = b
	return 0
v:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	e = fb
	goto w
x:
	fd = m.G0
	cK = fd - 48
	m.G0 = cK
	aJ = base.B2i32(L <= 0)
	c = cK
	goto y
z:
	if aJ != 0 {
		aa = L
		ar = C
		as = aJ
		at = bB
		au = bC
		av = ak
		goto c
	}
	cL = 2
	ff = *(*int32)(unsafe.Add(a, uint32(L<<(uint(cL)%32)+C-4)))
	fg = m.G0
	cM = 16
	bD = fg - cM
	m.G0 = bD
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cN
	fh = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	m.StepsLeft = b - 1
	fi = Fn8478(m, fh)
	a = m.M
	b = m.StepsLeft
	m.G0 = bD + cM
	al = ff
	aK = fi
	am = cL
	goto A
B:
	d = L
	P = 2
	goto g
C:
	bE = 0
	fl = m.G1
	if fl == 2 {
		goto a1
	}
	Y = al
	cQ = bE
a2:
	fs = m.G1
	if fs == 2 {
		goto a3
	}
	bF = bE
a4:
	fz = m.G1
	if fz == 0 {
		goto a5
	}
	aL = cQ
	cS = bE
a6:
	fA = m.G1
	if fA == 0 {
		goto a7
	}
	aM = aL
a8:
	fB = m.G1
	cT = 0
	if base.B2i32(fB == cT)|base.B2i32(bF == cT) != 0 {
		goto a9
	}
	bG = Y
ba:
	fE = m.G1
	if fE == 0 {
		goto bb
	}
	an = bG
	cU = aM
bc:
	fF = m.G1
	if fF == 0 {
		goto bd
	}
	bH = cU
be:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(bF == 1) != 0 {
		goto bf
	}
	cW = an
bg:
	fK = m.G1
	if fK == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fU = m.G1
	if fU == 1 {
		f = L
		g = C
		h = al
		i = aK
		j = am
		k = ak
		n = w
		o = x
		p = y
		l = 0
		goto a
	}
	aN = bI
	goto D
a1:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(cP)))
	fr = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	Y = fq
	cQ = fr
	goto a2
j:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cY
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	bI = 0
	goto d
a3:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bF = fy
	goto a4
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	aL = cR
	cS = cR & 32768
	goto a6
a7:
	if cS != 0 {
		an = Y
		cU = aL
		goto bc
	}
	aM = int32(uint32(aL)>>16) & 15
	goto a8
a9:
	m.StepsLeft = b - 1
	fC = Fn4637(m, Y, aM)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cX = Y
		cY = aM
		cZ = 0
		goto j
	}
	bG = fC
	goto ba
bb:
	bI = bG
	goto d
bd:
	fG = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bH = fG
	goto be
bf:
	m.StepsLeft = b - 1
	fI = Fn4637(m, an, bH)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fJ = m.G1
	if fJ == cV {
		cX = an
		cY = bH
		cZ = cV
		goto j
	}
	cW = fI
	goto bg
bh:
	bI = cW
	goto d
E:
	c1 = L - 1
	if c1 != 0 {
		d = c1
		P = aN
		goto g
	}
	aa = 0
	ar = C
	as = al
	at = aN
	au = am
	av = ak
	goto c
F:
	c2 = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		goto bi
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bJ = fX
	bK = 2
bj:
	fY = base.B2i32(bK != d)
	if bK != d {
		aa = d
		ar = C
		as = fY
		at = P
		au = bJ
		av = c2
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[76]))
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	q = f0
	ao = fZ
	z = bJ
	aO = c2
	goto G
bi:
	bJ = am
	bK = 1
	goto bj
H:
	c3 = f1
	goto I
J:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 1) != 0 {
		goto bk
	}
	bL = ao
bl:
	f5 = m.G1
	if f5 == 0 {
		goto bm
	}
bn:
	c5 = bL
	goto K
bk:
	m.StepsLeft = b - 1
	f3 = Fn7829(m, 16786025, 9)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	f4 = m.G1
	if f4 == c4 {
		f = d
		g = q
		h = ao
		i = P
		j = z
		k = aO
		n = w
		o = x
		p = y
		l = c4
		goto a
	}
	bL = f3
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[76])) = bL
	goto bn
L:
	aP = c5
	goto M
N:
	c6 = 1
	m.StepsLeft = b - 1
	f8 = Fn3371(m, P, 18730084, c6, aP)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == c6 {
		f = d
		g = q
		h = aP
		i = P
		j = z
		k = aO
		n = w
		o = x
		p = y
		l = 2
		goto a
	}
	c7 = f8
	goto O
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = c8
	aQ = 1
	E = base.B2i32(c8 == 10)
	goto Q
R:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 3) != 0 {
		goto bo
	}
	bQ = ap
bp:
	gQ = m.G1
	if gQ != 0 {
		goto bq
	}
	dm = base.B2i32(bQ != 0)
br:
	dn = bQ
	R = dm
	goto S
bo:
	bM = 0
	gd = m.G1
	if gd == 2 {
		goto bs
	}
	Z = ap
	aS = 16786025
	da = bM
	db = bM
bt:
	gm = m.G1
	if gm == 2 {
		goto bu
	}
	bN = bM
bv:
	gu = m.G1
	if gu == 0 {
		goto bw
	}
	aq = da
	Q = db
bx:
	gw = m.G1
	if gw == 0 {
		goto by
	}
	gx = m.G1
	dd = 0
	if base.B2i32(gx == dd)|base.B2i32(bN == dd) != 0 {
		goto bz
	}
bA:
	gz = m.G1
	if gz != 0 {
		goto bB
	}
	de = base.B2i32(Z != 2)
bC:
	aT = de
k:
	gA = m.G1
	if gA == 0 {
		goto bD
	}
	df = aT
bE:
	gB = m.G1
	if gB == 0 {
		goto bF
	}
	bO = Z
	bP = aS
bG:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(bN == 1) != 0 {
		goto bH
	}
bI:
	gF = m.G1
	if gF == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gP = m.G1
	if gP == 1 {
		f = d
		g = q
		h = ap
		i = aQ
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 3
		goto a
	}
	bQ = dl
	goto bp
bs:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 16
	gh = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	gj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Z = gi
	aS = gj
	da = gl
	db = gk
	goto bt
m:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dh
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dj
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	dl = 0
	goto l
bu:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bN = gt
	goto bv
bw:
	gv = m.G0
	dc = gv - 32
	m.G0 = dc
	aq = 1
	Q = dc
	goto bx
by:
	switch Z {
	case 0:
		goto bK
	default:
	case 6:
		aT = aq
		goto k
	}
	df = aq
	goto bE
bK:
	aT = 0
	goto k
bz:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, Q)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		dh = Z
		di = aS
		dj = aq
		dk = 0
		goto m
	}
	goto bA
bB:
	de = aq
	goto bC
bD:
	m.G0 = Q + 32
	dl = aT
	goto l
bF:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = Z
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = gC
	bP = Q + 16
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3887(m, bO, 17968656, bP)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gE = m.G1
	if gE == dg {
		dh = bO
		di = bP
		dj = df
		dk = dg
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dm = aQ
	goto br
T:
	gS = *(*int32)(unsafe.Add(a, _consts[77]))
	aV = gS
	goto U
V:
	m.StepsLeft = b - 1
	gU = Fn5966(m, q, aV)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		f = d
		g = q
		h = aV
		i = R
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 4
		goto a
	}
	S = gU
	goto W
X:
	if d != 1 {
		ab = d
		r = q
		aY = S
		A = R
		aw = z
		F = E
		ai = w
		J = x
		X = y
		goto h
	}
	if S != 0 {
		ab = d
		r = q
		aY = S
		A = R
		aw = z
		F = E
		ai = w
		J = x
		X = y
		goto h
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7714(m, c, q, 10)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = d
		g = q
		h = S
		i = R
		j = z
		k = E
		n = w
		o = x
		p = y
		l = 5
		goto a
	}
	goto aa
ab:
	ct = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	ez = *(*int64)(unsafe.Add(a, uint32(c)))
	cu = int64(uint64(ez) >> 3)
	g0 = base.B2i32(uint64(cu) < uint64(ct))
	if uint64(cu) < uint64(ct) {
		dp = g0
		dq = q
		dr = S
		aW = R
		ds = z
		dt = E
		bp = ez
		eA = ct
		eB = cu
		goto af
	}
	W = 2
	goto b
ac:
	do = 1
	m.StepsLeft = b - 1
	Fn8492(m, aa, do, 2)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == do {
		f = aa
		g = ar
		h = as
		i = at
		j = au
		k = av
		n = w
		o = x
		p = y
		l = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aX = D + 16
	g5 = *(*int32)(unsafe.Add(a, uint32(D)))
	du = g5 & 8192
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if g6 == 1 {
		goto bL
	}
	if du != 0 {
		goto bM
	}
	dx = aX
bN:
	if aW != 0 {
		goto bO
	}
	cv = bp ^ 7
bP:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dx+base.I32_wrap_i64(int64(uint64(cv)>>3))))))
	dy = int32(uint32(hb) >> (uint(base.I32_wrap_i64(cv)&7) % 32))
bQ:
	dz = 1
	W = dy<<(uint(dz)%32)&2 | dz
	goto b
bL:
	if du != 0 {
		goto bR
	}
	dv = aX
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != 0 {
		goto bT
	}
	bR = dw ^ 7
bU:
	g8 = base.I32_div_s(bR, int32(8))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+dv))))
	dy = int32(uint32(g9) >> (uint(bR&7) % 32))
	goto bQ
bR:
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	dv = g7
	goto bS
bT:
	bR = dw
	goto bU
bM:
	ha = *(*int32)(unsafe.Add(a, uint32(aX)))
	dx = ha
	goto bN
bO:
	cv = bp
	goto bP
ah:
	ax = aY
	goto ai
aj:
	if ax != 0 {
		dI = ab
		ac = r
		az = ax
		ad = aw
		cx = ai
		bu = J
		bv = X
		goto aG
	}
	he = base.B2i32(ab == 2)
	if ab == 2 {
		dK = he
		bU = r
		bV = ax
		bW = aw
		cz = ai
		cA = J
		cB = X
		goto aQ
	}
	aZ = c + 44
	a0 = c + 40
	ay = c + 36
	goto ak
al:
	m.StepsLeft = b - 1
	hg = Fn6708(m, r, aZ, a0, ay)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		f = aZ
		g = r
		h = a0
		i = A
		j = ay
		k = F
		n = ai
		o = J
		p = X
		l = 7
		goto a
	}
	dA = hg
	goto am
an:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = dB
	a2 = base.B2i32(dB == 2)
	bq = 0
	goto ao
ap:
	if a2 != 0 {
		dC = a2
		B = bq
		goto av
	}
	a3 = c + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7714(m, a3, a1, r)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = a1
		g = r
		h = a3
		i = A
		j = ay
		k = F
		n = bq
		o = J
		p = X
		l = 8
		goto a
	}
	goto as
at:
	jC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eC = jC
	goto au
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dE = 2
	a4 = dE
	T = dD
	a5 = base.B2i32(dD == dE)
	br = B
	goto ax
ay:
	if a5 != 0 {
		bS = r
		bT = a5
		eH = J
		cw = br
		goto aE
	}
	a6 = c + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn7714(m, a6, T, r)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		f = a4
		g = r
		h = T
		i = A
		j = a6
		k = F
		n = B
		o = J
		p = br
		l = 9
		goto a
	}
	goto aB
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dF = base.B2i32(eD != -1)
	hs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = eD + base.I64_extend_i32_u(dF&base.B2i32(hs == 0))
	ht = base.B2i32(uint64(B) < uint64(bs))
	if uint64(B) < uint64(bs) {
		goto bV
	}
	eE = B
bW:
	dG = ht
	dH = dF
	eF = bs
	eG = eE
	goto aD
bV:
	eE = bs
	goto bW
aF:
	eI = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	if eI < 0 {
		goto bX
	}
	bt = eI << 3
bY:
	if uint64(bt) < uint64(B) {
		W = a4
		goto b
	}
	hv = base.B2i32(T == 2)
	if T == 2 {
		goto bZ
	}
	eJ = cw
b0:
	bX = hv
	bY = bS
	bZ = T
	b0 = bT
	aH = B
	bx = bt
	N = eJ - B
	goto i
bX:
	bt = -1
	goto bY
bZ:
	eJ = bt
	goto b0
aH:
	aA = dI
	goto aI
aJ:
	dJ = 10
	m.StepsLeft = b - 1
	Fn7714(m, aA, ac, dJ)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		f = aA
		g = ac
		h = az
		i = A
		j = ad
		k = F
		n = cx
		o = bu
		p = bv
		l = dJ
		goto a
	}
	goto aK
aL:
	jD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aj = jD
	goto aM
aN:
	m.StepsLeft = b - 1
	jE = Fn7715(m, ad)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = aA
		g = ac
		h = az
		i = A
		j = ad
		k = F
		n = aj
		o = bu
		p = bv
		l = 11
		goto a
	}
	cy = jE
	goto aO
aP:
	eK = int64(*(*int32)(unsafe.Add(a, uint32(D+12))))
	if eK < 0 {
		goto b1
	}
	bw = eK << 3
b2:
	hD = base.B2i32(uint64(aj) <= uint64(bw))
	if uint64(aj) <= uint64(bw) {
		bX = hD
		bY = ac
		bZ = az
		b0 = ad
		aH = aj
		bx = bw
		N = cy
		goto i
	}
	W = 2
	goto b
b1:
	bw = -1
	goto b2
aR:
	hF = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = hF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3887(m, a7, 16882970, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		f = a7
		g = bU
		h = bV
		i = A
		j = bW
		k = F
		n = cz
		o = cA
		p = cB
		l = 12
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if uint64(bx-aH) < uint64(N) {
		goto b3
	}
	if N == 0 {
		goto b4
	}
	dL = D + 16
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if hK&32 != 0 {
		goto b5
	}
	dM = dL
b6:
	a8 = dM
	goto aX
b3:
	W = 2
	goto b
b4:
	W = 1
	goto b
b5:
	hL = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = hL
	goto b6
aY:
	hN = m.G1
	if hN == 2 {
		goto b7
	}
	dN = 0
	dO = t
	b1 = t
	dP = t
	b2 = a8
	b3 = A
	eL = aG
	aI = aG
	K = aH
b8:
	hY = m.G1
	if hY == 2 {
		goto b9
	}
	a9 = t
ca:
	h5 = m.G1
	if h5 == 0 {
		goto cb
	}
	aB = dN
	b4 = t
	bb = dO
	aC = dP
	s = eL
cc:
	h7 = m.G1
	if h7 == 0 {
		goto cd
	}
	dS = b4
	H = b1
ce:
	h8 = m.G1
	if h8 == 0 {
		goto cf
	}
	bc = aB
cg:
	h9 = m.G1
	dU = 0
	if base.B2i32(h9 == dU)|base.B2i32(a9 == dU) != 0 {
		goto ch
	}
	d6 = bb
ci:
	d7 = bc
	aF = d6
cj:
	iV = m.G1
	if iV == 0 {
		goto ck
	}
	d9 = d7
	cf = aF
	ea = H
cl:
	iW = m.G1
	if iW == 0 {
		goto cm
	}
	ed = d9
	ee = ea
	eN = aI
cn:
	ef = ed
	ag = cf
	bk = ee
	eO = eN
co:
	iX = m.G1
	if iX == 0 {
		goto cp
	}
	em = ef
	eR = eO
cq:
	en = em
	eo = ag
	ep = bk
	cF = eR
cr:
	i3 = m.G1
	if i3 == 0 {
		goto cs
	}
	cj = en
	ck = eo
	cl = ep
	bA = cF
ct:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(a9 == 1) != 0 {
		goto cu
	}
	cm = cj
cv:
	i7 = m.G1
	if i7 == 0 {
		co = cm
		goto n
	}
	bm = cm
	bn = ck
	bo = cl
	cG = bA
o:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(a9 == 2) != 0 {
		goto cw
	}
	et = bm
cx:
	jb = m.G1
	if jb == 0 {
		goto cy
	}
cz:
	co = et
n:
	je = m.G1
	if je == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jo = m.G1
	if jo == 1 {
		f = a8
		g = bY
		h = bZ
		i = A
		j = b0
		k = F
		n = aH
		o = bx
		p = N
		l = 13
		goto a
	}
	ey = ex
	goto aZ
b7:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 48
	hR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	hT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	jF = *(*int64)(unsafe.Add(a, uint32(G)+24))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+32))
	jG = *(*int64)(unsafe.Add(a, uint32(G)+36))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+44))
	jH = *(*int64)(unsafe.Add(a, uint32(G)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dN = hX
	dO = hU
	b1 = hV
	dP = hW
	b2 = hS
	b3 = hT
	eL = jF
	aI = jG
	K = jH
	goto b8
e:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cs
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cq
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(I)+36)) = cH
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = aC
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 48
	ex = 0
	goto p
b9:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	a9 = h4
	goto ca
cb:
	h6 = m.G0
	ba = h6 - 16
	m.G0 = ba
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dQ
	aB = ba
	b4 = base.B2i32(uint64(N) < 65)
	bb = dQ
	aC = ba
	s = N + K
	goto cc
cd:
	if b4 != 0 {
		d9 = aB
		cf = bb
		ea = b1
		goto cl
	}
	dR = base.I32_wrap_i64(int64(uint64(N+7) >> 3))
	dS = base.B2i32(1023 < uint32(dR))
	H = dR
	goto ce
cf:
	if dS != 0 {
		bc = aC + 12
		goto cg
	}
	dT = aB - (H+15)&-16
	m.G0 = dT
	d7 = aB
	aF = dT
	goto cj
ch:
	ae = 0
	ia = m.G1
	if ia == 2 {
		goto cB
	}
	b5 = bc
	aD = H
	b6 = ae
	dV = ae
	dW = ae
	bd = ae
	be = ae
cC:
	in = m.G1
	if in == 2 {
		goto cD
	}
	bf = ae
cE:
	iu = m.G1
	if iu == 0 {
		goto cF
	}
	bg = dV
	bh = dW
cG:
	iw = m.G1
	if iw == 0 {
		goto cH
	}
	bi = b5
cI:
	iy = m.G1
	dY = 0
	if base.B2i32(iy == dY)|base.B2i32(bf == dY) != 0 {
		goto cJ
	}
cK:
	iA = m.G1
	if iA == 0 {
		goto cL
	}
	aE = bi
cM:
	iB = m.G1
	if iB == 0 {
		goto cN
	}
	bj = bg
cO:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bf == 1) != 0 {
		goto cP
	}
	af = bj
cQ:
	iF = m.G1
	if iF == 0 {
		goto cR
	}
	b7 = bd
	b8 = be
cS:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bf == 2) != 0 {
		goto cT
	}
	b9 = aE
cU:
	iK = m.G1
	if iK == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iU = m.G1
	if iU == 1 {
		cp = bc
		cq = bb
		cr = H
		cH = aI
		cs = 0
		goto e
	}
	d6 = d5
	goto ci
cB:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 28
	ie = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(U)+20))
	il = *(*int32)(unsafe.Add(a, uint32(U)+24))
	im = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b5 = ig
	aD = im
	b6 = ih
	dV = ii
	dW = ij
	bd = ik
	be = il
	goto cC
f:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = ce
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cd
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 28
	d5 = 0
	goto q
cD:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	bf = it
	goto cE
cF:
	iv = m.G0
	dX = iv - 16
	m.G0 = dX
	bg = base.B2i32(0 <= aD)
	bh = dX
	goto cG
cH:
	if bg != 0 {
		aE = b5
		goto cM
	}
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = ix
	goto cI
cJ:
	dZ = 0
	m.StepsLeft = b - 1
	Fn3887(m, bi, 16963171, dZ)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		ca = bi
		cb = bg
		cc = bd
		cd = be
		ce = dZ
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d0
	bj = d0
	goto cO
cP:
	d1 = 0
	m.StepsLeft = b - 1
	iD = Fn4353(m, bj, d1, 32794, 1610612736, d1, 16)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	iE = m.G1
	if iE == d2 {
		ca = aE
		cb = bj
		cc = bd
		cd = be
		ce = d2
		goto f
	}
	af = iD
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	d3 = af + 12
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(iG)
	d4 = af + 4
	*(*int64)(unsafe.Add(a, uint32(d4))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = af
	b7 = d3
	b8 = d4
	goto cS
cT:
	m.StepsLeft = b - 1
	iI = Fn4485(m, aD)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		ca = aE
		cb = af
		cc = b7
		cd = b8
		ce = 2
		goto f
	}
	b9 = iI
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b6)
	m.G0 = bh + 16
	d5 = b9
	goto q
ck:
	if H != 0 {
		goto cW
	}
cX:
	d8 = base.B2i32(uint64(K) < uint64(s))
	if uint64(K) < uint64(s) {
		ef = d8
		ag = aF
		bk = H
		eO = aI
		goto co
	}
	bm = d8
	bn = aF
	bo = H
	cG = aI
	goto o
cW:
	base.MemoryFill(m, aF, int32(0), H)
	goto cX
cm:
	eM = 0
	eb = 0
	ec = base.B2i32(uint64(s) <= uint64(K))
	if uint64(s) <= uint64(K) {
		en = ec
		eo = cf
		ep = eb
		cF = eM
		goto cr
	}
	ed = ec
	ee = eb
	eN = eM
	goto cn
cp:
	eP = s - 1
	O = K
	cC = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int64(uint64(O) >> 3)
	if int64(uint64(eP)>>3) != base.I64_extend32_s(eQ) {
		goto cY
	}
	cg = base.I32_wrap_i64(eP) & 7
cZ:
	eg = base.I32_wrap_i64(O) & 7
	ah = cg - eg + 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eQ)+b2))))
	if b3 != 0 {
		goto c0
	}
	ej = -1
	bl = int32(int64(ej<<(uint(ah)%32))^int64(ej)) & int32(uint32(eh)>>(uint(cg^7)%32))
	by = s - (base.I64_extend_i32_u(ah) + O)
c1:
	if ag != 0 {
		goto c2
	}
	bz = cC | base.I64_extend_i32_u(bl)<<(uint(by)%64)
	cE = base.I64_extend_i32_u(ah) + O
	el = base.B2i32(uint64(cE) < uint64(s))
	if uint64(cE) < uint64(s) {
		O = cE
		cC = bz
		goto r
	}
	if 1073741823 < uint64(bz) {
		cj = el
		ck = ag
		cl = bk
		bA = bz
		goto ct
	}
	em = el
	eR = bz
	goto cq
cY:
	cg = 7
	goto cZ
c0:
	ei = -1
	bl = int32(int64(ei<<(uint(ah)%32))^int64(ei)) & int32(uint32(eh)>>(uint(eg)%32))
	by = O - K
	goto c1
c2:
	ch = ag + base.I32_wrap_i64(int64(uint64(by)>>3))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	ci = base.I32_wrap_i64(by) & 7
	iZ = int32(int64(iY) | int64(bl<<(uint(ci)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(iZ)
	if 9 <= uint32(ah+ci) {
		goto c3
	}
c4:
	cD = base.I64_extend_i32_u(ah) + O
	i2 = base.B2i32(uint64(s) <= uint64(cD))
	if uint64(s) <= uint64(cD) {
		bm = i2
		bn = ag
		bo = bk
		cG = cC
		goto o
	}
	O = cD
	goto r
c3:
	ek = ch + 1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	i1 = i0 | int32(uint32(bl)>>(uint(8-ci)%32))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(i1)
	goto c4
cs:
	eq = 1
	co = base.I32_wrap_i64(cF)<<(uint(eq)%32) | eq
	goto n
cu:
	m.StepsLeft = b - 1
	i5 = Fn3183(m, bA)
	a = m.M
	b = m.StepsLeft
	er = 1
	i6 = m.G1
	if i6 == er {
		cp = cj
		cq = ck
		cr = cl
		cH = bA
		cs = er
		goto e
	}
	cm = i5
	goto cv
cw:
	es = 1
	m.StepsLeft = b - 1
	i9 = Fn3169(m, bn, bo, es, 0, 66)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == es {
		cp = bm
		cq = bn
		cr = bo
		cH = cG
		cs = 2
		goto e
	}
	et = i9
	goto cx
cy:
	cn = aC + 12
	jc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jc == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cn)))
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = ev
	if eu == ev {
		goto s
	}
	ew = eu + 4
	jd = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(ew))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, jd)
	a = m.M
	b = m.StepsLeft
s:
	goto cz
cA:
	m.G0 = aC + 16
	ex = co
	goto p
a0:
	m.G0 = c + 48
	m.StepsLeft = b
	return W
}
func Fn7751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, fm, fn, fo, fp, fq, H, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var f, aa, cJ, aW, bQ, Q, cK, R, cL, fA, fB, fC, fD, fE, fF, fG int32
	var e, fH, fI, cM, cN, aX, c, aY, fJ, fK, cO, aZ, a0, fL, fM, a1 int32
	var G, fN, cP, cQ, bR, a2, fO, cR, bS, fP, cS, fQ, fR, a3, fS, cT int32
	var cU, fT, fU, bT, fV, cV, aE, bU, fW, cW, fX, a4, fY, cX, cY, aF int32
	var fZ, f0, cZ, a5, a6, a7, f1, bV, f2, f3, f4, f5, f6, ar, f7, f8 int32
	var f9, ga, gb, gc, bW, a8, a9, ba, c0, c1, gd, ge, gf, gg, gh, gi int32
	var gj, bX, gk, gl, bY, c2, gm, gn, gp, bb, bc, bZ, gq, c3, c4, gr int32
	var gs, S, gt, gu, c5, bd, be, b0, gv, c6, c7, c8, gw, c9, da, db int32
	var dc, gx, dd, gy, gz, de, df, dg, dh, gA, gB, gC, gD, gE, gF, as int32
	var gG, gH, gI, di, dj, gJ, d, gK, at, dk, gL, dl, gM, dm, dn, gN int32
	var gO, do, gP, dp, dq, b1, gQ, dr, ds, ab, bf, T, bg, I, gR, gS int32
	var dt, du, bh, bi, gT, dv, gU, gV, gW, dw, bj, gX, dx, dy, gY, gZ int32
	var b2, U, g0, g1, dz, dA, dB, au, av, g2, g3, g4, g5, g6, g7, dC int32
	var g8, g9, b3, bk, ha, hb, hc, hd, he, hf, hg, b4, hh, dD, hi, hj int32
	var b5, hk, hl, dE, hm, dF, dG, hn, ho, hp, hq, hr, hs, dH, ht, hu int32
	var hv, hw, hx, hy, hz, ac, hA, b6, hB, dI, hC, bl, b7, ad, ae, hD int32
	var dJ, dK, bm, bn, hE, dL, hF, hG, hH, dM, bo, hI, dN, dO, hJ, hK int32
	var b8, dP, hL, dQ, dR, dS, aw, hM, hN, dT, hO, dU, B, b9, V, ca int32
	var cb, cc, cd, hP, hQ, dV, hR, hS, hT, bp, ax, ay, af, C, hU, hV int32
	var hW, r, hX, hY, hZ, h0, h1, h2, dW, h3, h4, ce, bq, h5, h6, h7 int32
	var h8, h9, ia, ib, cf, ic, dX, id, ie, cg, ig, ih, dY, ii, dZ, d0 int32
	var ij, ik, il, im, in, io, d1, ip, iq, ir, is, it, br, iu, iv, iw int32
	var ix, iy, ch, iz, iA, iB, D, d2, d3, iC, iD, iE, iF, iG, iH, iI int32
	var d4, iJ, d5, bs, ci, d6, iK, d7, d8, cj, bt, iL, d9, ck, iM, ea int32
	var iN, iO, cl, iP, iQ, iR, iS, eb, ec, az, cm, iT, ed, iU, cn, ee int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, co, i4, i5, i6, aG, i7, aH int32
	var i8, cp, i9, ef, ja, cq, jb, eg, jc, bu, cr, ag, ah, ai, jd, eh int32
	var ei, bv, bw, je, ej, jf, jg, jh, ek, bx, ji, el, em, jj, jk, cs int32
	var en, jl, eo, ep, eq, aA, jm, jn, er, jo, es, aj, et, eu, ev, ew int32
	var ex, by, jp, jq, jr, ey, ez, js, bz, aI, aJ, aK, aL, jt, eA, ju int32
	var jv, jw, eB, bA, jx, jy, jz, eC, W, s, v, w, x, y, z, jA int32
	var jB, eD, jC, ct, bB, jD, jE, jF, t, eE, eF, aM, aN, E, F, jG int32
	var ak, cu, jH, jI, bC, jJ, eG, jK, bD, bE, jL, eH, jM, jN, cv, jO int32
	var bF, aO, jP, eI, jQ, jR, jS, jT, bG, J, K, L, jU, jV, jW, A int32
	var jX, jY, jZ, j0, j1, j2, eJ, j3, j4, cw, bH, j5, j6, j7, j8, j9 int32
	var ka, kb, cx, kc, eK, kd, ke, cy, kf, kg, eL, kh, eM, eN, ki, kj int32
	var kk, kl, km, kn, eO, ko, kp, kq, kr, ks, kt, eP, ku, cz, cA, kv int32
	var kw, aB, g, aC, al, am, kx, eQ, eR, aD, bI, ky, kz, cB, aP, aQ int32
	var kA, eS, eT, bJ, bK, kB, eU, kC, kD, kE, eV, bL, kF, eW, eX, kG int32
	var kH, cC, eY, kI, eZ, e0, cD, bM, kJ, kK, e1, aR, aS, aT, kL, bN int32
	var kM, aU, aV, kN, e2, bO, cE, kO, e3, kP, kQ, e4, X, u, an, ao int32
	var Y, ap, aq, kR, kS, cF, e5, bP, cG, kT, Z, e6, e7, cH, N, e8 int32
	var e9, kU, fa, fb, fc, fd, kV, fe, ff, fg, fh, fi, fj, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, cI, k4, k5, k6, k7, k8, k9, la, lb, fk, lc int32
	var ld, le, lf, lg, lh, li, fl, lj, lk, ll, lm, ln, lo, lp, h, i int32
	var j, k, l, n, o, p, q, lq, lr, ls, lt, lu, lv, O, lw, lx int32
	var ly int32
	_, _, _ = hl, ih, kg
	P = 0
	fm = m.G1
	if fm == 2 {
		goto A
	}
	f = l0
	aa = l1
	cJ = P
	aW = P
	bQ = P
	Q = P
	cK = P
	R = P
	cL = P
B:
	fA = m.G1
	if fA == 2 {
		goto C
	}
	e = P
D:
	fH = m.G1
	if fH == 0 {
		goto E
	}
	aX = cJ
	c = cK
	aY = cL
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	aZ = aX
	a0 = bQ
H:
	fL = m.G1
	if fL == 0 {
		goto I
	}
	a1 = aW
	G = a0
J:
	fN = m.G1
	if fN == 0 {
		goto K
	}
	bR = aZ
	a2 = a1
L:
	fO = m.G1
	if a2 != 0 {
		goto M
	}
	cR = 1
N:
	bS = 0
	fP = m.G1
	if base.B2i32(fP == bS)|base.B2i32(e == bS) != 0 {
		goto O
	}
	cS = bS
P:
	if cS != 0 {
		goto Q
	}
	a3 = bR
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	cV = a3
T:
	aE = cV
	bU = a2
U:
	fW = m.G1
	if fW == 0 {
		goto V
	}
	a4 = aa
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	a5 = a4
	a6 = aE
	a7 = bU
Y:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	d = a5
aa:
	gK = m.G1
	if gK == 0 {
		goto ab
	}
	ab = a6
	bf = a7
	T = G
	bg = Q
	I = R
ac:
	gR = m.G1
	if gR == 0 {
		goto ad
	}
	bh = bf
	bi = bg
ae:
	gT = m.G1
	if bh != 0 {
		goto af
	}
	dv = 1
ag:
	if dv != 0 {
		goto ah
	}
	bj = bi
ai:
	gX = m.G1
	if gX == 0 {
		goto aj
	}
	dA = bh
	dB = bj
ak:
	au = dA
	av = dB
g:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 3) != 0 {
		goto al
	}
am:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 4) != 0 {
		goto an
	}
	ac = T
ao:
	hA = m.G1
	if hA == 0 {
		goto ap
	}
	bl = f
	b7 = ab
	ad = au
	ae = av
aq:
	hD = m.G1
	if hD == 0 {
		goto ar
	}
	bm = bl
	bn = b7
as:
	hE = m.G1
	if bn != 0 {
		goto at
	}
	dL = 1
au:
	if dL != 0 {
		goto av
	}
	bo = bm
aw:
	hI = m.G1
	if hI == 0 {
		goto ax
	}
	dQ = bo
	dR = bn
ay:
	dS = dQ
	aw = dR
az:
	hM = m.G1
	if hM == 0 {
		goto aA
	}
	B = dS
	b9 = d
	V = aw
	ca = ad
	cb = ac
	cc = ae
	cd = I
k:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	bp = b9
	ax = ca
	ay = cb
	af = cc
	C = cd
aC:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	r = bp
aE:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 8) != 0 {
		goto aH
	}
	aH = ax
aI:
	i8 = m.G1
	if i8 == 0 {
		goto aJ
	}
	bu = B
	cr = V
	ag = aH
	ah = ay
	ai = af
aK:
	jd = m.G1
	if jd == 0 {
		goto aL
	}
	bv = bu
	bw = cr
aM:
	je = m.G1
	if bw != 0 {
		goto aN
	}
	ej = 1
aO:
	if ej != 0 {
		goto aP
	}
	bx = bv
aQ:
	ji = m.G1
	if ji == 0 {
		goto aR
	}
	eo = bx
	ep = bw
aS:
	eq = eo
	aA = ep
aT:
	jm = m.G1
	if jm == 0 {
		goto aU
	}
	aj = eq
	et = r
	eu = aA
	ev = ag
	ew = ah
	ex = ai
	by = C
aV:
	jp = m.G1
	if jp == 0 {
		goto aW
	}
	bz = et
	aI = eu
	aJ = ev
	aK = ew
	aL = ex
aX:
	jt = m.G1
	if aJ != 0 {
		goto aY
	}
	eA = 1
aZ:
	if eA != 0 {
		goto a0
	}
	bA = bz
a1:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 11) != 0 {
		goto a2
	}
	eC = bA
a3:
	W = aj
	s = eC
	v = aI
	w = aJ
	x = aK
	y = aL
	z = by
b:
	jA = m.G1
	if jA == 0 {
		goto a4
	}
	bB = W
a5:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
a7:
	jF = m.G1
	if jF == 0 {
		X = bB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	t = bB
	eE = s
	eF = v
	aM = w
	aN = x
	E = y
	F = z
a8:
	jG = m.G1
	if jG == 0 {
		goto a9
	}
	ak = eE
	cu = eF
ba:
	jH = m.G1
	if jH == 0 {
		goto bb
	}
	bD = ak
	bE = cu
bc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
	cv = bD
be:
	jO = m.G1
	if jO == 0 {
		aB = t
		g = cv
		aC = bE
		al = aM
		am = aN
		goto d
	}
	bF = cv
	aO = bE
h:
	jP = m.G1
	if jP == 0 {
		goto bf
	}
	bG = bF
	J = aO
	K = aM
	L = aN
bg:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 14) != 0 {
		goto bh
	}
	A = bG
bi:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
bk:
	ks = m.G1
	if ks == 0 {
		goto bl
	}
	cA = t
bm:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 16) != 0 {
		goto bn
	}
bo:
	aB = cA
	g = A
	aC = J
	al = K
	am = L
d:
	kx = m.G1
	if kx == 0 {
		goto bp
	}
	aD = aB
	bI = aC
bq:
	ky = m.G1
	if ky == 0 {
		goto br
	}
	cB = bI
	aP = al
	aQ = am
bs:
	kA = m.G1
	if kA == 0 {
		goto bt
	}
	bJ = aD
	bK = cB
bu:
	kB = m.G1
	if bK != 0 {
		goto bv
	}
	eU = 1
bw:
	if eU != 0 {
		goto bx
	}
	bL = bJ
by:
	kF = m.G1
	if kF == 0 {
		goto bz
	}
	eZ = bL
	e0 = bK
bA:
	cD = eZ
	bM = e0
bB:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(e == 18) != 0 {
		goto bC
	}
bD:
	e1 = cD
	aR = bM
	aS = aP
	aT = aQ
bE:
	kL = m.G1
	if kL == 0 {
		goto bF
	}
	bO = e1
	cE = aR
bG:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 19) != 0 {
		goto bH
	}
	e4 = g
bI:
	X = bO
	u = e4
	an = cE
	ao = aS
	Y = aT
	ap = E
	aq = F
c:
	kR = m.G1
	kS = m.G1
	if kS != 0 {
		goto bJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if cF&256 != 0 {
		cG = c
		goto l
	}
	e5 = 3145728
	bP = c & e5
	if bP == cF&e5 {
		cG = bP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bP | cF&-3145985
	cG = bP
l:
	kT = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = kT
	e6 = Y
	e7 = cG
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = Z | 536870912
	if Z != cH {
		goto bL
	}
	fa = Z
	fb = cH
	fc = e6
	fd = e7
bM:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	fe = fa
	ff = fb
	fg = fc
	fh = fd
	fi = kV & 1
bN:
	if fi != 0 {
		goto bO
	}
	fj = 1
bP:
	if fj != 0 {
		goto bQ
	}
bR:
	lp = m.G1
	if lp == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 36
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(H)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(H)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = fr
	aa = fz
	cJ = fs
	aW = ft
	bQ = fu
	Q = fv
	cK = fw
	R = fx
	cL = fy
	goto B
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = q
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aY
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 36
	m.StepsLeft = b
	return 0
C:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	e = fG
	goto D
E:
	fI = m.G0
	cM = fI - 16
	m.G0 = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = base.B2i32(0 <= cN)
	c = cN
	aY = cM
	goto F
G:
	if aX != 0 {
		t = f
		eE = aa
		eF = aX
		aM = aW
		aN = bQ
		E = Q
		F = R
		goto a8
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cO = 1
	aZ = cO
	a0 = base.B2i32(fK != cO)
	goto H
I:
	if a0 != 0 {
		aj = f
		et = aa
		eu = aZ
		ev = aW
		ew = a0
		ex = Q
		by = R
		goto aV
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a1 = base.B2i32(uint32(c&532676608) < 12582912)
	G = fM
	goto J
K:
	if a1 != 0 {
		aE = aZ
		bU = a1
		goto U
	}
	cP = 127
	cQ = int32(uint32(c)>>22) & cP
	bR = cQ
	a2 = base.B2i32(cQ != cP)
	goto L
M:
	cR = fO
	goto N
O:
	cS = cR
	goto P
Q:
	m.StepsLeft = b - 1
	fQ = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = f
		i = aa
		j = bR
		k = a2
		l = G
		n = Q
		o = c
		p = R
		q = 0
		goto a
	}
	a3 = fQ
	goto R
S:
	cT = 0
	if a3 < cT {
		bT = cT
		goto m
	}
	cU = a3 & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[53]))
	if fT <= cU {
		bT = 0
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cU<<4)+uint32(_consts[54])))
	bT = fU
m:
	fV = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	cV = fV
	goto T
V:
	cW = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aa+cW))))
	a4 = base.B2i32(fX != cW)
	goto W
X:
	if a4 != 0 {
		B = f
		b9 = a4
		V = aE
		ca = bU
		cb = G
		cc = Q
		cd = R
		goto k
	}
	cX = aE + G + 20
	cY = 24
	if uint32(cY) < uint32(cX) {
		goto bT
	}
	aF = cY
bU:
	fZ = base.B2i32(base.B2i32(uint32(aF) < 513) == 0)
	if base.B2i32(uint32(aF) < 513) == 0 {
		B = f
		b9 = aF
		V = aE
		ca = fZ
		cb = G
		cc = Q
		cd = R
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[49]))
	cZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cZ
	a5 = aF
	a6 = f0
	a7 = cZ
	goto Y
bT:
	aF = cX
	goto bU
Z:
	bV = 0
	f2 = m.G1
	if f2 == 2 {
		goto bV
	}
	bW = a7
	a8 = a6
	a9 = 5
	ba = a5
	c0 = bV
	c1 = bV
bW:
	gd = m.G1
	if gd == 2 {
		goto bX
	}
	bX = bV
bY:
	gk = m.G1
	if gk == 0 {
		goto bZ
	}
	bb = bW
	bc = c0
	bZ = c1
b0:
	gq = m.G1
	c3 = 0
	if base.B2i32(gq == c3)|base.B2i32(bX == c3) != 0 {
		goto b1
	}
	S = bb
b2:
	gt = m.G1
	gu = m.G1
	if gu != 0 {
		goto b3
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if S&3 != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if bd&31 != 26 {
		goto i
	}
	if bd&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bd & -131078
	c7 = bd
	c8 = c5
b4:
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	c9 = c7
	da = c8
	db = base.B2i32(gw&64 == 0)
b5:
	if db != 0 {
		goto b6
	}
	dc = 1
b7:
	if dc != 0 {
		goto b8
	}
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dj = 1
	gJ = m.G1
	if gJ == dj {
		h = f
		i = a5
		j = a6
		k = a7
		l = G
		n = Q
		o = c
		p = R
		q = dj
		goto a
	}
	d = di
	goto aa
bV:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bW = f7
	a8 = gc
	a9 = f8
	ba = f9
	c0 = ga
	c1 = gb
	goto bW
o:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dh
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bZ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	di = 0
	goto n
bX:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bX = gj
	goto bY
bZ:
	gl = m.G0
	bY = gl - 16
	m.G0 = bY
	c2 = 12
	gm = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+c2)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+328)))
	bb = gp
	bc = bY
	bZ = bY + c2
	goto b0
b1:
	c4 = 1
	m.StepsLeft = b - 1
	gr = Fn4354(m, bb, a8, a9, c4, ba, bZ)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == c4 {
		de = bb
		df = a9
		dg = ba
		dh = 0
		goto o
	}
	S = gr
	goto b2
b3:
	c9 = a9
	da = ba
	db = a8
	goto b5
i:
	be = int32(uint32(c5-12) >> 2)
	b0 = 127
	gv = base.B2i32(uint32(be) < uint32(b0))
	if uint32(be) < uint32(b0) {
		goto cb
	}
	c6 = b0
cc:
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c6<<19 | 1610612736
	c7 = gv
	c8 = be
	goto b4
cb:
	c6 = be
	goto cc
b6:
	dc = gt
	goto b7
b8:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bX == 1) != 0 {
		goto cd
	}
ce:
	goto b9
cd:
	m.StepsLeft = b - 1
	Fn4355(m, S)
	a = m.M
	b = m.StepsLeft
	dd = 1
	gy = m.G1
	if gy == dd {
		de = S
		df = c9
		dg = da
		dh = dd
		goto o
	}
	goto ce
ca:
	m.G0 = bc + 16
	di = S
	goto n
ab:
	at = d + 16
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = dk
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = gL & 8192
	if dl != 0 {
		goto cf
	}
	dm = at
cg:
	dn = f + 16
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gN&32 != 0 {
		goto ch
	}
	do = dn
ci:
	if G != 0 {
		goto cj
	}
	dp = dl
ck:
	dq = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(f+dq)))
	*(*int32)(unsafe.Add(a, uint32(d+dq))) = b1
	if dp != 0 {
		goto cl
	}
	dr = at
cm:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = at
	bf = base.B2i32(12582911 < uint32(ds&532676608))
	T = dr + b1
	bg = ds
	I = b1
	goto ac
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(at)))
	dm = gM
	goto cg
ch:
	gO = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gO
	goto ci
cj:
	if G != 0 {
		goto cn
	}
co:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = gP & 8192
	goto ck
cn:
	base.MemoryCopy(m, dm, do, G)
	goto co
cl:
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	dr = gQ
	goto cm
ad:
	if bf != 0 {
		dt = 127
		du = int32(uint32(bg)>>22) & dt
		bh = base.B2i32(du != dt)
		bi = du
		goto ae
	}
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(gS)
	au = bf
	av = bg
	goto g
af:
	dv = gT
	goto ag
ah:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 2) != 0 {
		goto cp
	}
	dw = bi
cq:
	bj = dw
	goto ai
cp:
	m.StepsLeft = b - 1
	gV = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = f
		i = d
		j = ab
		k = bh
		l = T
		n = bi
		o = c
		p = I
		q = 2
		goto a
	}
	dw = gV
	goto cq
aj:
	dx = 0
	if bj < dx {
		b2 = dx
		goto p
	}
	dy = bj & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[53]))
	if gY <= dy {
		b2 = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[54])))
	b2 = gZ
p:
	U = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(g0)
	g1 = base.B2i32(U < 2)
	if U < 2 {
		au = g1
		av = U
		goto g
	}
	dz = base.B2i32(U == 0)
	if U == 0 {
		au = dz
		av = U
		goto g
	}
	base.MemoryFill(m, T, int32(0), U)
	dA = dz
	dB = U
	goto ak
al:
	g3 = m.G1
	if g3 == 2 {
		goto cr
	}
	b3 = d
	bk = f
cs:
	ha = m.G1
	if ha == 2 {
		goto ct
	}
	b4 = 0
cu:
	hh = m.G1
	dD = 0
	if base.B2i32(hh == dD)|base.B2i32(b4 == dD) != 0 {
		goto cv
	}
	b5 = bk
cw:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(b4 == 1) != 0 {
		goto cx
	}
q:
	hw = m.G1
	if hw == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 3
		goto a
	}
	goto am
cr:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	b3 = g8
	bk = g9
	goto cs
r:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = b3
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dF
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto q
ct:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	b4 = hg
	goto cu
cv:
	m.StepsLeft = b - 1
	hi = Fn3462(m, bk)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		dF = bk
		dG = 0
		goto r
	}
	b5 = hi
	goto cw
cx:
	m.StepsLeft = b - 1
	hl = Fn3491(m, b3, b5)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hm = m.G1
	if hm == dE {
		dF = b5
		dG = dE
		goto r
	}
	goto q
an:
	m.StepsLeft = b - 1
	hy = Fn7419(m, f)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 4
		goto a
	}
	ac = hy
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&8192 != 0 {
		goto cy
	}
	dI = ab
cz:
	hC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bl = b6
	b7 = 1
	ad = base.B2i32(uint32(b6&532676608) < 12582912)
	ae = dI + hC
	goto aq
cy:
	hB = *(*int32)(unsafe.Add(a, uint32(ab)))
	dI = hB
	goto cz
ar:
	if ad != 0 {
		dS = bl
		aw = b7
		goto az
	}
	dJ = 127
	dK = int32(uint32(bl)>>22) & dJ
	bm = dK
	bn = base.B2i32(dK != dJ)
	goto as
at:
	dL = hE
	goto au
av:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 5) != 0 {
		goto cA
	}
	dM = bm
cB:
	bo = dM
	goto aw
cA:
	m.StepsLeft = b - 1
	hG = Fn3462(m, d)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		h = bm
		i = d
		j = bn
		k = ad
		l = ac
		n = ae
		o = c
		p = I
		q = 5
		goto a
	}
	dM = hG
	goto cB
ax:
	dN = 0
	if bo < dN {
		b8 = dN
		goto s
	}
	dO = bo & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[53]))
	if hJ <= dO {
		b8 = 0
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dO<<4)+uint32(_consts[54])))
	b8 = hK
s:
	dP = b8 + 12
	hL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = dP
	dR = hL
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(aw+ae))) = ac
	hN = base.B2i32(d == 0)
	if d == 0 {
		W = hN
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	dT = d & 3
	if dT != 0 {
		W = dT
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = hO | 65536
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	W = dU
	s = d
	v = aw
	w = ad
	x = ac
	y = ae
	z = I
	goto b
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dV = B + 12
	hR = *(*int32)(unsafe.Add(a, uint32(dV)))
	hS = *(*int32)(unsafe.Add(a, _consts[74]))
	hT = *(*int32)(unsafe.Add(a, _consts[49]))
	bp = hT
	ax = hQ
	ay = dV
	af = hR
	C = hS
	goto aC
aD:
	m.StepsLeft = b - 1
	hV = Fn7417(m, bp, ax, af, C)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = B
		i = bp
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 6
		goto a
	}
	r = hV
	goto aE
aF:
	hY = m.G1
	if hY == 2 {
		goto cC
	}
	ce = r
	bq = B
cD:
	h5 = m.G1
	if h5 == 2 {
		goto cE
	}
	cf = 0
cF:
	ic = m.G1
	dX = 0
	if base.B2i32(ic == dX)|base.B2i32(cf == dX) != 0 {
		goto cG
	}
	cg = bq
cH:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(cf == 1) != 0 {
		goto cI
	}
t:
	is = m.G1
	if is == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 7
		goto a
	}
	goto aG
cC:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 8
	h2 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	h4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ce = h3
	bq = h4
	goto cD
u:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = d0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ce
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	goto t
cE:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	cf = ib
	goto cF
cG:
	m.StepsLeft = b - 1
	id = Fn3462(m, bq)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		dZ = bq
		d0 = 0
		goto u
	}
	cg = id
	goto cH
cI:
	m.StepsLeft = b - 1
	ih = Fn3491(m, ce, cg)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ii = m.G1
	if ii == dY {
		dZ = cg
		d0 = dY
		goto u
	}
	goto t
aH:
	br = 0
	iu = m.G1
	if iu == 2 {
		goto cJ
	}
	D = r
	d2 = br
	d3 = br
cK:
	iC = m.G1
	if iC == 2 {
		goto cL
	}
	d4 = br
cM:
	iJ = m.G1
	if iJ == 0 {
		goto cN
	}
	bs = d2
	ci = d3
	d6 = br
cO:
	iK = m.G1
	if iK == 0 {
		goto cP
	}
	cj = bs
	bt = ci
cQ:
	iL = m.G1
	if bt != 0 {
		goto cR
	}
	d9 = 1
cS:
	ck = 0
	iM = m.G1
	if base.B2i32(iM == ck)|base.B2i32(d4 == ck) != 0 {
		goto cT
	}
	ea = ck
cU:
	if ea != 0 {
		goto cV
	}
	cl = cj
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	eb = cl
	ec = bt
cY:
	az = eb
	cm = ec
cZ:
	iT = m.G1
	if iT == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i7 = m.G1
	if i7 == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 8
		goto a
	}
	aH = aG
	goto aI
cJ:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	iA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	D = iz
	d2 = iA
	d3 = iB
	goto cK
c1:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = bt
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	aG = 0
	goto e
cL:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	d4 = iI
	goto cM
cN:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = d5
	ci = -17
	d6 = base.B2i32(uint32(d5&532676608) < 12582912)
	goto cO
cP:
	if d6 != 0 {
		az = bs
		cm = ci
		goto cZ
	}
	d7 = 127
	d8 = int32(uint32(bs)>>22) & d7
	cj = d8
	bt = base.B2i32(d8 != d7)
	goto cQ
cR:
	d9 = iL
	goto cS
cT:
	ea = d9
	goto cU
cV:
	m.StepsLeft = b - 1
	iN = Fn3462(m, D)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto c1
	}
	cl = iN
	goto cW
cX:
	m.StepsLeft = b - 1
	iQ = Fn3469(m, cl)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+12)))
	iS = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = iS
	ec = -16 - iR
	goto cY
c0:
	if az&8192 == 0 {
		goto c2
	}
	if az&1073745920 != 0 {
		goto c3
	}
	iX = *(*int32)(unsafe.Add(a, uint32(D+20)))
	aG = iX
	goto e
c2:
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	if az&31 != 26 {
		goto f
	}
	if az&118810 == 53274 {
		goto f
	}
	if az&131072 != 0 {
		goto c4
	}
	ed = 1610612736
c5:
	cn = ed
c6:
	ee = 66584576
	if cn&ee != ee {
		goto c7
	}
	m.StepsLeft = b - 1
	iV = Fn4352(m, D)
	a = m.M
	b = m.StepsLeft
	aG = iV + cm
	goto e
f:
	iU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cn = iU
	goto c6
c4:
	ed = 1879048193
	goto c5
c7:
	aG = cm + (int32(uint32(cn)>>17)&508 + 12)
	goto e
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aG = iW
	goto e
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	i9 = base.B2i32(uint32(aH) < uint32(cp+V+4))
	if uint32(aH) < uint32(cp+V+4) {
		W = B
		s = r
		v = i9
		w = aH
		x = cp
		y = af
		z = C
		goto b
	}
	ef = r + 16
	ja = *(*int32)(unsafe.Add(a, uint32(B+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if cq&8192 != 0 {
		goto c8
	}
	eg = ef
c9:
	jc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bu = cq
	cr = 1
	ag = base.B2i32(uint32(cq&532676608) < 12582912)
	ah = ja
	ai = eg + jc
	goto aK
c8:
	jb = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = jb
	goto c9
aL:
	if ag != 0 {
		eq = bu
		aA = cr
		goto aT
	}
	eh = 127
	ei = int32(uint32(bu)>>22) & eh
	bv = ei
	bw = base.B2i32(ei != eh)
	goto aM
aN:
	ej = je
	goto aO
aP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 9) != 0 {
		goto da
	}
	ek = bv
db:
	bx = ek
	goto aQ
da:
	m.StepsLeft = b - 1
	jg = Fn3462(m, r)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = bv
		i = r
		j = bw
		k = ag
		l = ah
		n = ai
		o = c
		p = C
		q = 9
		goto a
	}
	ek = jg
	goto db
aR:
	el = 0
	if bx < el {
		cs = el
		goto v
	}
	em = bx & 16777215
	jj = *(*int32)(unsafe.Add(a, _consts[53]))
	if jj <= em {
		cs = 0
		goto v
	}
	jk = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[54])))
	cs = jk
v:
	en = cs + 12
	jl = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = jl
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(aA+ai))) = ah
	jn = base.B2i32(r == 0)
	if r == 0 {
		W = jn
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	er = r & 3
	if er != 0 {
		W = er
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r)))
	es = jo | 65536
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	W = es
	s = r
	v = aA
	w = ag
	x = ah
	y = ai
	z = C
	goto b
aW:
	jq = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	jr = *(*int32)(unsafe.Add(a, _consts[49]))
	ey = 127
	ez = int32(uint32(c)>>22) & ey
	js = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	bz = ez
	aI = js
	aJ = base.B2i32(ez != ey)
	aK = jq
	aL = jr
	goto aX
aY:
	eA = jt
	goto aZ
a0:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 10) != 0 {
		goto dc
	}
	eB = bz
dd:
	bA = eB
	goto a1
dc:
	m.StepsLeft = b - 1
	jv = Fn3462(m, aj)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		h = aj
		i = bz
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 10
		goto a
	}
	eB = jv
	goto dd
a2:
	m.StepsLeft = b - 1
	jy = Fn7442(m, aL, aK, aI, bA)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = aj
		i = bA
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 11
		goto a
	}
	eC = jy
	goto a3
a4:
	jB = base.B2i32(s == 0)
	if s == 0 {
		X = jB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	eD = s & 3
	if eD != 0 {
		X = eD
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ct = jC & 8
	if ct != 0 {
		X = ct
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	bB = ct
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn8322(m, s)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		h = bB
		i = s
		j = v
		k = w
		l = x
		n = y
		o = c
		p = z
		q = 12
		goto a
	}
	goto a7
a9:
	ak = t & 3
	cu = base.B2i32(t == 0)
	goto ba
bb:
	if cu == 0 {
		goto de
	}
df:
	bC = base.B2i32(t == 0)
	if t == 0 {
		bF = ak
		aO = bC
		goto h
	}
	if ak != 0 {
		bF = ak
		aO = bC
		goto h
	}
	jJ = base.B2i32(c&16415 != 16389)
	if c&16415 != 16389 {
		bF = jJ
		aO = bC
		goto h
	}
	eG = bC
dg:
	jK = *(*int32)(unsafe.Add(a, _consts[49]))
	bD = jK
	bE = eG
	goto bc
de:
	jI = base.B2i32(c&2048|ak == 0)
	if c&2048|ak == 0 {
		eG = jI
		goto dg
	}
	goto df
bd:
	eH = 1
	m.StepsLeft = b - 1
	jM = Fn7422(m, bD, t, eH)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == eH {
		h = t
		i = bD
		j = bE
		k = aM
		l = aN
		n = E
		o = c
		p = F
		q = 13
		goto a
	}
	cv = jM
	goto be
bf:
	eI = 12288
	if c&eI == eI {
		jQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
		jR = *(*int32)(unsafe.Add(a, uint32(t+12)))
		jS = *(*int32)(unsafe.Add(a, _consts[74]))
		jT = *(*int32)(unsafe.Add(a, _consts[49]))
		bG = jT
		J = jQ
		K = jS
		L = jR
		goto bg
	}
	aB = t
	g = t
	aC = aO
	al = aM
	am = aN
	goto d
bh:
	m.StepsLeft = b - 1
	jV = Fn7417(m, bG, J, L, K)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		h = t
		i = bG
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 14
		goto a
	}
	A = jV
	goto bi
bj:
	jY = m.G1
	if jY == 2 {
		goto dh
	}
	cw = A
	bH = t
di:
	j5 = m.G1
	if j5 == 2 {
		goto dj
	}
	cx = 0
dk:
	kc = m.G1
	eK = 0
	if base.B2i32(kc == eK)|base.B2i32(cx == eK) != 0 {
		goto dl
	}
	cy = bH
dm:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cx == 1) != 0 {
		goto dn
	}
w:
	kr = m.G1
	if kr == 1 {
		h = t
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 15
		goto a
	}
	goto bk
dh:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	cw = j3
	bH = j4
	goto di
x:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eN
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cw
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 8
	goto w
dj:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	cx = kb
	goto dk
dl:
	m.StepsLeft = b - 1
	kd = Fn3462(m, bH)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		eM = bH
		eN = 0
		goto x
	}
	cy = kd
	goto dm
dn:
	m.StepsLeft = b - 1
	kg = Fn3491(m, cw, cy)
	a = m.M
	b = m.StepsLeft
	eL = 1
	kh = m.G1
	if kh == eL {
		eM = cy
		eN = eL
		goto x
	}
	goto w
bl:
	kt = base.B2i32(A == 0)
	if A == 0 {
		aB = kt
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	eP = A & 3
	if eP != 0 {
		aB = eP
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	cz = ku & 8
	if cz != 0 {
		aB = cz
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	cA = cz
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn8322(m, A)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		h = cA
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 16
		goto a
	}
	goto bo
bp:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = 12288
	aD = eQ
	bI = base.B2i32(eQ&eR != eR)
	goto bq
br:
	if bI != 0 {
		e1 = aD
		aR = bI
		aS = al
		aT = am
		goto bE
	}
	kz = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cB = 1
	aP = base.B2i32(uint32(aD&532676608) < 12582912)
	aQ = kz
	goto bs
bt:
	if aP != 0 {
		cD = aD
		bM = cB
		goto bB
	}
	eS = 127
	eT = int32(uint32(aD)>>22) & eS
	bJ = eT
	bK = base.B2i32(eT != eS)
	goto bu
bv:
	eU = kB
	goto bw
bx:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 17) != 0 {
		goto do
	}
	eV = bJ
dp:
	bL = eV
	goto by
do:
	m.StepsLeft = b - 1
	kD = Fn3462(m, g)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		h = bJ
		i = g
		j = bK
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 17
		goto a
	}
	eV = kD
	goto dp
bz:
	eW = 0
	if bL < eW {
		cC = eW
		goto y
	}
	eX = bL & 16777215
	kG = *(*int32)(unsafe.Add(a, _consts[53]))
	if kG <= eX {
		cC = 0
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(eX<<4)+uint32(_consts[54])))
	cC = kH
y:
	eY = cC + 12
	kI = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = eY
	e0 = kI
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn7411(m, g, aQ, 0, bM)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		h = cD
		i = g
		j = bM
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 18
		goto a
	}
	goto bD
bF:
	bN = *(*int32)(unsafe.Add(a, _consts[49]))
	kM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bN == kM {
		goto dq
	}
	e2 = aR
dr:
	bO = bN
	cE = e2
	goto bG
dq:
	if g == 0 {
		aV = aR
		goto j
	}
	if g&3 != 0 {
		aV = aR
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&31 != 26 {
		aV = aU
		goto j
	}
	if aU&127002 != 53274 {
		X = bN
		u = g
		an = aU
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	aV = aU
j:
	kN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if kN&67633150 == 0 {
		X = bN
		u = g
		an = aV
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	e2 = aV
	goto dr
bH:
	e3 = 1
	m.StepsLeft = b - 1
	kP = Fn7422(m, bO, g, e3)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == e3 {
		h = bO
		i = g
		j = cE
		k = aS
		l = aT
		n = E
		o = c
		p = F
		q = 19
		goto a
	}
	e4 = kP
	goto bI
bJ:
	fe = X
	ff = an
	fg = Y
	fh = c
	fi = X
	goto bN
bL:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	e8 = base.B2i32(N == Z)
	if N == Z {
		goto ds
	}
	e9 = N
dt:
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	kU = base.B2i32(Z != N)
	if Z != N {
		Z = N
		e6 = e8
		e7 = N
		goto bK
	}
	fa = N
	fb = kU
	fc = e8
	fd = N
	goto bM
ds:
	e9 = cH
	goto dt
bO:
	fj = kR
	goto bP
bQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 20) != 0 {
		goto du
	}
dv:
	goto bR
du:
	kX = m.G1
	if kX == 2 {
		goto dw
	}
	cI = u
dx:
	k4 = m.G1
	k5 = m.G1
	if k5 == 2 {
		goto dy
	}
	fk = 0
dz:
	if base.B2i32(k4 == 0)|base.B2i32(fk == 0) != 0 {
		goto dA
	}
dB:
	ld = m.G1
	if ld == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lo = m.G1
	if lo == 1 {
		h = fe
		i = u
		j = ff
		k = ao
		l = fg
		n = ap
		o = fh
		p = aq
		q = 20
		goto a
	}
	goto dv
dw:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	cI = k3
	goto dx
dC:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	fl = 4
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + fl
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = cI
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + fl
	goto z
dy:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fk = lb
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn6521(m, cI)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dC
	}
	goto dB
bS:
	m.G0 = aY + 16
	m.StepsLeft = b
	return u
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eU, eV, eW, eX, eY, t, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, j, k, l, n, f, di, dj, dk, dl, bw, bx, fa, fb, fc int32
	var fd, fe, ff, fg, o, fh, fi, by, bz, fj, p, bA, g, q, fk, dm int32
	var bB, dn, do, fl, dp, dq, dr, ds, aW, aX, r, fm, fn, bC, dt, du int32
	var fo, fp, aY, u, v, fq, dv, fr, fs, ft, fu, fv, C, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, an, dw, B, dx, S, O, D, E, F, fF int32
	var fG, fH, fI, fJ, fK, fL, T, fM, fN, dy, fO, h, aZ, fP, dz, bD int32
	var fQ, fR, fS, fT, fU, a0, fV, fW, fX, fY, bE, a1, dA, dB, fZ, f0 int32
	var f1, f2, f3, f4, f5, dC, f6, f7, bF, dD, bG, bH, f8, dE, dF, f9 int32
	var ga, dG, gb, gc, gd, ge, gf, gg, gh, a2, gi, gj, gk, dH, gl, K int32
	var gm, gn, gp, gq, gr, gs, gt, w, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, dI, bI, bJ, bK, U, bL, bM, bN, bO, bP, bQ, gF, gG int32
	var gH, gI, gJ, gK, gL, a3, gM, gN, a4, gO, dJ, bR, gP, gQ, gR, gS int32
	var gT, ao, gU, gV, gW, gX, gY, bS, bT, a5, dK, dL, gZ, g0, g1, g2 int32
	var g3, g4, g5, dM, g6, g7, bU, dN, g8, g9, ha, bV, bW, hb, dO, hc int32
	var hd, dP, he, hf, hg, hh, hi, hj, hk, ap, hl, hm, hn, dQ, ho, x int32
	var hp, bX, hq, dR, hr, aq, dS, V, ar, as, hs, ht, dT, dU, bY, a6 int32
	var a7, hu, a8, bZ, b0, hv, dV, hw, hx, dW, hy, hz, P, a9, ba, bb int32
	var hA, hB, hC, b1, b2, b3, b4, b5, b6, hD, hE, hF, hG, hH, hI, y int32
	var hJ, hK, hL, dX, dY, hM, s, hN, hO, Q, hP, dZ, hQ, hR, W, hS int32
	var hT, d0, d1, b7, bc, bd, hU, be, b8, b9, hV, hW, hX, d2, hY, d3 int32
	var hZ, at, h0, d4, d5, d6, d7, d8, d9, ea, ca, h1, cb, cc, cd, ce int32
	var cf, bf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, h2, h3, h4, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, h5, h6, h7, h8, h9, ia int32
	var G, ib, ic, id, cv, cw, cx, cy, cz, cA, eb, cB, cC, cD, ec, cE int32
	var ed, ie, cF, cG, cH, cI, cJ, cK, bg, X, cL, cM, cN, cO, ig, ih int32
	var ii, ij, H, I, L, aQ, J, c, bh, z, i, bi, N, bj, ik, ee int32
	var il, ef, eg, bk, aR, bl, Y, R, im, in, eh, io, cP, ip, ei, cQ int32
	var bm, Z, bn, iq, ir, is, it, iu, iv, ej, iw, ix, e, ek, iy, iz int32
	var cR, iA, iB, iC, iD, iE, iF, iG, iH, el, iI, em, iJ, cS, iK, en int32
	var iL, iM, iN, iO, iP, iQ, iR, eo, iS, iT, iU, ep, iV, eq, iW, iX int32
	var er, iY, cT, iZ, i0, i1, cU, i2, es, et, bo, eu, i3, i4, i5, ev int32
	var i6, i7, ew, i8, bp, aS, i9, ja, ex, ey, ez, eA, eB, eC, cV, bq int32
	var aT, cW, cX, aU, jb, cY, jc, cZ, eD, c0, jd, eE, je, eF, eG, eH int32
	var jf, jg, c1, jh, eI, eJ, eK, c2, aa, c3, c4, ji, eL, jj, jk, c5 int32
	var jl, jm, jn, jo, jp, c6, c7, jq, br, jr, js, jt, ju, jv, bs, jw int32
	var jx, jy, jz, bt, eM, eN, c8, jA, jB, jC, jD, jE, jF, jG, c9, jH int32
	var jI, eO, jJ, bu, aV, jK, eP, da, jL, jM, db, jN, dc, jO, jP, dd int32
	var jQ, de, jR, jS, jT, eQ, eR, eS, jU, jV, jW, jX, jY, jZ, bv, j0 int32
	var j1, j2, j3, j4, df, dg, j5, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j6, j7, j8, j9, ka, kb, A, kc, kd, ke int32
	var dh, eT int64
	_ = jR
	d = 0
	eU = m.G1
	if eU == 2 {
		goto t
	}
	j = l0
	k = l1
	l = l2
	n = l3
	f = l4
	di = d
	dj = d
	dk = d
	dl = d
	bw = d
	bx = d
u:
	fa = m.G1
	if fa == 2 {
		goto v
	}
	o = d
w:
	fh = m.G1
	if fh == 0 {
		goto x
	}
	p = di
	bA = dj
	g = dk
	q = dl
y:
	fk = m.G1
	if fk == 0 {
		goto z
	}
	aW = bA
	aX = bw
	r = bx
A:
	fm = m.G1
	if fm == 0 {
		goto B
	}
	u = aW
	v = aX
C:
	fq = m.G1
	dv = 0
	if base.B2i32(fq == dv)|base.B2i32(o == dv) != 0 {
		goto D
	}
	cF = j
	cG = k
	cH = l
	cI = n
	cJ = f
	cK = p
	bg = u
	X = g
	cL = q
	cM = v
	cN = o
	cO = r
E:
	ig = m.G1
	if ig == 0 {
		goto F
	}
	H = cF
	I = cG
	L = cH
	aQ = cI
	J = cJ
	c = cK
	bh = bg
	z = X
	i = cL
	bi = cM
	N = cN
	bj = cO
d:
	ik = m.G1
	if ik == 0 {
		goto G
	}
	bk = L
	aR = aQ
	bl = bh
	Y = bi
	R = bj
H:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(N == 1) != 0 {
		goto I
	}
	cP = bk
J:
	ip = m.G1
	if ip == 0 {
		goto K
	}
	bm = cP
	Z = aR
	bn = bl
L:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(N == 2) != 0 {
		goto M
	}
	eq = bm
N:
	iW = m.G1
	if iW == 0 {
		goto O
	}
	cT = eq
P:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(N == 3) != 0 {
		goto Q
	}
	cU = bn
R:
	i2 = m.G1
	if i2 == 0 {
		goto S
	}
	ey = H
	ez = I
	eA = cT
	eB = Z
	eC = c
T:
	cV = ey
	bq = ez
	aT = eA
	cW = eB
	cX = eC
	aU = cU
h:
	jb = m.G1
	if jb != 0 {
		goto U
	}
	cY = J & 1
V:
	jc = m.G1
	if jc == 0 {
		goto W
	}
	c2 = cY
	aa = cW
	c3 = J
	c4 = cX
X:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(N == 4) != 0 {
		goto Y
	}
	c5 = c2
Z:
	jl = m.G1
	if jl == 0 {
		goto aa
	}
	c7 = c4
ab:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(N == 5) != 0 {
		goto ac
	}
b:
	j4 = m.G1
	if j4 == 0 {
		goto ad
	}
ae:
	df = aU
	dg = z
i:
	j5 = m.G1
	if j5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 44
	eY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = eZ
	k = e9
	l = e0
	n = e1
	f = e2
	di = e3
	dj = e4
	dk = e5
	dl = e6
	bw = e7
	bx = e8
	goto u
a:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = am
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = al
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 44
	m.StepsLeft = b
	return 0
v:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	o = fg
	goto w
x:
	fi = m.G0
	by = fi - 16
	m.G0 = by
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bz
	fj = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	p = fj
	bA = base.B2i32(f&8 == 0)
	g = by
	q = bz
	goto y
z:
	if bA != 0 {
		dr = bw
		ds = bx
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p+180)))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = 0
	do = base.B2i32(bB&8192 == dn)
	if do == dn {
		goto ag
	}
	fl = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	dp = fl
ah:
	if dp == 0 {
		dr = bB
		ds = do
		goto j
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = dq
	df = dq
	dg = g
	goto i
j:
	aW = base.B2i32(f&4 == 0)
	aX = dr
	r = ds
	goto A
ag:
	dp = int32(uint32(bB)>>15) & 127
	goto ah
B:
	if aW != 0 {
		H = j
		I = k
		L = l
		aQ = n
		J = f
		c = p
		bh = aW
		z = g
		i = q
		bi = aX
		N = o
		bj = r
		goto d
	}
	fn = m.G0
	bC = fn - 16
	m.G0 = bC
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	fo = *(*int32)(unsafe.Add(a, uint32(du+248)))
	if fo == 0 {
		goto ai
	}
	aY = 2
aj:
	m.G0 = bC + 16
	if aY == 2 {
		H = j
		I = k
		L = l
		aQ = n
		J = f
		c = p
		bh = aY
		z = g
		i = q
		bi = aX
		N = o
		bj = r
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	u = aY
	v = g + 8
	goto C
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(du+244)))
	aY = fp
	goto aj
D:
	fr = m.G1
	if fr == 2 {
		goto ak
	}
	an = v
	dw = d
	B = u
	dx = d
	S = j
	O = f
	D = l
	E = n
	F = k
al:
	fF = m.G1
	if fF == 2 {
		goto am
	}
	T = d
an:
	fM = m.G1
	if fM == 0 {
		goto ao
	}
	h = dw
	aZ = dx
ap:
	fP = m.G1
	dz = 0
	if base.B2i32(fP == dz)|base.B2i32(T == dz) != 0 {
		goto aq
	}
	K = aZ
ar:
	gm = m.G1
	if gm|K != 0 {
		goto as
	}
	d6 = B
	d7 = S
	d8 = O
	d9 = D
	ea = E
	ca = 10
at:
	h1 = m.G1
	if h1 == 0 {
		goto au
	}
	cb = j
	cc = k
	cd = l
	ce = n
	cf = f
	bf = ca
	cg = p
	ch = u
	ci = g
	cj = h
	ck = d6
	cl = q
	cm = v
	cn = o
	co = K
	cp = d7
	cq = d8
	cr = d9
	cs = ea
	ct = r
	cu = F
k:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(T == 4) != 0 {
		goto av
	}
aw:
	h4 = m.G1
	if h4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ie = m.G1
	if ie == 1 {
		ab = cv
		ac = cw
		ad = cx
		ae = cy
		af = cz
		ag = cA
		ah = eb
		ai = cB
		aj = cC
		ak = cD
		al = cE
		am = 0
		goto a
	}
	cF = cv
	cG = cw
	cH = cx
	cI = cy
	cJ = cz
	cK = cA
	bg = ed
	X = cB
	cL = cC
	cM = cD
	cN = ec
	cO = cE
	goto E
ak:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 36
	fv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(C)))
	fx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(C)+24))
	an = fE
	dw = fB
	B = fw
	dx = fC
	S = fD
	O = fA
	D = fy
	E = fz
	F = fx
	goto al
c:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = aP
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aI
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 36
	cv = au
	cw = av
	cx = aw
	cy = ax
	cz = ay
	cA = aA
	eb = aB
	cB = aC
	cC = aF
	cD = aG
	ec = aH
	cE = aN
	ed = 0
	goto l
am:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	T = fL
	goto an
ao:
	fN = m.G0
	dy = fN - 16
	m.G0 = dy
	fO = *(*int32)(unsafe.Add(a, _consts[78]))
	h = dy
	aZ = fO
	goto ap
aq:
	bD = 0
	fQ = m.G1
	if fQ == 2 {
		goto ay
	}
	bE = B
	a1 = aZ
	dA = bD
	dB = bD
az:
	fZ = m.G1
	if fZ == 2 {
		goto aA
	}
	dC = bD
aB:
	f6 = m.G1
	if f6 == 0 {
		goto aC
	}
	bG = dA
	bH = dB
aD:
	f8 = m.G1
	dE = 0
	if base.B2i32(f8 == dE)|base.B2i32(dC == dE) != 0 {
		goto aE
	}
	dG = a1
aF:
	gb = m.G1
	if gb == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gl = m.G1
	if gl == 1 {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = an
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = aZ
		aJ = S
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = 0
		goto c
	}
	K = dH
	goto ar
ay:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	fW = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bE = fV
	a1 = fW
	dA = fY
	dB = fX
	goto az
aH:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = dF
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bG
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 16
	dH = 0
	goto m
aA:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	dC = f5
	goto aB
aC:
	f7 = m.G0
	bF = f7 - 16
	m.G0 = bF
	dD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dD
	bG = dD
	bH = bF
	goto aD
aE:
	dF = 0
	m.StepsLeft = b - 1
	f9 = Fn8526(m, bG, bE, a1, dF)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto aH
	}
	dG = f9
	goto aF
aG:
	m.G0 = bH + 16
	dH = dG
	goto m
as:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	s = an
aJ:
	hN = m.G1
	if hN == 0 {
		goto aK
	}
	Q = S
aL:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
	W = O
aN:
	hS = m.G1
	if hS == 0 {
		goto aO
	}
	b7 = B
	bc = D
	bd = E
aP:
	hU = m.G1
	if hU == 0 {
		goto aQ
	}
	b9 = b7
aR:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(T == 3) != 0 {
		goto aS
	}
aT:
	hX = m.G1
	if hX == 0 {
		goto aU
	}
	d2 = b9
aV:
	hY = m.G1
	if hY != 0 {
		goto aW
	}
	d3 = s + 20
	if bd&1 == 0 {
		goto aX
	}
	at = d3
aY:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = eT
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(at+20))) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(at+24)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	if h0 != 0 {
		goto aZ
	}
	d4 = 10
a0:
	d5 = d4
a1:
	d6 = d2
	d7 = Q
	d8 = W
	d9 = bc
	ea = bd
	ca = d5
	goto at
aI:
	gp = m.G1
	if gp == 2 {
		goto a2
	}
	dI = d
	bI = d
	bJ = d
	bK = d
	U = d
	bL = S
	bM = F
	bN = D
	bO = E
	bP = O
	bQ = an
a3:
	gF = m.G1
	if gF == 2 {
		goto a4
	}
	a3 = d
a5:
	gM = m.G1
	if gM == 0 {
		goto a6
	}
	a4 = dI
a7:
	gO = m.G1
	dJ = 0
	if base.B2i32(gO == dJ)|base.B2i32(a3 == dJ) != 0 {
		goto a8
	}
	x = bI
a9:
	hp = m.G1
	if hp == 0 {
		goto ba
	}
	V = a4
	ar = bJ
	as = bK
bb:
	hs = m.G1
	if hs == 0 {
		goto bc
	}
	bY = V
	a6 = as
	a7 = U
bd:
	hu = m.G1
	if hu == 0 {
		goto be
	}
	b0 = bY
bf:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(a3 == 1) != 0 {
		goto bg
	}
bh:
	hx = m.G1
	if hx == 0 {
		goto bi
	}
	dW = b0
bj:
	hy = m.G1
	if hy == 0 {
		goto bk
	}
	a9 = dW
	ba = a6
	bb = a7
e:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(a3 == 2) != 0 {
		goto bl
	}
bm:
	hC = m.G1
	if hC == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dY = 1
	hM = m.G1
	if hM == dY {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = an
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = S
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = dY
		goto c
	}
	s = dX
	goto aJ
a2:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 44
	gt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dI = gz
	bI = gE
	bJ = gA
	bK = gB
	U = gC
	bL = gu
	bM = gD
	bN = gv
	bO = gw
	bP = gx
	bQ = gy
	goto a3
f:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = b6
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = b1
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = b5
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 44
	dX = 0
	goto n
a4:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	a3 = gL
	goto a5
a6:
	gN = *(*int32)(unsafe.Add(a, _consts[79]))
	a4 = gN
	goto a7
a8:
	bR = 0
	gP = m.G1
	if gP == 2 {
		goto bo
	}
	bS = a4
	bT = 28
	a5 = 18072332
	dK = bR
	dL = bR
bp:
	gZ = m.G1
	if gZ == 2 {
		goto bq
	}
	dM = bR
br:
	g6 = m.G1
	if g6 == 0 {
		goto bs
	}
	bV = dK
	bW = dL
bt:
	hb = m.G1
	dO = 0
	if base.B2i32(hb == dO)|base.B2i32(dM == dO) != 0 {
		goto bu
	}
	dP = a5
bv:
	he = m.G1
	if he == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ho = m.G1
	if ho == 1 {
		b1 = a4
		b2 = bI
		b3 = bJ
		b4 = bK
		b5 = U
		b6 = 0
		goto f
	}
	x = dQ
	goto a9
bo:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(ao)))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bS = gU
	bT = gV
	a5 = gW
	dK = gY
	dL = gX
	goto bp
bx:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bS
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bV
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	dQ = 0
	goto o
bq:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dM = g5
	goto br
bs:
	g7 = m.G0
	bU = g7 - 16
	m.G0 = bU
	dN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dN
	g8 = *(*int32)(unsafe.Add(a, uint32(dN+28)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+12)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+328)))
	bV = ha
	bW = bU
	goto bt
bu:
	m.StepsLeft = b - 1
	hc = Fn4368(m, bV, bS, bT, a5)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bx
	}
	dP = hc
	goto bv
bw:
	m.G0 = bW + 16
	dQ = dP
	goto o
ba:
	bX = x + 20
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	dR = hq & 1
	if dR == 0 {
		goto by
	}
	aq = bX
bz:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(aq))) = dh
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(aq+24))) = dS
	V = base.B2i32(x == dS)
	ar = bX
	as = dR
	goto bb
by:
	hr = *(*int32)(unsafe.Add(a, uint32(bX)))
	aq = hr
	goto bz
bc:
	if V != 0 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	if x&3 != 0 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if ht&31 != 12 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dU = dT & -2
	bY = dU
	a6 = dU
	a7 = dT
	goto bd
be:
	a8 = bY
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 18072332 {
		dW = a8
		goto bj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a8+52)))
	if bZ != 0 {
		a8 = bZ
		goto bA
	}
	b0 = bZ
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3913(m, a6, 18072332)
	a = m.M
	b = m.StepsLeft
	dV = 1
	hw = m.G1
	if hw == dV {
		b1 = b0
		b2 = x
		b3 = ar
		b4 = a6
		b5 = a7
		b6 = dV
		goto f
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if a7&1 == 0 {
		goto bB
	}
	P = ar
bC:
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	*(*int32)(unsafe.Add(a, uint32(P+20))) = bQ
	*(*int32)(unsafe.Add(a, uint32(P+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(P+12))) = bO
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bM
	dX = x
	goto n
bB:
	hz = *(*int32)(unsafe.Add(a, uint32(ar)))
	P = hz
	goto bC
bl:
	m.StepsLeft = b - 1
	Fn3914(m, x, 16841156)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		b1 = a9
		b2 = x
		b3 = ar
		b4 = ba
		b5 = bb
		b6 = 2
		goto f
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	hO = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = hO
	goto aL
aM:
	dZ = 1
	m.StepsLeft = b - 1
	hQ = Fn8516(m, B, Q, dZ, h)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dZ {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = s
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = Q
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = 2
		goto c
	}
	W = hQ
	goto aN
aO:
	if s&3 != 0 {
		cb = j
		cc = k
		cd = l
		ce = n
		cf = f
		bf = s
		cg = p
		ch = u
		ci = g
		cj = h
		ck = B
		cl = q
		cm = v
		cn = o
		co = K
		cp = Q
		cq = W
		cr = D
		cs = E
		ct = r
		cu = F
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)))
	if hT&31 != 12 {
		cb = j
		cc = k
		cd = l
		ce = n
		cf = f
		bf = s
		cg = p
		ch = u
		ci = g
		cj = h
		ck = B
		cl = q
		cm = v
		cn = o
		co = K
		cp = Q
		cq = W
		cr = D
		cs = E
		ct = r
		cu = F
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	d1 = d0 & -2
	b7 = d1
	bc = d1
	bd = d0
	goto aP
aQ:
	be = b7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 18072332 {
		d2 = be
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(be+52)))
	if b8 != 0 {
		be = b8
		goto bD
	}
	b9 = b8
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3913(m, bc, 18072332)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = s
		aA = p
		aB = u
		aC = g
		aD = h
		aE = b9
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = Q
		aK = W
		aL = bc
		aM = bd
		aN = r
		aO = F
		aP = 3
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d5 = s
	goto a1
aX:
	hZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = hZ
	goto aY
aZ:
	d4 = W
	goto a0
au:
	m.G0 = h + 16
	cv = j
	cw = k
	cx = l
	cy = n
	cz = f
	cA = p
	eb = u
	cB = g
	cC = q
	cD = v
	ec = o
	cE = r
	ed = ca
	goto l
av:
	m.StepsLeft = b - 1
	Fn3914(m, bf, 16841156)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		au = cb
		av = cc
		aw = cd
		ax = ce
		ay = cf
		az = bf
		aA = cg
		aB = ch
		aC = ci
		aD = cj
		aE = ck
		aF = cl
		aG = cm
		aH = cn
		aI = co
		aJ = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = 4
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ih = base.B2i32(bg == 10)
	if bg == 10 {
		H = cF
		I = cG
		L = cH
		aQ = cI
		J = cJ
		c = cK
		bh = ih
		z = X
		i = cL
		bi = cM
		N = cN
		bj = cO
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, _consts[56])) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(X)+8))
	df = ij
	dg = X
	goto i
G:
	ee = 0
	il = base.B2i32(L == -1)
	if L == -1 {
		goto bE
	}
	ef = L
bF:
	if L == -1 {
		goto bG
	}
	eg = aQ
bH:
	bk = ef
	aR = eg
	bl = ee
	Y = il
	R = z + 8
	goto H
bE:
	ef = ee
	goto bF
bG:
	eg = c
	goto bH
I:
	m.StepsLeft = b - 1
	in = Fn7983(m, c, R, bk, aR, J)
	a = m.M
	b = m.StepsLeft
	eh = 1
	io = m.G1
	if io == eh {
		ab = H
		ac = I
		ad = bk
		ae = aR
		af = J
		ag = c
		ah = bl
		ai = z
		aj = i
		ak = Y
		al = R
		am = eh
		goto a
	}
	cP = in
	goto J
K:
	if cP != 0 {
		ei = c + 24
		cQ = *(*int32)(unsafe.Add(a, uint32(ei)))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[80]))) = 0
		bm = cQ + 112
		Z = ei
		bn = cQ
		goto L
	}
	cV = H
	bq = I
	aT = 0
	cW = aR
	cX = c
	aU = bl
	goto h
M:
	ir = m.G1
	if ir == 2 {
		goto bI
	}
	e = bm
	ek = 0
bJ:
	iy = m.G0
	iz = m.G1
	if iz != 0 {
		goto bK
	}
	cR = iy
bL:
	iA = m.G1
	iB = m.G1
	if iB == 2 {
		goto bM
	}
	el = 0
bN:
	if base.B2i32(iA == 0)|base.B2i32(el == 0) != 0 {
		goto bO
	}
	en = e
bP:
	iL = m.G1
	if iL == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iV = m.G1
	if iV == 1 {
		ab = H
		ac = I
		ad = bm
		ae = Z
		af = J
		ag = c
		ah = bn
		ai = z
		aj = i
		ak = Y
		al = R
		am = 2
		goto a
	}
	eq = ep
	goto N
bR:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = 0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = e
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = cR
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 8
	ep = 0
	goto p
bI:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 8
	iv = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(ej)))
	ix = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	e = iw
	ek = ix
	goto bJ
bK:
	cR = ek
	goto bL
bM:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	el = iH
	goto bN
bO:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	switch iI {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	case 3:
		goto bU
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iK = m.G1
	if iK == 1 {
		goto bR
	}
	en = cS
	goto bP
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = e
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 24584
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[37])) = e
	m.StepsLeft = b - 1
	Fn9765(m, e)
	a = m.M
	b = m.StepsLeft
	cS = -1
	goto g
bU:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = 2
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	cS = iJ
	goto g
bT:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = 2
	em = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = em
	cS = em
	goto g
bQ:
	m.G0 = cR
	ep = en
	goto p
O:
	iX = *(*int32)(unsafe.Add(a, uint32(Z)))
	er = iX + 104
	iY = m.G0
	*(*int32)(unsafe.Add(a, uint32(er))) = iY - 4
	cT = er
	goto P
Q:
	m.StepsLeft = b - 1
	i0 = m.T0[H].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		ab = H
		ac = I
		ad = cT
		ae = Z
		af = J
		ag = c
		ah = bn
		ai = z
		aj = i
		ak = Y
		al = R
		am = 3
		goto a
	}
	cU = i0
	goto R
S:
	es = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c+192))) = 0
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eu = bo + 228
	i3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if et != i3 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(eu))) = et
	i4 = *(*int32)(unsafe.Add(a, uint32(bo+244)))
	if i4 != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ew = i7 + 172
	i8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = i8 - 1
	bp = c + 160
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	i9 = base.B2i32(aS&3 != 1)
	if aS&3 != 1 {
		cV = i9
		bq = bo
		aT = es
		cW = aS
		cX = bp
		aU = cU
		goto h
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ex = ja&3 | aS&252
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(ex)
	ey = ex
	ez = bo
	eA = es
	eB = aS
	eC = bp
	goto T
bV:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto bW
bX:
	i5 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ev = i5 + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = i6 | 4
	goto bY
U:
	cY = cV
	goto V
W:
	if cY != 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(cZ+180)))
	c0 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if c0&8192 != 0 {
		goto bZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(eD+12)))
	eE = jd
b0:
	if eE == 0 {
		goto b1
	}
	eH = cZ + 160
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jg = jf & 127
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(jg)
	c1 = i + 16
	jh = *(*int32)(unsafe.Add(a, uint32(c1)))
	eI = jh | 2
	*(*int32)(unsafe.Add(a, uint32(c1))) = eI
	eJ = eI
	eK = c1
b2:
	c2 = eJ
	aa = cZ
	c3 = c0
	c4 = eK
	goto X
bZ:
	eE = int32(uint32(c0)>>15) & 127
	goto b0
b1:
	je = *(*int32)(unsafe.Add(a, uint32(i+16)))
	eF = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eG = je & (eF ^ -1)
	if eG != 0 {
		eJ = eG
		eK = eF
		goto b2
	}
	goto b
Y:
	eL = 1
	m.StepsLeft = b - 1
	jj = Fn7903(m, aa, eL)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == eL {
		ab = c2
		ac = bq
		ad = aT
		ae = aa
		af = c3
		ag = c4
		ah = aU
		ai = z
		aj = i
		ak = Y
		al = R
		am = 4
		goto a
	}
	c5 = jj
	goto Z
aa:
	if c5 == 0 {
		goto b3
	}
b4:
	jo = *(*int32)(unsafe.Add(a, uint32(aa+248)))
	if jo != 0 {
		goto b5
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aa+244)))
	c6 = jp
b6:
	if c6 == 2 {
		goto b
	}
	c7 = c6
	goto ab
b3:
	jm = *(*int32)(unsafe.Add(a, uint32(i+16)))
	jn = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if jm&(jn^-1)&10 == 0 {
		goto b
	}
	goto b4
b5:
	c6 = 2
	goto b6
ac:
	br = 0
	jr = m.G1
	if jr == 2 {
		goto b7
	}
	bt = c7
	eM = br
	eN = br
	c8 = br
b8:
	jA = m.G1
	if jA == 2 {
		goto b9
	}
	c9 = br
ca:
	jH = m.G1
	if jH == 0 {
		goto cb
	}
	bu = eM
	aV = eN
cc:
	jK = m.G1
	eP = 0
	if base.B2i32(jK == eP)|base.B2i32(c9 == eP) != 0 {
		goto cd
	}
	db = bu
ce:
	jN = m.G1
	if jN != 0 {
		goto cf
	}
	dc = base.B2i32(db != 10)
cg:
	jO = m.G1
	if jO == 0 {
		goto ch
	}
	dd = db
ci:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c9 == 1) != 0 {
		goto cj
	}
q:
	jT = m.G1
	if jT == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j3 = m.G1
	if j3 == 1 {
		ab = c5
		ac = bq
		ad = aT
		ae = aa
		af = c3
		ag = c7
		ah = aU
		ai = z
		aj = i
		ak = Y
		al = R
		am = 5
		goto a
	}
	goto b
b7:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = jw
	eM = jz
	eN = jx
	c8 = jy
	goto b8
s:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = eS
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = eR
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	goto r
b9:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	c9 = jG
	goto ca
cb:
	jI = m.G0
	eO = jI - 16
	m.G0 = eO
	jJ = *(*int32)(unsafe.Add(a, _consts[81]))
	bu = jJ
	aV = eO
	goto cc
cd:
	da = 0
	m.StepsLeft = b - 1
	jL = Fn8653(m, bt, bu, da, da)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		eQ = bu
		eR = c8
		eS = da
		goto s
	}
	db = jL
	goto ce
cf:
	dc = c8
	goto cg
ch:
	if dc != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	jP = *(*int32)(unsafe.Add(a, _consts[82]))
	dd = jP
	goto ci
cj:
	de = 1
	m.StepsLeft = b - 1
	jR = Fn8516(m, bt, dd, de, aV)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == de {
		eQ = dd
		eR = dc
		eS = de
		goto s
	}
	goto q
ck:
	m.G0 = aV + 16
	goto r
ad:
	*(*int32)(unsafe.Add(a, _consts[56])) = aT
	goto ae
af:
	m.G0 = dg + 16
	m.StepsLeft = b
	return df
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fC, fD, fE, fF, fG, p, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, e, k, q, aB, g, b7, dl, dm int32
	var dn, do, b8, dp, dq, dr, ds, dt, du, fY, fZ, f0, f1, f2, f3, f4 int32
	var n, f5, dv, dw, dx, dy, dz, dA, dB, dC, dD, aH, a7, d, c, b9 int32
	var aR, aC, f, o, h, i, f6, a8, dE, dF, ca, cb, a9, f7, cc, ba int32
	var dG, dH, ac, bb, X, w, aS, f8, dI, f9, ga, dJ, gb, cd, aT, Y int32
	var gc, bc, gd, dK, dL, bd, ge, gf, be, ce, gg, dM, gh, gi, gj, gk int32
	var gl, gm, gn, ad, gp, gq, gr, gs, gt, gu, gv, dN, gw, dO, gx, gy int32
	var gz, dP, gA, gB, dQ, dR, gC, gD, gE, gF, gG, gH, dS, gI, gJ, gK int32
	var gL, gM, dT, dU, gN, H, gO, dV, gP, dW, dX, dY, gQ, cf, gR, cg int32
	var gS, ch, aI, ci, dZ, aU, d0, d1, gT, gU, d2, gV, gW, gX, d3, gY int32
	var cj, d4, d5, gZ, g0, d6, g1, ck, d7, d8, aJ, ae, u, g2, cl, d9 int32
	var aV, cm, ea, cn, aK, eb, ec, ed, aW, ee, ef, eg, co, eh, cp, ei int32
	var cq, cr, cs, ct, cu, bf, bg, aL, g3, ej, bh, bi, aX, bj, g4, cv int32
	var cw, cx, bk, cy, g5, g6, g7, s, aD, aE, Z, cz, cA, aY, bl, g8 int32
	var cB, g9, cC, ek, cD, el, ha, em, hb, en, eo, aa, N, O, aZ, P int32
	var hc, ep, hd, eq, er, j, W, he, hf, hg, es, hh, cE, af, hi, bm int32
	var hj, hk, hl, bn, hm, et, hn, ho, hp, hq, hr, hs, ht, ag, hu, hv int32
	var hw, hx, hy, hz, hA, eu, hB, ev, hC, hD, hE, ew, hF, hG, ex, ey int32
	var hH, hI, hJ, hK, hL, hM, ez, hN, hO, hP, hQ, hR, eA, hS, Q, hT int32
	var eB, eC, hU, eD, hV, cF, hW, cG, hX, cH, ab, eE, eF, a0, eG, eH int32
	var a1, eI, eJ, hY, hZ, eK, h0, h1, h2, eL, h3, a2, eM, h4, cI, eN int32
	var eO, h5, h6, eP, eQ, cJ, bo, cK, cL, cM, eR, eS, eT, eU, eV, eW int32
	var eX, a3, aF, x, aM, ah, bp, h7, cN, eY, a4, cO, eZ, cP, aN, e0 int32
	var e1, e2, a5, e3, e4, e5, cQ, e6, cR, e7, cS, cT, cU, cV, cW, bq int32
	var br, aO, bs, bt, cX, h8, e8, bu, bv, a6, bw, bx, by, h9, cY, cZ int32
	var c0, bz, c1, c2, c3, ia, ib, ic, bA, c4, bB, bC, bD, e9, c5, c6 int32
	var bE, c7, c8, c9, da, bF, db, dc, dd, de, id, bG, ie, ig, ih, fa int32
	var y, B, R, S, C, T, U, V, v, I, J, D, t, z, K, A int32
	var E, F, ii, df, bH, fb, bI, fc, aP, aG, fd, bJ, ij, ik, il, im int32
	var dg, fe, ff, fg, aQ, fh, dh, fi, fj, fk, di, fl, fm, fn, fo, fp int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, in, fq, io, ip, iq, ir, is, it, iu, fr, iv, iw, ix, iy int32
	var iz, iA, iB, fs, iC, iD, ft, fu, dj, iE, fv, fw, iF, iG, iH, iI int32
	var iJ, iK, iL, fx, iM, iN, iO, iP, iQ, iR, iS, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, iT, iU, iV int32
	var iW, iX, iY, r, iZ, i0, i1 int32
	var fy, i2, fz, b2, fA, l, fB, b3, b4, dk, L, b5, b6, aA int64
	G = 0
	fy = 0
	fC = m.G1
	if fC == 2 {
		goto o
	}
	e = l0
	k = l1
	q = l2
	aB = l3
	g = l4
	b7 = l5
	dl = G
	dm = G
	dn = G
	do = G
	b8 = G
	dp = G
	dq = G
	dr = G
	ds = G
	dt = G
	du = G
	fz = fy
p:
	fY = m.G1
	if fY == 2 {
		goto q
	}
	n = G
r:
	f5 = m.G1
	if f5 == 0 {
		goto s
	}
	aH = b7
	a7 = dl
	d = dm
	c = dn
	b9 = do
	aR = dp
	aC = dq
	f = dr
	o = ds
	h = dt
	i = du
	l = fz
	fB = fy
t:
	f6 = m.G1
	if f6 == 0 {
		goto u
	}
	ac = aH
	bb = a7
	X = b9
	w = b8
	aS = aR
v:
	f8 = m.G1
	dI = 0
	if base.B2i32(f8 == dI)|base.B2i32(n == dI) != 0 {
		goto w
	}
x:
	ga = m.G1
	if ga == 0 {
		goto y
	}
	cd = aB
	aT = bb
	Y = aC
z:
	gc = m.G1
	if gc == 0 {
		goto A
	}
	bc = cd
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	be = bc
	ce = aT
D:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	H = ac
F:
	gO = m.G1
	if gO == 0 {
		goto G
	}
	d7 = be
	d8 = ce
H:
	aJ = d7
	ae = H
	u = d8
c:
	g2 = m.G1
	if g2 == 0 {
		goto I
	}
	bf = aJ
	bg = ae
	aL = u
J:
	g3 = m.G1
	if g3 == 0 {
		goto K
	}
	bh = bf
	bi = bg
	aX = aL
	bj = aS
L:
	g4 = m.G1
	if g4 == 0 {
		goto M
	}
	cv = q
	cw = bh
	cx = bi
	bk = aX
	cy = bj
N:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
P:
	g7 = m.G1
	if g7 == 0 {
		goto Q
	}
	s = cv
	aD = cw
	aE = cx
	Z = bk
	cz = X
	cA = w
	aY = cy
	bl = Y
f:
	g8 = m.G1
	if g8 == 0 {
		goto R
	}
	aa = aE
	N = cz
	O = cA
	aZ = aY
	P = bl
S:
	hc = m.G1
	if hc == 0 {
		goto T
	}
	j = d
	W = aZ
U:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
W:
	hg = m.G1
	if hg == 0 {
		goto X
	}
	cE = aD
	af = Z
Y:
	hi = m.G1
	if hi == 0 {
		goto Z
	}
	bm = cE
aa:
	hj = m.G1
	if hj == 0 {
		goto ab
	}
	bn = bm
ac:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(n == 4) != 0 {
		goto ad
	}
	Q = bn
ae:
	hT = m.G1
	if hT == 0 {
		goto af
	}
	eS = Q
	eT = aa
	eU = af
	eV = N
	eW = O
	eX = W
ag:
	a3 = eS
	aF = eT
	x = eU
	aM = eV
	ah = eW
	bp = eX
d:
	h7 = m.G1
	if h7 == 0 {
		goto ah
	}
	bq = a3
	br = aF
	aO = x
	bs = aM
	bt = ah
	cX = bp
ai:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	bu = bq
	bv = br
	a6 = aO
	bw = bs
	bx = bt
	by = cX
ak:
	h9 = m.G1
	if h9 == 0 {
		goto al
	}
	cY = s
	cZ = bu
	c0 = bv
	bz = a6
	c1 = bw
	c2 = bx
	c3 = by
am:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
ao:
	ic = m.G1
	if ic == 0 {
		goto ap
	}
	bA = e
	c4 = k
	bB = cY
	bC = cZ
	bD = g
	e9 = c0
	c5 = bz
	c6 = j
	bE = c
	c7 = c1
	c8 = c2
	c9 = c3
	da = P
	bF = f
	db = n
	dc = o
	dd = h
	de = i
	dk = l
aq:
	id = m.G1
	if id != 0 {
		goto ar
	}
	bG = bD ^ 1
as:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(db == 6) != 0 {
		goto at
	}
	fa = c9
au:
	y = bA
	B = c4
	R = bB
	S = bC
	C = bD
	T = bG
	U = c5
	V = c6
	v = bE
	I = c7
	J = c8
	D = fa
	t = da
	z = bF
	K = db
	A = dc
	E = dd
	F = de
	L = dk
a:
	ii = m.G1
	if ii == 0 {
		goto av
	}
	bK = y
	bL = B
	bM = R
	bN = S
	bO = C
	bP = T
	bQ = U
	bR = V
	bS = v
	bT = I
	bU = J
	bV = D
	bW = t
	bX = z
	bY = K
	bZ = A
	b0 = E
	b1 = F
	b6 = L
e:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bY == 7) != 0 {
		goto aw
	}
ax:
	iS = m.G1
	if iS == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 76
	fG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	fI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fT = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(p)+56))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(p)+64))
	i2 = *(*int64)(unsafe.Add(a, uint32(p)+68))
	fX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = fH
	k = fX
	q = fI
	aB = fJ
	g = fK
	b7 = fL
	dl = fM
	dm = fN
	dn = fO
	do = fP
	b8 = fR
	dp = fQ
	dq = fS
	dr = fT
	ds = fU
	dt = fV
	du = fW
	fz = i2
	goto p
b:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = az
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(r)+68)) = aA
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 76
	m.StepsLeft = b
	return 0
q:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	n = f4
	goto r
s:
	dv = 4
	dw = *(*int32)(unsafe.Add(a, uint32(k+dv)))
	dx = 16
	dy = *(*int32)(unsafe.Add(a, uint32(q+dx)))
	dz = b7 & -4
	dA = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+dv)))
	dC = dB + dx
	b2 = *(*int64)(unsafe.Add(a, uint32(dC)))
	dD = base.I32_wrap_i64(b2)
	fA = b2 & 1
	aH = dB
	a7 = dD
	d = int32(uint32(dD) >> 24)
	c = dw - dy<<2
	b9 = dC
	aR = base.B2i32(fA == 0)
	aC = base.I32_wrap_i64(int64(uint64(b2) >> 40))
	f = dA
	o = dz
	h = dw
	i = dy
	l = fA
	fB = b2
	goto t
u:
	if aR != 0 {
		s = q
		aD = aB
		aE = aH
		Z = a7
		cz = b9
		cA = b8
		aY = aR
		bl = aC
		goto f
	}
	a8 = base.I32_wrap_i64(int64(uint64(fB) >> 8))
	dE = a8 & 24958
	if dE != 0 {
		s = q
		aD = aB
		aE = aH
		Z = a7
		cz = dE
		cA = a8
		aY = aR
		bl = aC
		goto f
	}
	dF = 8
	ca = *(*int32)(unsafe.Add(a, uint32(e+dF)))
	cb = 28
	a9 = ca - cb
	f7 = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	cc = 2
	ba = c + f7<<(uint(cc)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	dH = base.B2i32(uint32(a9) <= uint32(ba+dG<<(uint(cc)%32)+cb))
	if uint32(a9) <= uint32(ba+dG<<(uint(cc)%32)+cb) {
		bK = e
		bL = k
		bM = q
		bN = aB
		bO = g
		bP = dH
		bQ = ca
		bR = d
		bS = c
		bT = a9
		bU = a8
		bV = ba
		bW = aC
		bX = f
		bY = n
		bZ = o
		b0 = h
		b1 = i
		b6 = l
		goto e
	}
	ac = dH
	bb = ca
	X = a9
	w = a8
	aS = ba
	goto v
w:
	m.StepsLeft = b - 1
	Fn8798(m, bb, q, aB, d)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		ai = e
		aj = k
		ak = q
		al = aB
		am = g
		an = ac
		ao = bb
		ap = d
		aq = c
		ar = X
		as = w
		at = aS
		au = aC
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 0
		goto b
	}
	goto x
y:
	dJ = q + 16
	gb = *(*int32)(unsafe.Add(a, uint32(dJ)))
	cd = dJ
	aT = gb
	Y = aC & 255
	goto z
A:
	if g != 0 {
		bf = cd
		bg = ac
		aL = aT
		goto J
	}
	bc = base.B2i32(aT != 1)
	goto B
C:
	if bc != 0 {
		aJ = bc
		ae = ac
		u = aT
		goto c
	}
	dK = 0
	dL = base.B2i32(w&128 == dK)
	if dL == dK {
		goto az
	}
	bd = 1
	ge = base.B2i32(w&bd == 0)
	if w&bd == 0 {
		aJ = ge
		ae = ac
		u = bd
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	be = gf
	ce = bd
	goto D
az:
	aJ = dL
	ae = ac
	u = 1
	goto c
E:
	dM = 0
	gh = m.G1
	if gh == 2 {
		goto aA
	}
	ad = be
aB:
	gp = m.G1
	if gp == 2 {
		goto aC
	}
	dN = dM
aD:
	gw = m.G1
	if gw != 0 {
		goto aE
	}
	dO = base.B2i32(ad == 0)
aF:
	gx = m.G1
	if gx == 0 {
		goto aG
	}
aH:
	gz = m.G1
	dP = 0
	if base.B2i32(gz == dP)|base.B2i32(dN == dP) != 0 {
		goto aI
	}
	dQ = ad
aJ:
	dR = dQ
aK:
	gC = m.G1
	if gC == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = 1
	gN = m.G1
	if gN == dU {
		ai = e
		aj = k
		ak = q
		al = be
		am = g
		an = ac
		ao = ce
		ap = d
		aq = c
		ar = X
		as = w
		at = aS
		au = Y
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = dU
		goto b
	}
	H = dT
	goto F
aA:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ad = gn
	goto aB
aM:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + dS
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = ad
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + dS
	dT = 0
	goto g
aC:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	dN = gv
	goto aD
aE:
	dO = dM
	goto aF
aG:
	if dO != 0 {
		goto h
	}
	if ad&3 != 0 {
		goto h
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gy&31 == 7 {
		dR = ad
		goto aK
	}
h:
	goto aH
aI:
	m.StepsLeft = b - 1
	gA = Fn5987(m, ad, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		goto aM
	}
	dQ = gA
	goto aJ
aL:
	dT = dR
	goto g
G:
	if H == 2 {
		goto aN
	}
	dW = q + 16
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if dY&8192 != 0 {
		goto aO
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cf = gQ
aP:
	gR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(gR+16)))
	if cg&1 == 0 {
		goto aQ
	}
	ch = int32(uint32(cg) >> 24)
aR:
	if cf < ch {
		goto aS
	}
	aI = ch
aT:
	if aI <= 0 {
		goto aU
	}
	ci = H + 12
	if aI != 1 {
		goto aV
	}
	d4 = dX
aW:
	d5 = d4 << 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gZ&32 != 0 {
		goto aX
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	d6 = g0
aY:
	g1 = *(*int32)(unsafe.Add(a, uint32(d6+d5)))
	*(*int32)(unsafe.Add(a, uint32(c+d5))) = g1
aZ:
	ck = aI
a0:
	*(*int32)(unsafe.Add(a, uint32(dW))) = ck
	d7 = dW
	d8 = ck
	goto H
aN:
	dV = q + 16
	gP = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = dV
	ae = H
	u = gP
	goto c
aO:
	cf = int32(uint32(dY)>>15) & 127
	goto aP
aQ:
	gS = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	ch = gS
	goto aR
aS:
	aI = cf
	goto aT
aU:
	ck = 0
	goto a0
aV:
	dZ = H + 20
	aU = 4
	d0 = dX
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = c + aU
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gT&32 != 0 {
		goto a2
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d2 = gU
a3:
	gV = *(*int32)(unsafe.Add(a, uint32(d2+aU-4)))
	*(*int32)(unsafe.Add(a, uint32(d1-4))) = gV
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gW&32 != 0 {
		goto a4
	}
	gX = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d3 = gX
a5:
	gY = *(*int32)(unsafe.Add(a, uint32(d3+aU)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gY
	cj = d0 + 2
	if aI&2147483646 != cj {
		aU = aU + 8
		d0 = cj
		goto a1
	}
	if aI&1 == 0 {
		goto aZ
	}
	d4 = cj
	goto aW
a2:
	d2 = ci
	goto a3
a4:
	d3 = ci
	goto a5
aX:
	d6 = ci
	goto aY
I:
	cl = 0
	if u == d {
		y = e
		B = k
		R = q
		S = aJ
		C = g
		T = ae
		U = u
		V = d
		v = c
		I = X
		J = w
		D = cl
		t = Y
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	d9 = base.B2i32(d <= u)
	if d <= u {
		bh = d9
		bi = ae
		aX = u
		bj = cl
		goto L
	}
	aV = d - u
	if aV <= 0 {
		cr = d9
		cs = ae
		ct = aV
		cu = w
		goto i
	}
	cm = aV & 7
	if uint32(u-d) <= 4294967288 {
		goto a6
	}
	ee = aV
	ef = w
	eg = 0
a7:
	co = 2
	eh = cm
	cp = h + (eg<<(uint(co)%32) + u<<(uint(co)%32) - i<<(uint(co)%32))
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 2
	ei = cp + 4
	cq = eh - 1
	if cq != 0 {
		eh = cq
		cp = ei
		goto a8
	}
	cr = cq
	cs = ei
	ct = ee
	cu = ef
i:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = d
	y = e
	B = k
	R = q
	S = cr
	C = g
	T = cs
	U = u
	V = d
	v = c
	I = ct
	J = cu
	D = cl
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
a6:
	ea = 0
	cn = ea - aV&2147483640
	aK = c + u<<2
	eb = ea
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aK))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+24))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = b3
	ec = 8
	*(*int64)(unsafe.Add(a, uint32(aK+ec))) = b3
	ed = aK + 32
	aW = eb - ec
	if aW != cn {
		aK = ed
		eb = aW
		goto a9
	}
	if cm == 0 {
		cr = cm
		cs = ed
		ct = cn
		cu = aW
		goto i
	}
	ee = cn
	ef = aW
	eg = 0 - aW
	goto a7
K:
	ej = base.B2i32(aL != d)
	if aL != d {
		cv = ej
		cw = bf
		cx = bg
		bk = aL
		cy = aS
		goto N
	}
	y = e
	B = k
	R = ej
	S = bf
	C = g
	T = bg
	U = aL
	V = d
	v = c
	I = X
	J = w
	D = 0
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
M:
	if uint32(aX) <= uint32(d) {
		y = e
		B = k
		R = q
		S = bh
		C = g
		T = bi
		U = aX
		V = d
		v = c
		I = X
		J = w
		D = bj
		t = Y
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+16))) = d
	y = e
	B = k
	R = q
	S = bh
	C = g
	T = bi
	U = aX
	V = d
	v = c
	I = X
	J = w
	D = bj
	t = Y
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
O:
	m.StepsLeft = b - 1
	Fn8828(m, e, f, 0, bk, d, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		ai = e
		aj = k
		ak = cv
		al = cw
		am = g
		an = cx
		ao = bk
		ap = d
		aq = c
		ar = X
		as = w
		at = cy
		au = Y
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 2
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cB = base.I32_wrap_i64(l)
	if cB == 0 {
		goto ba
	}
	cC = bl & 255
bb:
	ek = 8
	cD = *(*int32)(unsafe.Add(a, uint32(e+ek)))
	el = 28
	ha = *(*int32)(unsafe.Add(a, uint32(aE+ek)))
	em = 2
	hb = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if uint32(cD-el) <= uint32(ha<<(uint(em)%32)+c+hb<<(uint(em)%32)+el) {
		bK = e
		bL = k
		bM = s
		bN = aD
		bO = g
		bP = aE
		bQ = Z
		bR = d
		bS = c
		bT = cD
		bU = cB
		bV = aY
		bW = cC
		bX = f
		bY = n
		bZ = o
		b0 = h
		b1 = i
		b6 = l
		goto e
	}
	if aY != 0 {
		goto bc
	}
	en = aE + 17
bd:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	aa = eo
	N = cD
	O = cB
	aZ = eo & 24958
	P = cC
	goto S
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = g9
	goto bb
bc:
	en = Z
	goto bd
T:
	if aZ != 0 {
		bA = e
		c4 = k
		bB = s
		bC = aD
		bD = g
		e9 = aa
		c5 = Z
		c6 = d
		bE = c
		c7 = N
		c8 = O
		c9 = aZ
		da = P
		bF = f
		db = n
		dc = o
		dd = h
		de = i
		dk = l
		goto aq
	}
	if O != 0 {
		goto be
	}
	ep = Z + 8
	hd = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = ep
	er = hd
bf:
	j = er
	W = eq
	goto U
be:
	eq = aZ
	er = d
	goto bf
V:
	m.StepsLeft = b - 1
	Fn8798(m, N, s, aD, j)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		ai = e
		aj = k
		ak = s
		al = aD
		am = g
		an = aa
		ao = Z
		ap = j
		aq = c
		ar = N
		as = O
		at = W
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 3
		goto b
	}
	goto W
X:
	es = s + 16
	hh = *(*int32)(unsafe.Add(a, uint32(es)))
	cE = es
	af = hh
	goto Y
Z:
	if g != 0 {
		bq = cE
		br = aa
		aO = af
		bs = N
		bt = O
		cX = W
		goto ai
	}
	bm = base.B2i32(aa&129 != 1)
	goto aa
ab:
	if bm != 0 {
		a3 = bm
		aF = aa
		x = af
		aM = N
		ah = O
		bp = W
		goto d
	}
	hk = base.B2i32(af != 1)
	if af != 1 {
		a3 = hk
		aF = aa
		x = af
		aM = N
		ah = O
		bp = W
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = hl
	goto ac
ad:
	et = 0
	hn = m.G1
	if hn == 2 {
		goto bg
	}
	ag = bn
bh:
	hu = m.G1
	if hu == 2 {
		goto bi
	}
	eu = et
bj:
	hB = m.G1
	if hB != 0 {
		goto bk
	}
	ev = base.B2i32(ag == 0)
bl:
	hC = m.G1
	if hC == 0 {
		goto bm
	}
bn:
	hE = m.G1
	ew = 0
	if base.B2i32(hE == ew)|base.B2i32(eu == ew) != 0 {
		goto bo
	}
	ex = ag
bp:
	ey = ex
bq:
	hH = m.G1
	if hH == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hS = m.G1
	if hS == 1 {
		ai = e
		aj = k
		ak = s
		al = bn
		am = g
		an = aa
		ao = af
		ap = j
		aq = c
		ar = N
		as = O
		at = W
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 4
		goto b
	}
	Q = eA
	goto ae
bg:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ag = ht
	goto bh
bs:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	ez = 4
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + ez
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ag
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + ez
	eA = 0
	goto j
bi:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	eu = hA
	goto bj
bk:
	ev = et
	goto bl
bm:
	if ev != 0 {
		goto k
	}
	if ag&3 != 0 {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if hD&31 == 7 {
		ey = ag
		goto bq
	}
k:
	goto bn
bo:
	m.StepsLeft = b - 1
	hF = Fn5987(m, ag, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto bs
	}
	ex = hF
	goto bp
br:
	eA = ey
	goto j
af:
	eB = base.B2i32(Q != 2)
	if eB == 0 {
		goto bt
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eD&8192 != 0 {
		goto bu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	cF = hV
bv:
	hW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(hW+16)))
	if cG&1 == 0 {
		goto bw
	}
	cH = int32(uint32(cG) >> 24)
bx:
	if cF < cH {
		goto by
	}
	ab = cH
bz:
	eE = 0
	eF = base.B2i32(eE < ab)
	if eF == eE {
		goto bA
	}
	a0 = Q + 12
	eG = 0
	if ab != 1 {
		goto bB
	}
	cI = eG
	eN = W
bC:
	eO = cI << 2
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h5&32 != 0 {
		goto bD
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	eP = h6
bE:
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+eO)))
	*(*int32)(unsafe.Add(a, uint32(c+eO))) = eQ
	cJ = eQ
	bo = ab
	cK = a0
	cL = cI
	cM = eN
l:
	eR = s + 16
	*(*int32)(unsafe.Add(a, uint32(eR))) = bo
	eS = eR
	eT = cJ
	eU = bo
	eV = cK
	eW = cL
	eX = cM
	goto ag
bt:
	eC = s + 16
	hU = *(*int32)(unsafe.Add(a, uint32(eC)))
	a3 = eC
	aF = eB
	x = hU
	aM = N
	ah = O
	bp = W
	goto d
bu:
	cF = int32(uint32(eD)>>15) & 127
	goto bv
bw:
	hX = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	cH = hX
	goto bx
by:
	ab = cF
	goto bz
bA:
	cJ = eF
	bo = 0
	cK = N
	cL = O
	cM = W
	goto l
bB:
	eH = Q + 20
	a1 = 4
	eI = eG
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = a1 + c
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hY&32 != 0 {
		goto bG
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(eH)))
	eK = hZ
bH:
	h0 = *(*int32)(unsafe.Add(a, uint32(eK+a1-4)))
	*(*int32)(unsafe.Add(a, uint32(eJ-4))) = h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h1&32 != 0 {
		goto bI
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	eL = h2
bJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(eL+a1)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h3
	a2 = eI + 2
	eM = base.B2i32(ab&2147483646 != a2)
	if ab&2147483646 != a2 {
		a1 = a1 + 8
		eI = a2
		goto bF
	}
	h4 = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		cJ = h4
		bo = ab
		cK = a0
		cL = a2
		cM = eM
		goto l
	}
	cI = a2
	eN = eM
	goto bC
bG:
	eK = a0
	goto bH
bI:
	eL = a0
	goto bJ
bD:
	eP = a0
	goto bE
ah:
	cN = 0
	if x == j {
		y = e
		B = k
		R = s
		S = a3
		C = g
		T = aF
		U = x
		V = j
		v = c
		I = aM
		J = ah
		D = cN
		t = P
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	eY = base.B2i32(j <= x)
	if j <= x {
		bu = eY
		bv = aF
		a6 = x
		bw = aM
		bx = ah
		by = cN
		goto ak
	}
	a4 = j - x
	if a4 <= 0 {
		cT = eY
		cU = aF
		cV = a4
		cW = ah
		goto m
	}
	cO = a4 & 7
	if uint32(x-j) <= 4294967288 {
		goto bK
	}
	e3 = a4
	e4 = ah
	e5 = 0
bL:
	cQ = 2
	e6 = cO
	cR = h + (e5<<(uint(cQ)%32) + x<<(uint(cQ)%32) - i<<(uint(cQ)%32))
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 2
	e7 = cR + 4
	cS = e6 - 1
	if cS != 0 {
		e6 = cS
		cR = e7
		goto bM
	}
	cT = cS
	cU = e7
	cV = e3
	cW = e4
m:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = j
	y = e
	B = k
	R = s
	S = cT
	C = g
	T = cU
	U = x
	V = j
	v = c
	I = cV
	J = cW
	D = cN
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
bK:
	eZ = 0
	cP = eZ - a4&2147483640
	aN = c + x<<2
	e0 = eZ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aN))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+24))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+16))) = b4
	e1 = 8
	*(*int64)(unsafe.Add(a, uint32(aN+e1))) = b4
	e2 = aN + 32
	a5 = e0 - e1
	if a5 != cP {
		aN = e2
		e0 = a5
		goto bN
	}
	if cO == 0 {
		cT = cO
		cU = e2
		cV = cP
		cW = a5
		goto m
	}
	e3 = cP
	e4 = a5
	e5 = 0 - a5
	goto bL
aj:
	e8 = base.B2i32(aO != j)
	if aO != j {
		cY = e8
		cZ = bq
		c0 = br
		bz = aO
		c1 = bs
		c2 = bt
		c3 = cX
		goto am
	}
	y = e
	B = k
	R = e8
	S = bq
	C = g
	T = br
	U = aO
	V = j
	v = c
	I = bs
	J = bt
	D = 0
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
al:
	if a6 <= j {
		y = e
		B = k
		R = s
		S = bu
		C = g
		T = bv
		U = a6
		V = j
		v = c
		I = bw
		J = bx
		D = by
		t = P
		z = f
		K = n
		A = o
		E = h
		F = i
		L = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s+16))) = j
	y = e
	B = k
	R = s
	S = bu
	C = g
	T = bv
	U = a6
	V = j
	v = c
	I = bw
	J = bx
	D = by
	t = P
	z = f
	K = n
	A = o
	E = h
	F = i
	L = l
	goto a
an:
	m.StepsLeft = b - 1
	Fn8828(m, e, f, 0, bz, j, j)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		ai = e
		aj = k
		ak = cY
		al = cZ
		am = g
		an = c0
		ao = bz
		ap = j
		aq = c
		ar = c1
		as = c2
		at = c3
		au = P
		av = f
		aw = o
		ax = h
		ay = i
		aA = l
		az = 5
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bG = e9
	goto as
at:
	m.StepsLeft = b - 1
	ig = Fn8832(m, bA, bF, bB, bC, bE, bG)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		ai = bA
		aj = c4
		ak = bB
		al = bC
		am = bD
		an = bG
		ao = c5
		ap = c6
		aq = bE
		ar = c7
		as = c8
		at = c9
		au = da
		av = bF
		aw = dc
		ax = dd
		ay = de
		aA = dk
		az = 6
		goto b
	}
	fa = ig
	goto au
av:
	df = 4
	*(*int32)(unsafe.Add(a, uint32(B+df))) = v
	bH = *(*int32)(unsafe.Add(a, uint32(z+df)))
	fb = 8
	bI = *(*int32)(unsafe.Add(a, uint32(bH+fb)))
	fc = 2
	aP = v + bI<<(uint(fc)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(y+fb)))
	fd = 28
	bJ = aG - fd
	ij = *(*int32)(unsafe.Add(a, uint32(bH+df)))
	if uint32(bJ) <= uint32(aP+ij<<(uint(fc)%32)+fd) {
		bK = y
		bL = B
		bM = bH
		bN = aP
		bO = C
		bP = bI
		bQ = bJ
		bR = aG
		bS = v
		bT = I
		bU = J
		bV = D
		bW = t
		bX = z
		bY = K
		bZ = A
		b0 = E
		b1 = F
		b6 = L
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(A+4)))
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = bI - t
	if dg <= 0 {
		goto n
	}
	fe = dg & 7
	if uint32(t-bI) <= 4294967288 {
		goto bO
	}
	fi = 0
bP:
	fj = 2
	fk = fe
	di = E + (t<<2 + fi<<(uint(fj)%32) - F<<(uint(fj)%32))
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = 2
	fl = fk - 1
	if fl != 0 {
		fk = fl
		di = di + 4
		goto bQ
	}
n:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	fm = aP + 8
	if C != 0 {
		goto bR
	}
	fn = 572653569
bS:
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = ik | 1
	fo = 8
	*(*int64)(unsafe.Add(a, uint32(aG-fo))) = 0
	fp = 12
	*(*int32)(unsafe.Add(a, uint32(aG-fp))) = fm
	*(*int32)(unsafe.Add(a, uint32(aG-20))) = z
	*(*int32)(unsafe.Add(a, uint32(aG-24))) = aP + fp
	*(*int32)(unsafe.Add(a, uint32(bJ))) = il + D<<2
	*(*int32)(unsafe.Add(a, uint32(aG-16))) = im
	*(*int32)(unsafe.Add(a, uint32(y+fo))) = bJ
	m.StepsLeft = b
	return 10
bO:
	ff = 0
	fg = ff
	aQ = v + t<<2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aQ))) = b5
	*(*int64)(unsafe.Add(a, uint32(aQ+24))) = b5
	*(*int64)(unsafe.Add(a, uint32(aQ+16))) = b5
	fh = 8
	*(*int64)(unsafe.Add(a, uint32(aQ+fh))) = b5
	dh = fg - fh
	if dh != ff-dg&2147483640 {
		fg = dh
		aQ = aQ + 32
		goto bT
	}
	if fe == 0 {
		goto n
	}
	fi = 0 - dh
	goto bP
bR:
	fn = 572653825
	goto bS
aw:
	fq = 0
	io = m.G1
	if io == 2 {
		goto bU
	}
	fr = fq
bV:
	iv = m.G1
	if iv == 2 {
		goto bW
	}
	fs = fq
bX:
	iC = m.G1
	if iC == 0 {
		goto bY
	}
	dj = fr
bZ:
	iE = m.G1
	fv = 0
	if base.B2i32(iE == fv)|base.B2i32(fs == fv) != 0 {
		goto b0
	}
b1:
	iG = m.G1
	if iG == 0 {
		goto b2
	}
b3:
	iR = m.G1
	if iR == 1 {
		ai = bK
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		au = bW
		av = bX
		aw = bZ
		ax = b0
		ay = b1
		aA = b6
		az = 7
		goto b
	}
	goto ax
bU:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	fr = iu
	goto bV
b4:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	fx = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + fx
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dj
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + fx
	goto b3
bW:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	fs = iB
	goto bX
bY:
	iD = m.G0
	ft = iD - 16
	m.G0 = ft
	fu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = fu
	dj = fu
	goto bZ
b0:
	fw = 1
	m.StepsLeft = b - 1
	Fn8488(m, dj, fw)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == fw {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var X, be, bf, bg, bh, bi, t, bj, bk, bl, u, b, v, bm, bn, bo int32
	var bp, bq, br, bs, w, bt, bu, k, bv, bw, Y, bx, by, x, bz, bA int32
	var y, bB, bC, Z, bD, z, bE, bF, bG, bH, bI, aa, ab, l, bJ, ac int32
	var bK, bL, ad, bM, ae, bN, af, ag, bO, ah, bP, ai, bQ, A, n, o int32
	var bR, B, aj, bS, C, ak, al, D, bT, bU, E, am, g, bV, bW, bX int32
	var bY, bZ, an, b0, b1, b2, b3, ao, b4, b5, b6, b7, ap, h, F, aq int32
	var G, b8, b9, H, ar, as, at, p, ca, cb, cc, cd, ce, cf, cg, au int32
	var av, ch, aw, ci, ax, cj, ay, ck, az, cl, aA, cm, aB, I, cn, co int32
	var aC, cp, aD, q, aE, cq, cr, cs, aF, ct, aG, cu, aH, cv, aI, J int32
	var cw, cx, aJ, r, cy, cz, aK, cA, aL, cB, K, aM, f, cC, L, cD int32
	var aN, aO, aP, N, cE, aQ, O, aR, s, aS, aT, cF, cG, cH, P, aU int32
	var Q, cI, aV, aW, cJ, cK, cL, cM, cN, cO, cP, aX, cQ, cR, cS, cT int32
	var cU, cV, cW, aY, cX, cY, i, R, cZ, aZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a0, c8, c9, da, db, dc, dd, de, S, df, a1, dg, dh, di int32
	var dj, dk, dl, dm, a2, dn, do, dp, dq, dr, ds, dt, a3, du, dv, j int32
	var T, dw, a4, dx, dy, dz, dA, dB, dC, dD, dE, a5, dF, dG, dH, dI int32
	var dJ, a6, dK, dL, U, V, dM, a7, a8, dN, a9, dO, ba, dP, c, dQ int32
	var bb, e, dR, bc, bd, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0 int32
	_, _ = c0, dx
	X = 0
	be = m.G1
	if be == 2 {
		goto t
	}
	u = l0
	b = l1
	v = X
u:
	bm = m.G1
	if bm == 2 {
		goto v
	}
	w = X
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	k = u
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	Q = k
A:
	cI = m.G1
	aV = 0
	if base.B2i32(cI == aV)|base.B2i32(w == aV) != 0 {
		goto B
	}
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	S = Q
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	U = S
	V = v
j:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	c = U
a:
	dQ = m.G1
	if dQ != 0 {
		goto J
	}
	bb = 0
K:
	e = bb
b:
	dR = m.G1
	if dR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = bj
	b = bk
	v = bl
	goto u
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bd
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	m.StepsLeft = d
	return 0
v:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	w = bs
	goto w
x:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	k = bu
	goto y
z:
	switch k {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	default:
		S = k
		goto E
	}
Z:
	Q = bw
	goto A
Y:
	K = 1
	if l2 <= 0 {
		c = K
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = base.I32_extend8_s(aM)
	if 0 <= f {
		e = K
		goto b
	}
	if aM&127 == 0 {
		e = K
		goto b
	}
	cC = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cC
		goto a
	}
	L = f + 95
	if uint32(L&255) <= 8 {
		goto aa
	}
	if uint32((f+80)&255) <= 71 {
		goto ab
	}
	if uint32((f+127)&255) <= 31 {
		goto ac
	}
	N = f + 86
	if 84 < uint32(N&255) {
		s = N
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aQ = N
	O = cE
ad:
	aR = 2
	if base.I32_extend8_s(O) < -95 {
		e = aR
		goto b
	}
	if uint32((O+-64)&255) < 63 {
		e = aR
		goto b
	}
	s = aQ
e:
	if f&-2 == -88 {
		goto ae
	}
af:
	if 5 < uint32(s&255) {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((cF+95)&255) {
		goto l
	}
	m.StepsLeft = d
	return 2
X:
	aI = 1
	if l2 <= 0 {
		c = aI
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= J {
		e = aI
		goto b
	}
	cw = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cw
		goto a
	}
	cx = base.B2i32(uint32((J+1)&255) < 130)
	if uint32((J+1)&255) < 130 {
		c = cx
		goto a
	}
	aJ = 2
	r = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if r < -1 {
		e = aJ
		goto b
	}
	if uint32((r+-64)&255) < 63 {
		e = aJ
		goto b
	}
	cy = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cy
		goto a
	}
	cz = base.B2i32(uint32((r-58)&255) < 246)
	if uint32((r-58)&255) < 246 {
		c = cz
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cA = base.B2i32(125 < uint32((aK+127)&255))
	if 125 < uint32((aK+127)&255) {
		c = cA
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cB = base.B2i32(10 <= uint32((aL-48)&255))
	if 10 <= uint32((aL-48)&255) {
		c = cB
		goto a
	}
	m.StepsLeft = d
	return 4
W:
	aD = 1
	if l2 <= 0 {
		c = aD
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= q {
		e = aD
		goto b
	}
	if l2 == 1 {
		goto m
	}
	if 93 < uint32((q+95)&255) {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cq = base.B2i32(94 <= uint32((aE+95)&255))
	if 94 <= uint32((aE+95)&255) {
		c = cq
		goto a
	}
	m.StepsLeft = d
	return 2
V:
	aB = 1
	if l2 <= 0 {
		c = aB
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= I {
		e = aB
		goto b
	}
	cn = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = cn
		goto a
	}
	co = base.B2i32(93 < uint32((I+95)&255))
	if 93 < uint32((I+95)&255) {
		c = co
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cp = base.B2i32(94 <= uint32((aC+95)&255))
	if 94 <= uint32((aC+95)&255) {
		c = cp
		goto a
	}
	m.StepsLeft = d
	return 2
U:
	as = 1
	if l2 <= 0 {
		c = as
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.I32_extend8_s(at)
	if 0 <= p {
		e = as
		goto b
	}
	if l2 == 1 {
		goto f
	}
	if 14 < uint32((p+127)&255) {
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(ca) <= 159 {
		goto f
	}
	m.StepsLeft = d
	return 2
T:
	F = 1
	if l2 <= 0 {
		c = F
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(aq)
	if 0 <= G {
		e = F
		goto b
	}
	if aq&127 == 0 {
		e = F
		goto b
	}
	b8 = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = b8
		goto a
	}
	b9 = base.B2i32(125 < uint32((G+127)&255))
	if 125 < uint32((G+127)&255) {
		c = b9
		goto a
	}
	H = 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((ar+127)&255) < 126 {
		e = H
		goto b
	}
	if 26 <= uint32((ar&-33-65)&255) {
		c = H
		goto a
	}
	e = H
	goto b
S:
	if l2 <= 0 {
		goto c
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= g {
		ap = 1
		goto n
	}
	if l2 == 1 {
		goto g
	}
	if 29 < uint32((g+62)&255) {
		goto g
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= bV {
		goto g
	}
	h = 2
d:
	m.StepsLeft = d
	return h
R:
	al = 1
	if l2 <= 0 {
		c = al
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= D {
		e = al
		goto b
	}
	bT = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bT
		goto a
	}
	bU = base.B2i32(uint32((D+1)&255) < 162)
	if uint32((D+1)&255) < 162 {
		c = bU
		goto a
	}
	E = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32((am+-64)&255) < 63 {
		e = E
		goto b
	}
	if 94 <= uint32((am+95)&255) {
		c = E
		goto a
	}
	e = E
	goto b
Q:
	A = 1
	if l2 <= 0 {
		c = A
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		e = A
		goto b
	}
	if uint32((n+95)&255) < 63 {
		e = A
		goto b
	}
	bR = base.B2i32(l2 == 1)
	if l2 == 1 {
		c = bR
		goto a
	}
	if uint32((o+127)&255) <= 30 {
		goto ag
	}
	bS = base.B2i32(28 < uint32((o+32)&255))
	if 28 < uint32((o+32)&255) {
		U = bS
		V = n
		goto j
	}
	C = 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if ak < -3 {
		e = C
		goto b
	}
	if 63 <= uint32((ak+-64)&255) {
		c = C
		goto a
	}
	e = C
	goto b
P:
	aa = 1
	if l2 <= 0 {
		c = aa
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.I32_extend8_s(ab)
	if 0 <= l {
		e = aa
		goto b
	}
	bJ = base.B2i32(l2 == 1)
	if l2 == 1 {
		goto o
	}
	if l != -114 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bK = base.B2i32(94 <= uint32((ac+95)&255))
	if 94 <= uint32((ac+95)&255) {
		c = bK
		goto a
	}
	m.StepsLeft = d
	return 2
M:
	m.StepsLeft = d
	return base.B2i32(0 < l2)
N:
	bH = base.B2i32(l2 <= 0)
	if l2 <= 0 {
		c = bH
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = d
	return base.B2i32(0 <= bI)
O:
	bw = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Z
	}
	Y = 0
	if l2 == Y {
		e = Y
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[83]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[84]))))
	if x == 0 {
		goto ah
	}
	if l2 == 1 {
		c = x
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[83]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(bA+x<<4)+uint32(_consts[84]))))
	if y == 0 {
		goto ai
	}
	if l2 == 2 {
		c = y
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[83]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bC+y<<4)+uint32(_consts[84]))))
	if Z == 0 {
		goto aj
	}
	bD = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = bD
		goto a
	}
	z = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[83]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+Z<<(uint(z)%32))+uint32(_consts[84]))))
	if bG != 0 {
		c = z
		goto a
	}
	e = z
	goto b
ah:
	m.StepsLeft = d
	return 1
ai:
	m.StepsLeft = d
	return 2
aj:
	m.StepsLeft = d
	return 3
o:
	if l2 == 1 {
		c = bJ
		goto a
	}
	if uint32((l+95)&255) <= 93 {
		goto ak
	}
	if uint32(l2) < 3 {
		goto h
	}
	if l != -113 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bM = base.B2i32(93 < uint32((ad+95)&255))
	if 93 < uint32((ad+95)&255) {
		c = bM
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	bN = base.B2i32(94 <= uint32((ae+95)&255))
	if 94 <= uint32((ae+95)&255) {
		c = bN
		goto a
	}
	m.StepsLeft = d
	return 3
h:
	af = ab - 163
	switch af {
	case 0:
		goto al
	default:
		c = af
		goto a
	case 3:
		goto am
	case 4:
		goto an
	}
ak:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 94 <= uint32((bL+95)&255) {
		goto h
	}
	m.StepsLeft = d
	return 2
an:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bQ = base.B2i32(33 <= uint32((ai+95)&255))
	if 33 <= uint32((ai+95)&255) {
		c = bQ
		goto a
	}
	m.StepsLeft = d
	return 2
am:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bP = base.B2i32(24 <= uint32((ah+95)&255))
	if 24 <= uint32((ah+95)&255) {
		c = bP
		goto a
	}
	m.StepsLeft = d
	return 2
al:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bO = base.B2i32(26 <= uint32((ag+63)&255))
	if 26 <= uint32((ag+63)&255) {
		c = bO
		goto a
	}
	m.StepsLeft = d
	return 2
ag:
	B = 2
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aj < -3 {
		e = B
		goto b
	}
	if uint32((aj+-64)&255) < 63 {
		e = B
		goto b
	}
	U = B
	V = n
	goto j
n:
	h = ap
	goto d
c:
	ap = 0
	goto n
g:
	if uint32(l2) < 3 {
		goto c
	}
	if g == -32 {
		goto ao
	}
	if uint32((g+31)&255) <= 11 {
		goto ap
	}
	if g != -19 {
		goto i
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < an {
		goto p
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b0 {
		goto p
	}
	h = 3
	goto d
ao:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if bW&224 != 160 {
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bX {
		goto c
	}
	h = 3
	goto d
q:
	if ao&240 != 160 {
		goto c
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < b4 {
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if b5 != 237 {
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if b6&240 != 176 {
		goto c
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= b7 {
		goto c
	}
	h = 6
	goto d
p:
	if uint32(l2) < 6 {
		goto c
	}
	ao = an
	goto q
i:
	if g&-2 == -18 {
		goto aq
	}
	if uint32(l2) < 6 {
		goto c
	}
	if g != -19 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ao = b3
	goto q
ap:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < bY {
		goto i
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= bZ {
		goto i
	}
	h = 3
	goto d
aq:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < b1 {
		goto c
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= b2 {
		goto c
	}
	h = 3
	goto d
f:
	cb = base.B2i32(uint32(l2) < 3)
	if uint32(l2) < 3 {
		c = cb
		goto a
	}
	if 9 < uint32((p+112)&255) {
		goto r
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(cc) < 160 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cd) <= 159) {
		m.StepsLeft = d
		return 3
	}
r:
	if p&-2 != -102 {
		goto s
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ce&240 != 224 {
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if !(uint32(cf) <= 159) {
		m.StepsLeft = d
		return 3
	}
s:
	cg = base.B2i32(l2 == 3)
	if l2 == 3 {
		c = cg
		goto a
	}
	au = at - 156
	switch au {
	case 0:
		goto ar
	case 1:
	default:
		c = au
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ck = base.B2i32(9 < uint32((ay+11)&255))
	if 9 < uint32((ay+11)&255) {
		c = ck
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cl = base.B2i32(uint32(az) < 160)
	if uint32(az) < 160 {
		c = cl
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cm = base.B2i32(uint32(aA) <= 159)
	if uint32(aA) <= 159 {
		c = cm
		goto a
	}
	m.StepsLeft = d
	return 4
ar:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ch = base.B2i32(4 < uint32((av+16)&255))
	if 4 < uint32((av+16)&255) {
		c = ch
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	ci = base.B2i32(uint32(aw) < 160)
	if uint32(aw) < 160 {
		c = ci
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cj = base.B2i32(uint32(ax) <= 159)
	if uint32(ax) <= 159 {
		c = cj
		goto a
	}
	m.StepsLeft = d
	return 4
m:
	cr = base.B2i32(uint32(l2) < 4)
	if uint32(l2) < 4 {
		c = cr
		goto a
	}
	cs = base.B2i32(q != -114)
	if q != -114 {
		c = cs
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ct = base.B2i32(15 < uint32((aF+95)&255))
	if 15 < uint32((aF+95)&255) {
		c = ct
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cu = base.B2i32(93 < uint32((aG+95)&255))
	if 93 < uint32((aG+95)&255) {
		c = cu
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cv = base.B2i32(94 <= uint32((aH+95)&255))
	if 94 <= uint32((aH+95)&255) {
		c = cv
		goto a
	}
	m.StepsLeft = d
	return 4
aa:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((cD+95)&255) < 94) {
		s = f + 86
		goto e
	}
	m.StepsLeft = d
	return 2
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(uint32((aN+95)&255) < 94) {
		aQ = f + 86
		O = aN
		goto ad
	}
	m.StepsLeft = d
	return 2
ac:
	aO = 2
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aP < -1 {
		e = aO
		goto b
	}
	if uint32((aP+-64)&255) < 63 {
		e = aO
		goto b
	}
	s = f + 86
	goto e
ae:
	aS = 2
	aT = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aT < -95 {
		e = aS
		goto b
	}
	if uint32((aT+-64)&255) < 63 {
		e = aS
		goto b
	}
	goto af
l:
	if 6 < uint32((f+8)&255) {
		goto as
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if !(94 <= uint32((cG+95)&255)) {
		m.StepsLeft = d
		return 2
	}
as:
	cH = base.B2i32(6 < uint32(L&255))
	if 6 < uint32(L&255) {
		c = cH
		goto a
	}
	P = 2
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if aU < -95 {
		e = P
		goto b
	}
	if uint32((aU+-64)&255) < 63 {
		e = P
		goto b
	}
	c = P
	goto a
B:
	aW = 0
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	aX = aW
au:
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	aY = aW
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	R = aX
ay:
	cZ = m.G1
	aZ = 0
	if base.B2i32(cZ == aZ)|base.B2i32(aY == aZ) != 0 {
		goto az
	}
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
aC:
	dd = m.G1
	if dd == 1 {
		bc = Q
		bd = 0
		goto k
	}
	goto C
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aX = cP
	goto au
aD:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a0
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a0
	goto aC
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aY = cW
	goto aw
ax:
	cY = m.G0
	i = cY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 365
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16855314
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16906952
	*(*int32)(unsafe.Add(a, uint32(i))) = 16948654
	R = i
	goto ay
az:
	m.StepsLeft = d - 1
	c0 = Fn9710(m, 18698112, 17008085, R)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	a2 = a1
aF:
	dn = m.G1
	if dn == 2 {
		goto aG
	}
	a3 = a1
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	T = a2
aJ:
	dw = m.G1
	a4 = 0
	if base.B2i32(dw == a4)|base.B2i32(a3 == a4) != 0 {
		goto aK
	}
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
aN:
	a6 = 1
	dK = m.G1
	if dK == a6 {
		bc = S
		bd = a6
		goto k
	}
	goto G
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a2 = dm
	goto aF
aO:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a5
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = T
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a5
	goto aN
aG:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a3 = dt
	goto aH
aI:
	dv = m.G0
	j = dv - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 955
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16855291
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16906952
	*(*int32)(unsafe.Add(a, uint32(j))) = 16979541
	T = j
	goto aJ
aK:
	m.StepsLeft = d - 1
	dx = Fn9710(m, 18698112, 17008085, T)
	a = m.M
	d = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a7 = V - 130
	switch a7 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
	default:
		c = a7
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dP = base.B2i32(33 <= uint32((ba+-64)&255))
	if 33 <= uint32((ba+-64)&255) {
		c = dP
		goto a
	}
	m.StepsLeft = d
	return 2
aQ:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dO = base.B2i32(24 <= uint32((a9+97)&255))
	if 24 <= uint32((a9+97)&255) {
		c = dO
		goto a
	}
	m.StepsLeft = d
	return 2
aP:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dN = base.B2i32(26 <= uint32((a8-96)&255))
	if 26 <= uint32((a8-96)&255) {
		c = dN
		goto a
	}
	m.StepsLeft = d
	return 2
J:
	bb = c
	goto K
L:
	m.StepsLeft = d
	return e
}
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, eC, eD, eE, eF, eG, I, eH, eI, eJ, eK, eL, eM, eN, e, cJ int32
	var cK, cL, cM, cN, cO, eO, eP, eQ, eR, eS, eT, eU, g, eV, cP, cQ int32
	var c, cR, i, k, cS, cT, cU, eW, bF, bG, eX, f, j, eY, l, bH int32
	var eZ, e0, e1, e2, cV, ar, cW, e3, cX, e4, e5, e6, as, at, R, au int32
	var av, e7, cY, cZ, e8, e9, fa, c0, aw, J, c1, S, fb, c2, ax, ay int32
	var fc, c3, fd, bI, fe, ff, c4, az, aA, fg, c5, fh, c6, fi, fj, fk int32
	var c7, bJ, T, c8, bK, fl, fm, fn, c9, da, fo, fp, aB, aC, aD, aE int32
	var aF, fq, fr, fs, U, db, bL, V, dc, dd, ft, fu, fv, de, fw, fx int32
	var aG, aH, aI, aJ, aK, aL, fy, fz, fA, aM, df, bM, aN, dg, dh, fB int32
	var di, fC, fD, aO, aP, aQ, aR, aS, aT, fE, fF, fG, aU, dj, bN, aV int32
	var dk, dl, fH, dm, fI, fJ, aW, aX, aY, aZ, a0, a1, fK, fL, fM, K int32
	var W, N, B, dn, X, fN, do, fO, fP, fQ, fR, a2, a3, a4, a5, fS int32
	var fT, fU, O, a6, Y, P, h, a7, a8, Z, fV, dp, fW, fX, a9, ba int32
	var bb, bc, bd, be, fY, fZ, f0, aa, dq, dr, bO, ab, ds, dt, bP, f1 int32
	var v, du, f2, dv, f3, dw, f4, bQ, bR, f5, bS, dx, f6, dy, f7, bT int32
	var dz, bU, bV, f8, f9, ga, gb, gc, dA, C, ac, gd, ge, gf, dB, bf int32
	var bg, bh, bW, bi, bj, gg, gh, gi, ad, dC, dD, bX, ae, dE, dF, bY int32
	var gj, w, dG, gk, dH, gl, dI, gm, bZ, b0, gn, b1, dJ, gp, dK, gq int32
	var b2, dL, b3, b4, gr, gs, gt, gu, gv, dM, D, af, gw, gx, gy, dN int32
	var bk, bl, bm, b5, bn, bo, gz, gA, gB, ag, dO, dP, b6, ah, dQ, dR int32
	var b7, gC, x, dS, gD, dT, gE, dU, gF, b8, b9, gG, ca, dV, gH, dW int32
	var gI, cb, dX, cc, cd, gJ, gK, gL, gM, gN, dY, E, ai, gO, gP, gQ int32
	var dZ, bp, bq, br, ce, bs, bt, gR, gS, gT, aj, d0, d1, cf, ak, d2 int32
	var d3, cg, gU, y, d4, gV, d5, gW, d6, gX, ch, ci, gY, cj, d7, gZ int32
	var d8, g0, ck, d9, cl, cm, g1, g2, g3, g4, g5, ea, F, al, g6, g7 int32
	var g8, eb, bu, bv, bw, cn, bx, by, g9, ha, hb, am, ec, ed, co, an int32
	var ee, ef, cp, hc, z, eg, hd, eh, he, ei, hf, cq, cr, hg, cs, ej int32
	var hh, ek, hi, ct, el, cu, cv, hj, hk, hl, hm, hn, em, G, ao, ho int32
	var hp, hq, en, bz, bA, bB, cw, bC, bD, hr, hs, ht, ap, eo, ep, cx int32
	var bE, eq, er, es, hu, A, et, hv, eu, hw, ev, hx, cy, cz, hy, cA int32
	var ew, hz, ex, hA, cB, ey, cC, cD, hB, hC, hD, hE, hF, ez, H, aq int32
	var hG, hH, hI, eA, cE, cF, cG, eB, cH, cI, hJ, hK, d, hL, n, o int32
	var p, q, r, s, t, u, hM, hN, hO, hP, hQ, hR, L, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	Q = 0
	eC = m.G1
	if eC == 2 {
		goto q
	}
	e = l0
	cJ = l1
	cK = l2
	cL = Q
	cM = Q
	cN = Q
	cO = Q
r:
	eO = m.G1
	if eO == 2 {
		goto s
	}
	g = Q
t:
	eV = m.G1
	if eV == 0 {
		goto u
	}
	c = cM
	cR = cN
v:
	i = cJ
	k = cK
	cS = cL
	cT = cR
	cU = cO
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto x
	}
	bF = cS
	bG = cU
y:
	eX = m.G1
	if eX == 0 {
		goto z
	}
	as = i
	at = k
	R = bF
	au = cT
	av = bG
A:
	e7 = m.G1
	cY = 0
	if base.B2i32(e7 == cY)|base.B2i32(g == cY) != 0 {
		goto B
	}
C:
	e9 = m.G1
	if e9 == 0 {
		goto D
	}
	c0 = as
	aw = at
	J = R
	c1 = au
	S = av
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	ax = c0
	ay = c1
G:
	fc = m.G1
	if ax != 0 {
		goto H
	}
	c3 = 1
I:
	if c3 != 0 {
		goto J
	}
K:
	ff = m.G1
	if ff == 0 {
		goto L
	}
	az = ax
	aA = ay
M:
	fg = m.G1
	if az != 0 {
		goto N
	}
	c5 = 1
O:
	if c5 != 0 {
		goto P
	}
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
	c7 = az
	bJ = aw
	T = J
	c8 = aA
	bK = S
S:
	fl = m.G1
	if fl == 0 {
		goto T
	}
	aB = e
	aC = c7
	aD = bJ
	aE = T
	aF = c8
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	fs = m.G1
	if fs == 0 {
		d = c
		goto a
	}
	U = aB
	db = aC
	bL = aD
	V = aE
	dc = aF
	dd = bK
X:
	ft = m.G1
	if ft == 0 {
		goto Y
	}
	aG = U
	aH = db
	aI = bL
	aJ = V
	aK = dc
	aL = dd
Z:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	fA = m.G1
	if fA == 0 {
		d = c
		goto a
	}
	aM = aG
	df = aH
	bM = aI
	aN = aJ
	dg = aK
	dh = aL
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	aO = aM
	aP = df
	aQ = bM
	aR = aN
	aS = dg
	aT = dh
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	fG = m.G1
	if fG == 0 {
		d = c
		goto a
	}
	aU = aO
	dj = aP
	bN = aQ
	aV = aR
	dk = aS
	dl = aT
ah:
	fH = m.G1
	if fH == 0 {
		goto ai
	}
	aW = aU
	aX = dj
	aY = bN
	aZ = aV
	a0 = dk
	a1 = dl
aj:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
al:
	fM = m.G1
	if fM == 0 {
		d = c
		goto a
	}
	K = aW
	W = aX
	N = aY
	B = aZ
	dn = a0
	X = a1
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
	a2 = K
	a3 = W
	a4 = N
	a5 = dn
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	fU = m.G1
	if fU == 0 {
		d = c
		goto a
	}
	O = a2
	a6 = a3
	Y = a4
	P = B
	h = c
	a7 = a5
	a8 = X
	Z = g
o:
	fV = m.G1
	if fV == 0 {
		goto ar
	}
	a9 = O
	ba = a6
	bb = Y
	bc = P
	bd = a7
	be = a8
as:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(Z == 8) != 0 {
		goto at
	}
au:
	f0 = m.G1
	if f0 == 0 {
		d = h
		goto a
	}
	aa = a9
	dq = ba
	dr = bb
	bO = bc
	ab = h
	ds = bd
	dt = be
	bP = Z
av:
	f1 = m.G1
	if f1 == 0 {
		goto aw
	}
	bf = aa
	bg = dq
	bh = dr
	bW = bO
	bi = ds
	bj = dt
ax:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bP == 9) != 0 {
		goto ay
	}
az:
	gi = m.G1
	if gi == 0 {
		d = ab
		goto a
	}
	ad = bf
	dC = bg
	dD = bh
	bX = bW
	ae = ab
	dE = bi
	dF = bj
	bY = bP
aA:
	gj = m.G1
	if gj == 0 {
		goto aB
	}
	bk = ad
	bl = dC
	bm = dD
	b5 = bX
	bn = dE
	bo = dF
aC:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(bY == 10) != 0 {
		goto aD
	}
aE:
	gB = m.G1
	if gB == 0 {
		d = ae
		goto a
	}
	ag = bk
	dO = bl
	dP = bm
	b6 = b5
	ah = ae
	dQ = bn
	dR = bo
	b7 = bY
aF:
	gC = m.G1
	if gC == 0 {
		goto aG
	}
	bp = ag
	bq = dO
	br = dP
	ce = b6
	bs = dQ
	bt = dR
aH:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(b7 == 11) != 0 {
		goto aI
	}
aJ:
	gT = m.G1
	if gT == 0 {
		d = ah
		goto a
	}
	aj = bp
	d0 = bq
	d1 = br
	cf = ce
	ak = ah
	d2 = bs
	d3 = bt
	cg = b7
aK:
	gU = m.G1
	if gU == 0 {
		goto aL
	}
	bu = aj
	bv = d0
	bw = d1
	cn = cf
	bx = d2
	by = d3
aM:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(cg == 12) != 0 {
		goto aN
	}
aO:
	hb = m.G1
	if hb == 0 {
		d = ak
		goto a
	}
	am = bu
	ec = bv
	ed = bw
	co = cn
	an = ak
	ee = bx
	ef = by
	cp = cg
aP:
	hc = m.G1
	if hc == 0 {
		goto aQ
	}
	bz = am
	bA = ec
	bB = ed
	cw = co
	bC = ee
	bD = ef
aR:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(cp == 13) != 0 {
		goto aS
	}
aT:
	ht = m.G1
	if ht == 0 {
		d = an
		goto a
	}
	ap = bz
	eo = bA
	ep = bB
	cx = cw
	bE = an
	eq = bC
	er = bD
	es = cp
aU:
	hu = m.G1
	if hu == 0 {
		goto aV
	}
	cE = ap
	cF = eo
	cG = ep
	eB = cx
	cH = eq
	cI = er
aW:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(es == 14) != 0 {
		goto aX
	}
aY:
	d = bE
a:
	hL = m.G1
	if hL == 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b
	return
q:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 28
	eG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	eI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+24))
	e = eH
	cJ = eI
	cK = eJ
	cL = eK
	cM = eL
	cN = eM
	cO = eN
	goto r
b:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = u
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = t
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 28
	m.StepsLeft = b
	return
s:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	g = eU
	goto t
u:
	cP = m.G0
	cQ = cP - 96
	m.G0 = cQ
	c = cQ
	cR = cP
	goto v
x:
	bF = i
	bG = 1
	goto y
z:
	f = bF
	j = bG
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	l = eY - 4
	switch l {
	case 0, 111:
	default:
		d = c
		goto a
	case 7:
		goto a2
	case 28:
		aa = e
		dq = i
		dr = k
		bO = f
		ab = c
		ds = l
		dt = j
		bP = g
		goto av
	case 40:
		ad = e
		dC = i
		dD = k
		bX = f
		ae = c
		dE = l
		dF = j
		bY = g
		goto aA
	case 51, 65, 120, 133, 135:
		O = e
		a6 = i
		Y = k
		P = f
		h = c
		a7 = l
		a8 = j
		Z = g
		goto o
	case 61:
		ag = e
		dO = i
		dP = k
		b6 = f
		ah = c
		dQ = l
		dR = j
		b7 = g
		goto aF
	case 78:
		aj = e
		d0 = i
		d1 = k
		cf = f
		ak = c
		d2 = l
		d3 = j
		cg = g
		goto aK
	case 79:
		K = e
		W = i
		N = k
		B = f
		dn = l
		X = j
		goto am
	case 81:
		U = e
		db = i
		bL = k
		V = f
		dc = l
		dd = j
		goto X
	case 82, 134, 138:
		aM = e
		df = i
		bM = k
		aN = f
		dg = l
		dh = j
		goto ac
	case 83, 140:
		aU = e
		dj = i
		bN = k
		aV = f
		dk = l
		dl = j
		goto ah
	case 95:
		am = e
		ec = i
		ed = k
		co = f
		an = c
		ee = l
		ef = j
		cp = g
		goto aP
	case 102:
		ap = e
		eo = i
		ep = k
		cx = f
		bE = c
		eq = l
		er = j
		es = g
		goto aU
	case 113:
		goto a3
	case 119:
		c0 = i
		aw = k
		J = f
		c1 = l
		S = j
		goto E
	case 122:
		c7 = i
		bJ = k
		T = f
		c8 = l
		bK = j
		goto S
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	as = e6
	at = 0
	R = f
	au = l
	av = j
	goto A
p:
	cW = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if cW == 1 {
		goto a4
	}
	cX = 0
a5:
	e4 = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+cW<<2-4)))
	f = e5
	j = cX
	goto a1
a2:
	e0 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if e0 != 0 {
		d = c
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if e1 != 0 {
		d = c
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if e2 != 0 {
		d = c
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cV == 0 {
		d = c
		goto a
	}
	ar = cV
	goto p
a3:
	bH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bH == 0 {
		d = c
		goto a
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if eZ == 141 {
		ar = bH
		goto p
	}
	d = c
	goto a
a4:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	cX = j & base.B2i32(e3&8 == 0)
	goto a5
B:
	cZ = 0
	m.StepsLeft = b - 1
	Fn9369(m, e, as, cZ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		n = e
		o = as
		p = at
		q = R
		r = c
		s = au
		t = av
		u = cZ
		goto b
	}
	goto C
D:
	fa = *(*int32)(unsafe.Add(a, uint32(R+20)))
	i = fa
	k = at
	cS = R
	cT = au
	cU = av
	goto w
F:
	if S&1 == 0 {
		d = c
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ax = base.B2i32(c2 == 0)
	ay = c2
	goto G
H:
	c3 = fc
	goto I
J:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 1) != 0 {
		goto a6
	}
a7:
	goto K
a6:
	bI = 1
	m.StepsLeft = b - 1
	Fn9369(m, e, ay, bI)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bI {
		n = e
		o = ax
		p = aw
		q = J
		r = c
		s = ay
		t = S
		u = bI
		goto b
	}
	goto a7
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(J+20)))
	az = base.B2i32(c4 == 0)
	aA = c4
	goto M
N:
	c5 = fg
	goto O
P:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 2) != 0 {
		goto a8
	}
a9:
	goto Q
a8:
	c6 = 1
	m.StepsLeft = b - 1
	Fn9369(m, e, aA, c6)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == c6 {
		n = e
		o = az
		p = aw
		q = J
		r = c
		s = aA
		t = S
		u = 2
		goto b
	}
	goto a9
R:
	fk = 54
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fk)
	d = c
	goto a
T:
	fm = 100
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e+476))))
	if fn&2 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16983371
	switch bJ - 1 {
	case 0:
		goto ba
	case 1:
		d = c
		goto a
	default:
		c9 = 16839349
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c9
	da = 8
	fo = *(*int32)(unsafe.Add(a, uint32(T+da)))
	fp = *(*int32)(unsafe.Add(a, uint32(T+12)))
	hV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hW
	aB = e + 264
	aC = e + 4
	aD = c + da
	aE = fp
	aF = fo
	goto U
ba:
	c9 = 16832585
	goto bb
V:
	m.StepsLeft = b - 1
	Fn9119(m, aC, aB, aF, aE, 323, aD, c)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		n = aB
		o = aC
		p = aD
		q = aE
		r = c
		s = aF
		t = bK
		u = 3
		goto b
	}
	goto W
Y:
	fu = 84
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(U+476))))
	if fv&2 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16983371
	switch bL - 1 {
	case 0:
		goto bc
	case 1:
		d = c
		goto a
	default:
		de = 16839349
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = de
	fw = *(*int32)(unsafe.Add(a, uint32(V+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(V+12)))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hY
	aG = U + 264
	aH = U + 4
	aI = c + 24
	aJ = fx
	aK = fw
	aL = c + 16
	goto Z
bc:
	de = 16832585
	goto bd
aa:
	m.StepsLeft = b - 1
	Fn9119(m, aH, aG, aK, aJ, 324, aI, aL)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		n = aG
		o = aH
		p = aI
		q = aJ
		r = c
		s = aK
		t = aL
		u = 4
		goto b
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16984056
	switch bM - 1 {
	case 0:
		goto be
	case 1:
		d = c
		goto a
	default:
		di = 16839349
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = di
	fC = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	fD = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	hZ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h0
	aO = aM + 264
	aP = aM + 4
	aQ = c + 40
	aR = fD
	aS = fC
	aT = c + 32
	goto ae
be:
	di = 16832585
	goto bf
af:
	m.StepsLeft = b - 1
	Fn9119(m, aP, aO, aS, aR, 323, aQ, aT)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		n = aO
		o = aP
		p = aQ
		q = aR
		r = c
		s = aS
		t = aT
		u = 5
		goto b
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16984041
	switch bN - 1 {
	case 0:
		goto bg
	case 1:
		d = c
		goto a
	default:
		dm = 16839349
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dm
	fI = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h2
	aW = aU + 264
	aX = aU + 4
	aY = c + 56
	aZ = fJ
	a0 = fI
	a1 = c + 48
	goto aj
bg:
	dm = 16832585
	goto bh
ak:
	m.StepsLeft = b - 1
	Fn9119(m, aX, aW, a0, aZ, 324, aY, a1)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		n = aW
		o = aX
		p = aY
		q = aZ
		r = c
		s = a0
		t = a1
		u = 6
		goto b
	}
	goto al
an:
	do = base.B2i32(N != 1)
	if N != 1 {
		O = K
		a6 = W
		Y = N
		P = B
		h = c
		a7 = do
		a8 = X
		Z = g
		goto o
	}
	fO = base.B2i32(W != B)
	if W != B {
		O = K
		a6 = fO
		Y = N
		P = B
		h = c
		a7 = do
		a8 = X
		Z = g
		goto o
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K+476))))
	if fP&2 != 0 {
		d = c
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B+8)))
	fR = *(*int32)(unsafe.Add(a, uint32(B+12)))
	a2 = K + 264
	a3 = K + 4
	a4 = fQ
	a5 = fR
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9114(m, a3, a2, a4, a5, 318)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		n = a2
		o = a3
		p = a4
		q = B
		r = c
		s = a5
		t = X
		u = 7
		goto b
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 18097944
	switch Y - 1 {
	case 0:
		goto bi
	case 1:
		d = h
		goto a
	default:
		dp = 16839349
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = dp
	fW = *(*int32)(unsafe.Add(a, uint32(P+8)))
	fX = *(*int32)(unsafe.Add(a, uint32(P+12)))
	h3 = *(*int64)(unsafe.Add(a, uint32(h)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(h)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = h4
	a9 = O + 264
	ba = O + 4
	bb = h + 72
	bc = fX
	bd = fW
	be = h - -64
	goto as
bi:
	dp = 16832585
	goto bj
at:
	m.StepsLeft = b - 1
	Fn9119(m, ba, a9, bd, bc, 324, bb, be)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		n = a9
		o = ba
		p = bb
		q = bc
		r = h
		s = bd
		t = be
		u = 8
		goto b
	}
	goto au
aw:
	v = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	du = 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	switch f2 - 6 {
	case 0:
		goto bk
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		C = du
		goto c
	case 60:
		goto bl
	}
	C = 0
c:
	ac = C
i:
	if ac == 0 {
		d = ab
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ge = *(*int32)(unsafe.Add(a, uint32(v+12)))
	gf = *(*int32)(unsafe.Add(a, uint32(aa+472)))
	if uint32(gf) < 2 {
		goto bm
	}
	dB = 310
bn:
	bf = dB
	bg = aa + 4
	bh = aa + 264
	bW = v
	bi = gd
	bj = ge
	goto ax
bl:
	dx = 2
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dx))))
	if f6&dx != 0 {
		goto bo
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if dy == 0 {
		goto bp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bT = f7
	dz = dy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if f8 != 8 {
		C = bU
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	m.StepsLeft = b - 1
	ga = Fn9424(m, f9)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		C = bU
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bV+20)))
	m.StepsLeft = b - 1
	gc = Fn9424(m, gb)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		C = bU
		goto c
	}
	dA = dz - 1
	if dA != 0 {
		bT = bT + 4
		dz = dA
		goto bq
	}
	ac = 1
	goto i
bk:
	dv = 2
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dv))))
	if f3&dv != 0 {
		goto br
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if dw == 0 {
		C = du
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bQ = f4
	bR = dw - 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bS = Fn9424(m, f5)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		C = bS
		goto c
	}
	if bR != 0 {
		bQ = bQ + 4
		bR = bR - 1
		goto bs
	}
	C = bS
	goto c
br:
	ac = 1
	goto i
bo:
	ac = 1
	goto i
bp:
	ac = 1
	goto i
bm:
	dB = 311
	goto bn
ay:
	m.StepsLeft = b - 1
	Fn9114(m, bg, bh, bi, bj, bf)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		n = bf
		o = bg
		p = bh
		q = bW
		r = ab
		s = bi
		t = bj
		u = 9
		goto b
	}
	goto az
aB:
	w = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	dG = 1
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	switch gk - 6 {
	case 0:
		goto bt
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		D = dG
		goto d
	case 60:
		goto bu
	}
	D = 0
d:
	af = D
j:
	if af == 0 {
		d = ae
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w+8)))
	gx = *(*int32)(unsafe.Add(a, uint32(w+12)))
	gy = *(*int32)(unsafe.Add(a, uint32(ad+472)))
	if uint32(gy) < 2 {
		goto bv
	}
	dN = 310
bw:
	bk = dN
	bl = ad + 4
	bm = ad + 264
	b5 = w
	bn = gw
	bo = gx
	goto aC
bu:
	dJ = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(w+dJ))))
	if gp&dJ != 0 {
		goto bx
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if dK == 0 {
		goto by
	}
	gq = *(*int32)(unsafe.Add(a, uint32(w+28)))
	b2 = gq
	dL = dK
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if gr != 8 {
		D = b3
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	m.StepsLeft = b - 1
	gt = Fn9424(m, gs)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		D = b3
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	m.StepsLeft = b - 1
	gv = Fn9424(m, gu)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		D = b3
		goto d
	}
	dM = dL - 1
	if dM != 0 {
		b2 = b2 + 4
		dL = dM
		goto bz
	}
	af = 1
	goto j
bt:
	dH = 2
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(w+dH))))
	if gl&dH != 0 {
		goto bA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if dI == 0 {
		D = dG
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bZ = gm
	b0 = dI - 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	b1 = Fn9424(m, gn)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		D = b1
		goto d
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 - 1
		goto bB
	}
	D = b1
	goto d
bA:
	af = 1
	goto j
bx:
	af = 1
	goto j
by:
	af = 1
	goto j
bv:
	dN = 311
	goto bw
aD:
	m.StepsLeft = b - 1
	Fn9114(m, bl, bm, bn, bo, bk)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		n = bk
		o = bl
		p = bm
		q = b5
		r = ae
		s = bn
		t = bo
		u = 10
		goto b
	}
	goto aE
aG:
	x = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	dS = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch gD - 6 {
	case 0:
		goto bC
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		E = dS
		goto e
	case 60:
		goto bD
	}
	E = 0
e:
	ai = E
k:
	if ai == 0 {
		d = ah
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x+8)))
	gP = *(*int32)(unsafe.Add(a, uint32(x+12)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag+472)))
	if uint32(gQ) < 2 {
		goto bE
	}
	dZ = 310
bF:
	bp = dZ
	bq = ag + 4
	br = ag + 264
	ce = x
	bs = gO
	bt = gP
	goto aH
bD:
	dV = 2
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(x+dV))))
	if gH&dV != 0 {
		goto bG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if dW == 0 {
		goto bH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(x+28)))
	cb = gI
	dX = dW
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if gJ != 8 {
		E = cc
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	m.StepsLeft = b - 1
	gL = Fn9424(m, gK)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		E = cc
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	m.StepsLeft = b - 1
	gN = Fn9424(m, gM)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		E = cc
		goto e
	}
	dY = dX - 1
	if dY != 0 {
		cb = cb + 4
		dX = dY
		goto bI
	}
	ai = 1
	goto k
bC:
	dT = 2
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(x+dT))))
	if gE&dT != 0 {
		goto bJ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if dU == 0 {
		E = dS
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x+20)))
	b8 = gF
	b9 = dU - 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.StepsLeft = b - 1
	ca = Fn9424(m, gG)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		E = ca
		goto e
	}
	if b9 != 0 {
		b8 = b8 + 4
		b9 = b9 - 1
		goto bK
	}
	E = ca
	goto e
bJ:
	ai = 1
	goto k
bG:
	ai = 1
	goto k
bH:
	ai = 1
	goto k
bE:
	dZ = 311
	goto bF
aI:
	m.StepsLeft = b - 1
	Fn9114(m, bq, br, bs, bt, bp)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		n = bp
		o = bq
		p = br
		q = ce
		r = ah
		s = bs
		t = bt
		u = 11
		goto b
	}
	goto aJ
aL:
	y = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	d4 = 1
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	switch gV - 6 {
	case 0:
		goto bL
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		F = d4
		goto f
	case 60:
		goto bM
	}
	F = 0
f:
	al = F
l:
	if al == 0 {
		d = ak
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	g7 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj+472)))
	if uint32(g8) < 2 {
		goto bN
	}
	eb = 310
bO:
	bu = eb
	bv = aj + 4
	bw = aj + 264
	cn = y
	bx = g6
	by = g7
	goto aM
bM:
	d7 = 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+d7))))
	if gZ&d7 != 0 {
		goto bP
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if d8 == 0 {
		goto bQ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	ck = g0
	d9 = d8
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ck)))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if g1 != 8 {
		F = cl
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	m.StepsLeft = b - 1
	g3 = Fn9424(m, g2)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		F = cl
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cm+20)))
	m.StepsLeft = b - 1
	g5 = Fn9424(m, g4)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		F = cl
		goto f
	}
	ea = d9 - 1
	if ea != 0 {
		ck = ck + 4
		d9 = ea
		goto bR
	}
	al = 1
	goto l
bL:
	d5 = 2
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(y+d5))))
	if gW&d5 != 0 {
		goto bS
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if d6 == 0 {
		F = d4
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y+20)))
	ch = gX
	ci = d6 - 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn9424(m, gY)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		F = cj
		goto f
	}
	if ci != 0 {
		ch = ch + 4
		ci = ci - 1
		goto bT
	}
	F = cj
	goto f
bS:
	al = 1
	goto l
bP:
	al = 1
	goto l
bQ:
	al = 1
	goto l
bN:
	eb = 311
	goto bO
aN:
	m.StepsLeft = b - 1
	Fn9114(m, bv, bw, bx, by, bu)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		n = bu
		o = bv
		p = bw
		q = cn
		r = ak
		s = bx
		t = by
		u = 12
		goto b
	}
	goto aO
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(co+32)))
	eg = 1
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch hd - 6 {
	case 0:
		goto bU
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		G = eg
		goto g
	case 60:
		goto bV
	}
	G = 0
g:
	ao = G
m:
	if ao == 0 {
		d = an
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(z+8)))
	hp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(am+472)))
	if uint32(hq) < 2 {
		goto bW
	}
	en = 310
bX:
	bz = en
	bA = am + 4
	bB = am + 264
	cw = z
	bC = ho
	bD = hp
	goto aR
bV:
	ej = 2
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(z+ej))))
	if hh&ej != 0 {
		goto bY
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if ek == 0 {
		goto bZ
	}
	hi = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ct = hi
	el = ek
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ct)))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if hj != 8 {
		G = cu
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	m.StepsLeft = b - 1
	hl = Fn9424(m, hk)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		G = cu
		goto g
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	m.StepsLeft = b - 1
	hn = Fn9424(m, hm)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		G = cu
		goto g
	}
	em = el - 1
	if em != 0 {
		ct = ct + 4
		el = em
		goto b0
	}
	ao = 1
	goto m
bU:
	eh = 2
	he = int32(*(*uint8)(unsafe.Add(a, uint32(z+eh))))
	if he&eh != 0 {
		goto b1
	}
	ei = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ei == 0 {
		G = eg
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(z+20)))
	cq = hf
	cr = ei - 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.StepsLeft = b - 1
	cs = Fn9424(m, hg)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		G = cs
		goto g
	}
	if cr != 0 {
		cq = cq + 4
		cr = cr - 1
		goto b2
	}
	G = cs
	goto g
b1:
	ao = 1
	goto m
bY:
	ao = 1
	goto m
bZ:
	ao = 1
	goto m
bW:
	en = 311
	goto bX
aS:
	m.StepsLeft = b - 1
	Fn9114(m, bA, bB, bC, bD, bz)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		n = bz
		o = bA
		p = bB
		q = cw
		r = an
		s = bC
		t = bD
		u = 13
		goto b
	}
	goto aT
aV:
	A = *(*int32)(unsafe.Add(a, uint32(cx+60)))
	et = 1
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	switch hv - 6 {
	case 0:
		goto b3
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		H = et
		goto h
	case 60:
		goto b4
	}
	H = 0
h:
	aq = H
n:
	if aq == 0 {
		d = bE
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	hH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	hI = *(*int32)(unsafe.Add(a, uint32(ap+472)))
	if uint32(hI) < 2 {
		goto b5
	}
	eA = 310
b6:
	cE = eA
	cF = ap + 4
	cG = ap + 264
	eB = A
	cH = hG
	cI = hH
	goto aW
b4:
	ew = 2
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(A+ew))))
	if hz&ew != 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if ex == 0 {
		goto b8
	}
	hA = *(*int32)(unsafe.Add(a, uint32(A+28)))
	cB = hA
	ey = ex
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(cB)))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	if hB != 8 {
		H = cC
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	m.StepsLeft = b - 1
	hD = Fn9424(m, hC)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		H = cC
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	m.StepsLeft = b - 1
	hF = Fn9424(m, hE)
	a = m.M
	b = m.StepsLeft
	if hF == 0 {
		H = cC
		goto h
	}
	ez = ey - 1
	if ez != 0 {
		cB = cB + 4
		ey = ez
		goto b9
	}
	aq = 1
	goto n
b3:
	eu = 2
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(A+eu))))
	if hw&eu != 0 {
		goto ca
	}
	ev = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if ev == 0 {
		H = et
		goto h
	}
	hx = *(*int32)(unsafe.Add(a, uint32(A+20)))
	cy = hx
	cz = ev - 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.StepsLeft = b - 1
	cA = Fn9424(m, hy)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		H = cA
		goto h
	}
	if cz != 0 {
		cy = cy + 4
		cz = cz - 1
		goto cb
	}
	H = cA
	goto h
ca:
	aq = 1
	goto n
b7:
	aq = 1
	goto n
b8:
	aq = 1
	goto n
b5:
	eA = 311
	goto b6
aX:
	m.StepsLeft = b - 1
	Fn9114(m, cF, cG, cH, cI, cE)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		n = cE
		o = cF
		p = cG
		q = eB
		r = bE
		s = cH
		t = cI
		u = 14
		goto b
	}
	goto aY
aZ:
	m.G0 = d + 96
	goto a0
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dp, dq, dr, ds, dt, h, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, R, O, bu, at, b7, b8, b9, ca, au, av int32
	var aw, ax, ay, az, aA, dJ, dK, dL, dM, dN, dO, dP, u, dQ, dR, cb int32
	var cc, dS, Z, aN, S, c, dT, dU, cd, dV, aB, P, dW, dX, dY, aO int32
	var aP, aQ, aR, dZ, ce, d0, d1, aS, cf, cg, ch, d2, d3, d4, aT, aU int32
	var aV, aW, d5, ci, d6, d7, bv, bw, bx, by, d8, cj, d9, ea, eb, ec int32
	var ed, ee, ef, ck, eg, eh, ei, ej, ek, el, em, cl, en, eo, aa, bz int32
	var ep, cm, eq, er, es, et, eu, ev, ew, ex, cn, ey, ez, eA, eB, eC int32
	var eD, eE, d, l, n, co, bA, eF, bB, cp, cq, cr, i, j, p, q int32
	var r, s, ab, bC, o, bD, f, eG, eH, cs, eI, ac, e, eJ, aX, eK int32
	var eL, eM, aY, aC, eN, eO, eP, ct, cu, eQ, cv, bE, aZ, eR, cw, ad int32
	var eS, eT, eU, eV, a0, aD, eW, eX, eY, bF, aE, eZ, e0, a1, e1, e2 int32
	var e3, a2, aF, e4, e5, e6, cx, ae, e7, cy, e8, e9, aG, fa, bG, fb int32
	var a3, fc, cz, bH, fd, fe, ff, a4, fg, cA, a5, bI, fh, fi, fj, a6 int32
	var a7, fk, fl, T, af, v, t, fm, ag, cB, a8, fn, bJ, aH, cC, cD int32
	var fo, a9, fp, bK, bL, cE, cF, cG, bM, cH, fq, bN, cI, ba, cJ, cK int32
	var cL, cM, cN, cO, cP, bO, cQ, bP, bQ, fr, cR, fs, cS, cT, cU, cV int32
	var ft, cW, fu, bb, bc, bR, bS, bd, fv, fw, fx, fy, fz, fA, aI, fB int32
	var fC, fD, fE, fF, be, cX, bT, bU, bV, fG, fH, fI, fJ, fK, fL, fM int32
	var cY, fN, cZ, U, c0, fO, fP, bW, c1, c2, bf, fQ, c3, fR, fS, c4 int32
	var ah, fT, fU, fV, fW, fX, fY, fZ, f0, aJ, f1, f2, f3, c5, f4, bX int32
	var f5, ai, aj, ak, al, am, an, ao, ap, f6, c6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, ge, gf, gg, gh, gi, gj, gk, c8, gl, gm, aq, bY, gn int32
	var c9, gp, gq, gr, gs, gt, gu, gv, gw, da, gx, gy, gz, gA, gB, gC int32
	var gD, V, bg, aK, aL, bh, bi, bj, w, aM, bk, bl, bm, bn, bo, bp int32
	var gE, db, gF, dc, gG, dd, gH, gI, bZ, bq, b0, b1, gJ, br, gK, gL int32
	var gM, gN, gO, ar, gP, gQ, gR, gS, gT, gU, bs, de, b2, b3, b4, b5 int32
	var gV, gW, gX, gY, gZ, g0, g1, df, g2, dg, W, dh, g3, g4, b6, di int32
	var dj, bt, g5, dk, g6, g7, dl, Q, g8, dm, g9, ha, hb, hc, hd, he int32
	var hf, as, hg, hh, hi, dn, hj, do, X, Y, hk, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, hl, hm, hn, ho, hp int32
	var hq, k, hr, hs, ht int32
	var hu, hv, hw, hx int64
	_, _ = eq, gp
	g = 0
	dp = m.G1
	if dp == 2 {
		goto l
	}
	R = l0
	O = l1
	bu = l2
	at = l3
	b7 = g
	b8 = g
	b9 = g
	ca = g
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
m:
	dJ = m.G1
	if dJ == 2 {
		goto n
	}
	u = g
o:
	dQ = m.G1
	if dQ == 0 {
		goto p
	}
	Z = b7
	aN = b8
	S = b9
	c = ca
q:
	dT = m.G1
	if dT == 0 {
		goto r
	}
	aB = bu
	P = aN
s:
	dW = m.G1
	if dW == 0 {
		goto t
	}
	aO = R
	aP = aB
	aQ = at
	aR = Z
u:
	dZ = m.G1
	ce = 0
	if base.B2i32(dZ == ce)|base.B2i32(u == ce) != 0 {
		goto v
	}
w:
	d1 = m.G1
	if d1 == 0 {
		X = O
		Y = c
		goto b
	}
	aS = aO
	cf = aP
	cg = aQ
	ch = aR
x:
	d2 = m.G1
	if d2 == 0 {
		goto y
	}
	aT = aS
	aU = cf
	aV = cg
	aW = ch
z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(u == 1) != 0 {
		goto A
	}
B:
	d7 = m.G1
	if d7 == 0 {
		X = O
		Y = c
		goto b
	}
	bv = aT
	bw = aU
	bx = aV
	by = aW
C:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
E:
	eE = m.G1
	if eE == 0 {
		goto F
	}
	d = bv
	l = bw
	n = bx
	co = by
	bA = P
G:
	eF = m.G1
	if eF == 0 {
		goto H
	}
	cp = O
	cq = bA
	cr = au
	i = av
	j = aw
	p = ax
	q = ay
	r = az
	s = aA
I:
	ab = cp
	bC = co
	o = cq
	bD = S
	f = cr
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto J
	}
	ac = bC
	e = bD
K:
	eJ = m.G1
	if eJ == 0 {
		goto L
	}
	aX = ab
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aY = aX
	aC = ac
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	eP = m.G1
	if eP == 0 {
		goto R
	}
	ct = aY
	cu = aC
S:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	bE = ct
	aZ = cu
U:
	eR = m.G1
	if eR == 0 {
		goto V
	}
	a0 = bE
	aD = aZ
W:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
Y:
	eY = m.G1
	if eY == 0 {
		goto Z
	}
	bF = a0
	aE = aD
g:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
	a1 = bF
ab:
	e1 = m.G1
	if e1 == 0 {
		goto ac
	}
	a2 = a1
	aF = aE
ad:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(u == 5) != 0 {
		goto ae
	}
af:
	e6 = m.G1
	if e6 == 0 {
		goto ag
	}
	cx = a2
	ae = aF
ah:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	a5 = cx
	bI = ae
aj:
	fh = m.G1
	if fh == 0 {
		goto ak
	}
	a6 = bI
	a7 = e
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(u == 6) != 0 {
		goto am
	}
an:
	T = a5
	af = a6
	v = a7
	t = f
c:
	fm = m.G1
	if fm == 0 {
		goto ao
	}
	cF = T
	cG = af
	bM = v
	cH = t
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	cL = cF
	cM = cG
	cN = o
	cO = cH
ar:
	cP = cL
	bO = cM
	cQ = cN
	bP = bM
	bQ = cO
as:
	fr = m.G1
	if fr == 0 {
		goto at
	}
	bb = d
	bc = cP
	bR = l
	bS = n
	bd = cQ
au:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(u == 7) != 0 {
		goto av
	}
	bX = bc
aw:
	f5 = m.G1
	if f5 == 0 {
		X = bX
		Y = c
		goto b
	}
	ai = bb
	aj = bX
	ak = bR
	al = bS
	am = bO
	an = bd
	ao = bP
	ap = bQ
d:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(u == 8) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	V = ai
	bg = aj
	aK = ak
	aL = al
	bh = am
	bi = an
	bj = ao
	w = c
	aM = ap
	bk = i
	bl = j
	bm = p
	bn = q
	bo = r
	bp = s
e:
	gE = m.G1
	if gE == 0 {
		goto aA
	}
	bZ = V
	bq = bg
	b0 = aK
	b1 = bi
aB:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(u == 9) != 0 {
		goto aC
	}
	do = bq
aD:
	X = do
	Y = w
b:
	hk = m.G1
	if hk == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 60
	dt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = du
	O = dI
	bu = dv
	at = dw
	b7 = dx
	b8 = dy
	b9 = dz
	ca = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
	ay = dF
	az = dG
	aA = dH
	goto m
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = N
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = L
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 60
	m.StepsLeft = b
	return 0
n:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	u = dP
	goto o
p:
	dR = m.G0
	cb = dR - 32
	m.G0 = cb
	cc = *(*int32)(unsafe.Add(a, uint32(R+288)))
	dS = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	Z = base.B2i32(O == 0)
	aN = dS
	S = cc
	c = cb
	goto q
r:
	if Z != 0 {
		d = R
		l = bu
		n = at
		co = Z
		bA = aN
		goto G
	}
	if aN == 0 {
		X = O
		Y = c
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	aB = dV - 89
	P = cd
	goto s
t:
	switch aB {
	case 0:
		aS = R
		cf = aB
		cg = at
		ch = Z
		goto x
	default:
		bv = R
		bw = aB
		bx = at
		by = Z
		goto C
	case 8:
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aO = R + 276
	aP = R + 4
	aQ = dX
	aR = dY
	goto u
v:
	m.StepsLeft = b - 1
	Fn9114(m, aP, aO, aQ, aR, 200)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		x = aO
		y = O
		z = aP
		A = aQ
		B = aR
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 0
		goto a
	}
	goto w
y:
	d3 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aT = aS + 276
	aU = aS + 4
	aV = d3
	aW = d4
	goto z
A:
	m.StepsLeft = b - 1
	Fn9114(m, aU, aT, aV, aW, 174)
	a = m.M
	b = m.StepsLeft
	ci = 1
	d6 = m.G1
	if d6 == ci {
		x = aT
		y = O
		z = aU
		A = aV
		B = aW
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = ci
		goto a
	}
	goto B
D:
	cj = 0
	d9 = m.G1
	if d9 == 2 {
		goto aF
	}
	ck = cj
aG:
	eg = m.G1
	if eg == 2 {
		goto aH
	}
	cl = cj
aI:
	en = m.G1
	if en == 0 {
		goto aJ
	}
	bz = ck
aK:
	ep = m.G1
	cm = 0
	if base.B2i32(ep == cm)|base.B2i32(cl == cm) != 0 {
		goto aL
	}
aM:
	es = m.G1
	if es == 0 {
		goto aN
	}
aO:
	eD = m.G1
	if eD == 1 {
		x = bv
		y = O
		z = bw
		A = bx
		B = by
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 2
		goto a
	}
	goto E
aF:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	ck = ef
	goto aG
aP:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + cn
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bz
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + cn
	goto aO
aH:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cl = em
	goto aI
aJ:
	eo = m.G0
	aa = eo - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 15505
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16803942
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16979541
	bz = aa
	goto aK
aL:
	m.StepsLeft = b - 1
	eq = Fn9710(m, 18698112, 17008085, bz)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if bA != 0 {
		bB = 0
		cp = bB
		cq = bB
		cr = bB
		i = d + 276
		j = d + 4
		p = S + 16
		q = d + 172
		r = S + 24
		s = d + 288
		goto I
	}
	X = 0
	Y = c
	goto b
J:
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = *(*int32)(unsafe.Add(a, uint32(eH+o<<2)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	ac = eI - 89
	e = cs
	goto K
L:
	switch ac {
	case 0:
		a5 = ab
		bI = ac
		goto aj
	default:
		T = ab
		af = ac
		v = e
		t = f
		goto c
	case 8:
	}
	aX = base.B2i32(ab&1 == 0)
	goto M
N:
	if aX != 0 {
		ct = aX
		cu = ac
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aY = eM
	aC = eL
	goto O
P:
	m.StepsLeft = b - 1
	Fn9114(m, j, i, aY, aC, 199)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		x = d
		y = aY
		z = l
		A = n
		B = aC
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 3
		goto a
	}
	goto Q
R:
	T = 1
	af = aC
	v = e
	t = f
	goto c
T:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = cv
	aZ = cv
	goto U
V:
	cw = bE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ad == 0 {
		bF = ad
		aE = aZ
		goto g
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+30))))
	if eS != 0 {
		bF = ad
		aE = aZ
		goto g
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+28))))
	if eT&64 == 0 {
		cw = ad
		goto aQ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a0 = eV
	aD = eU
	goto W
X:
	m.StepsLeft = b - 1
	Fn9114(m, j, i, a0, aD, 201)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		x = d
		y = a0
		z = l
		A = n
		B = aD
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 4
		goto a
	}
	goto Y
Z:
	T = 0
	af = aD
	v = e
	t = f
	goto c
aa:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+28))))
	a1 = base.B2i32(e0&32 == 0)
	goto ab
ac:
	if a1 != 0 {
		cx = a1
		ae = aE
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a2 = e3
	aF = e2
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9114(m, j, i, a2, aF, 198)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		x = d
		y = a2
		z = l
		A = n
		B = aF
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 5
		goto a
	}
	goto af
ag:
	T = 0
	af = aF
	v = e
	t = f
	goto c
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e8 = base.B2i32(uint32(cy) < 2)
	if uint32(cy) < 2 {
		ai = d
		aj = e8
		ak = l
		al = n
		am = ae
		an = o
		ao = e
		ap = f
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = e + 8
	fa = *(*int32)(unsafe.Add(a, uint32(aG)))
	bG = e9 + fa
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fb != 95 {
		ai = d
		aj = bG
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+1))))
	if a3 == 48 {
		ai = d
		aj = a3
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	fc = base.B2i32(base.B2i32(uint32((a3-48)&255) < 10) == 0)
	if base.B2i32(uint32((a3-48)&255) < 10) == 0 {
		ai = d
		aj = fc
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	cz = 255
	bH = f & cz
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	fe = *(*int32)(unsafe.Add(a, uint32(aG)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fd+fe+1))))
	a4 = (ff - 48) & cz
	fg = base.B2i32(uint32(a4) < uint32(bH))
	if uint32(a4) < uint32(bH) {
		goto aR
	}
	cA = a4
aS:
	T = 0
	af = fg
	v = a4
	t = cA
	goto c
aR:
	cA = bH
	goto aS
ak:
	if f&255 == 0 {
		cF = a5
		cG = bI
		bM = e
		cH = f
		goto ap
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a6 = fi
	a7 = fj
	goto al
am:
	m.StepsLeft = b - 1
	Fn9114(m, j, i, a6, a7, 173)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		x = d
		y = a5
		z = l
		A = n
		B = a6
		C = o
		D = a7
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 6
		goto a
	}
	goto an
ao:
	ag = o + 1
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = base.B2i32(uint32(ag) < uint32(cB))
	if uint32(ag) < uint32(cB) {
		ab = T
		bC = a8
		o = ag
		bD = v
		f = t
		goto f
	}
	if t&255 != 0 {
		goto aT
	}
	cE = T & 1
	if cE != 0 {
		cP = cE
		bO = a8
		cQ = ag
		bP = v
		bQ = t
		goto as
	}
	X = 0
	Y = c
	goto b
aT:
	fn = *(*int32)(unsafe.Add(a, uint32(d+288)))
	bJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if bJ == 0 {
		V = d
		bg = bJ
		aK = l
		aL = n
		bh = a8
		bi = ag
		bj = v
		w = c
		aM = t
		bk = i
		bl = j
		bm = p
		bn = q
		bo = r
		bp = s
		goto e
	}
	aH = bJ
	cC = a8
	cD = ag
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aH+30))))
	if fo == 1 {
		V = d
		bg = aH
		aK = l
		aL = n
		bh = cC
		bi = cD
		bj = v
		w = c
		aM = t
		bk = i
		bl = j
		bm = p
		bn = q
		bo = r
		bp = s
		goto e
	}
	a9 = aH + 28
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bK = fp | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bL != 0 {
		aH = bL
		cC = bK
		cD = a9
		goto aU
	}
	V = d
	bg = bL
	aK = l
	aL = n
	bh = bK
	bi = a9
	bj = v
	w = c
	aM = t
	bk = i
	bl = j
	bm = p
	bn = q
	bo = r
	bp = s
	goto e
aq:
	bN = 1
	cI = 0
	ba = o + bN
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = base.B2i32(uint32(ba) < uint32(cJ))
	if uint32(ba) < uint32(cJ) {
		ab = bN
		bC = cK
		o = ba
		bD = bM
		f = cI
		goto f
	}
	cL = bN
	cM = cK
	cN = ba
	cO = cI
	goto ar
at:
	cR = d + 28
	fs = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fs + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = 8
	cU = *(*int32)(unsafe.Add(a, uint32(n+cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cU - cV
	ft = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cW = cV - ft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cW
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	hu = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hu
	bb = c + cT
	bc = cS
	bR = cW
	bS = cU
	bd = fu
	goto au
av:
	fw = m.G1
	if fw == 2 {
		goto aV
	}
	be = bd
	cX = g
	bT = bc
	bU = bb
	bV = g
aW:
	fG = m.G1
	if fG == 2 {
		goto aX
	}
	cY = g
aY:
	fN = m.G1
	if fN == 0 {
		goto aZ
	}
	U = cX
	c0 = g
a0:
	fO = m.G1
	if fO == 0 {
		goto a1
	}
a2:
	fQ = m.G1
	c3 = 0
	if base.B2i32(fQ == c3)|base.B2i32(cY == c3) != 0 {
		goto a3
	}
	c4 = U
a4:
	ah = c4
a5:
	fT = m.G1
	if fT == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f4 = m.G1
	if f4 == 1 {
		x = bb
		y = bc
		z = bR
		A = bS
		B = bO
		C = bd
		D = bP
		E = c
		F = bQ
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 7
		goto a
	}
	bX = c5
	goto aw
aV:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	be = fB
	cX = fE
	bT = fF
	bU = fD
	bV = fC
	goto aW
a7:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = U
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	c5 = 0
	goto h
aX:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cY = fM
	goto aY
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(be)))
	U = cZ
	c0 = base.B2i32(cZ == 0)
	goto a0
a1:
	if c0 != 0 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(U+8)))
	c1 = fP - bW
	c2 = U + bW
	bf = (-12 - c2) & 3
	if uint32(c1) < uint32(bf) {
		goto i
	}
	if !(uint32(c1-bf) < 16) {
		*(*int32)(unsafe.Add(a, uint32(U+8))) = bf + bW + 16
		ah = bf + (c2 + 12)
		goto a5
	}
i:
	goto a2
a3:
	m.StepsLeft = b - 1
	fR = Fn9069(m, be, 16, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto a7
	}
	c4 = fR
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bT
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(bV)
	fU = 90
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(fU)
	hv = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hv
	c5 = ah
	goto h
ax:
	c6 = 0
	f7 = m.G1
	if f7 == 2 {
		goto a8
	}
	c7 = c6
a9:
	ge = m.G1
	if ge == 2 {
		goto ba
	}
	c8 = c6
bb:
	gl = m.G1
	if gl == 0 {
		goto bc
	}
	bY = c7
bd:
	gn = m.G1
	c9 = 0
	if base.B2i32(gn == c9)|base.B2i32(c8 == c9) != 0 {
		goto be
	}
bf:
	gr = m.G1
	if gr == 0 {
		goto bg
	}
bh:
	gC = m.G1
	if gC == 1 {
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = ao
		E = c
		F = ap
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 8
		goto a
	}
	goto ay
a8:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	c7 = gd
	goto a9
bi:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + da
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = bY
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + da
	goto bh
ba:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	c8 = gk
	goto bb
bc:
	gm = m.G0
	aq = gm - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 15536
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16803942
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aq))) = 16968522
	bY = aq
	goto bd
be:
	m.StepsLeft = b - 1
	gp = Fn9710(m, 18698112, 17008085, bY)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	db = V + 28
	gF = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = gF + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	gG = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gG - dd
	gH = *(*int32)(unsafe.Add(a, uint32(V+172)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = dd - gH
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	hw = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hw
	bZ = w + 16
	bq = dc
	b0 = aM & 255
	b1 = gI
	goto aB
aC:
	br = 0
	gK = m.G1
	if gK == 2 {
		goto bj
	}
	bs = b1
	de = br
	b2 = b0
	b3 = bq
	b4 = bZ
	b5 = br
bk:
	gV = m.G1
	if gV == 2 {
		goto bl
	}
	df = br
bm:
	g2 = m.G1
	if g2 == 0 {
		goto bn
	}
	W = de
	dh = br
bo:
	g3 = m.G1
	if g3 == 0 {
		goto bp
	}
bq:
	g5 = m.G1
	dk = 0
	if base.B2i32(g5 == dk)|base.B2i32(df == dk) != 0 {
		goto br
	}
	dl = W
bs:
	Q = dl
bt:
	g8 = m.G1
	if g8 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hj = m.G1
	if hj == 1 {
		x = bZ
		y = bq
		z = b0
		A = aL
		B = bh
		C = b1
		D = bj
		E = w
		F = aM
		G = bk
		H = bl
		I = bm
		J = bn
		K = bo
		L = bp
		N = 9
		goto a
	}
	do = dn
	goto aD
bj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(ar)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bs = gP
	de = gT
	b2 = gS
	b3 = gU
	b4 = gR
	b5 = gQ
	goto bk
bv:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = W
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 24
	dn = 0
	goto j
bl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	df = g1
	goto bm
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(bs)))
	W = dg
	dh = base.B2i32(dg == 0)
	goto bo
bp:
	if dh != 0 {
		goto k
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	di = g4 - b6
	dj = W + b6
	bt = (-12 - dj) & 3
	if uint32(di) < uint32(bt) {
		goto k
	}
	if !(uint32(di-bt) < 20) {
		*(*int32)(unsafe.Add(a, uint32(W+8))) = bt + b6 + 20
		Q = bt + (dj + 12)
		goto bt
	}
k:
	goto bq
br:
	m.StepsLeft = b - 1
	g6 = Fn9069(m, bs, 20, 4)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto bv
	}
	dl = g6
	goto bs
bu:
	dm = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+17)) = uint16(dm)
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b3
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(b5)
	g9 = 111
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(g9)
	*(*uint8)(unsafe.Add(a, uint32(Q)+19)) = uint8(dm)
	hx = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = hx
	dn = Q
	goto j
aE:
	m.G0 = Y + 32
	m.StepsLeft = b
	return X
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, eO, eP, eQ, eR, eS, g, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, b, h, cK, n, a3, an, ao, cL, o, p, e3, e4, e5, e6, e7 int32
	var e8, e9, r, fa, fb, cM, a4, ap, fc, cN, cO, bV, bW, fd, cP, fe int32
	var aC, a5, ff, cQ, fg, fh, cR, fi, fj, cS, cT, W, fk, fl, a6, cU int32
	var fm, bX, a7, fn, cV, cW, fo, bY, a8, a9, fp, fq, cX, fr, bZ, fs int32
	var cY, cZ, c0, ft, c1, ae, b0, k, fu, c2, ba, D, fv, fw, c3, fx int32
	var aD, bb, fy, c4, fz, fA, fB, fC, c5, c6, bc, fD, aq, fE, c7, fF int32
	var bd, aE, fG, c8, fH, fI, fJ, fK, c9, da, be, fL, b1, db, fM, dc int32
	var fN, fO, fP, bf, bg, fQ, aF, aG, bh, fR, bi, dd, fS, fT, fU, fV int32
	var fW, ar, as, b2, aH, fX, fY, de, bj, b3, fZ, df, dg, bk, bl, dh int32
	var f0, di, f1, aI, bm, f2, dj, f3, f4, f5, f6, dk, b4, b5, f7, bn int32
	var b6, dl, dm, dn, do, b7, dp, f8, dq, dr, aJ, aK, f9, ga, ds, dt int32
	var du, b8, gb, dv, gc, bo, aL, gd, dw, ge, gf, gg, gh, dx, dy, at int32
	var gi, b9, dz, ca, dA, dB, dC, cb, gj, cc, cd, ce, cf, cg, ch, gk int32
	var d, X, bp, aM, af, e, gl, ci, gm, bq, dD, cj, dE, gn, dF, dG int32
	var dH, T, dI, br, bs, dJ, ck, gp, dK, gq, aN, bt, gr, dL, gs, gt int32
	var gu, gv, dM, dN, au, gw, bu, dO, cl, cm, dP, dQ, bv, bw, ag, ac int32
	var gx, dR, dS, dT, cn, bx, gy, dU, gz, aO, by, gA, dV, gB, gC, gD int32
	var gE, dW, dX, av, gF, bz, dY, co, cp, gG, dZ, d0, d1, d2, ah, ai int32
	var gH, d3, d4, bA, bB, d5, gI, d6, gJ, aP, bC, gK, d7, gL, gM, gN int32
	var gO, d8, d9, aQ, gP, cq, cr, cs, bD, ct, aj, gQ, cu, ea, aR, gR int32
	var gS, eb, gT, aS, bE, gU, ec, gV, gW, gX, gY, ed, ee, aT, gZ, aU int32
	var g0, ef, eg, eh, f, q, s, t, u, i, v, w, g1, ei, g2, ej int32
	var ek, cv, g3, el, g4, aV, em, g5, g6, g7, g8, g9, en, cw, ha, eo int32
	var hb, hc, ep, eq, aW, hd, he, hf, E, F, G, H, I, J, K, L int32
	var N, hg, hh, hi, hj, hk, hl, j, hm, hn, ho int32
	var bF, hp, hq, hr, hs, ht, U, O, x, y, z, bG, hu, er, hv, bH int64
	var es, bI, et, eu, cx, aX, aY, bJ, ak, bK, cy, bL, cz, cA, cB, cC int64
	var cD, cE, cF, cG, aw, V, Y, Z, aZ, cH, bM, ev, ax, al, bN, ew int64
	var am, a0, cI, cJ, bO, bP, bQ, ex, ey, aa, a1, ez, eA, bR, bS, a2 int64
	var ay, az, eB, aA, eC, eD, bT, eE, eF, eG, eH, eI, bU, eJ, eK, l int64
	var A, B, C, eL, aB, hw, eM, eN, ad, P, Q, R, S int64
	ab = 0
	bF = 0
	eO = m.G1
	if eO == 2 {
		goto m
	}
	b = l0
	h = l1
	U = l2
	cK = ab
	n = 1
	a3 = ab
	an = ab
	ao = ab
	cL = ab
	o = ab
	p = ab
	O = bF
	x = bF
	y = bF
	z = bF
n:
	e3 = m.G1
	if e3 == 2 {
		goto o
	}
	r = ab
p:
	fa = m.G1
	if fa == 0 {
		goto q
	}
	a4 = cK
	ap = cL
r:
	fc = m.G1
	if fc == 0 {
		goto s
	}
	cO = a4
t:
	bV = cO
	bW = a3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fd = m.G1
	if fd == 0 {
		goto u
	}
	aC = bV
	a5 = bW
v:
	ff = m.G1
	if ff|a5 == 0 {
		goto w
	}
	fh = m.G1
	cR = 0
	if base.B2i32(fh == cR)|base.B2i32(r == cR) != 0 {
		goto x
	}
	cS = aC
y:
	cT = a5
	W = cS
z:
	fk = m.G1
	if fk == 0 {
		goto A
	}
	cU = cT
B:
	fm = m.G1
	if fm == 0 {
		goto C
	}
	bY = W
	a8 = cU
	a9 = ao
D:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
	bZ = bY
F:
	fs = m.G1
	if fs == 0 {
		ae = bZ
		b0 = a8
		k = a9
		goto g
	}
	cY = bZ
	cZ = a8
	c0 = a9
G:
	ft = m.G1
	if ft != 0 {
		goto H
	}
	c1 = 0
I:
	ae = cY
	b0 = cZ
	k = c1
g:
	fu = m.G1
	if fu == 0 {
		goto J
	}
	ba = b0
	D = an
K:
	fv = m.G1
	if fv == 0 {
		goto L
	}
	aD = ae
	bb = ba
M:
	fy = m.G1
	if fy|bb == 0 {
		goto N
	}
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
	c5 = aD
P:
	c6 = bb
	bc = c5
Q:
	fD = m.G1
	if fD != 0 {
		goto R
	}
	aq = base.B2i32(bc&-33 != 88)
S:
	fE = m.G1
	if fE == 0 {
		goto T
	}
	bd = h
	aE = bc
U:
	fG = m.G1
	if fG|bd == 0 {
		goto V
	}
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(r == 3) != 0 {
		goto W
	}
	c9 = aE
X:
	da = bd
	be = c9
Y:
	fL = m.G1
	if fL == 0 {
		goto Z
	}
	bf = da
	bg = be
aa:
	fQ = m.G1
	if fQ == 0 {
		goto ab
	}
	aF = bf
	aG = bg
	bh = aq
h:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	ar = aF
	as = aG
	b2 = n
	aH = bh
i:
	fX = m.G1
	if fX == 0 {
		goto ad
	}
	bj = ar
	b3 = b2
	bH = O
ae:
	fZ = m.G1
	if fZ == 0 {
		goto af
	}
	df = as
ag:
	dg = bj
	bk = df
	bl = b3
	dh = aH
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f0 = m.G1
	if f0 == 0 {
		goto ai
	}
	aI = dg
	bm = dh
aj:
	f2 = m.G1
	if f2|bm == 0 {
		goto ak
	}
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(r == 4) != 0 {
		goto al
	}
	dk = aI
am:
	b4 = bm
	b5 = dk
an:
	f7 = m.G1
	if f7 == 0 {
		goto ao
	}
	do = b5
	b7 = bk
	dp = bl
ap:
	f8 = m.G1
	if f8 != 0 {
		goto aq
	}
	es = base.I64_extend_i32_u(b7)
ar:
	dq = do
	dr = b7
	aJ = dp
	aK = b4
	bI = es
as:
	f9 = m.G1
	if f9 == 0 {
		goto at
	}
	ds = dq
	et = x
	eu = y
au:
	dt = ds
	du = dr
	b8 = aJ
	cx = bI
	aX = et
	aY = eu
	bJ = z
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gb = m.G1
	if gb == 0 {
		goto aw
	}
	bo = dt
	aL = du
ax:
	gd = m.G1
	if gd|bo == 0 {
		goto ay
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(r == 5) != 0 {
		goto az
	}
	dx = aL
aA:
	dy = bo
	at = dx
aB:
	gi = m.G1
	if gi == 0 {
		goto aC
	}
	dC = dy
	cb = b8
	cz = cx
	cA = aX
	cB = aY
	cC = bJ
aD:
	gj = m.G1
	if gj == 0 {
		goto aE
	}
	cc = dC
	cd = at
	ce = cb
	cf = aK
	cg = D
	ch = k
	cD = cz
	cE = cA
	cF = cB
	cG = cC
j:
	gk = m.G1
	if gk == 0 {
		goto aF
	}
	d = cc
	X = cd
	bp = ce
	aM = cf
	af = cg
	e = ch
	aw = cD
	V = cE
	Y = cF
	Z = cG
d:
	gl = m.G1
	if gl != 0 {
		goto aG
	}
	ci = base.B2i32((d-1)&d == 0)
aH:
	gm = m.G1
	if gm == 0 {
		goto aI
	}
	dF = X
	dG = ci
	dH = aM
	T = o
aJ:
	dI = dF
	br = dG
	bs = dH
	dJ = af
	ck = p
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gp = m.G1
	if gp == 0 {
		goto aL
	}
	aN = dI
	bt = dJ
aM:
	gr = m.G1
	if gr|bt == 0 {
		goto aN
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(r == 6) != 0 {
		goto aO
	}
	dM = aN
aP:
	dN = bt
	au = dM
aQ:
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	bv = br
	bw = bs
	ag = dN
	ac = ck
aS:
	gx = m.G1
	if gx == 0 {
		goto aT
	}
	dS = bw
	ev = aw
	ax = Y
	al = Z
aU:
	dT = au
	cn = bv
	bx = dS
	bN = ev
	ew = V
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gy = m.G1
	if gy == 0 {
		goto aW
	}
	aO = dT
	by = cn
	am = ew
aX:
	gA = m.G1
	if gA|by == 0 {
		goto aY
	}
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(r == 7) != 0 {
		goto aZ
	}
	dW = aO
a0:
	dX = by
	av = dW
a1:
	gF = m.G1
	if gF == 0 {
		goto a2
	}
	co = dX
	cp = bx
	cI = bN
a3:
	gG = m.G1
	if gG == 0 {
		f = d
		q = av
		s = co
		t = cp
		u = ag
		i = e
		v = T
		w = ac
		l = cI
		A = am
		B = ax
		C = al
		goto a
	}
	dZ = av
	d0 = co
	d1 = cp
	d2 = ag
	ah = T
	ai = ac
	cJ = cI
	bO = am
	bP = ax
	bQ = al
a4:
	gH = m.G1
	if gH != 0 {
		goto a5
	}
	d3 = 0
a6:
	d4 = dZ
	bA = d3
	bB = d1
	d5 = d2
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gI = m.G1
	if gI == 0 {
		goto a8
	}
	aP = d4
	bC = d5
a9:
	gK = m.G1
	if gK|bC == 0 {
		goto ba
	}
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(r == 8) != 0 {
		goto bb
	}
	d8 = aP
bc:
	d9 = bC
	aQ = d8
bd:
	gP = m.G1
	if gP == 0 {
		goto be
	}
	bD = bA
	ct = bB
	aj = d9
bf:
	gQ = m.G1
	if gQ == 0 {
		goto bg
	}
	ey = cJ
	aa = bO
bh:
	cu = aQ
	ea = bD
	aR = ct
	a1 = ey
	ez = bP
	eA = bQ
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gR = m.G1
	if gR == 0 {
		goto bj
	}
	aS = cu
	bE = ea
	a2 = ez
	ay = eA
bk:
	gU = m.G1
	if gU|bE == 0 {
		goto bl
	}
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(r == 9) != 0 {
		goto bm
	}
	ed = aS
bn:
	ee = bE
	aT = ed
bo:
	gZ = m.G1
	if gZ == 0 {
		goto bp
	}
	eg = ee
	eh = aR
	eJ = a1
	eK = a2
bq:
	f = d
	q = aT
	s = eg
	t = eh
	u = aj
	i = e
	v = ah
	w = ai
	l = eJ
	A = aa
	B = eK
	C = ay
a:
	g1 = m.G1
	if g1 == 0 {
		goto br
	}
	ej = s
bs:
	ek = q
	cv = ej
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g3 = m.G1
	if g3 != 0 {
		goto bu
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = el
	em = base.B2i32(el == g4)
bv:
	g5 = m.G1
	if em|g5 == 0 {
		goto bw
	}
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(r == 10) != 0 {
		goto bx
	}
	en = aV
by:
	cw = en
bz:
	ha = m.G1
	if ha == 0 {
		goto bA
	}
bB:
	hc = m.G1
	if hc == 0 {
		goto bC
	}
	eq = i
	eL = l
bD:
	aW = eq
	aB = eL
e:
	hd = m.G1
	if hd == 0 {
		goto bE
	}
	eN = U
bF:
	ad = eN
c:
	hf = m.G1
	if hf == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 80
	eS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	hq = *(*int64)(unsafe.Add(a, uint32(g)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+36))
	hr = *(*int64)(unsafe.Add(a, uint32(g)+40))
	hs = *(*int64)(unsafe.Add(a, uint32(g)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ht = *(*int64)(unsafe.Add(a, uint32(g)+60))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = eT
	h = e2
	U = hp
	cK = eV
	n = eU
	a3 = eW
	an = eX
	ao = eY
	cL = eZ
	o = e0
	p = e1
	O = hq
	x = hr
	y = hs
	z = ht
	goto n
b:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = N
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = L
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 80
	m.StepsLeft = c
	return 0
o:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	r = e9
	goto p
q:
	fb = m.G0
	cM = fb - 16
	m.G0 = cM
	a4 = base.B2i32(36 < uint32(h))
	ap = cM
	goto r
s:
	if a4 != 0 {
		cc = h
		cd = a4
		ce = n
		cf = a3
		cg = an
		ch = ao
		cD = O
		cE = x
		cF = y
		cG = z
		goto j
	}
	cN = base.B2i32(h == 1)
	if h == 1 {
		cc = h
		cd = cN
		ce = n
		cf = a3
		cg = an
		ch = ao
		cD = O
		cE = x
		cF = y
		cG = z
		goto j
	}
	cO = cN
	goto t
u:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = cP
	a5 = base.B2i32(cP == fe)
	goto v
w:
	cQ = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cT = cQ
	W = fg
	goto z
x:
	m.StepsLeft = c - 1
	fi = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		E = h
		F = aC
		G = n
		H = a5
		I = an
		J = ao
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 0
		goto b
	}
	cS = fi
	goto y
A:
	fl = base.B2i32(uint32(W-9) < 5)
	if uint32(W-9) < 5 {
		bV = W
		bW = fl
		goto f
	}
	a6 = W - 32
	switch a6 {
	case 0:
		bV = W
		bW = a6
		goto f
	default:
		cY = W
		cZ = a6
		c0 = ao
		goto G
	case 11, 13:
	}
	cU = a6
	goto B
C:
	if W == 45 {
		goto bH
	}
	bX = 0
bI:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = base.B2i32(a7 == fn)
	if cV == 0 {
		goto bJ
	}
	bY = a7
	a8 = cV
	a9 = bX
	goto D
bH:
	bX = -1
	goto bI
bJ:
	cW = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ae = fo
	b0 = cW
	k = bX
	goto g
E:
	m.StepsLeft = c - 1
	fq = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	cX = 1
	fr = m.G1
	if fr == cX {
		E = h
		F = bY
		G = n
		H = a8
		I = an
		J = a9
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = cX
		goto b
	}
	bZ = fq
	goto F
H:
	c1 = c0
	goto I
J:
	c2 = base.B2i32(h != 16)
	ba = c2 & base.B2i32(h != 0)
	D = c2
	goto K
L:
	if ba != 0 {
		aF = h
		aG = ae
		bh = ba
		goto h
	}
	fw = base.B2i32(ae != 48)
	if ae != 48 {
		aF = h
		aG = ae
		bh = fw
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = c3
	bb = base.B2i32(c3 == fx)
	goto M
N:
	c4 = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	c6 = c4
	bc = fz
	goto Q
O:
	m.StepsLeft = c - 1
	fB = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		E = h
		F = aD
		G = n
		H = bb
		I = D
		J = k
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 2
		goto b
	}
	c5 = fB
	goto P
R:
	aq = c6
	goto S
T:
	if aq != 0 {
		bf = h
		bg = bc
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bd = base.B2i32(c7 == fF)
	aE = c7
	goto U
V:
	c8 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	da = c8
	be = fH
	goto Y
W:
	m.StepsLeft = c - 1
	fJ = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		E = bd
		F = aE
		G = n
		H = aq
		I = D
		J = k
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 3
		goto b
	}
	c9 = fJ
	goto X
Z:
	b1 = 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[85]))))
	fM = base.B2i32(uint32(db) < uint32(b1))
	if uint32(db) < uint32(b1) {
		d = b1
		X = be
		bp = n
		aM = fM
		af = D
		e = k
		aw = O
		V = x
		Y = y
		Z = z
		goto d
	}
	bG = 0
	hu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if bG <= hu {
		goto bK
	}
	if n != 0 {
		ad = bG
		goto c
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(fN - fO)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fP
	ad = bG
	goto c
bK:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc - 1
	if n == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc - 2
	ad = bG
	goto c
ab:
	if bf != 0 {
		ar = bf
		as = bg
		b2 = n
		aH = aq
		goto i
	}
	d = 8
	X = bg
	bp = n
	aM = aq
	af = D
	e = k
	aw = O
	V = x
	Y = y
	Z = z
	goto d
ac:
	if aF != 0 {
		goto bM
	}
	bi = 10
bN:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[85]))))
	fS = base.B2i32(uint32(dd) < uint32(bi))
	if uint32(dd) < uint32(bi) {
		ar = bi
		as = aG
		b2 = fS
		aH = bh
		goto i
	}
	er = 0
	hv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if er <= hv {
		goto bO
	}
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(fU - fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	ad = er
	goto c
bM:
	bi = aF
	goto bN
bO:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT - 1
	goto bP
ad:
	fY = base.B2i32(ar != 10)
	if ar != 10 {
		d = ar
		X = as
		bp = fY
		aM = aH
		af = D
		e = k
		aw = O
		V = x
		Y = y
		Z = z
		goto d
	}
	de = as - 48
	bj = base.B2i32(9 < uint32(de))
	b3 = de
	bH = 0
	goto ae
af:
	if bj != 0 {
		dq = bj
		dr = as
		aJ = b3
		aK = aH
		bI = bH
		goto as
	}
	df = 0
	goto ag
ai:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = di
	bm = base.B2i32(di == f1)
	goto aj
ak:
	dj = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b4 = dj
	b5 = f3
	goto an
al:
	m.StepsLeft = c - 1
	f5 = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		E = aI
		F = bk
		G = bl
		H = bm
		I = D
		J = k
		K = o
		L = p
		P = bH
		Q = x
		R = y
		S = z
		N = 4
		goto b
	}
	dk = f5
	goto am
ao:
	bn = bk*10 + bl
	b6 = b5 - 48
	dl = base.B2i32(9 < uint32(b6))
	if dl == 0 {
		goto bQ
	}
	dn = dl
bR:
	do = dn
	b7 = bn
	dp = b6
	goto ap
bQ:
	dm = base.B2i32(uint32(bn) < 429496729)
	if uint32(bn) < 429496729 {
		dg = dm
		bk = bn
		bl = b6
		dh = b4
		goto ah
	}
	dn = dm
	goto bR
aq:
	es = bH
	goto ar
at:
	ga = base.B2i32(9 < uint32(aJ))
	if 9 < uint32(aJ) {
		aW = k
		aB = bI
		goto e
	}
	ds = ga
	et = bI * 10
	eu = base.I64_extend_i32_u(aJ)
	goto au
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = base.B2i32(dv == gc)
	aL = dv
	goto ax
ay:
	dw = aL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dy = dw
	at = ge
	goto aB
az:
	m.StepsLeft = c - 1
	gg = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		E = bo
		F = aL
		G = b8
		H = aK
		I = D
		J = k
		K = o
		L = p
		P = cx
		Q = aX
		R = aY
		S = bJ
		N = 5
		goto b
	}
	dx = gg
	goto aA
aC:
	ak = aX + aY
	b9 = at - 48
	dz = base.B2i32(9 < uint32(b9))
	if dz == 0 {
		goto bS
	}
	dA = dz
bT:
	if 9 < uint32(b9) {
		aW = k
		aB = ak
		goto e
	}
	f = 10
	q = at
	s = dA
	t = aK
	u = D
	i = k
	v = o
	w = p
	l = ak
	A = aX
	B = aY
	C = bJ
	goto a
bU:
	bK = ak * 10
	cy = base.I64_extend_i32_u(b9)
	bL = cy ^ -1
	dB = base.B2i32(uint64(bK) <= uint64(bL))
	if uint64(bK) <= uint64(bL) {
		dt = dB
		du = at
		b8 = ca
		cx = ak
		aX = bK
		aY = cy
		bJ = bL
		goto av
	}
	dC = dB
	cb = ca
	cz = ak
	cA = bK
	cB = cy
	cC = bL
	goto aD
bS:
	ca = base.B2i32(uint64(ak) < 1844674407370955162)
	if uint64(ak) < 1844674407370955162 {
		goto bU
	}
	dA = ca
	goto bT
aE:
	f = 10
	q = at
	s = cb
	t = aK
	u = D
	i = k
	v = o
	w = p
	l = cz
	A = cA
	B = cB
	C = cC
	goto a
aF:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	ad = 0
	goto c
aG:
	ci = bp
	goto aH
aI:
	if ci == 0 {
		goto bV
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[85]))))
	if uint32(d) <= uint32(cj) {
		goto bW
	}
	dE = int32(uint32(d*23)>>5) & 7
	gn = int32(*(*int8)(unsafe.Add(a, uint32(dE)+uint32(_consts[86]))))
	dF = dE
	dG = cj
	dH = 0
	T = gn
	goto aJ
bV:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[85]))))
	dD = base.B2i32(uint32(bq) < uint32(d))
	if uint32(bq) < uint32(d) {
		dZ = X
		d0 = dD
		d1 = bq
		d2 = af
		ah = o
		ai = p
		cJ = aw
		bO = V
		bP = Y
		bQ = Z
		goto a4
	}
	f = d
	q = X
	s = dD
	t = bq
	u = af
	i = e
	v = o
	w = p
	l = 0
	A = V
	B = Y
	C = Z
	goto a
bW:
	f = d
	q = X
	s = cj
	t = aM
	u = af
	i = e
	v = o
	w = p
	l = 0
	A = V
	B = Y
	C = Z
	goto a
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = dK
	bt = base.B2i32(dK == gq)
	goto aM
aN:
	dL = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dN = dL
	au = gs
	goto aQ
aO:
	m.StepsLeft = c - 1
	gu = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		E = d
		F = aN
		G = br
		H = bs
		I = bt
		J = e
		K = T
		L = ck
		P = aw
		Q = V
		R = Y
		S = Z
		N = 6
		goto b
	}
	dM = gu
	goto aP
aR:
	bu = bs << (uint(T) % 32)
	dO = int32(int64(bu) | int64(br))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[85]))))
	cm = base.B2i32(uint32(d) <= uint32(cl))
	if cm == 0 {
		goto bX
	}
	dQ = bu
bY:
	bv = cl
	bw = dO
	ag = dQ
	ac = cm
	goto aS
bX:
	dP = base.B2i32(uint32(bu) < 134217728)
	if uint32(bu) < 134217728 {
		dI = au
		br = cl
		bs = dO
		dJ = dP
		ck = cm
		goto aK
	}
	dQ = dP
	goto bY
aT:
	aZ = base.I64_extend_i32_u(bw)
	if ac != 0 {
		f = d
		q = au
		s = bv
		t = bw
		u = ag
		i = e
		v = T
		w = ac
		l = aZ
		A = V
		B = Y
		C = Z
		goto a
	}
	cH = base.I64_extend_i32_u(T)
	bM = int64(base.Ui64(int64(-1)) >> (uint(cH) % 64))
	dR = base.B2i32(uint64(bM) < uint64(aZ))
	if uint64(bM) < uint64(aZ) {
		f = d
		q = au
		s = bv
		t = dR
		u = ag
		i = e
		v = T
		w = ac
		l = aZ
		A = V
		B = cH
		C = bM
		goto a
	}
	dS = dR
	ev = aZ
	ax = cH
	al = bM
	goto aU
aW:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = dU
	by = base.B2i32(dU == gz)
	am = base.I64_extend_i32_u(cn) & 255
	goto aX
aY:
	dV = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dX = dV
	av = gB
	goto a1
aZ:
	m.StepsLeft = c - 1
	gD = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		E = d
		F = aO
		G = by
		H = bx
		I = ag
		J = e
		K = T
		L = ac
		P = bN
		Q = am
		R = ax
		S = al
		N = 7
		goto b
	}
	dW = gD
	goto a0
a2:
	a0 = am | bN<<(uint(ax)%64)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[85]))))
	if uint32(d) <= uint32(bz) {
		f = d
		q = av
		s = bz
		t = bx
		u = ag
		i = e
		v = T
		w = ac
		l = a0
		A = am
		B = ax
		C = al
		goto a
	}
	dY = base.B2i32(uint64(a0) <= uint64(al))
	if uint64(a0) <= uint64(al) {
		dT = av
		cn = bz
		bx = dY
		bN = a0
		ew = am
		goto aV
	}
	co = bz
	cp = dY
	cI = a0
	goto a3
a5:
	d3 = d0
	goto a6
a8:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = d6
	bC = base.B2i32(d6 == gJ)
	goto a9
ba:
	d7 = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	d9 = d7
	aQ = gL
	goto bd
bb:
	m.StepsLeft = c - 1
	gN = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		E = d
		F = aP
		G = bA
		H = bB
		I = bC
		J = e
		K = ah
		L = ai
		P = cJ
		Q = bO
		R = bP
		S = bQ
		N = 8
		goto b
	}
	d8 = gN
	goto bc
be:
	cq = bB + d*bA
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85]))))
	cs = base.B2i32(uint32(d) <= uint32(cr))
	if base.B2i32(cs == 0)&base.B2i32(uint32(cq) < 119304647) != 0 {
		d4 = aQ
		bA = cq
		bB = cr
		d5 = cs
		goto a7
	}
	bD = cq
	ct = cr
	aj = cs
	goto bf
bg:
	ex = base.I64_extend_i32_u(bD)
	if aj != 0 {
		f = d
		q = aQ
		s = bD
		t = ct
		u = aj
		i = e
		v = ah
		w = ai
		l = ex
		A = bO
		B = bP
		C = bQ
		goto a
	}
	ey = ex
	aa = base.I64_extend_i32_u(d)
	goto bh
bj:
	bR = a1 * aa
	bS = base.I64_extend_i32_u(aR) & 255
	gS = base.B2i32(uint64(bS^-1) < uint64(bR))
	if uint64(bS^-1) < uint64(bR) {
		f = d
		q = cu
		s = gS
		t = aR
		u = aj
		i = e
		v = ah
		w = ai
		l = a1
		A = aa
		B = bR
		C = bS
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aS = eb
	bE = base.B2i32(eb == gT)
	a2 = bR
	ay = bS
	goto bk
bl:
	ec = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ee = ec
	aT = gV
	goto bo
bm:
	m.StepsLeft = c - 1
	gX = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		E = d
		F = aS
		G = bE
		H = aR
		I = aj
		J = e
		K = ah
		L = ai
		P = a1
		Q = aa
		R = a2
		S = ay
		N = 9
		goto b
	}
	ed = gX
	goto bn
bp:
	az = a2 + ay
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[85]))))
	g0 = base.B2i32(uint32(d) <= uint32(aU))
	if uint32(d) <= uint32(aU) {
		f = d
		q = aT
		s = g0
		t = aU
		u = aj
		i = e
		v = ah
		w = ai
		l = az
		A = aa
		B = a2
		C = ay
		goto a
	}
	eB = 0
	aA = 32
	eC = int64(uint64(az) >> (uint(aA) % 64))
	eD = int64(uint64(aa) >> (uint(aA) % 64))
	bT = 4294967295
	eE = az & bT
	eF = aa & bT
	eG = eE * eF
	eH = int64(uint64(eG)>>(uint(aA)%64)) + eE*eD
	eI = eF*eC + eH&bT
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aa*eB + eB*az + eC*eD + int64(uint64(eH)>>(uint(aA)%64)) + int64(uint64(eI)>>(uint(aA)%64))
	*(*int64)(unsafe.Add(a, uint32(ap))) = eG&bT | eI<<(uint(aA)%64)
	bU = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	ef = base.B2i32(bU == 0)
	if bU == 0 {
		cu = aT
		ea = ef
		aR = aU
		a1 = az
		ez = bU
		eA = ay
		goto bi
	}
	eg = ef
	eh = aU
	eJ = az
	eK = bU
	goto bq
br:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))))
	g2 = base.B2i32(uint32(f) <= uint32(ei))
	if uint32(f) <= uint32(ei) {
		aW = i
		aB = l
		goto e
	}
	ej = g2
	goto bs
bu:
	aV = ek
	em = cv
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cw = g6
	goto bz
bx:
	m.StepsLeft = c - 1
	g8 = Fn9643(m, b)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		E = f
		F = aV
		G = cv
		H = t
		I = u
		J = i
		K = v
		L = w
		P = l
		Q = A
		R = B
		S = C
		N = 10
		goto b
	}
	en = g8
	goto by
bA:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[85]))))
	hb = base.B2i32(uint32(eo) < uint32(f))
	if uint32(eo) < uint32(f) {
		ek = cw
		cv = hb
		goto bt
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	if U&1 == 0 {
		goto bZ
	}
	ep = 0
b0:
	eq = ep
	eL = U
	goto bD
bZ:
	ep = i
	goto b0
bE:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 0 <= hw {
		goto b1
	}
b2:
	if uint64(aB) < uint64(U) {
		goto k
	}
	if base.I32_wrap_i64(U)&1 != 0 {
		goto l
	}
	if aW != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	ad = U - 1
	goto c
b1:
	he = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = he - 1
	goto b2
k:
	eM = base.I64_extend_i32_s(aW)
	eN = aB ^ eM - eM
	goto bF
l:
	if uint64(aB) <= uint64(U) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	ad = U
	goto c
bG:
	m.G0 = ap + 16
	m.StepsLeft = c
	return ad
}
