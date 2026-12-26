package p74

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p64"
	"math"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32) int64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var A, B, C, D, E, F, G, H, I, J, K, bi, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var t, v, ag, ah, ai, aj, ak int64
	var bj, b, g, k, c, o, p, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, h, s, aE, i, l, d int32
	var q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, bk, bl, bm, j, n, e, r, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bn, bo, bp, bq int32
	var br, u, x, y, bs, bf, bg, w, bt, z, bu, bh int32
	A = 0
	bj = m.G0
	b = bj - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + l1
	if l1 <= 0 {
		goto e
	}
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	g = b + 8
	k = b + 24
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(o) <= uint32(c) {
		h = 0
		goto c
	}
	p = 1
	al = c + p
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	B = base.I64_extend_i32_u(am & 127)
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	if 0 <= am {
		h = p
		goto c
	}
	if uint32(o) <= uint32(al) {
		goto h
	}
	an = c + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	C = base.I64_extend_i32_u(ao&127)<<7 | B
	*(*int64)(unsafe.Add(a, uint32(k))) = C
	if 0 <= ao {
		h = p
		goto c
	}
	if uint32(o) <= uint32(an) {
		goto i
	}
	ap = c + 3
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	D = base.I64_extend_i32_u(aq&127)<<14 | C
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	if 0 <= aq {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ap) {
		goto j
	}
	ar = c + 4
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	E = base.I64_extend_i32_u(as&127)<<21 | D
	*(*int64)(unsafe.Add(a, uint32(k))) = E
	if 0 <= as {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ar) {
		goto k
	}
	at = c + 5
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	F = base.I64_extend_i32_u(au&127)<<28 | E
	*(*int64)(unsafe.Add(a, uint32(k))) = F
	if 0 <= au {
		h = p
		goto c
	}
	if uint32(o) <= uint32(at) {
		goto l
	}
	av = c + 6
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	G = base.I64_extend_i32_u(aw&127)<<35 | F
	*(*int64)(unsafe.Add(a, uint32(k))) = G
	if 0 <= aw {
		h = p
		goto c
	}
	if uint32(o) <= uint32(av) {
		goto m
	}
	ax = c + 7
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	H = base.I64_extend_i32_u(ay&127)<<42 | G
	*(*int64)(unsafe.Add(a, uint32(k))) = H
	if 0 <= ay {
		h = p
		goto c
	}
	if uint32(o) <= uint32(ax) {
		goto n
	}
	az = c + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	I = base.I64_extend_i32_u(aA&127)<<49 | H
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	if 0 <= aA {
		h = p
		goto c
	}
	if uint32(o) <= uint32(az) {
		goto o
	}
	aB = c + 9
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	J = base.I64_extend_i32_u(aC&127)<<56 | I
	*(*int64)(unsafe.Add(a, uint32(k))) = J
	if 0 <= aC {
		h = p
		goto c
	}
	if uint32(o) <= uint32(aB) {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 10
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aD)<<63 | J
	h = base.B2i32(0 <= aD)
c:
	s = h
d:
	if s == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bi = int64(uint64(K) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bi)
	aE = base.I32_wrap_i64(K) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	switch aE {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	case 5:
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = br
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	x = u
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(y) < uint32(x) {
		goto u
	}
	if uint32(x) < uint32(y) {
		goto g
	}
e:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if bs != 0 {
		goto v
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(bf)
	m.StepsLeft = f - 1
	bg = Fn5856(m, bf, 5, 17841600)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bg
	t = base.I64_extend_i32_s(bg)
w:
	if t != 0 {
		goto x
	}
	ak = A
y:
	m.G0 = b + 32
	m.StepsLeft = f
	return ak
h:
	s = 0
	goto d
i:
	s = 0
	goto d
j:
	s = 0
	goto d
k:
	s = 0
	goto d
l:
	s = 0
	goto d
m:
	s = 0
	goto d
n:
	s = 0
	goto d
o:
	s = 0
	goto d
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = bq + 4
	goto f
r:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	j = b + 8
	n = b + 24
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(r) <= uint32(e) {
		goto a
	}
	aX = e + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	X = base.I64_extend_i32_u(aY & 127)
	*(*int64)(unsafe.Add(a, uint32(n))) = X
	if 0 <= aY {
		goto a
	}
	if uint32(r) <= uint32(aX) {
		goto a
	}
	aZ = e + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	Y = base.I64_extend_i32_u(a0&127)<<7 | X
	*(*int64)(unsafe.Add(a, uint32(n))) = Y
	if 0 <= a0 {
		goto a
	}
	if uint32(r) <= uint32(aZ) {
		goto a
	}
	a1 = e + 3
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	Z = base.I64_extend_i32_u(a2&127)<<14 | Y
	*(*int64)(unsafe.Add(a, uint32(n))) = Z
	if 0 <= a2 {
		goto a
	}
	if uint32(r) <= uint32(a1) {
		goto a
	}
	a3 = e + 4
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	aa = base.I64_extend_i32_u(a4&127)<<21 | Z
	*(*int64)(unsafe.Add(a, uint32(n))) = aa
	if 0 <= a4 {
		goto a
	}
	if uint32(r) <= uint32(a3) {
		goto a
	}
	a5 = e + 5
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	ab = base.I64_extend_i32_u(a6&127)<<28 | aa
	*(*int64)(unsafe.Add(a, uint32(n))) = ab
	if 0 <= a6 {
		goto a
	}
	if uint32(r) <= uint32(a5) {
		goto a
	}
	a7 = e + 6
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ac = base.I64_extend_i32_u(a8&127)<<35 | ab
	*(*int64)(unsafe.Add(a, uint32(n))) = ac
	if 0 <= a8 {
		goto a
	}
	if uint32(r) <= uint32(a7) {
		goto a
	}
	a9 = e + 7
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	ad = base.I64_extend_i32_u(ba&127)<<42 | ac
	*(*int64)(unsafe.Add(a, uint32(n))) = ad
	if 0 <= ba {
		goto a
	}
	if uint32(r) <= uint32(a9) {
		goto a
	}
	bb = e + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	ae = base.I64_extend_i32_u(bc&127)<<49 | ad
	*(*int64)(unsafe.Add(a, uint32(n))) = ae
	if 0 <= bc {
		goto a
	}
	if uint32(r) <= uint32(bb) {
		goto a
	}
	bd = e + 9
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	be = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	af = base.I64_extend_i32_u(be&127)<<56 | ae
	*(*int64)(unsafe.Add(a, uint32(n))) = af
	if 0 <= be {
		goto a
	}
	if uint32(r) <= uint32(bd) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e + 10
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bn)<<63 | af
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = bo + bp
	goto f
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = bm + 8
	goto f
p:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	i = b + 8
	l = b + 24
	*(*int64)(unsafe.Add(a, uint32(l))) = L
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(q) <= uint32(d) {
		goto b
	}
	aF = d + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	N = base.I64_extend_i32_u(aG & 127)
	*(*int64)(unsafe.Add(a, uint32(l))) = N
	if 0 <= aG {
		goto b
	}
	if uint32(q) <= uint32(aF) {
		goto b
	}
	aH = d + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	O = base.I64_extend_i32_u(aI&127)<<7 | N
	*(*int64)(unsafe.Add(a, uint32(l))) = O
	if 0 <= aI {
		goto b
	}
	if uint32(q) <= uint32(aH) {
		goto b
	}
	aJ = d + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	P = base.I64_extend_i32_u(aK&127)<<14 | O
	*(*int64)(unsafe.Add(a, uint32(l))) = P
	if 0 <= aK {
		goto b
	}
	if uint32(q) <= uint32(aJ) {
		goto b
	}
	aL = d + 4
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	Q = base.I64_extend_i32_u(aM&127)<<21 | P
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
	if 0 <= aM {
		goto b
	}
	if uint32(q) <= uint32(aL) {
		goto b
	}
	aN = d + 5
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	R = base.I64_extend_i32_u(aO&127)<<28 | Q
	*(*int64)(unsafe.Add(a, uint32(l))) = R
	if 0 <= aO {
		goto b
	}
	if uint32(q) <= uint32(aN) {
		goto b
	}
	aP = d + 6
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	S = base.I64_extend_i32_u(aQ&127)<<35 | R
	*(*int64)(unsafe.Add(a, uint32(l))) = S
	if 0 <= aQ {
		goto b
	}
	if uint32(q) <= uint32(aP) {
		goto b
	}
	aR = d + 7
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	T = base.I64_extend_i32_u(aS&127)<<42 | S
	*(*int64)(unsafe.Add(a, uint32(l))) = T
	if 0 <= aS {
		goto b
	}
	if uint32(q) <= uint32(aR) {
		goto b
	}
	aT = d + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	U = base.I64_extend_i32_u(aU&127)<<49 | T
	*(*int64)(unsafe.Add(a, uint32(l))) = U
	if 0 <= aU {
		goto b
	}
	if uint32(q) <= uint32(aT) {
		goto b
	}
	aV = d + 9
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	V = base.I64_extend_i32_u(aW&127)<<56 | U
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	if 0 <= aW {
		goto b
	}
	if uint32(q) <= uint32(aV) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 10
	bk = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bk)<<63 | V
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = bl
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto e
v:
	t = 0
	goto w
x:
	m.StepsLeft = f - 1
	w = Fn6052(m, 128)
	a = m.M
	f = m.StepsLeft
	bt = 8
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bt)
	if 128 <= uint64(t) {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(t)
	aj = 2
A:
	ak = aj | base.I64_extend_i32_u(w)<<32
	goto y
z:
	z = w + 1
	v = t
	ag = 2
B:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bu = base.I32_wrap_i64(v) | 128
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bu)
	bh = z + 1
	ah = ag + 1
	ai = int64(uint64(v) >> 7)
	if 16383 < uint64(v) {
		z = bh
		v = ai
		ag = ah
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(ai)
	aj = ah
	goto A
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, d, R, S, T, U, V, W, e, j, c int32
	var C, D, E, X, Y, Z, aa, ab, ac, ad, k, ae, af, F, q, r int32
	var g, ag, ah, l, n, ai, G, s, aj, ak, t, al, am, H, an, ao int32
	var I, u, J, ap, v, o, h, aq, w, ar, as, x, at, au, av, aw int32
	var ax, K, p, ay, y, z, A, B, az, aA, aB, aC, aD, aE, f, aF int32
	var aG, aH int32
	_ = av
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	e = l0
	j = l1
	c = l2
	C = i
	D = i
	E = i
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	k = i
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	q = C
	r = D
	g = E
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	l = q
	n = r
k:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(k == G) != 0 {
		goto l
	}
	t = l
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	o = t
	h = n
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	x = e
q:
	at = m.G1
	if at|x&-3 == 0 {
		p = h
		goto a
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax != 0 {
		goto t
	}
	K = 1
u:
	p = K
a:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 24
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	j = W
	c = S
	C = T
	D = U
	E = V
	goto e
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto g
h:
	af = m.G0
	F = af - 16
	m.G0 = F
	q = base.B2i32(e == 10)
	r = 1
	g = F
	goto i
j:
	if q != 0 {
		p = r
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	l = ah
	n = 0
	goto k
l:
	s = 0
	m.StepsLeft = b - 1
	aj = Fn5050(m, j, l, s, s)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		y = e
		z = l
		A = n
		B = s
		goto b
	}
	t = aj
	goto m
n:
	if t&-3 == 0 {
		p = n
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&8192 != 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = an
	u = ao
x:
	J = 2
	if u == 0 {
		v = J
		goto c
	}
	if u <= 0 {
		v = J
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+0)))
	v = ap
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	o = am
	h = 0
	goto o
w:
	I = c + 8
	u = int32(uint32(H)>>15) & 127
	goto x
p:
	w = 1
	m.StepsLeft = b - 1
	ar = Fn5050(m, e, o, w, g)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == w {
		y = e
		z = o
		A = h
		B = w
		goto b
	}
	x = ar
	goto q
r:
	m.StepsLeft = b - 1
	av = Fn183(m, c, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		y = x
		z = o
		A = h
		B = 2
		goto b
	}
	goto s
t:
	K = h
	goto u
v:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
}
func Fn95(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, g, K, L, N, O, d, c, r, y, P int32
	var Q, R, S, T, U, V, e, W, X, z, f, Y, A, Z, aa, s int32
	var ab, ac, h, ad, ae, B, af, t, ag, i, ah, ai, j, aj, C, ak int32
	var al, u, am, v, an, ao, w, ap, D, aq, ar, E, x, as, k, l int32
	var n, o, at, au, av, aw, ax, ay, p, az, aA, aB int32
	q = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	d = l0
	c = l1
	r = q
	y = q
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	e = q
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	f = y
h:
	Y = m.G1
	A = 0
	if base.B2i32(Y == A)|base.B2i32(e == A) != 0 {
		goto i
	}
	s = r
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	h = s
l:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	t = h
n:
	ag = m.G1
	if ag != 0 {
		goto o
	}
	i = base.B2i32(t == 0)
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	j = c
r:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	u = j
t:
	am = m.G1
	if am == 0 {
		x = u
		goto b
	}
	v = u
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	w = d
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	E = v
y:
	x = E
b:
	as = m.G1
	if as == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = K
	c = O
	r = L
	y = N
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = o
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto f
g:
	X = m.G0
	z = X - 16
	m.G0 = z
	f = z
	goto h
i:
	m.StepsLeft = b - 1
	Z = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		k = d
		l = c
		n = r
		o = 0
		goto a
	}
	s = Z
	goto j
k:
	if s != 0 {
		x = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	h = ac
	goto l
m:
	m.StepsLeft = b - 1
	ae = Fn2825(m, c, h)
	a = m.M
	b = m.StepsLeft
	B = 1
	af = m.G1
	if af == B {
		k = d
		l = c
		n = h
		o = B
		goto a
	}
	t = ae
	goto n
o:
	i = t
	goto p
q:
	if i != 0 {
		v = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	j = ai
	goto r
s:
	C = 1
	m.StepsLeft = b - 1
	ak = Fn5050(m, d, j, C, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == C {
		k = d
		l = j
		n = i
		o = 2
		goto a
	}
	u = ak
	goto t
v:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	w = ao
	goto w
x:
	D = 0
	m.StepsLeft = b - 1
	aq = Fn2836(m, D, D, w)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		k = w
		l = v
		n = i
		o = 3
		goto a
	}
	E = aq
	goto y
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
}
func Fn98(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, z, A, B, C, D, i, E, F, G, e, f, r, H, I, J int32
	var K, L, N, O, h, P, Q, g, s, R, t, S, T, b, U, V int32
	var u, W, c, X, Y, Z, aa, ab, ac, ad, v, w, ae, x, y, af int32
	var ag, j, ah, ai, aj, k, l, n, o, ak, al, am, an, ao, ap, p int32
	var aq, ar, as int32
	var at, au, av, aw int64
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	e = l0
	f = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	h = q
e:
	P = m.G1
	Q = m.G1
	if Q != 0 {
		goto f
	}
	g = base.B2i32(e == f)
g:
	if g != 0 {
		goto h
	}
	s = 1
i:
	if s != 0 {
		goto j
	}
	v = f
	w = g
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	x = v
	y = w
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	j = e
o:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = E
	f = G
	r = F
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
	m.StepsLeft = d
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	h = O
	goto e
f:
	g = r
	goto g
h:
	s = P
	goto i
j:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(h == t) != 0 {
		goto s
	}
	b = g
t:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	c = f
v:
	X = m.G1
	if X == 0 {
		goto w
	}
x:
	v = c
	w = b
	goto k
s:
	m.StepsLeft = d - 1
	S = Fn1043(m, e, 17107704)
	a = m.M
	d = m.StepsLeft
	T = m.G1
	if T == 1 {
		k = e
		l = f
		n = g
		o = 0
		goto a
	}
	b = S
	goto t
u:
	m.StepsLeft = d - 1
	V = Fn1043(m, f, 17107704)
	a = m.M
	d = m.StepsLeft
	u = 1
	W = m.G1
	if W == u {
		k = e
		l = f
		n = b
		o = u
		goto a
	}
	c = V
	goto v
w:
	if b == 0 {
		x = c
		y = b
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	goto x
l:
	m.StepsLeft = d
	return e
n:
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	j = ag
	goto o
p:
	m.StepsLeft = d - 1
	Fn1016(m, j, 16836343, 0)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		k = j
		l = x
		n = y
		o = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn155(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, b, q, D int32
	var r, s, t, ao, ap, aq, ar, as, at, au, u, av, aw, j, k, g int32
	var ax, E, v, ay, az, aA, aB, aC, w, aD, aE, aF, l, F, G, aG int32
	var aH, aI, aJ, aK, aL, aM, H, aN, I, n, d, aO, J, x, y, z int32
	var aP, K, aQ, aR, o, aS, aT, L, N, O, aU, P, aV, Q, aW, aX int32
	var aY, aZ, a0, a1, A, a2, a3, a4, R, a5, B, a6, a7, S, e, C int32
	var a8, a9, ba, T, p, U, V, bb, W, bc, bd, be, X, Y, bf, bg int32
	var bh, bi, Z, aa, ab, ac, bj, bk, bl, bm, bn, bo, h, bp, bq, br int32
	i = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	q = l1
	D = i
	r = i
	s = i
	t = i
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	u = i
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	k = q
	g = D
j:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(u == E) != 0 {
		goto k
	}
	B = s
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	e = k
	C = r
n:
	a8 = m.G1
	a9 = m.G1
	if a9 != 0 {
		goto o
	}
	if C != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = T
	U = base.B2i32(uint32(e) <= uint32(ba-T))
p:
	if U != 0 {
		goto q
	}
	V = 1
r:
	if V != 0 {
		goto s
	}
	Y = p
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
a:
	bi = m.G1
	if bi == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ai
	q = an
	D = aj
	r = ak
	s = al
	t = am
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = au
	goto h
i:
	aw = m.G0
	j = aw - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	k = j + 12
	g = j
	goto j
k:
	v = 0
	ay = m.G1
	if ay == 2 {
		goto x
	}
	l = k
	F = v
	G = v
y:
	aG = m.G1
	if aG == 2 {
		goto z
	}
	H = v
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	n = F
	d = G
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	z = n
E:
	aP = m.G1
	K = 0
	if base.B2i32(aP == K)|base.B2i32(H == K) != 0 {
		goto F
	}
	o = d
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	L = z
I:
	N = L
	O = o
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		Z = k
		aa = r
		ab = s
		ac = 0
		goto b
	}
	B = R
	goto l
x:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l = aD
	F = aF
	G = aE
	goto y
L:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	R = 0
	goto c
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	H = aM
	goto A
B:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = base.B2i32(I == 0)
	d = I
	goto C
D:
	if n != 0 {
		y = n
		goto d
	}
	J = d & 3
	if J != 0 {
		y = J
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&31 == 5 {
		N = x
		O = d
		goto J
	}
	y = x
d:
	z = y
	goto E
F:
	m.StepsLeft = c - 1
	aQ = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto L
	}
	o = aQ
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	L = aT
	goto I
K:
	P = O + 12
	if N&8192 != 0 {
		goto M
	}
	Q = P
N:
	R = Q
	goto c
M:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aV
	goto N
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	e = S
	C = base.B2i32(S == 0)
	goto n
o:
	p = C
	U = t
	goto p
q:
	V = a8
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(u == 1) != 0 {
		goto O
	}
P:
	bd = m.G1
	if bd != 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = be
R:
	Y = X
	goto t
O:
	m.StepsLeft = c - 1
	Fn85(m, b, e)
	a = m.M
	c = m.StepsLeft
	W = 1
	bc = m.G1
	if bc == W {
		Z = e
		aa = p
		ab = B
		ac = W
		goto b
	}
	goto P
Q:
	X = p
	goto R
u:
	if e != 0 {
		goto S
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh + e
	goto a
S:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bg+Y, B, e)
	goto T
v:
	m.G0 = g + 16
	goto w
}
func Fn183(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, C, D, E, F, G, e, H, I, J, K, L, b, d, i, o int32
	var p, N, O, P, Q, R, S, T, j, U, q, r, s, V, t, f int32
	var k, W, u, v, X, Y, l, Z, aa, ab, w, n, ac, ad, x, ae int32
	var af, y, z, A, B, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	h = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	b = l0
	d = l1
	i = h
	o = h
	p = h
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = h
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	f = o
	k = p
h:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	l = i
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	n = k
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
a:
	af = m.G1
	if af == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = H
	d = I
	i = L
	o = J
	p = K
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
	m.StepsLeft = c
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	j = T
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 0
	s = base.B2i32(q&8192 == r)
	if s == r {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = V
r:
	f = t
	k = s
	goto h
q:
	t = int32(uint32(q)>>15) & 127
	goto r
i:
	v = 1
	m.StepsLeft = c - 1
	X = Fn184(m, b, v)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == v {
		z = i
		A = k
		B = 0
		goto b
	}
	l = X
	goto j
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aa&32 != 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = ab
t:
	*(*int32)(unsafe.Add(a, uint32(w+f<<2))) = d
	n = base.B2i32(d == 0)
	goto l
s:
	w = b + 8
	goto t
m:
	if n != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = c - 1
	Fn1499(m, l, d)
	a = m.M
	c = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = l
		A = n
		B = x
		goto b
	}
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = f + 1
		m.StepsLeft = c
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<15 + 32768 | y&-4161537
	m.StepsLeft = c
	return b
}
func Fn187(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, B, aE, aF, aG, b, aa, g, aH, aI, aJ int32
	var aK, aL, aM, aN, q, aO, ab, ac, d, aP, aQ, aR, ad, C, ae, D int32
	var E, aS, af, j, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, e int32
	var ag, ah, F, G, a3, a4, a5, a6, a7, a8, a9, r, ba, ai, s, t int32
	var bb, aj, bc, ak, bd, be, f, bf, u, H, v, w, bg, al, am, x int32
	var y, bh, an, bi, bj, ao, bk, ap, I, bl, bm, aq, bn, ar, as, J int32
	var K, bo, bp, bq, br, at, h, bs, L, N, O, P, Q, bt, bu, bv int32
	var bw, bx, by, l, bz, bA, bB, bC, bD, au, av, bE, aw, ax, z, bF int32
	var bG, R, bH, S, bI, bJ, ay, T, U, A, bK, i, n, o, bL, bM int32
	var bN, V, W, X, Y, bO, bP, bQ, bR, bS, bT, Z, bU, bV, bW int32
	p = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	b = l0
	aa = p
	g = p
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	q = p
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	ac = p
	d = aa
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	D = d
	E = g
n:
	aS = m.G1
	af = 0
	if base.B2i32(aS == af)|base.B2i32(q == af) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	au = D
	av = E
r:
	bE = m.G1
	if bE != 0 {
		goto s
	}
	aw = b + 8
t:
	ax = av
	z = aw
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	R = ax
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	ay = b
y:
	T = ay
	U = z
	A = R
e:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	i = T
	n = U
	o = A
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b = aE
	aa = aF
	g = aG
	goto h
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = Y
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	m.StepsLeft = c
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	q = aN
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = ab & 8192
	d = ab
	goto l
m:
	if ac == 0 {
		goto D
	}
	if d&4161536 != 0 {
		au = d
		av = g
		goto r
	}
E:
	if b == 0 {
		i = b
		n = d
		o = g
		goto b
	}
	if b&3 != 0 {
		i = b
		n = d
		o = g
		goto b
	}
	ad = d & 31
	if ad == 27 {
		i = b
		n = d
		o = g
		goto b
	}
	if d&2048 != 0 {
		i = b
		n = d
		o = g
		goto b
	}
	C = 2
	if ad != 5 {
		T = b
		U = d
		A = C
		goto e
	}
	ae = base.B2i32(d&49152 == 0)
	if d&49152 == 0 {
		T = b
		U = ae
		A = C
		goto e
	}
	D = ae
	E = C
	goto n
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aQ == 0 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ax = g
	z = aR
	goto u
o:
	j = 0
	aT = m.G1
	if aT == 2 {
		goto F
	}
	e = b
	ag = j
	ah = j
	F = j
	G = j
G:
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	r = j
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	s = ag
	t = ah
K:
	bb = m.G1
	if t != 0 {
		goto L
	}
	aj = 1
M:
	if aj == 0 {
		h = s
		goto a
	}
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(r == ak) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	u = s
	H = t
	v = F
	w = G
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	x = u
	y = H
S:
	bh = m.G1
	if y != 0 {
		goto T
	}
	an = 1
U:
	if an != 0 {
		goto V
	}
	I = x
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	ar = I
	as = y
Y:
	J = ar
	K = as
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(r == 2) != 0 {
		goto aa
	}
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	at = J
ad:
	h = at
a:
	bs = m.G1
	if bs == 0 {
		goto ae
	}
f:
	bC = m.G1
	if bC == 1 {
		V = b
		W = D
		X = E
		Y = 0
		goto c
	}
	goto p
F:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aY
	ag = a2
	ah = aZ
	F = a1
	G = a0
	goto G
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Q
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	goto f
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto I
J:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	s = ai
	t = base.B2i32(ai&1074321408 == 0)
	goto K
L:
	aj = bb
	goto M
N:
	m.StepsLeft = c - 1
	Fn3983(m, e)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		L = s
		N = t
		O = F
		P = G
		Q = 0
		goto d
	}
	goto O
P:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&8192 == 0 {
		h = f
		goto a
	}
	if f&1073745920 == 0 {
		h = f
		goto a
	}
	if e == 0 {
		h = f
		goto a
	}
	if e&3 != 0 {
		h = f
		goto a
	}
	if f&31 == 27 {
		h = f
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	u = f
	H = 1
	v = base.B2i32(uint32(f&532676608) < 12582912)
	w = bf
	goto Q
R:
	if v != 0 {
		J = u
		K = H
		goto Z
	}
	al = 127
	am = int32(uint32(u)>>22) & al
	x = am
	y = base.B2i32(am != al)
	goto S
T:
	an = bh
	goto U
V:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 1) != 0 {
		goto af
	}
	ap = x
ag:
	I = ap
	goto W
af:
	m.StepsLeft = c - 1
	bj = Fn604(m, e)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		L = x
		N = y
		O = v
		P = w
		Q = ao
		goto d
	}
	ap = bj
	goto ag
X:
	m.StepsLeft = c - 1
	bm = Fn611(m, I)
	a = m.M
	c = m.StepsLeft
	aq = bm + 12
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = aq
	as = bn
	goto Y
aa:
	m.StepsLeft = c - 1
	Fn3975(m, e, w, 0, K)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		L = J
		N = K
		O = v
		P = w
		Q = 2
		goto d
	}
	goto ab
ac:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	at = br
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = h & -3145729
	goto f
q:
	m.StepsLeft = c
	return 2
s:
	aw = au
	goto t
v:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	R = bG
	goto w
x:
	S = 1
	m.StepsLeft = c - 1
	bI = Fn188(m, b, S)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == S {
		V = b
		W = z
		X = R
		Y = S
		goto c
	}
	ay = bI
	goto y
z:
	m.StepsLeft = c
	return A
A:
	m.StepsLeft = c - 1
	Fn1119(m, i)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		V = i
		W = n
		X = o
		Y = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, H, I, J, K, p, L, N, O, d, g, c, P, Q, R int32
	var S, T, U, V, e, W, X, t, u, Y, v, Z, w, x, aa, ab int32
	var y, ac, z, ad, A, k, f, ae, l, af, ag, B, ah, C, ai, n int32
	var aj, ak, al, o, am, an, ao, D, ap, q, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, r, az, aA, aB int32
	s = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	d = l0
	g = l1
	c = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	e = s
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	t = base.B2i32(2 <= uint32(d))
g:
	if t != 0 {
		goto h
	}
	u = 1
i:
	if u != 0 {
		goto j
	}
	q = d
	E = g
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = L
	g = N
	c = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto e
f:
	t = s
	goto g
h:
	u = W
	goto i
j:
	Y = m.G1
	if d != 0 {
		goto o
	}
	v = 1
p:
	if v != 0 {
		goto q
	}
	z = d
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = z
	f = g
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	C = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = C
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	D = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	q = D
	E = f
	goto k
o:
	v = Y
	goto p
q:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(e == w) != 0 {
		goto F
	}
	y = d
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	z = y
	goto r
F:
	x = 1
	m.StepsLeft = b - 1
	aa = Fn214(m, c, x)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == x {
		h = d
		i = g
		j = 0
		goto a
	}
	y = aa
	goto G
H:
	m.StepsLeft = b
	return c
s:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	k = A
	f = base.B2i32(A&1 == 0)
	goto t
u:
	if f != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn214(m, c, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		h = l
		i = f
		j = B
		goto a
	}
	C = ag
	goto x
y:
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	ak = Fn2657(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = f
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn214(m, c, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = f
		j = 3
		goto a
	}
	D = an
	goto D
E:
	m.StepsLeft = b
	return c
l:
	F = 1
	m.StepsLeft = b - 1
	Fn4903(m, q, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = q
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, C, D, E, F, G, e, H, I, J, K, L, o, d, b, i int32
	var p, N, O, P, Q, R, S, T, j, U, q, r, s, V, t, f int32
	var k, W, u, v, X, Y, l, Z, aa, ab, w, n, ac, ad, x, ae int32
	var af, y, z, A, B, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	h = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	o = l0
	d = l1
	b = l2
	i = h
	p = h
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = h
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	f = o
	k = p
h:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	l = i
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	n = k
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
a:
	af = m.G1
	if af == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = H
	d = I
	b = J
	i = L
	p = K
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
	m.StepsLeft = c
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	j = T
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 0
	s = base.B2i32(q&8192 == r)
	if s == r {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = V
r:
	f = t
	k = s
	goto h
q:
	t = int32(uint32(q)>>15) & 127
	goto r
i:
	v = 1
	m.StepsLeft = c - 1
	X = Fn184(m, b, v)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == v {
		z = i
		A = k
		B = 0
		goto b
	}
	l = X
	goto j
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aa&32 != 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = ab
t:
	*(*int32)(unsafe.Add(a, uint32(w+f<<2))) = d
	n = base.B2i32(d == 0)
	goto l
s:
	w = b + 8
	goto t
m:
	if n != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = c - 1
	Fn1499(m, l, d)
	a = m.M
	c = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = l
		A = n
		B = x
		goto b
	}
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = f + 1
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<15 + 32768 | y&-4161537
	m.StepsLeft = c
	return 0
}
func Fn337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, J, K, L, N, g, O, P, Q, R, o, d, z, p, S int32
	var T, U, V, W, X, Y, h, Z, aa, A, ab, B, e, i, ac, ad int32
	var C, ae, af, D, c, ag, E, ah, q, r, j, ai, F, aj, k, s int32
	var ak, G, al, am, f, t, an, ao, u, ap, aq, ar, H, as, v, w int32
	var x, y, at, au, av, aw, ax, ay, l, az, aA, aB int32
	n = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	o = l0
	d = l1
	z = n
	p = n
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	h = n
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = o
	i = z
h:
	ac = m.G1
	if ac|i == 0 {
		c = e >> 1
		goto i
	}
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(h == C) != 0 {
		goto j
	}
	D = i
k:
	c = D
i:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	r = e
	j = p
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	k = r
	s = c
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	f = k
	t = s
b:
	an = m.G1
	if an == 0 {
		goto s
	}
	u = t
t:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	H = f
v:
	as = m.G1
	if as == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = O
	d = R
	z = P
	p = Q
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = Y
	goto f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(o+8)))
	A = 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa+A)))
	B = *(*int32)(unsafe.Add(a, uint32(ab-A)))
	e = B
	i = base.B2i32(B&1 == 0)
	goto h
j:
	m.StepsLeft = b - 1
	ae = Fn2657(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		v = e
		w = i
		x = p
		y = 0
		goto a
	}
	D = ae
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&8192 != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	q = ah
y:
	r = q
	j = base.B2i32(q < c)
	goto m
x:
	q = int32(uint32(E)>>15) & 127
	goto y
n:
	if j != 0 {
		f = r
		t = c
		goto b
	}
	F = base.B2i32(0 <= c)
	if 0 <= c {
		f = c
		t = F
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	k = aj
	s = F
	goto o
p:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16834086, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		v = k
		w = s
		x = j
		y = G
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	u = ao
	goto t
u:
	m.StepsLeft = b - 1
	aq = Fn195(m, d, u, 0, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = f
		w = u
		x = j
		y = 2
		goto a
	}
	H = aq
	goto v
w:
	m.StepsLeft = b
	return H
}
func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, af, ag, ah, ai, aj, h, ak, al, am, an, p, d, q, A, ao int32
	var ap, aq, ar, as, at, au, r, av, aw, B, C, D, E, f, i, s int32
	var F, ax, ay, G, az, aA, H, e, aB, t, aC, aD, I, aE, j, k int32
	var J, K, aF, aG, u, aH, aI, aJ, aK, aL, v, aM, aN, aO, g, L int32
	var N, aP, aQ, aR, aS, aT, aU, aV, w, aW, aX, aY, l, x, aZ, O int32
	var a0, a1, c, a2, a3, a4, P, a5, a6, Q, R, y, S, a7, T, U int32
	var V, W, a8, a9, ba, bb, bc, bd, z, be, bf, bg, X, Y, bh, Z int32
	var aa, bi, ab, ac, ad, ae, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	o = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	p = l0
	d = l1
	q = o
	A = o
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	r = o
g:
	av = m.G1
	if av != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	B = 16
	C = *(*int32)(unsafe.Add(a, uint32(aw+B)))
	D = C - B
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = E
	i = C
	s = D
	F = base.B2i32(E&1 == 0)
i:
	ax = m.G1
	if F|ax == 0 {
		goto j
	}
	ay = m.G1
	G = 0
	if base.B2i32(ay == G)|base.B2i32(r == G) != 0 {
		goto k
	}
	H = f
l:
	e = H
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	j = e
	k = d
	J = i
o:
	K = 1
	aF = m.G1
	if aF|j == 0 {
		aa = k<<(uint(K)%32) | K
		goto p
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	Z = j
r:
	aa = Z
p:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = ak
	d = an
	q = al
	A = am
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	r = au
	goto g
h:
	f = p
	i = q
	s = A
	F = q
	goto i
j:
	e = f >> 1
	goto m
k:
	m.StepsLeft = b - 1
	az = Fn2657(m, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		ab = f
		ac = d
		ad = i
		ae = 0
		goto a
	}
	H = az
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t&8192 == 0 {
		goto t
	}
	if int32(uint32(t)>>15)&127 <= e {
		goto u
	}
	I = d + 8
v:
	aE = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = aE
	j = base.B2i32(e+1073741825 < 0)
	k = e + 1
	J = t
	goto o
w:
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = aD
	goto v
t:
	aC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e < aC {
		goto w
	}
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b
	return 0
q:
	u = 0
	aH = m.G1
	if aH == 2 {
		goto x
	}
	g = k
	L = u
	N = u
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	w = u
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	l = L
	x = N
C:
	aZ = m.G1
	O = 0
	if base.B2i32(aZ == O)|base.B2i32(w == O) != 0 {
		goto D
	}
	c = l
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bh = m.G1
	if bh == Y {
		ab = j
		ac = k
		ad = J
		ae = Y
		goto a
	}
	Z = X
	goto r
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = aM
	L = aO
	N = aN
	goto y
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	X = 0
	goto b
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = aV
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	l = aY
	x = aX
	goto C
D:
	m.StepsLeft = b - 1
	a0 = Fn1440(m, l, x, 10, 20)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		V = l
		W = 0
		goto c
	}
	c = a0
	goto E
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3&-253953 | 57344
	goto G
H:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	a5 = m.G1
	if a5 == P {
		V = c
		W = P
		goto c
	}
	goto I
J:
	Q = g >> 31
	R = Q ^ g - Q
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&16384 != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = R
	T = y
	U = 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = U
	if g < 0 {
		goto M
	}
N:
	X = c
	goto b
K:
	S = y&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = S
	U = R
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = T & -8193
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	m.StepsLeft = b
	return 6
}
func Fn344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ae, af, ag, ah, ai, h, aj, ak, al, am, p, d, q, A, an int32
	var ao, ap, aq, ar, as, at, r, au, av, B, C, D, f, i, s, E int32
	var aw, ax, F, ay, az, G, e, aA, t, aB, aC, H, aD, j, k, I int32
	var J, aE, aF, u, aG, aH, aI, aJ, aK, v, aL, aM, aN, g, K, L int32
	var aO, aP, aQ, aR, aS, aT, aU, w, aV, aW, aX, l, x, aY, N, aZ int32
	var a0, c, a1, a2, a3, O, a4, a5, P, Q, y, R, a6, S, T, U int32
	var V, a7, a8, a9, ba, bb, bc, z, bd, be, bf, W, X, bg, Y, Z int32
	var bh, aa, ab, ac, ad, bi, bj, bk, bl, bm, bn, n, bo, bp, bq int32
	o = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	p = l0
	d = l1
	q = o
	A = o
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	r = o
g:
	au = m.G1
	if au != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(p+8)))
	B = *(*int32)(unsafe.Add(a, uint32(av+16)))
	C = B - 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = D
	i = B
	s = C
	E = base.B2i32(D&1 == 0)
i:
	aw = m.G1
	if E|aw == 0 {
		goto j
	}
	ax = m.G1
	F = 0
	if base.B2i32(ax == F)|base.B2i32(r == F) != 0 {
		goto k
	}
	G = f
l:
	e = G
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	j = e
	k = d
	I = i
o:
	J = 1
	aE = m.G1
	if aE|j == 0 {
		Z = k<<(uint(J)%32) | J
		goto p
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	Y = j
r:
	Z = Y
p:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = aj
	d = am
	q = ak
	A = al
	goto e
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto g
h:
	f = p
	i = q
	s = A
	E = q
	goto i
j:
	e = f >> 1
	goto m
k:
	m.StepsLeft = b - 1
	ay = Fn2657(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		aa = f
		ab = d
		ac = i
		ad = 0
		goto a
	}
	G = ay
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t&8192 == 0 {
		goto t
	}
	if int32(uint32(t)>>15)&127 <= e {
		goto u
	}
	H = d + 8
v:
	aD = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(i-16))) = aD
	j = base.B2i32(e+1073741825 < 0)
	k = e + 1
	I = t
	goto o
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	H = aC
	goto v
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e < aB {
		goto w
	}
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b
	return 0
q:
	u = 0
	aG = m.G1
	if aG == 2 {
		goto x
	}
	g = k
	K = u
	L = u
y:
	aO = m.G1
	if aO == 2 {
		goto z
	}
	w = u
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	l = K
	x = L
C:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(w == N) != 0 {
		goto D
	}
	c = l
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
G:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bg = m.G1
	if bg == X {
		aa = j
		ab = k
		ac = I
		ad = X
		goto a
	}
	Y = W
	goto r
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = aL
	K = aN
	L = aM
	goto y
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	W = 0
	goto b
z:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = aU
	goto A
B:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	l = aX
	x = aW
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn1440(m, l, x, 10, 20)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		U = l
		V = 0
		goto c
	}
	c = aZ
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a2&-253953 | 57344
	goto G
H:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	a4 = m.G1
	if a4 == O {
		U = c
		V = O
		goto c
	}
	goto I
J:
	P = g >> 31
	Q = P ^ g - P
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&16384 != 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q
	S = y
	T = 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = T
	if g < 0 {
		goto M
	}
N:
	W = c
	goto b
K:
	R = y&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = Q
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	m.StepsLeft = b
	return 6
}
func Fn367(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, S, T, U, V, W, n, X, Y, Z, i, f, A, aa, ab, ac int32
	var ad, ae, af, ag, B, ah, ai, C, g, aj, D, o, ak, al, am, an int32
	var ao, p, ap, aq, ar, c, E, F, as, at, au, av, aw, ax, ay, q int32
	var az, aA, aB, G, aC, r, s, aD, H, aE, aF, d, aG, aH, aI, aJ int32
	var I, aK, aL, J, K, aM, aN, aO, aP, aQ, aR, t, aS, aT, aU, j int32
	var aV, e, aW, L, N, aX, aY, u, O, k, v, h, w, P, Q, aZ int32
	var x, a0, R, y, a1, a2, a3, a4, a5, a6, z, a7, a8, a9 int32
	l = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	i = l0
	f = l
	A = l
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	B = l
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	g = A
k:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(B == D) != 0 {
		goto l
	}
	e = i
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = X
	f = Z
	A = Y
	goto g
o:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	m.StepsLeft = b
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	B = ag
	goto i
j:
	ai = m.G0
	C = ai - 16
	m.G0 = C
	g = C
	goto k
l:
	o = 0
	ak = m.G1
	if ak == 2 {
		goto p
	}
	c = i
	E = o
	F = o
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	q = o
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	r = E
	s = F
u:
	aD = m.G1
	H = 0
	if base.B2i32(aD == H)|base.B2i32(q == H) != 0 {
		goto v
	}
	d = r
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto o
	}
	e = j
	goto m
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = ap
	E = ar
	F = aq
	goto q
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	j = 0
	goto a
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	q = ay
	goto s
t:
	if c&1 != 0 {
		goto C
	}
	if c == 0 {
		goto b
	}
	if c&2 != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 10 {
		goto b
	}
	j = c
	goto a
C:
	j = c
	goto a
b:
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	G = aB + 8
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	r = G
	s = aC
	goto u
v:
	m.StepsLeft = b - 1
	aE = Fn2843(m, c, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		J = r
		K = 0
		goto d
	}
	d = aE
	goto w
x:
	if d&1 == 0 {
		goto D
	}
E:
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = s
	j = d
	goto a
c:
	goto y
D:
	if d == 0 {
		goto c
	}
	if d&2 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 != 10 {
		goto c
	}
	goto E
z:
	m.StepsLeft = b - 1
	Fn2844(m, c, 16811085, 16784433, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	aK = m.G1
	if aK == I {
		J = d
		K = I
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if e&1 != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N&16384 == 0 {
		goto G
	}
	u = e + 8
	O = int32(uint32(N)>>15) & 7
H:
	k = u
	v = O<<2 + u
I:
	h = v
	w = k - v
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(k) {
		goto K
	}
	P = 4
	Q = h - P
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aZ == 0 {
		h = Q
		w = w + P
		goto J
	}
K:
	if h == k {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h-4)))
	R = base.I32_clz(a0)
	if f != 0 {
		goto M
	}
N:
	y = 0 - (w + int32(uint32(R)>>3))
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
F:
	L = e >> 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e>>1 ^ L - L
	k = g + 12
	v = g + 16
	goto I
G:
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(e+8)))
	u = aX
	O = aY
	goto H
L:
	x = 0
	if f == x {
		y = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	y = x
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = R & 7
	goto N
}
func Fn385(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, j, k, I, J, K, L, N int32
	var O, P, l, Q, t, R, S, c, T, n, U, d, V, W, o, e int32
	var f, p, X, u, g, v, w, q, Y, x, Z, aa, y, z, A, ab int32
	var ac, ad, ae, af, ag, r, ah, ai, aj int32
	var ak, s float64
	h = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	s = l0
	j = h
	k = h
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	l = h
g:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(l == t) != 0 {
		goto h
	}
	c = j
i:
	T = m.G1
	if T != 0 {
		goto j
	}
	n = base.B2i32(c == 0)
k:
	U = m.G1
	if U == 0 {
		goto l
	}
	q = n
m:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
a:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*float64)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = ak
	j = H
	k = G
	goto e
b:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = b
	return 0
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = P
	goto g
h:
	m.StepsLeft = b - 1
	R = Fn386(m, s)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		y = j
		z = k
		A = 0
		goto b
	}
	c = R
	goto i
j:
	n = k
	goto k
l:
	if n != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&31 != 10 {
		goto a
	}
	if d&16384 != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = V
	e = W
q:
	if e == 0 {
		goto r
	}
	f = e
	p = o + e<<2 - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != 0 {
		goto t
	}
	u = f - 1
	if u != 0 {
		f = u
		p = p - 4
		goto s
	}
	m.StepsLeft = b
	return 1
p:
	o = c + 8
	e = int32(uint32(d)>>15) & 7
	goto q
r:
	m.StepsLeft = b
	return 1
t:
	if f != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if d&8192 != 0 {
		goto u
	}
	if !(1073741824 < uint32(g)) {
		w = 1
		m.StepsLeft = b
		return w - g<<(uint(w)%32)
	}
c:
	q = f
	goto m
u:
	if 1073741823 < uint32(g) {
		goto c
	}
	v = 1
	m.StepsLeft = b
	return g<<(uint(v)%32) | v
n:
	m.StepsLeft = b - 1
	Fn352(m, c, q)
	a = m.M
	b = m.StepsLeft
	x = 1
	Z = m.G1
	if Z == x {
		y = c
		z = q
		A = x
		goto b
	}
	goto a
o:
	m.StepsLeft = b
	return c
}
func Fn467(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aA, aB, aC, aD, aE, s, aF, aG, aH, S, T, t, aI, aJ, aK int32
	var aL, aM, aN, aO, j, aP, aQ, aR, k, l, aS, U, V, aT, aU, aV int32
	var aW, aX, g, aY, aZ, a0, a1, a2, u, v, w, x, W, a3, a4, a5 int32
	var a6, a7, a8, a9, X, ba, y, Y, bb, Z, aa, z, A, bc, ab, n int32
	var ac, bd, be, ad, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, ae int32
	var bp, b, bq, af, ag, o, p, br, B, C, bs, ah, bt, D, bu, E int32
	var bv, q, bw, bx, by, bz, bA, F, bB, bC, bD, e, G, H, bE, bF int32
	var bG, bH, bI, bJ, bK, I, bL, ai, bM, bN, f, bO, J, bP, K, aj int32
	var ak, al, am, an, ao, ap, r, aq, bQ, bR, ar, bS, as, bT, bU, at int32
	var au, av, aw, bV, bW, bX, bY, bZ, b0, L, b1, b2, b3, ax, b4, ay int32
	var b5, N, O, P, Q, b6, b7, b8, b9, ca, cb, R, cc, cd, ce int32
	var d, az int64
	i = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	S = i
	T = i
	t = i
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	j = i
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = S
	l = T
l:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(j == U) != 0 {
		goto m
	}
	b = k
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	o = l
	p = t
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	C = o
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	D = C
b:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	E = D
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	ay = p
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	S = aF
	T = aG
	t = aH
	goto h
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	m.StepsLeft = c
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	j = aO
	goto j
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aR
	l = aQ
	goto l
m:
	V = 0
	aT = m.G1
	if aT == 2 {
		goto z
	}
	u = k
	v = l
	w = 3
	x = 80
	W = V
A:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	X = V
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	z = u
	A = W
E:
	bc = m.G1
	ab = 0
	if base.B2i32(bc == ab)|base.B2i32(X == ab) != 0 {
		goto F
	}
	ad = z
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		N = k
		O = l
		P = t
		Q = 0
		goto a
	}
	b = ae
	goto n
z:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = aY
	v = aZ
	w = a0
	x = a1
	W = a2
	goto A
I:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = n
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ae = 0
	goto c
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	X = a9
	goto C
D:
	y = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if y != 0 {
		goto J
	}
	Z = y
	aa = 0
K:
	z = Z
	A = aa
	goto E
J:
	Y = y + 12
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	aa = bb
	goto K
F:
	n = 0
	ac = 1
	m.StepsLeft = c - 1
	bd = Fn1438(m, A, v, w, n, n, n, ac, x)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == ac {
		goto I
	}
	ad = bd
	goto G
H:
	ae = ad
	goto c
o:
	af = b + 56
	d = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = d
	*(*int64)(unsafe.Add(a, uint32(b+72))) = d
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	ag = b + 16
	*(*int64)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	o = base.B2i32(b == 0)
	p = ag
	goto p
q:
	if o != 0 {
		D = o
		goto b
	}
	B = b & 3
	if B != 0 {
		D = B
		goto b
	}
	C = B
	goto r
s:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		N = b
		O = C
		P = p
		Q = ah
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b+60))) = 2
	E = b + 12
	goto v
w:
	q = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	e = q
	G = q
	H = q
M:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	I = q
O:
	bL = m.G1
	ai = 0
	if base.B2i32(bL == ai)|base.B2i32(I == ai) != 0 {
		goto P
	}
	f = H
Q:
	bO = m.G1
	if bO == 0 {
		goto R
	}
	J = G
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	r = e
	aq = J
U:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(I == 1) != 0 {
		goto V
	}
	as = r
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
d:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		N = b
		O = E
		P = p
		Q = 2
		goto a
	}
	ay = ax
	goto x
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e = bB
	G = bC
	H = bD
	goto M
f:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aw
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	ax = 0
	goto e
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	I = bK
	goto O
P:
	m.StepsLeft = c - 1
	bM = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		at = e
		au = G
		av = H
		aw = 0
		goto f
	}
	f = bM
	goto Q
R:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	J = base.B2i32(e <= 0)
	goto S
T:
	if J != 0 {
		goto d
	}
	K = 2
	aj = int32(uint32(e) >> 3)
	ak = aj | int32(uint32(int32(uint32(e)>>(uint(K)%32))|e|aj)>>(uint(K)%32))
	al = 4
	am = ak | int32(uint32(ak)>>(uint(al)%32))
	an = am | int32(uint32(am)>>8)
	ao = int32(uint32(an) >> 16)
	ap = (an|ao)<<(uint(K)%32) + al
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	r = ap
	aq = ao
	goto U
V:
	m.StepsLeft = c - 1
	bR = Fn1441(m, r, 8)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bS = m.G1
	if bS == ar {
		at = r
		au = aq
		av = f
		aw = ar
		goto f
	}
	as = bR
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	goto d
Y:
	ax = f
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	m.StepsLeft = c
	return b
}
func Fn468(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aA, aB, aC, aD, aE, s, aF, aG, aH, S, T, t, aI, aJ, aK int32
	var aL, aM, aN, aO, j, aP, aQ, aR, k, l, aS, U, V, aT, aU, aV int32
	var aW, aX, g, aY, aZ, a0, a1, a2, u, v, w, x, W, a3, a4, a5 int32
	var a6, a7, a8, a9, X, ba, y, Y, bb, Z, aa, z, A, bc, ab, n int32
	var ac, bd, be, ad, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, ae int32
	var bp, b, bq, af, ag, o, p, br, B, C, bs, ah, bt, D, bu, E int32
	var bv, q, bw, bx, by, bz, bA, F, bB, bC, bD, e, G, H, bE, bF int32
	var bG, bH, bI, bJ, bK, I, bL, ai, bM, bN, f, bO, J, bP, K, aj int32
	var ak, al, am, an, ao, ap, r, aq, bQ, bR, ar, bS, as, bT, bU, at int32
	var au, av, aw, bV, bW, bX, bY, bZ, b0, L, b1, b2, b3, ax, b4, ay int32
	var b5, N, O, P, Q, b6, b7, b8, b9, ca, cb, R, cc, cd, ce int32
	var d, az int64
	i = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	S = i
	T = i
	t = i
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	j = i
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = S
	l = T
l:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(j == U) != 0 {
		goto m
	}
	b = k
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	o = l
	p = t
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	C = o
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	D = C
b:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	E = D
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	ay = p
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	S = aF
	T = aG
	t = aH
	goto h
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	m.StepsLeft = c
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	j = aO
	goto j
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aR
	l = aQ
	goto l
m:
	V = 0
	aT = m.G1
	if aT == 2 {
		goto z
	}
	u = k
	v = l
	w = 3
	x = 80
	W = V
A:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	X = V
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	z = u
	A = W
E:
	bc = m.G1
	ab = 0
	if base.B2i32(bc == ab)|base.B2i32(X == ab) != 0 {
		goto F
	}
	ad = z
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		N = k
		O = l
		P = t
		Q = 0
		goto a
	}
	b = ae
	goto n
z:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = aY
	v = aZ
	w = a0
	x = a1
	W = a2
	goto A
I:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = n
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ae = 0
	goto c
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	X = a9
	goto C
D:
	y = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if y != 0 {
		goto J
	}
	Z = y
	aa = 0
K:
	z = Z
	A = aa
	goto E
J:
	Y = y + 12
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	aa = bb
	goto K
F:
	n = 0
	ac = 1
	m.StepsLeft = c - 1
	bd = Fn1438(m, A, v, w, n, n, n, ac, x)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == ac {
		goto I
	}
	ad = bd
	goto G
H:
	ae = ad
	goto c
o:
	af = b + 56
	d = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = d
	*(*int64)(unsafe.Add(a, uint32(b+72))) = d
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	ag = b + 16
	*(*int64)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	o = base.B2i32(b == 0)
	p = ag
	goto p
q:
	if o != 0 {
		D = o
		goto b
	}
	B = b & 3
	if B != 0 {
		D = B
		goto b
	}
	C = B
	goto r
s:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		N = b
		O = C
		P = p
		Q = ah
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b+60))) = 2
	E = b + 12
	goto v
w:
	q = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	e = q
	G = q
	H = q
M:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	I = q
O:
	bL = m.G1
	ai = 0
	if base.B2i32(bL == ai)|base.B2i32(I == ai) != 0 {
		goto P
	}
	f = H
Q:
	bO = m.G1
	if bO == 0 {
		goto R
	}
	J = G
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	r = e
	aq = J
U:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(I == 1) != 0 {
		goto V
	}
	as = r
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
d:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		N = b
		O = E
		P = p
		Q = 2
		goto a
	}
	ay = ax
	goto x
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e = bB
	G = bC
	H = bD
	goto M
f:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aw
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	ax = 0
	goto e
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	I = bK
	goto O
P:
	m.StepsLeft = c - 1
	bM = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		at = e
		au = G
		av = H
		aw = 0
		goto f
	}
	f = bM
	goto Q
R:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	J = base.B2i32(e <= 0)
	goto S
T:
	if J != 0 {
		goto d
	}
	K = 2
	aj = int32(uint32(e) >> 3)
	ak = aj | int32(uint32(int32(uint32(e)>>(uint(K)%32))|e|aj)>>(uint(K)%32))
	al = 4
	am = ak | int32(uint32(ak)>>(uint(al)%32))
	an = am | int32(uint32(am)>>8)
	ao = int32(uint32(an) >> 16)
	ap = (an|ao)<<(uint(K)%32) + al
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	r = ap
	aq = ao
	goto U
V:
	m.StepsLeft = c - 1
	bR = Fn1441(m, r, 8)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bS = m.G1
	if bS == ar {
		at = r
		au = aq
		av = f
		aw = ar
		goto f
	}
	as = bR
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	goto d
Y:
	ax = f
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	m.StepsLeft = c
	return b
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, B, C, D, E, F, j, G, H, I, d, e, c, J, K, L int32
	var N, O, P, Q, h, R, k, S, v, T, U, V, w, x, W, X int32
	var l, Y, f, Z, y, g, aa, i, ab, n, ac, ad, o, ae, p, z int32
	var af, A, ag, ah, q, r, s, ai, aj, ak, al, am, an, t, ao, ap int32
	var aq int32
	u = 0
	B = m.G1
	if B == 2 {
		goto e
	}
	d = l0
	e = l1
	c = l2
f:
	J = m.G1
	if J == 2 {
		goto g
	}
	h = u
h:
	R = m.G1
	if R != 0 {
		goto i
	}
	k = base.B2i32(2 <= uint32(d))
j:
	S = m.G1
	if S == 0 {
		goto k
	}
	v = k
l:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(h == w) != 0 {
		goto o
	}
	l = d
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	f = l
c:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	i = c
s:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	o = f
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
	p = o
	z = i
w:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	ah = m.G1
	if ah == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = G
	e = H
	c = I
	goto f
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = s
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = b
	return 0
g:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
	goto h
i:
	k = u
	goto j
k:
	if k != 0 {
		p = d
		z = c
		goto w
	}
	v = base.B2i32(d != 1)
	goto l
m:
	if v != 0 {
		f = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&-3 != 0 {
		f = d
		goto c
	}
	goto n
o:
	x = 1
	m.StepsLeft = b - 1
	W = Fn497(m, x, e, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == x {
		q = d
		r = c
		s = 0
		goto b
	}
	l = W
	goto p
q:
	m.StepsLeft = b
	return l
r:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	i = aa
	goto s
d:
	switch c {
	case 0:
		g = 17863916
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	y = 17865128
D:
	g = y
	goto a
B:
	g = 17863912
	goto a
A:
	g = 17863908
	goto a
C:
	y = 17863836
	goto D
t:
	n = 1
	m.StepsLeft = b - 1
	ac = Fn486(m, f, e, i, n, 249)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == n {
		q = f
		r = i
		s = n
		goto b
	}
	o = ac
	goto u
v:
	m.StepsLeft = b
	return o
x:
	A = 1
	m.StepsLeft = b - 1
	Fn4903(m, p, 0, A)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == A {
		q = p
		r = z
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, f, E, F, z, ba int32
	var bb, bc, bd, be, bf, bg, i, bh, bi, G, bj, n, c, bk, H, bl int32
	var bm, bn, bo, bp, bq, br, o, bs, bt, bu, bv, bw, bx, by, bz, I int32
	var bA, bB, J, bC, K, bD, bE, bF, bG, bH, L, bI, bJ, bK, bL, bM int32
	var N, bN, g, bO, bP, O, bQ, bR, P, bS, Q, j, bT, bU, p, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, q, b3, b4, b5, b6, b7, b8, b9, ca int32
	var R, cb, cc, S, cd, T, ce, cf, cg, ch, ci, U, cj, ck, cl, cm int32
	var cn, V, co, h, cp, cq, W, cr, cs, ct, X, Y, cu, Z, aa, A int32
	var ab, r, s, t, cv, cw, cx, cy, cz, cA, u, cB, cC, cD int32
	var ac, ad, B, ae, af, ag, ah, ai, aj, ak, al, am, C, an, ao, ap int64
	var aq, ar, as, d, cE, at, cF, au, cG, av, cH, aw, cI, ax, cJ, ay int64
	var cK, D, az, v, aA, aB, w, aC, e, aD, aE, x, aF, aG, aH, aI int64
	var y, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0 int64
	k = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	f = l0
	E = k
	F = k
	z = k
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	i = k
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	n = E
	c = F
o:
	bk = m.G1
	H = 0
	if base.B2i32(bk == H)|base.B2i32(i == H) != 0 {
		goto p
	}
	g = n
q:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto r
	}
	O = base.B2i32(g&1 == 0)
s:
	if bO|O != 0 {
		goto t
	}
	j = g >> 1
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	p = f
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	h = p
y:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto z
	}
	W = base.B2i32(h&1 == 0)
A:
	if cp|W != 0 {
		goto B
	}
	Y = h >> 1
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = a6
	E = a9
	F = a7
	z = a8
	goto k
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = t
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	i = bg
	goto m
n:
	bi = m.G0
	G = bi - 16
	m.G0 = G
	bj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = bj
	c = G
	goto o
p:
	bl = m.G1
	if bl == 2 {
		goto E
	}
	o = n
F:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto G
	}
	I = 0
H:
	if base.B2i32(bs == 0)|base.B2i32(I == 0) != 0 {
		goto I
	}
	J = o
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bN = m.G1
	if bN == 1 {
		r = f
		s = n
		t = 0
		goto a
	}
	g = N
	goto q
E:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	o = br
	goto F
L:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + L
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = o
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + L
	N = 0
	goto b
G:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	I = bz
	goto H
I:
	m.StepsLeft = b - 1
	bA = Fn1616(m, o, 1005)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto L
	}
	J = bA
	goto J
K:
	K = 1
	N = J<<(uint(K)%32) | K
	goto b
r:
	O = z
	goto s
t:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 1) != 0 {
		goto M
	}
	Q = g
N:
	j = Q
	goto u
M:
	m.StepsLeft = b - 1
	bR = Fn2657(m, g)
	a = m.M
	b = m.StepsLeft
	P = 1
	bS = m.G1
	if bS == P {
		r = f
		s = g
		t = P
		goto a
	}
	Q = bR
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	bU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = bU
	goto w
x:
	bW = m.G1
	if bW == 2 {
		goto O
	}
	q = p
P:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto Q
	}
	R = 0
R:
	if base.B2i32(b3 == 0)|base.B2i32(R == 0) != 0 {
		goto S
	}
	S = q
T:
	cd = m.G1
	if cd == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		r = p
		s = j
		t = 2
		goto a
	}
	h = V
	goto y
O:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	q = b2
	goto P
V:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + U
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + U
	V = 0
	goto c
Q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	R = ca
	goto R
S:
	m.StepsLeft = b - 1
	cb = Fn1616(m, q, 1005)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto V
	}
	S = cb
	goto T
U:
	T = 1
	V = S<<(uint(T)%32) | T
	goto c
z:
	W = j
	goto A
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	X = h
X:
	Y = X
	goto C
W:
	m.StepsLeft = b - 1
	cs = Fn2657(m, h)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = h
		s = j
		t = 3
		goto a
	}
	X = cs
	goto X
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = 8
	ac = *(*int64)(unsafe.Add(a, _consts[13]))
	aa = c + 16
	ad = *(*int64)(unsafe.Add(a, _consts[14]))
	A = c + Z
	B = ad ^ 7237128888997146477
	ae = ac ^ 7816392313619706465
	af = ac ^ 8317987319222330741
	ag = ad ^ 8387220255154660723
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int64)(unsafe.Add(a, uint32(A)))
	ai = ah ^ ag
	aj = ai + ae
	ak = B + af
	al = ak ^ base.I64_rotl(B, int64(13))
	am = aj + al
	C = am ^ base.I64_rotl(al, int64(17))
	an = base.I64_rotl(ai, int64(16)) ^ aj
	ao = 32
	ap = an + base.I64_rotl(ak, ao)
	aq = base.I64_rotl(an, int64(21)) ^ ap
	ar = base.I64_rotl(am, ao)
	as = ah ^ ap
	ab = A + 8
	if ab != aa {
		A = ab
		B = C
		ae = ar
		af = as
		ag = aq
		goto Y
	}
	d = base.I64_extend_i32_u(Z) << 56
	switch int32(-1) {
	case 0:
		ay = d
		goto d
	case 1:
		ax = d
		goto e
	case 2:
		aw = d
		goto f
	case 3:
		av = d
		goto g
	case 4:
		au = d
		goto h
	case 5:
		at = d
		goto i
	case 6:
		goto Z
	default:
		D = d
	}
aa:
	az = D ^ aq
	v = 16
	aA = ar + az
	aB = base.I64_rotl(az, v) ^ aA
	w = 21
	aC = C + as
	e = 32
	aD = aB + base.I64_rotl(aC, e)
	aE = base.I64_rotl(aB, w) ^ aD
	x = 13
	aF = aC ^ base.I64_rotl(C, x)
	aG = aA + aF
	aH = base.I64_rotl(aG, e) ^ 255 + aE
	aI = base.I64_rotl(aE, v) ^ aH
	y = 17
	aJ = aG ^ base.I64_rotl(aF, y)
	aK = aJ + (D ^ aD)
	aL = base.I64_rotl(aK, e) + aI
	aM = base.I64_rotl(aI, w) ^ aL
	aN = aK ^ base.I64_rotl(aJ, x)
	aO = aN + aH
	aP = base.I64_rotl(aO, e) + aM
	aQ = base.I64_rotl(aM, v) ^ aP
	aR = base.I64_rotl(aN, y) ^ aO
	aS = aR + aL
	aT = base.I64_rotl(aS, e) + aQ
	aU = base.I64_rotl(aQ, w) ^ aT
	aV = base.I64_rotl(aR, x) ^ aS
	aW = aV + aP
	aX = base.I64_rotl(aW, e) + aU
	aY = base.I64_rotl(aV, y) ^ aW
	aZ = base.I64_rotl(aY, x) ^ (aY + aT)
	a0 = aZ + aX
	m.G0 = c + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(aU, v)^aX, w) ^ base.I64_rotl(aZ, y) ^ base.I64_rotl(a0, e) ^ a0)
d:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	D = ay | cK
	goto aa
e:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ay = cJ<<8 | ax
	goto d
f:
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ax = cI<<16 | aw
	goto e
g:
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	aw = cH<<24 | av
	goto f
h:
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	av = cG<<32 | au
	goto g
i:
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	au = cF<<40 | at
	goto h
Z:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	at = cE<<48 | d
	goto i
}
func Fn657(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, Q, R, S, T, U, s, V, W, b, t, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, e, af, ag, ah, ai, aj, g, ak, n, al, am, u int32
	var an, h, v, w, ao, x, ap, aq, j, ar, y, as, z, A, B, k int32
	var at, au, av, C, D, d, f, aw, o, ax, ay, az, aA, aB, E, aC int32
	var aD, F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, p, aN, aO int32
	var q, r, aP, I, aQ, aR, aS, aT, aU, aV, aW, aX, J, aY, aZ, a0 int32
	var K, a1, a2, L, N, O, a3, a4, a5, a6, a7, a8, P, a9, ba, bb int32
	i = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	t = i
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = i
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(b == 0)
h:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto i
	}
	if e != 0 {
		d = b
		f = e
		goto a
	}
	if b&3 != 0 {
		d = b
		f = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah&31 != 12 {
		d = b
		f = e
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(ai-1) {
		d = b
		f = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aj != 17109184 {
		d = b
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if g != 0 {
		goto j
	}
	n = i
k:
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if n < al {
		goto l
	}
	u = 0
m:
	if u != g {
		d = b
		f = g
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	h = g
	v = an
n:
	if v != 0 {
		goto o
	}
	w = 1
p:
	if w != 0 {
		goto q
	}
	B = b
	k = h
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	d = B
	f = k
a:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = V
	t = W
	goto d
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = c
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = ad
	goto f
g:
	e = t
	goto h
i:
	h = e
	v = i
	goto n
j:
	ak = *(*int32)(unsafe.Add(a, uint32(g+68)))
	n = ak & 16777215
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(n*12)+uint32(_consts[17])))
	u = am
	goto m
o:
	w = af
	goto p
q:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(l == x) != 0 {
		goto w
	}
	j = h
x:
	ar = m.G1
	if ar != 0 {
		goto y
	}
	if j < 0 {
		d = b
		f = j
		goto a
	}
	y = b + 16
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	A = as
z:
	B = z
	k = A
	goto r
w:
	m.StepsLeft = c - 1
	ap = Fn603(m, h)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		L = b
		N = h
		O = 0
		goto b
	}
	j = ap
	goto x
y:
	z = b
	A = j
	goto z
s:
	au = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if au == 1 {
		goto A
	}
	D = 0
B:
	m.StepsLeft = c
	return D
A:
	av = *(*int32)(unsafe.Add(a, uint32(k+68)))
	if av&16777216 != 0 {
		goto C
	}
	C = 6
D:
	D = C
	goto B
C:
	C = 0
	goto D
t:
	o = 0
	ax = m.G1
	if ax == 2 {
		goto E
	}
	F = o
	G = o
F:
	aE = m.G1
	if aE == 2 {
		goto G
	}
	H = o
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = F
	r = G
J:
	aP = m.G1
	I = 0
	if base.B2i32(aP == I)|base.B2i32(H == I) != 0 {
		goto K
	}
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
N:
	K = 1
	a1 = m.G1
	if a1 == K {
		L = d
		N = f
		O = K
		goto b
	}
	goto u
E:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aD
	G = aC
	goto F
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto N
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto H
I:
	aM = m.G0
	p = aM - 16
	m.G0 = p
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = c - 1
	aO = Fn2806(m, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	q = aN
	r = p
	goto J
K:
	m.StepsLeft = c - 1
	Fn1016(m, q, 16903374, r)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, f, c, p, O int32
	var P, aK, aL, aM, aN, aO, aP, aQ, h, aR, aS, i, Q, aT, aU, R int32
	var q, B, S, T, aV, j, C, U, D, E, aW, V, aX, W, X, F int32
	var G, k, l, Y, Z, aa, ab, H, I, ac, ad, r, aY, ae, af, aZ int32
	var a0, a1, a2, a3, ag, a4, a5, s, ah, a6, a7, a8, a9, ba, bb, bc int32
	var ai, bd, be, d, aj, bf, t, J, bg, ak, K, bh, bi, al, bj, bk int32
	var bl, bm, bn, bo, bp, am, bq, br, bs, an, bt, u, bu, ao, bv, v int32
	var bw, ap, bx, by, bz, bA, bB, aq, bC, bD, w, ar, bE, bF, bG, bH int32
	var bI, bJ, bK, as, bL, bM, e, at, bN, x, L, bO, au, av, aw, bP int32
	var bQ, ax, bR, bS, bT, bU, bV, bW, bX, ay, bY, bZ, b0, az, b1, N int32
	var b2, b3, b4, b5, y, z, A, b6, b7, b8, b9, ca, cb, n, cc, cd int32
	var ce int32
	_ = b3
	o = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = l0
	c = l1
	p = l2
	O = o
	P = o
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	h = o
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	C = p
	U = o
	D = O
	E = P
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	r = C
m:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(h == ae) != 0 {
		goto n
	}
	u = r
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	v = u
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	N = f
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto u
	}
a:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = aF
	c = aG
	p = aH
	O = aJ
	P = aI
	goto g
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = A
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = aQ
	goto i
j:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q&8192 != 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(i+8)))
	R = aT
	q = aU
x:
	B = 2
	if q == 0 {
		j = B
		goto c
	}
	if c < 0 {
		goto y
	}
	if q <= c {
		j = B
		goto c
	}
	T = c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(R+T<<2)))
	j = aV
c:
	C = j
	U = base.B2i32(j != 2)
	D = i
	E = aS
	goto k
w:
	R = i + 8
	q = int32(uint32(Q)>>15) & 127
	goto x
y:
	S = q + c
	if 0 <= S {
		T = S
		goto z
	}
	j = B
	goto c
l:
	if U != 0 {
		v = C
		goto r
	}
	if c < 0 {
		goto a
	}
	V = c & 16777215
	aX = *(*int32)(unsafe.Add(a, _consts[16]))
	if aX <= V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(V*12)+uint32(_consts[17])))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	F = f
	G = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if l != 0 {
		goto B
	}
	Y = 0
C:
	if Y == 0 {
		goto D
	}
	ab = 1
	if uint32((k-65)&255) < 26 {
		goto E
	}
	H = k
F:
	if uint32((l-65)&255) < 26 {
		goto G
	}
	I = l
H:
	if H == I&255 {
		F = F + ab
		G = G + ab
		goto A
	}
	if base.I32_extend8_s(I) < base.I32_extend8_s(H) {
		goto I
	}
	ac = -1
J:
	ad = ac
K:
	if ad == 0 {
		goto a
	}
	r = X
	goto m
B:
	Y = k
	goto C
D:
	if l&255 != 0 {
		goto L
	}
	Z = 0
M:
	if k != 0 {
		goto N
	}
	aa = Z
O:
	ad = aa
	goto K
L:
	Z = -1
	goto M
N:
	aa = 1
	goto O
E:
	H = k | 32
	goto F
G:
	I = l | 32
	goto H
I:
	ac = 1
	goto J
n:
	af = 0
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	s = r
	ah = af
Q:
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	ai = af
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	t = s
	J = ah
U:
	bg = m.G1
	ak = 0
	if base.B2i32(bg == ak)|base.B2i32(ai == ak) != 0 {
		goto V
	}
	al = t
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = m.G1
	if bt == 1 {
		y = f
		z = r
		A = 0
		goto b
	}
	u = an
	goto o
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = a4
	ah = a5
	goto Q
Y:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = K
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	an = 0
	goto d
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ai = bc
	goto S
T:
	be = m.G0
	d = be - 32
	m.G0 = d
	m.StepsLeft = b - 1
	aj = Fn6046(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	t = d + 12
	J = d
	goto U
V:
	K = 0
	m.StepsLeft = b - 1
	bh = Fn3981(m, t, K, K)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto Y
	}
	al = bh
	goto W
X:
	m.G0 = J + 32
	an = al
	goto d
p:
	m.StepsLeft = b - 1
	Fn181(m, D, c, u)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		y = f
		z = u
		A = ao
		goto b
	}
	goto q
s:
	ap = 0
	bx = m.G1
	if bx == 2 {
		goto Z
	}
	w = f
	ar = ap
aa:
	bE = m.G1
	if bE == 2 {
		goto ab
	}
	as = ap
ac:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
	x = w
	L = ar
ae:
	bO = m.G1
	au = 0
	if base.B2i32(bO == au)|base.B2i32(as == au) != 0 {
		goto af
	}
	ax = x
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		y = f
		z = v
		A = 2
		goto b
	}
	N = az
	goto t
Z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	w = bC
	ar = bD
	goto aa
ai:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aw
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = L
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	az = 0
	goto e
ab:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	as = bK
	goto ac
ad:
	bM = m.G0
	e = bM - 32
	m.G0 = e
	m.StepsLeft = b - 1
	at = Fn6046(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bN
	x = e + 12
	L = e
	goto ae
af:
	av = 1
	aw = 0
	m.StepsLeft = b - 1
	bP = Fn3981(m, x, av, aw)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == av {
		goto ai
	}
	ax = bP
	goto ag
ah:
	m.G0 = L + 32
	az = ax
	goto e
u:
	m.StepsLeft = b - 1
	b3 = Fn1661(m, E, N, v)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		y = N
		z = v
		A = 3
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, a3, a4, a5, a6, o, a7, a8, a9, ba, ag, G, c, p, bb, bc int32
	var bd, be, bf, bg, bh, d, bi, f, bj, bk, ah, ai, bl, bm, bn, bo int32
	var bp, H, bq, br, bs, q, I, aj, bt, bu, bv, bw, bx, by, bz, ak int32
	var bA, bB, J, bC, al, bD, bE, am, bF, bG, bH, bI, bJ, bK, bL, K int32
	var bM, bN, bO, an, bP, e, bQ, ao, L, bR, r, bS, bT, bU, bV, bW int32
	var s, bX, bY, bZ, b0, N, ap, aq, ar, b1, b2, b3, b4, b5, b6, b7 int32
	var O, b8, b9, as, P, at, ca, Q, cb, au, av, cc, R, aw, cd, ax int32
	var ay, ce, g, S, T, t, cf, az, cg, aA, aB, ch, ci, cj, U, ck int32
	var u, V, cl, cm, aC, cn, aD, aE, co, cp, cq, cr, cs, ct, v, cu int32
	var cv, cw, aF, aG, cx, W, cy, aH, X, cz, cA, h, cB, cC, cD, Y int32
	var cE, w, x, cF, i, cG, cH, cI, cJ, cK, y, cL, cM, cN, cO, z int32
	var Z, aI, aJ, cP, cQ, cR, cS, cT, cU, cV, aa, cW, aK, cX, ab, cY int32
	var aL, cZ, ac, c0, aM, c1, ad, A, c2, aN, c3, aO, aP, c4, c5, c6 int32
	var B, c7, aQ, c8, aR, c9, aS, da, db, dc, dd, de, df, C, dg, dh int32
	var di, aT, dj, aU, D, j, dk, dl, aV, aW, dm, dn, do, dp, dq, dr int32
	var aX, ds, dt, ae, E, du, dv, dw, dx, dy, dz, dA, af, dB, aY, dC int32
	var dD, dE, aZ, dF, dG, a0, dH, dI, dJ, dK, dL, dM, a1, dN, dO, dP int32
	var dQ, dR, dS, k, l, n, dT, dU, dV, dW, dX, dY, F, dZ, d0, d1 int32
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	ag = l0
	G = l1
	c = l2
	p = l3
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	d = 0
m:
	bi = m.G1
	if bi != 0 {
		goto n
	}
	f = 2
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bk = m.G1
	ah = 0
	if base.B2i32(bk == ah)|base.B2i32(d == ah) != 0 {
		goto r
	}
	e = f
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	L = c
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	W = L
w:
	cy = m.G1
	if cy == 0 {
		D = e
		j = W
		goto b
	}
	aH = e
	X = W
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	h = aH
z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	Y = X
B:
	cE = m.G1
	if cE == 0 {
		D = h
		j = Y
		goto b
	}
	w = h
	x = Y
c:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	aU = x
D:
	D = w
	j = aU
b:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto E
	}
	aV = base.B2i32(j&-3 == 0)
F:
	if aV != 0 {
		goto G
	}
	aW = 1
H:
	if aW != 0 {
		goto I
	}
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ag = a7
	G = a8
	c = a9
	p = ba
	goto k
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = n
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	m.StepsLeft = b
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	d = bh
	goto m
n:
	f = ag
	goto o
p:
	switch c {
	case 0:
		w = f
		x = c
		goto c
	case 1:
		aH = f
		X = c
		goto x
	default:
	}
	goto q
r:
	ai = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	q = c
	I = p
	aj = ai
M:
	bt = m.G1
	if bt == 2 {
		goto N
	}
	ak = ai
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	J = aj
Q:
	bC = m.G1
	al = 0
	if base.B2i32(bC == al)|base.B2i32(ak == al) != 0 {
		goto R
	}
	am = q
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		k = f
		l = c
		n = 0
		goto a
	}
	e = an
	goto s
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q = bq
	I = br
	aj = bs
	goto M
U:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	an = 0
	goto d
N:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ak = bz
	goto O
P:
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	J = bB
	goto Q
R:
	m.StepsLeft = b - 1
	bD = Fn172(m, J, q, I)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto U
	}
	am = bD
	goto S
T:
	an = am
	goto d
t:
	ao = base.B2i32(c < 2)
	if c < 2 {
		w = e
		x = ao
		goto c
	}
	L = ao
	goto u
v:
	r = 0
	bS = m.G1
	if bS == 2 {
		goto V
	}
	N = e
	ap = r
	aq = r
	ar = r
W:
	b1 = m.G1
	if b1 == 2 {
		goto X
	}
	O = r
Y:
	b8 = m.G1
	if b8 == 0 {
		goto Z
	}
	g = N
	S = ap
	T = aq
	t = ar
aa:
	cf = m.G1
	if g != 0 {
		goto ab
	}
	az = 1
ac:
	if az != 0 {
		goto ad
	}
ae:
	cj = m.G1
	if cj != 0 {
		goto af
	}
	U = t + 12
ag:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(O == 1) != 0 {
		goto ah
	}
	aC = g
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	cx = m.G1
	if cx == aG {
		k = e
		l = L
		n = aG
		goto a
	}
	W = aF
	goto w
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	N = bX
	ap = b0
	aq = bY
	ar = bZ
	goto W
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aE
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = S
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aF = 0
	goto e
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	O = b7
	goto Y
Z:
	b9 = m.G0
	as = 16
	P = b9 - as
	m.G0 = P
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	ca = *(*int32)(unsafe.Add(a, uint32(at+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(ca+as)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	au = cb & 2
	if au == 0 {
		goto ak
	}
	ax = Q
	ay = au
al:
	ce = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	g = ce
	S = at
	T = ay
	t = P
	goto aa
ak:
	av = Q
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(av-4)))
	R = cc & -4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cd = base.B2i32(aw&2 == 0)
	if aw&2 == 0 {
		av = R
		goto am
	}
	ax = R
	ay = cd
	goto al
ab:
	az = cf
	goto ac
ad:
	cg = m.G1
	aA = 0
	if base.B2i32(cg == aA)|base.B2i32(O == aA) != 0 {
		goto an
	}
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
	goto ae
an:
	aB = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aB)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aD = T
		aE = aB
		goto f
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	U = T
	goto ag
ah:
	u = 1
	V = 0
	m.StepsLeft = b - 1
	cl = Fn5056(m, S, g, u, U, V, V, V, u)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == u {
		aD = U
		aE = u
		goto f
	}
	aC = cl
	goto ai
aj:
	m.G0 = t + 16
	aF = aC
	goto e
y:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	h = cA
	goto z
A:
	m.StepsLeft = b - 1
	cC = Fn5057(m, h)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		k = h
		l = X
		n = 2
		goto a
	}
	Y = cC
	goto B
C:
	i = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	z = i
	Z = i
	aI = i
	aJ = i
ar:
	cP = m.G1
	if cP == 2 {
		goto as
	}
	aa = i
at:
	cW = m.G1
	if cW == 0 {
		goto au
	}
	ad = aI
	A = aJ
av:
	c2 = m.G1
	if A != 0 {
		goto aw
	}
	aN = 1
ax:
	if aN != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aa == 1) != 0 {
		goto aA
	}
	aR = z
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		k = w
		l = x
		n = 3
		goto a
	}
	aU = aT
	goto D
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cL
	Z = cM
	aI = cO
	aJ = cN
	goto ar
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aS
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	aT = 0
	goto g
as:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aa = cV
	goto at
au:
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	cX = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(cX+16)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cY&2 == 0 {
		goto aD
	}
	aM = ab
aE:
	c1 = *(*int32)(unsafe.Add(a, uint32(aM-4)))
	ad = aK
	A = c1
	goto av
aD:
	aL = ab
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	ac = cZ & -4
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c0&2 == 0 {
		aL = ac
		goto aF
	}
	aM = ac
	goto aE
aw:
	aN = c2
	goto ax
ay:
	c3 = m.G1
	aO = 0
	if base.B2i32(c3 == aO)|base.B2i32(aa == aO) != 0 {
		goto aG
	}
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
	goto az
aG:
	aP = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aP)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aS = aP
		goto h
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	B = 0
	m.StepsLeft = b - 1
	c7 = Fn5056(m, ad, A, z, Z, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c8 = m.G1
	if c8 == aQ {
		aS = aQ
		goto h
	}
	aR = c7
	goto aB
aC:
	aT = aR
	goto g
E:
	aV = j
	goto F
G:
	aW = dk
	goto H
I:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 4) != 0 {
		goto aJ
	}
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
	goto J
aJ:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	ae = D
	E = G
aN:
	du = m.G1
	if du == 2 {
		goto aO
	}
	af = 0
aP:
	dB = m.G1
	aY = 0
	if base.B2i32(dB == aY)|base.B2i32(af == aY) != 0 {
		goto aQ
	}
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
aT:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(af == 1) != 0 {
		goto aU
	}
aV:
	dG = m.G1
	if dG == 0 {
		goto aW
	}
aX:
	dQ = m.G1
	if dQ == 1 {
		k = D
		l = j
		n = 4
		goto a
	}
	goto aK
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aX)))
	dt = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ae = ds
	E = dt
	goto aN
i:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ae
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = E
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	goto aX
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	af = dA
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn811(m, E, ae)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		a0 = 0
		goto i
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(E+16))) = 1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5133(m)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dF = m.G1
	if dF == aZ {
		a0 = aZ
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b
	return 2
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, aL, aM, aN, aO, v, aP, aQ, aR, aS, Q, c, k, w, aT, aU int32
	var aV, aW, aX, aY, aZ, d, a0, x, a1, a2, a3, R, S, a4, a5, a6 int32
	var a7, a8, E, a9, ba, bb, y, F, T, bc, bd, be, bf, bg, bh, bi int32
	var U, bj, bk, G, bl, V, bm, bn, W, bo, bp, bq, br, bs, bt, bu int32
	var H, bv, bw, bx, X, by, Y, l, bz, bA, e, bB, z, bC, bD, bE int32
	var bF, bG, n, bH, bI, bJ, bK, bL, o, p, Z, aa, ab, bM, bN, bO int32
	var bP, bQ, bR, bS, I, bT, bU, ac, A, B, q, bV, ad, bW, ae, bX int32
	var bY, r, bZ, J, b0, b1, K, b2, b3, af, L, b4, ag, ah, ai, b5 int32
	var aj, ak, al, b6, b7, b8, b9, ca, cb, s, cc, cd, ce, am, an, cf int32
	var N, cg, ch, t, ao, ci, ap, cj, ck, cl, cm, cn, co, cp, aq, cq int32
	var cr, cs, ct, cu, cv, cw, ar, cx, cy, cz, as, f, cA, at, cB, au int32
	var cC, cD, av, aw, cE, cF, cG, cH, cI, cJ, ax, cK, cL, cM, cN, cO int32
	var O, cP, u, cQ, ay, cR, cS, cT, cU, cV, az, cW, cX, C, g, cY int32
	var cZ, c0, c1, c2, c3, c4, aA, c5, aB, c6, c7, aC, c8, c9, da, db int32
	var dc, dd, de, aD, df, dg, dh, di, dj, aE, dk, dl, dm, dn, do, dp int32
	var dq, aF, dr, ds, dt, du, dv, dw, dx, aG, dy, dz, P, dA, aH, dB int32
	var dC, dD, dE, dF, dG, dH, aI, dI, dJ, dK, dL, dM, dN, dO, aJ, dP int32
	var dQ, dR, h, i, j, dS, dT, dU, dV, dW, dX, D, dY, dZ, d0 int32
	aK = m.G1
	if aK == 2 {
		goto h
	}
	Q = l0
	c = l1
	k = l2
	w = l3
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	d = 0
k:
	a0 = m.G1
	if a0 != 0 {
		goto l
	}
	x = 2
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
o:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(d == R) != 0 {
		goto p
	}
	Y = x
q:
	l = Y
d:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	e = k
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	N = l
u:
	cg = m.G1
	ch = m.G1
	if ch != 0 {
		goto v
	}
	t = base.B2i32(N == 0)
w:
	if t != 0 {
		goto x
	}
	ao = 1
y:
	if ao != 0 {
		goto z
	}
	aJ = t
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 5) != 0 {
		goto B
	}
C:
	dR = m.G1
	if dR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = aP
	c = aQ
	k = aR
	w = aS
	goto i
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = j
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	d = aZ
	goto k
l:
	x = Q
	goto m
n:
	switch k {
	case 0:
		l = x
		goto d
	case 1:
		goto E
	default:
	}
	goto o
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	l = a2
	goto d
p:
	S = 0
	a4 = m.G1
	if a4 == 2 {
		goto F
	}
	y = k
	F = w
	T = S
G:
	bc = m.G1
	if bc == 2 {
		goto H
	}
	U = S
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	G = T
K:
	bl = m.G1
	V = 0
	if base.B2i32(bl == V)|base.B2i32(U == V) != 0 {
		goto L
	}
	W = y
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		h = x
		i = k
		j = 0
		goto a
	}
	Y = X
	goto q
F:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	y = a9
	F = ba
	T = bb
	goto G
O:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	X = 0
	goto e
H:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	U = bi
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bk
	goto K
L:
	m.StepsLeft = b - 1
	bm = Fn172(m, G, y, F)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto O
	}
	W = bm
	goto M
N:
	X = W
	goto e
r:
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = bA
	goto s
t:
	z = 0
	bC = m.G1
	if bC == 2 {
		goto P
	}
	o = l
	p = e
	Z = z
	aa = z
	ab = z
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	I = z
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	A = Z
	B = aa
	q = ab
U:
	bV = m.G1
	if B != 0 {
		goto V
	}
	ad = 1
W:
	if ad != 0 {
		goto X
	}
	ai = A
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 1
	cf = m.G1
	if cf == an {
		h = l
		i = e
		j = an
		goto a
	}
	N = am
	goto u
P:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bH
	p = bL
	Z = bI
	aa = bJ
	ab = bK
	goto Q
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = al
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	am = 0
	goto f
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	I = bS
	goto S
T:
	bU = m.G0
	ac = bU - 16
	m.G0 = ac
	A = 6
	B = base.B2i32(o == p)
	q = ac
	goto U
V:
	ad = bV
	goto W
X:
	bW = m.G1
	ae = 0
	if base.B2i32(bW == ae)|base.B2i32(I == ae) != 0 {
		goto aa
	}
	r = A
ab:
	bZ = m.G1
	if bZ != 0 {
		goto ac
	}
	J = base.B2i32(r != 10)
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
af:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(I == 1) != 0 {
		goto ag
	}
	af = r
ah:
	L = af
ai:
	b4 = m.G1
	if b4 != 0 {
		goto aj
	}
	if L&-3 != 0 {
		goto ak
	}
	ag = 0
al:
	ah = ag
am:
	ai = ah
	goto Y
aa:
	m.StepsLeft = b - 1
	bX = Fn4917(m, o, p)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aj = A
		ak = B
		al = 0
		goto g
	}
	r = bX
	goto ab
ac:
	J = B
	goto ad
ae:
	if J != 0 {
		L = r
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto af
ag:
	K = 1
	m.StepsLeft = b - 1
	b2 = Fn5050(m, o, 140, K, q)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == K {
		aj = r
		ak = J
		al = K
		goto g
	}
	af = b2
	goto ah
aj:
	ah = L
	goto am
ak:
	ag = 6
	goto al
Z:
	m.G0 = q + 16
	am = ai
	goto f
v:
	t = N
	goto w
x:
	ao = cg
	goto y
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 2) != 0 {
		goto an
	}
	u = t
ao:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto ap
	}
aq:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto ar
	}
as:
	dO = m.G1
	if dO == 0 {
		goto at
	}
	aJ = u
	goto A
an:
	ap = 0
	cj = m.G1
	if cj == 2 {
		goto au
	}
	aq = ap
av:
	cq = m.G1
	if cq == 2 {
		goto aw
	}
	ar = ap
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	as = c
	f = aq
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
aB:
	cB = m.G1
	au = 0
	if base.B2i32(cB == au)|base.B2i32(ar == au) != 0 {
		goto aC
	}
	av = f
aD:
	aw = av
aE:
	cE = m.G1
	if cE == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cP = m.G1
	if cP == 1 {
		h = t
		i = e
		j = 2
		goto a
	}
	u = O
	goto ao
au:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aq = cp
	goto av
aG:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + ax
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = f
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + ax
	O = 0
	goto c
aw:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ar = cw
	goto ax
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = cz & 1
	f = cy
	goto az
aA:
	if as != 0 {
		aw = f
		goto aE
	}
	if !(uint32(f) <= 1073741823) {
		goto aB
	}
	at = 1
	O = f<<(uint(at)%32) | at
	goto c
aC:
	m.StepsLeft = b - 1
	cC = Fn359(m, f)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aG
	}
	av = cC
	goto aD
aF:
	O = aw
	goto c
ap:
	ay = 0
	cR = m.G1
	if cR == 2 {
		goto aH
	}
	C = c
	g = u
aI:
	cY = m.G1
	if cY == 2 {
		goto aJ
	}
	aA = ay
aK:
	c5 = m.G1
	if c5 == 0 {
		goto aL
	}
	aB = ay
aM:
	c6 = m.G1
	if c6 == 0 {
		goto aN
	}
aO:
	c7 = m.G1
	aC = 0
	if base.B2i32(c7 == aC)|base.B2i32(aA == aC) != 0 {
		goto aP
	}
b:
	di = m.G1
	if di == 1 {
		h = u
		i = e
		j = 3
		goto a
	}
	goto aq
aH:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	C = cW
	g = cX
	goto aI
aQ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	goto b
aJ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aA = c4
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = g
	aB = base.B2i32(g == 0)
	goto aM
aN:
	if aB != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1499(m, C, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aQ
	}
	goto b
ar:
	aE = 0
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	aF = aE
aS:
	dr = m.G1
	if dr == 2 {
		goto aT
	}
	aG = aE
aU:
	dy = m.G1
	if dy == 0 {
		goto aV
	}
	P = aF
aW:
	dA = m.G1
	aH = 0
	if base.B2i32(dA == aH)|base.B2i32(aG == aH) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
a0:
	dN = m.G1
	if dN == 1 {
		h = u
		i = e
		j = 4
		goto a
	}
	goto as
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aF = dq
	goto aS
a1:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + aI
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = P
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + aI
	goto a0
aT:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aG = dx
	goto aU
aV:
	dz = *(*int32)(unsafe.Add(a, _consts[10]))
	P = dz
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5134(m, P, 2)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn808(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = aJ
		i = e
		j = 5
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 2
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, aV, aW, aX, aY, o, aZ, a0, a1, a2, ad, F, c, p, a3, a4 int32
	var a5, a6, a7, a8, a9, d, ba, f, bb, bc, ae, af, bd, be, bf, bg int32
	var bh, G, bi, bj, bk, q, H, ag, bl, bm, bn, bo, bp, bq, br, ah int32
	var bs, bt, I, bu, ai, bv, bw, aj, bx, by, bz, bA, bB, bC, bD, J int32
	var bE, bF, bG, ak, bH, e, bI, al, K, bJ, r, bK, bL, bM, bN, bO int32
	var s, bP, bQ, bR, bS, L, am, an, ao, bT, bU, bV, bW, bX, bY, bZ int32
	var N, b0, b1, ap, O, aq, b2, P, b3, ar, as, b4, Q, at, b5, au int32
	var av, b6, g, R, S, t, b7, aw, b8, ax, ay, b9, ca, cb, T, cc int32
	var u, U, cd, ce, az, cf, aA, aB, cg, ch, ci, cj, ck, cl, v, cm int32
	var cn, co, aC, aD, cp, V, cq, aE, W, cr, cs, h, ct, cu, cv, X int32
	var cw, w, x, cx, i, cy, cz, cA, cB, cC, y, cD, cE, cF, cG, z int32
	var Y, aF, aG, cH, cI, cJ, cK, cL, cM, cN, Z, cO, aH, cP, aa, cQ int32
	var aI, cR, ab, cS, aJ, cT, ac, A, cU, aK, cV, aL, aM, cW, cX, cY int32
	var B, cZ, aN, c0, aO, c1, aP, c2, c3, c4, c5, c6, c7, C, c8, c9 int32
	var da, aQ, db, aR, D, j, dc, dd, aS, aT, de, df, dg, dh, k, l int32
	var n, di, dj, dk, dl, dm, dn, E, do, dp, dq int32
	_ = df
	aU = m.G1
	if aU == 2 {
		goto i
	}
	ad = l0
	F = l1
	c = l2
	p = l3
j:
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	d = 0
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	f = 2
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
p:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(d == ae) != 0 {
		goto q
	}
	e = f
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	K = c
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	V = K
v:
	cq = m.G1
	if cq == 0 {
		D = e
		j = V
		goto b
	}
	aE = e
	W = V
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	h = aE
y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	X = W
A:
	cw = m.G1
	if cw == 0 {
		D = h
		j = X
		goto b
	}
	w = h
	x = X
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	aR = x
C:
	D = w
	j = aR
b:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto D
	}
	aS = base.B2i32(j&-3 == 0)
E:
	if aS != 0 {
		goto F
	}
	aT = 1
G:
	if aT != 0 {
		goto H
	}
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = aZ
	F = a0
	c = a1
	p = a2
	goto j
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = n
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	m.StepsLeft = b
	return 0
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto l
m:
	f = ad
	goto n
o:
	switch c {
	case 0:
		w = f
		x = c
		goto c
	case 1:
		aE = f
		W = c
		goto w
	default:
	}
	goto p
q:
	af = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	q = c
	H = p
	ag = af
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	ah = af
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	I = ag
P:
	bu = m.G1
	ai = 0
	if base.B2i32(bu == ai)|base.B2i32(ah == ai) != 0 {
		goto Q
	}
	aj = q
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		k = f
		l = c
		n = 0
		goto a
	}
	e = ak
	goto r
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	q = bi
	H = bj
	ag = bk
	goto L
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	ak = 0
	goto d
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto N
O:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	I = bt
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn172(m, I, q, H)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	aj = bv
	goto R
S:
	ak = aj
	goto d
s:
	al = base.B2i32(c < 2)
	if c < 2 {
		w = e
		x = al
		goto c
	}
	K = al
	goto t
u:
	r = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	L = e
	am = r
	an = r
	ao = r
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	N = r
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	g = L
	R = am
	S = an
	t = ao
Z:
	b7 = m.G1
	if g != 0 {
		goto aa
	}
	aw = 1
ab:
	if aw != 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb != 0 {
		goto ae
	}
	T = t + 12
af:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(N == 1) != 0 {
		goto ag
	}
	az = g
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	cp = m.G1
	if cp == aD {
		k = e
		l = K
		n = aD
		goto a
	}
	V = aC
	goto v
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	L = bP
	am = bS
	an = bQ
	ao = bR
	goto V
f:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aC = 0
	goto e
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	N = bZ
	goto X
Y:
	b1 = m.G0
	ap = 16
	O = b1 - ap
	m.G0 = O
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	b2 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	P = *(*int32)(unsafe.Add(a, uint32(b2+ap)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ar = b3 & 2
	if ar == 0 {
		goto aj
	}
	au = P
	av = ar
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(au-4)))
	g = b6
	R = aq
	S = av
	t = O
	goto Z
aj:
	as = P
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(as-4)))
	Q = b4 & -4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b5 = base.B2i32(at&2 == 0)
	if at&2 == 0 {
		as = Q
		goto al
	}
	au = Q
	av = b5
	goto ak
aa:
	aw = b7
	goto ab
ac:
	b8 = m.G1
	ax = 0
	if base.B2i32(b8 == ax)|base.B2i32(N == ax) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	goto ad
am:
	ay = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, ay)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aA = S
		aB = ay
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	T = S
	goto af
ag:
	u = 1
	U = 0
	m.StepsLeft = b - 1
	cd = Fn5056(m, R, g, u, T, U, U, U, u)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == u {
		aA = T
		aB = u
		goto f
	}
	az = cd
	goto ah
ai:
	m.G0 = t + 16
	aC = az
	goto e
x:
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	h = cs
	goto y
z:
	m.StepsLeft = b - 1
	cu = Fn5057(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = h
		l = W
		n = 2
		goto a
	}
	X = cu
	goto A
B:
	i = 0
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	z = i
	Y = i
	aF = i
	aG = i
aq:
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	Z = i
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	ac = aF
	A = aG
au:
	cU = m.G1
	if A != 0 {
		goto av
	}
	aK = 1
aw:
	if aK != 0 {
		goto ax
	}
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aO = z
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		k = w
		l = x
		n = 3
		goto a
	}
	aR = aQ
	goto C
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cD
	Y = cE
	aF = cG
	aG = cF
	goto aq
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aP
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aQ = 0
	goto g
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Z = cN
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	cP = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cQ&2 == 0 {
		goto aC
	}
	aJ = aa
aD:
	cT = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	ac = aH
	A = cT
	goto au
aC:
	aI = aa
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	ab = cR & -4
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS&2 == 0 {
		aI = ab
		goto aE
	}
	aJ = ab
	goto aD
av:
	aK = cU
	goto aw
ax:
	cV = m.G1
	aL = 0
	if base.B2i32(cV == aL)|base.B2i32(Z == aL) != 0 {
		goto aF
	}
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	goto ay
aF:
	aM = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aM)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aP = aM
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	B = 0
	m.StepsLeft = b - 1
	cZ = Fn5056(m, ac, A, z, Y, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	aN = 1
	c0 = m.G1
	if c0 == aN {
		aP = aN
		goto h
	}
	aO = cZ
	goto aA
aB:
	aQ = aO
	goto g
D:
	aS = j
	goto E
F:
	aT = dc
	goto G
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 4) != 0 {
		goto aI
	}
aJ:
	goto I
aI:
	m.StepsLeft = b - 1
	df = Fn183(m, F, D)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = D
		l = j
		n = 4
		goto a
	}
	goto aJ
J:
	m.StepsLeft = b
	return 2
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, aV, aW, aX, aY, o, aZ, a0, a1, a2, ad, F, c, p, a3, a4 int32
	var a5, a6, a7, a8, a9, d, ba, f, bb, bc, ae, af, bd, be, bf, bg int32
	var bh, G, bi, bj, bk, q, H, ag, bl, bm, bn, bo, bp, bq, br, ah int32
	var bs, bt, I, bu, ai, bv, bw, aj, bx, by, bz, bA, bB, bC, bD, J int32
	var bE, bF, bG, ak, bH, e, bI, al, K, bJ, r, bK, bL, bM, bN, bO int32
	var s, bP, bQ, bR, bS, L, am, an, ao, bT, bU, bV, bW, bX, bY, bZ int32
	var N, b0, b1, ap, O, aq, b2, P, b3, ar, as, b4, Q, at, b5, au int32
	var av, b6, g, R, S, t, b7, aw, b8, ax, ay, b9, ca, cb, T, cc int32
	var u, U, cd, ce, az, cf, aA, aB, cg, ch, ci, cj, ck, cl, v, cm int32
	var cn, co, aC, aD, cp, V, cq, aE, W, cr, cs, h, ct, cu, cv, X int32
	var cw, w, x, cx, i, cy, cz, cA, cB, cC, y, cD, cE, cF, cG, z int32
	var Y, aF, aG, cH, cI, cJ, cK, cL, cM, cN, Z, cO, aH, cP, aa, cQ int32
	var aI, cR, ab, cS, aJ, cT, ac, A, cU, aK, cV, aL, aM, cW, cX, cY int32
	var B, cZ, aN, c0, aO, c1, aP, c2, c3, c4, c5, c6, c7, C, c8, c9 int32
	var da, aQ, db, aR, D, j, dc, dd, aS, aT, de, df, dg, dh, k, l int32
	var n, di, dj, dk, dl, dm, dn, E, do, dp, dq int32
	_ = df
	aU = m.G1
	if aU == 2 {
		goto i
	}
	ad = l0
	F = l1
	c = l2
	p = l3
j:
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	d = 0
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	f = 2
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
p:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(d == ae) != 0 {
		goto q
	}
	e = f
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	K = c
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	V = K
v:
	cq = m.G1
	if cq == 0 {
		D = e
		j = V
		goto b
	}
	aE = e
	W = V
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	h = aE
y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	X = W
A:
	cw = m.G1
	if cw == 0 {
		D = h
		j = X
		goto b
	}
	w = h
	x = X
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	aR = x
C:
	D = w
	j = aR
b:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto D
	}
	aS = j & -3
E:
	if aS != 0 {
		goto F
	}
	aT = 1
G:
	if aT != 0 {
		goto H
	}
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ad = aZ
	F = a0
	c = a1
	p = a2
	goto j
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = n
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	m.StepsLeft = b
	return 0
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto l
m:
	f = ad
	goto n
o:
	switch c {
	case 0:
		w = f
		x = c
		goto c
	case 1:
		aE = f
		W = c
		goto w
	default:
	}
	goto p
q:
	af = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	q = c
	H = p
	ag = af
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	ah = af
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	I = ag
P:
	bu = m.G1
	ai = 0
	if base.B2i32(bu == ai)|base.B2i32(ah == ai) != 0 {
		goto Q
	}
	aj = q
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		k = f
		l = c
		n = 0
		goto a
	}
	e = ak
	goto r
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	q = bi
	H = bj
	ag = bk
	goto L
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	ak = 0
	goto d
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto N
O:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	I = bt
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn172(m, I, q, H)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	aj = bv
	goto R
S:
	ak = aj
	goto d
s:
	al = base.B2i32(c < 2)
	if c < 2 {
		w = e
		x = al
		goto c
	}
	K = al
	goto t
u:
	r = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	L = e
	am = r
	an = r
	ao = r
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	N = r
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	g = L
	R = am
	S = an
	t = ao
Z:
	b7 = m.G1
	if g != 0 {
		goto aa
	}
	aw = 1
ab:
	if aw != 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb != 0 {
		goto ae
	}
	T = t + 12
af:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(N == 1) != 0 {
		goto ag
	}
	az = g
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	cp = m.G1
	if cp == aD {
		k = e
		l = K
		n = aD
		goto a
	}
	V = aC
	goto v
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	L = bP
	am = bS
	an = bQ
	ao = bR
	goto V
f:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aC = 0
	goto e
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	N = bZ
	goto X
Y:
	b1 = m.G0
	ap = 16
	O = b1 - ap
	m.G0 = O
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	b2 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	P = *(*int32)(unsafe.Add(a, uint32(b2+ap)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ar = b3 & 2
	if ar == 0 {
		goto aj
	}
	au = P
	av = ar
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(au-4)))
	g = b6
	R = aq
	S = av
	t = O
	goto Z
aj:
	as = P
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(as-4)))
	Q = b4 & -4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b5 = base.B2i32(at&2 == 0)
	if at&2 == 0 {
		as = Q
		goto al
	}
	au = Q
	av = b5
	goto ak
aa:
	aw = b7
	goto ab
ac:
	b8 = m.G1
	ax = 0
	if base.B2i32(b8 == ax)|base.B2i32(N == ax) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	goto ad
am:
	ay = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, ay)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aA = S
		aB = ay
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	T = S
	goto af
ag:
	u = 1
	U = 0
	m.StepsLeft = b - 1
	cd = Fn5056(m, R, g, u, T, U, U, U, u)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == u {
		aA = T
		aB = u
		goto f
	}
	az = cd
	goto ah
ai:
	m.G0 = t + 16
	aC = az
	goto e
x:
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	h = cs
	goto y
z:
	m.StepsLeft = b - 1
	cu = Fn5057(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = h
		l = W
		n = 2
		goto a
	}
	X = cu
	goto A
B:
	i = 0
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	z = i
	Y = i
	aF = i
	aG = i
aq:
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	Z = i
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	ac = aF
	A = aG
au:
	cU = m.G1
	if A != 0 {
		goto av
	}
	aK = 1
aw:
	if aK != 0 {
		goto ax
	}
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aO = z
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		k = w
		l = x
		n = 3
		goto a
	}
	aR = aQ
	goto C
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cD
	Y = cE
	aF = cG
	aG = cF
	goto aq
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aP
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aQ = 0
	goto g
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Z = cN
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	cP = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cQ&2 == 0 {
		goto aC
	}
	aJ = aa
aD:
	cT = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	ac = aH
	A = cT
	goto au
aC:
	aI = aa
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	ab = cR & -4
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cS&2 == 0 {
		aI = ab
		goto aE
	}
	aJ = ab
	goto aD
av:
	aK = cU
	goto aw
ax:
	cV = m.G1
	aL = 0
	if base.B2i32(cV == aL)|base.B2i32(Z == aL) != 0 {
		goto aF
	}
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	goto ay
aF:
	aM = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aM)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aP = aM
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	B = 0
	m.StepsLeft = b - 1
	cZ = Fn5056(m, ac, A, z, Y, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	aN = 1
	c0 = m.G1
	if c0 == aN {
		aP = aN
		goto h
	}
	aO = cZ
	goto aA
aB:
	aQ = aO
	goto g
D:
	aS = j
	goto E
F:
	aT = dc
	goto G
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 4) != 0 {
		goto aI
	}
aJ:
	goto I
aI:
	m.StepsLeft = b - 1
	df = Fn183(m, F, D)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = D
		l = j
		n = 4
		goto a
	}
	goto aJ
J:
	m.StepsLeft = b
	return 2
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, af, d, c, q, a4, a5 int32
	var a6, a7, a8, a9, ba, e, bb, g, bc, bd, ag, ah, be, bf, bg, bh int32
	var bi, H, bj, bk, bl, r, I, ai, bm, bn, bo, bp, bq, br, bs, aj int32
	var bt, bu, J, bv, ak, bw, bx, al, by, bz, bA, bB, bC, bD, bE, K int32
	var bF, bG, bH, am, bI, f, bJ, an, L, bK, s, bL, bM, bN, bO, bP int32
	var t, bQ, bR, bS, bT, N, ao, ap, aq, bU, bV, bW, bX, bY, bZ, b0 int32
	var O, b1, b2, ar, P, as, b3, Q, b4, at, au, b5, R, av, b6, aw int32
	var ax, b7, h, S, T, u, b8, ay, b9, az, aA, ca, cb, cc, U, cd int32
	var v, V, ce, cf, aB, cg, aC, aD, ch, ci, cj, ck, cl, cm, w, cn int32
	var co, cp, aE, aF, cq, W, cr, aG, X, cs, ct, i, cu, cv, cw, Y int32
	var cx, x, y, cy, j, cz, cA, cB, cC, cD, z, cE, cF, cG, cH, A int32
	var Z, aH, aI, cI, cJ, cK, cL, cM, cN, cO, aa, cP, aJ, cQ, ab, cR int32
	var aK, cS, ac, cT, aL, cU, ad, B, cV, aM, cW, aN, aO, cX, cY, cZ int32
	var C, c0, aP, c1, aQ, c2, aR, c3, c4, c5, c6, c7, c8, D, c9, da int32
	var db, aS, dc, aT, E, F, dd, aU, de, ae, df, dg, dh, di, k, l int32
	var n, o, dj, dk, dl, dm, dn, do, G, dp, dq, dr int32
	_ = dg
	aV = m.G1
	if aV == 2 {
		goto i
	}
	af = l0
	d = l1
	c = l2
	q = l3
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	e = 0
l:
	bb = m.G1
	if bb != 0 {
		goto m
	}
	g = 2
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
p:
	bd = m.G1
	ag = 0
	if base.B2i32(bd == ag)|base.B2i32(e == ag) != 0 {
		goto q
	}
	f = g
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	L = c
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	W = L
v:
	cr = m.G1
	if cr == 0 {
		E = f
		F = W
		goto b
	}
	aG = f
	X = W
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	i = aG
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	Y = X
A:
	cx = m.G1
	if cx == 0 {
		E = i
		F = Y
		goto b
	}
	x = i
	y = Y
c:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	aT = y
C:
	E = x
	F = aT
b:
	dd = m.G1
	if dd == 0 {
		goto D
	}
	ae = d
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	af = a0
	d = a1
	c = a2
	q = a3
	goto j
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = o
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	e = ba
	goto l
m:
	g = af
	goto n
o:
	switch c {
	case 0:
		x = g
		y = c
		goto c
	case 1:
		aG = g
		X = c
		goto w
	default:
	}
	goto p
q:
	ah = 0
	be = m.G1
	if be == 2 {
		goto I
	}
	r = c
	I = q
	ai = ah
J:
	bm = m.G1
	if bm == 2 {
		goto K
	}
	aj = ah
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	J = ai
N:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(aj == ak) != 0 {
		goto O
	}
	al = r
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		k = g
		l = d
		n = c
		o = 0
		goto a
	}
	f = am
	goto r
I:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = bj
	I = bk
	ai = bl
	goto J
R:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	am = 0
	goto d
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	aj = bs
	goto L
M:
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	J = bu
	goto N
O:
	m.StepsLeft = b - 1
	bw = Fn172(m, J, r, I)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto R
	}
	al = bw
	goto P
Q:
	am = al
	goto d
s:
	an = base.B2i32(c < 2)
	if c < 2 {
		x = f
		y = an
		goto c
	}
	L = an
	goto t
u:
	s = 0
	bL = m.G1
	if bL == 2 {
		goto S
	}
	N = f
	ao = s
	ap = s
	aq = s
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	O = s
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	h = N
	S = ao
	T = ap
	u = aq
X:
	b8 = m.G1
	if h != 0 {
		goto Y
	}
	ay = 1
Z:
	if ay != 0 {
		goto aa
	}
ab:
	cc = m.G1
	if cc != 0 {
		goto ac
	}
	U = u + 12
ad:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(O == 1) != 0 {
		goto ae
	}
	aB = h
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cq = m.G1
	if cq == aF {
		k = f
		l = d
		n = L
		o = aF
		goto a
	}
	W = aE
	goto v
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	N = bQ
	ao = bT
	ap = bR
	aq = bS
	goto T
f:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aD
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	aE = 0
	goto e
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	O = b0
	goto V
W:
	b2 = m.G0
	ar = 16
	P = b2 - ar
	m.G0 = P
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	b3 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(b3+ar)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	at = b4 & 2
	if at == 0 {
		goto ah
	}
	aw = Q
	ax = at
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	h = b7
	S = as
	T = ax
	u = P
	goto X
ah:
	au = Q
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(au-4)))
	R = b5 & -4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	b6 = base.B2i32(av&2 == 0)
	if av&2 == 0 {
		au = R
		goto aj
	}
	aw = R
	ax = b6
	goto ai
Y:
	ay = b8
	goto Z
aa:
	b9 = m.G1
	az = 0
	if base.B2i32(b9 == az)|base.B2i32(O == az) != 0 {
		goto ak
	}
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	goto ab
ak:
	aA = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aA)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aC = T
		aD = aA
		goto f
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	U = T
	goto ad
ae:
	v = 1
	V = 0
	m.StepsLeft = b - 1
	ce = Fn5056(m, S, h, v, U, V, V, V, v)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == v {
		aC = U
		aD = v
		goto f
	}
	aB = ce
	goto af
ag:
	m.G0 = u + 16
	aE = aB
	goto e
x:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	i = ct
	goto y
z:
	m.StepsLeft = b - 1
	cv = Fn5057(m, i)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = i
		l = d
		n = X
		o = 2
		goto a
	}
	Y = cv
	goto A
B:
	j = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	A = j
	Z = j
	aH = j
	aI = j
ao:
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	aa = j
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	ad = aH
	B = aI
as:
	cV = m.G1
	if B != 0 {
		goto at
	}
	aM = 1
au:
	if aM != 0 {
		goto av
	}
aw:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
	aQ = A
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		k = x
		l = d
		n = y
		o = 3
		goto a
	}
	aT = aS
	goto C
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	cF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cE
	Z = cF
	aH = cH
	aI = cG
	goto ao
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ad
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	aS = 0
	goto g
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aa = cO
	goto aq
ar:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(cQ+16)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cR&2 == 0 {
		goto aA
	}
	aL = ab
aB:
	cU = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	ad = aJ
	B = cU
	goto as
aA:
	aK = ab
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	ac = cS & -4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cT&2 == 0 {
		aK = ac
		goto aC
	}
	aL = ac
	goto aB
at:
	aM = cV
	goto au
av:
	cW = m.G1
	aN = 0
	if base.B2i32(cW == aN)|base.B2i32(aa == aN) != 0 {
		goto aD
	}
aE:
	cY = m.G1
	if cY == 0 {
		goto aF
	}
	goto aw
aD:
	aO = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aO)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aR = aO
		goto h
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	C = 0
	m.StepsLeft = b - 1
	c0 = Fn5056(m, ad, B, A, Z, C, C, C, C)
	a = m.M
	b = m.StepsLeft
	aP = 1
	c1 = m.G1
	if c1 == aP {
		aR = aP
		goto h
	}
	aQ = c0
	goto ay
az:
	aS = aQ
	goto g
D:
	if F&-3 != 0 {
		goto aG
	}
	aU = 12
aH:
	de = *(*int32)(unsafe.Add(a, uint32(aU+d)))
	ae = de
	goto E
aG:
	aU = 8
	goto aH
F:
	m.StepsLeft = b - 1
	dg = Fn183(m, ae, E)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		k = E
		l = ae
		n = F
		o = 4
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 2
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, d, am, an, ao, ap, aq, I, i, e, f, J int32
	var ar, as, at, au, av, aw, ax, j, ay, az, K, c, k, aA, aB, aC int32
	var L, N, aD, aE, aF, aG, aH, s, aI, aJ, aK, l, t, O, aL, aM int32
	var aN, aO, aP, aQ, aR, P, aS, aT, u, aU, Q, aV, aW, R, aX, aY int32
	var aZ, a0, a1, a2, a3, v, a4, a5, a6, S, a7, T, g, a8, U, a9 int32
	var n, o, ba, bb, bc, bd, be, bf, p, bg, bh, bi, bj, q, w, x int32
	var y, bk, bl, bm, bn, bo, bp, bq, br, V, W, bs, bt, X, bu, bv int32
	var bw, bx, by, bz, bA, r, bB, bC, bD, Y, Z, bE, z, bF, A, bG int32
	var aa, B, bH, ab, bI, bJ, bK, bL, bM, bN, bO, ac, bP, bQ, bR, bS int32
	var bT, bU, bV, ad, bW, bX, C, bY, ae, bZ, b0, b1, b2, b3, b4, b5 int32
	var af, b6, b7, b8, b9, ca, cb, cc, ag, cd, D, E, F, G, H, ce int32
	var cf, cg, ch, ci, cj, h, ck, cl, cm int32
	ah = m.G1
	if ah == 2 {
		goto e
	}
	I = l0
	i = l1
	e = l2
	f = l3
	J = l4
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = 0
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = I
	k = J
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
l:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(j == L) != 0 {
		goto m
	}
	T = k
n:
	g = T
b:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	n = e
	o = f
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	z = n
r:
	bF = m.G1
	if bF != 0 {
		goto s
	}
	A = base.B2i32(z&-3 == 0)
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	B = c
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	ag = B
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = am
	i = an
	e = ao
	f = ap
	J = aq
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto h
i:
	az = m.G0
	K = az - 16
	m.G0 = K
	c = K
	k = 2
	goto j
k:
	switch e {
	case 0:
		g = k
		goto b
	case 1:
		goto B
	default:
	}
	goto l
B:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aB
	goto b
m:
	N = 0
	aD = m.G1
	if aD == 2 {
		goto C
	}
	l = e
	t = f
	O = N
D:
	aL = m.G1
	if aL == 2 {
		goto E
	}
	P = N
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	u = O
H:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(P == Q) != 0 {
		goto I
	}
	R = l
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		D = c
		E = e
		F = f
		G = k
		H = 0
		goto a
	}
	T = S
	goto n
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = aI
	t = aJ
	O = aK
	goto D
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	S = 0
	goto c
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	u = aT
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn172(m, u, l, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto L
	}
	R = aV
	goto J
K:
	S = R
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(i+U)))
	n = a9
	o = c + U
	goto p
q:
	bb = m.G1
	if bb == 2 {
		goto M
	}
	q = n
	w = 141
	x = 1
	y = o
N:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto O
	}
	V = 0
P:
	if base.B2i32(bk == 0)|base.B2i32(V == 0) != 0 {
		goto Q
	}
	X = q
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bE = m.G1
	if bE == Z {
		D = c
		E = n
		F = o
		G = g
		H = Z
		goto a
	}
	z = Y
	goto r
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bg
	w = bh
	x = bi
	y = bj
	goto N
T:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	Y = 0
	goto d
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	V = br
	goto P
Q:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn4948(m, q, w, x, y, W)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == W {
		goto T
	}
	X = bs
	goto R
S:
	Y = X
	goto d
s:
	A = z
	goto t
u:
	if A != 0 {
		ag = c
		goto z
	}
	aa = i + 8
	*(*int32)(unsafe.Add(a, uint32(aa))) = 6
	B = aa
	goto v
w:
	ab = 0
	bI = m.G1
	if bI == 2 {
		goto U
	}
	ac = ab
V:
	bP = m.G1
	if bP == 2 {
		goto W
	}
	ad = ab
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	C = ac
Z:
	bY = m.G1
	ae = 0
	if base.B2i32(bY == ae)|base.B2i32(ad == ae) != 0 {
		goto aa
	}
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 1 {
		D = B
		E = A
		F = o
		G = g
		H = 2
		goto a
	}
	goto x
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ac = bO
	goto V
ae:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + af
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = C
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + af
	goto ad
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ad = bV
	goto X
Y:
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	C = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5134(m, C, 2)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = ag + 16
	m.StepsLeft = b
	return 2
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, I, c, f, g, J int32
	var al, am, an, ao, ap, aq, ar, j, as, at, K, d, k, au, av, aw int32
	var L, N, ax, ay, az, aA, aB, s, aC, aD, aE, l, t, O, aF, aG int32
	var aH, aI, aJ, aK, aL, P, aM, aN, u, aO, Q, aP, aQ, R, aR, aS int32
	var aT, aU, aV, aW, aX, v, aY, aZ, a0, S, a1, T, h, a2, a3, n int32
	var o, a4, a5, a6, a7, a8, a9, p, ba, bb, bc, bd, q, w, x, y int32
	var be, bf, bg, bh, bi, bj, bk, bl, U, V, bm, bn, W, bo, bp, bq int32
	var br, bs, bt, bu, r, bv, bw, bx, X, Y, by, z, bz, Z, aa, bA int32
	var A, bB, bC, bD, B, C, bE, bF, bG, bH, D, E, F, G, H, bI int32
	var bJ, bK, bL, bM, bN, i, bO, bP, bQ int32
	_ = bF
	ab = m.G1
	if ab == 2 {
		goto f
	}
	I = l0
	c = l1
	f = l2
	g = l3
	J = l4
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	j = 0
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	d = I
	k = J
k:
	au = m.G1
	if au == 0 {
		goto l
	}
m:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(j == L) != 0 {
		goto n
	}
	T = k
o:
	h = T
b:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	n = f
	o = g
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	z = n
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	A = z
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	B = c
	C = A
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
c:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = ag
	c = ah
	f = ai
	g = aj
	J = ak
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = H
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = b
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	j = ar
	goto i
j:
	at = m.G0
	K = at - 16
	m.G0 = K
	d = K
	k = 2
	goto k
l:
	switch f {
	case 0:
		h = k
		goto b
	case 1:
		goto z
	default:
	}
	goto m
z:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	h = av
	goto b
n:
	N = 0
	ax = m.G1
	if ax == 2 {
		goto A
	}
	l = f
	t = g
	O = N
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	P = N
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	u = O
F:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(P == Q) != 0 {
		goto G
	}
	R = l
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		D = c
		E = f
		F = g
		G = k
		H = 0
		goto a
	}
	T = S
	goto o
A:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = aC
	t = aD
	O = aE
	goto B
J:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	S = 0
	goto d
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	u = aN
	goto F
G:
	m.StepsLeft = b - 1
	aP = Fn172(m, u, l, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto J
	}
	R = aP
	goto H
I:
	S = R
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = a3
	o = d + 12
	goto q
r:
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	q = n
	w = 141
	x = 1
	y = o
L:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto M
	}
	U = 0
N:
	if base.B2i32(be == 0)|base.B2i32(U == 0) != 0 {
		goto O
	}
	W = q
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	by = m.G1
	if by == Y {
		D = c
		E = n
		F = o
		G = h
		H = Y
		goto a
	}
	z = X
	goto s
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ba
	w = bb
	x = bc
	y = bd
	goto L
R:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	X = 0
	goto e
M:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	U = bl
	goto N
O:
	V = 1
	m.StepsLeft = b - 1
	bm = Fn4948(m, q, w, x, y, V)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == V {
		goto R
	}
	W = bm
	goto P
Q:
	X = W
	goto e
t:
	Z = -3
	aa = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = base.B2i32(z&Z != aa) ^ base.B2i32(bA&Z != aa)
	goto u
v:
	if A != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	B = bD
	C = bC
	goto w
x:
	m.StepsLeft = b - 1
	bF = Fn183(m, B, C)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		D = B
		E = C
		F = o
		G = h
		H = 2
		goto a
	}
	goto c
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, v, i, S, T int32
	var U, a1, a2, a3, a4, a5, a6, a7, j, a8, am, a9, ba, bb, bc, bd int32
	var an, be, bf, w, V, bg, bh, bi, bj, bk, bl, bm, bn, ao, ap, bo int32
	var bp, aq, bq, br, bs, bt, bu, bv, bw, ar, bx, by, bz, as, bA, k int32
	var bB, bC, bD, bE, bF, bG, x, l, n, bH, W, bI, bJ, bK, bL, bM int32
	var y, bN, bO, bP, bQ, f, c, d, at, bR, bS, bT, bU, bV, bW, bX int32
	var o, bY, au, av, p, bZ, X, q, b0, aw, ax, b1, b2, r, b3, b4 int32
	var s, t, b5, ay, b6, az, b7, z, b8, A, b9, aA, ca, cb, Y, cc int32
	var aB, aC, Z, aD, cd, aE, aF, aG, aH, ce, cf, aa, cg, ch, ci, B int32
	var C, D, E, F, cj, ck, cl, cm, cn, co, G, cp, cq, cr, ab, aI int32
	var cs, g, ct, aJ, cu, cv, ac, ad, cw, aK, aL, cx, cy, H, cz, cA int32
	var ae, cB, I, cC, cD, cE, cF, cG, af, cH, cI, cJ, e, ag, ah, cK int32
	var cL, cM, cN, cO, cP, cQ, J, cR, ai, cS, aj, aM, aN, aO, cT, cU int32
	var aP, cV, cW, aQ, cX, cY, cZ, c0, c1, ak, c2, c3, c4, c5, c6, c7 int32
	var al, c8, c9, da, db, dc, K, L, N, O, P, Q, dd, de, df, dg int32
	var dh, di, u, dj, dk, dl int32
	R = 0
	aR = m.G1
	if aR == 2 {
		goto j
	}
	v = l0
	i = l1
	S = l2
	T = R
	U = R
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	j = R
m:
	a8 = m.G1
	am = 0
	if base.B2i32(a8 == am)|base.B2i32(j == am) != 0 {
		goto n
	}
	k = S
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	x = v
	l = T
	n = U
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	g = i
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	ad = x
u:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	H = g
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	ae = ad
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = aW
	i = a0
	S = aX
	T = aY
	U = aZ
	goto k
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = Q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = P
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	j = a7
	goto m
n:
	a9 = m.G1
	if a9 == 2 {
		goto C
	}
	w = v
	V = i
D:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto E
	}
	ao = 0
F:
	if base.B2i32(bg == 0)|base.B2i32(ao == 0) != 0 {
		goto G
	}
	aq = w
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G1
	if bA == 1 {
		K = v
		L = i
		N = S
		O = T
		P = U
		Q = 0
		goto a
	}
	k = as
	goto o
C:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	w = be
	V = bf
	goto D
J:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ap
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	as = 0
	goto g
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ao = bn
	goto F
G:
	ap = 0
	m.StepsLeft = b - 1
	bo = Fn5036(m, w, V, ap)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto J
	}
	aq = bo
	goto H
I:
	as = aq
	goto g
p:
	bC = *(*int32)(unsafe.Add(a, _consts[19]))
	bD = *(*int32)(unsafe.Add(a, _consts[10]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	m.StepsLeft = b - 1
	bF = Fn4895(m, bE)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, _consts[20]))
	x = bG
	l = bC
	n = bF
	goto q
r:
	W = 0
	bI = m.G1
	if bI == 2 {
		goto K
	}
	f = x
	c = 48
	d = 17109288
	at = W
L:
	bR = m.G1
	if bR == 2 {
		goto M
	}
	o = W
N:
	bY = m.G1
	if bY == 0 {
		goto O
	}
	av = W
	p = at
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	q = p
R:
	b0 = m.G1
	aw = 0
	if base.B2i32(b0 == aw)|base.B2i32(o == aw) != 0 {
		goto S
	}
	r = d
T:
	b3 = m.G1
	if b3 == 0 {
		goto U
	}
	s = r
	t = q
h:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 1) != 0 {
		goto V
	}
	z = s
W:
	b8 = m.G1
	if b8 != 0 {
		goto X
	}
	A = z + 16
Y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 2) != 0 {
		goto Z
	}
	Y = c
aa:
	cc = m.G1
	if cc == 0 {
		goto ab
	}
ac:
	aB = A
	aC = Y
	Z = z
	aD = t
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	aE = aB
	aF = aC
	aG = Z
	aH = aD
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	aa = aE
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	cs = m.G1
	if cs == aI {
		K = x
		L = i
		N = k
		O = l
		P = n
		Q = aI
		goto a
	}
	g = ab
	goto s
K:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = bN
	c = bO
	d = bP
	at = bQ
	goto L
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	ab = 0
	goto d
M:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	o = bX
	goto N
O:
	au = *(*int32)(unsafe.Add(a, uint32(d+32)))
	av = base.B2i32(au&2 == 0)
	p = au
	goto P
Q:
	if av != 0 {
		s = d
		t = p
		goto h
	}
	if p&1 == 0 {
		aE = f
		aF = c
		aG = d
		aH = p
		goto af
	}
	X = c + 16
	if 320 < uint32(X) {
		s = d
		t = X
		goto h
	}
	q = X
	goto R
S:
	ax = 0
	m.StepsLeft = b - 1
	b1 = Fn1446(m, f, 2, ax, d, q)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		B = f
		C = c
		D = d
		E = q
		F = ax
		goto b
	}
	r = b1
	goto T
U:
	b4 = base.B2i32(c == 0)
	if c == 0 {
		aB = b4
		aC = c
		Z = r
		aD = q
		goto ad
	}
	base.MemoryFill(m, r+16, int32(0), c)
	ab = r
	goto d
V:
	ay = 0
	m.StepsLeft = b - 1
	b6 = Fn1446(m, f, ay, ay, s, 20)
	a = m.M
	b = m.StepsLeft
	az = 1
	b7 = m.G1
	if b7 == az {
		B = f
		C = c
		D = s
		E = t
		F = az
		goto b
	}
	z = b6
	goto W
X:
	A = f
	goto Y
Z:
	aA = 1
	m.StepsLeft = b - 1
	ca = Fn1441(m, aA, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aA {
		B = A
		C = c
		D = z
		E = t
		F = 2
		goto b
	}
	Y = ca
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	goto ac
ae:
	ab = Z
	goto d
ag:
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = cf
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		B = aa
		C = aF
		D = aG
		E = aH
		F = 3
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aJ = g + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if cu&2 == 0 {
		goto al
	}
	ac = aJ
am:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 10
	ad = ac
	goto u
al:
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ac = cv
	goto am
v:
	aK = 0
	aL = 2
	m.StepsLeft = b - 1
	cx = Fn871(m, g, k, l, aK, aK, 589, aL, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = ad
		L = g
		N = k
		O = l
		P = n
		Q = aL
		goto a
	}
	H = cx
	goto w
x:
	cA = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = cA
	goto y
z:
	I = 0
	cC = m.G1
	if cC == 2 {
		goto an
	}
	e = H
	ag = ae
	ah = I
ao:
	cK = m.G1
	if cK == 2 {
		goto ap
	}
	J = I
aq:
	cR = m.G1
	if cR != 0 {
		goto ar
	}
	ai = base.B2i32(e == 0)
as:
	cS = m.G1
	if cS == 0 {
		goto at
	}
	aN = ai
	aO = I
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
aw:
	cU = m.G1
	aP = 0
	if base.B2i32(cU == aP)|base.B2i32(J == aP) != 0 {
		goto ax
	}
e:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(J == 1) != 0 {
		goto ay
	}
az:
	cY = m.G1
	if cY == 0 {
		goto i
	}
c:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(J == 2) != 0 {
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
i:
	db = m.G1
	if db == 1 {
		K = ae
		L = H
		N = k
		O = l
		P = n
		Q = 3
		goto a
	}
	goto A
an:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	cI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e = cH
	ag = cI
	ah = cJ
	goto ao
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ak
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	goto i
ap:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	J = cQ
	goto aq
ar:
	ai = I
	goto as
at:
	if ai != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = aj & 31
	if aM == 27 {
		goto c
	}
	if aj&2048 != 0 {
		goto c
	}
	aN = aj
	aO = base.B2i32(aM != 5)
	goto au
av:
	if aO != 0 {
		goto e
	}
	if aN&49152 == 0 {
		goto e
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4019(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ak = 0
		goto f
	}
	goto e
ay:
	m.StepsLeft = b - 1
	Fn4817(m, e, ag, ah)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cX = m.G1
	if cX == aQ {
		ak = aQ
		goto f
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ak = 2
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return H
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, i, aq, ar, as, at, j, d, I, k, au int32
	var av, aw, ax, ay, az, aA, l, aB, aC, n, aD, J, aE, aF, aG, aH int32
	var aI, K, aJ, aK, o, t, aL, aM, aN, aO, aP, aQ, aR, aS, L, aT int32
	var aU, N, aV, aW, aX, aY, aZ, a0, a1, O, a2, a3, a4, P, a5, f int32
	var a6, a7, a8, Q, R, g, p, a9, ba, bb, S, bc, T, e, bd, U int32
	var u, v, be, V, W, X, w, bf, x, bg, bh, bi, bj, bk, y, bl int32
	var bm, bn, h, Y, Z, bo, bp, bq, br, bs, bt, bu, z, bv, bw, bx int32
	var q, A, by, aa, bz, bA, c, bB, bC, bD, ab, bE, bF, ac, ad, B int32
	var ae, bG, af, ag, ah, ai, bH, bI, bJ, bK, bL, bM, C, bN, bO, bP int32
	var aj, bQ, ak, D, bR, E, F, G, H, bS, bT, bU, bV, bW, bX, r int32
	var bY, bZ, b0 int32
	s = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	j = l0
	d = l1
	I = s
	k = s
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	l = s
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	n = I
k:
	aD = m.G1
	J = 0
	if base.B2i32(aD == J)|base.B2i32(l == J) != 0 {
		goto l
	}
	f = j
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	g = f
	p = n
o:
	a9 = m.G1
	if a9|p == 0 {
		e = g >> 1
		goto p
	}
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	T = p
r:
	e = T
p:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	u = g
	v = k
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	w = u
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	ak = w
x:
	D = ak
b:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = aq
	d = at
	I = ar
	k = as
	goto g
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = H
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	m.StepsLeft = b
	return 0
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto i
j:
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	n = aC
	goto k
l:
	aE = m.G1
	if aE == 2 {
		goto z
	}
	o = j
	t = n
A:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto B
	}
	L = 0
C:
	if base.B2i32(aL == 0)|base.B2i32(L == 0) != 0 {
		goto D
	}
	N = o
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		E = j
		F = n
		G = k
		H = 0
		goto a
	}
	f = P
	goto m
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = aJ
	t = aK
	goto A
G:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	P = 0
	goto c
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	L = aS
	goto C
D:
	m.StepsLeft = b - 1
	aT = Fn4807(m, o, t, 2)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto G
	}
	N = aT
	goto E
F:
	P = N
	goto c
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a7&32 != 0 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Q = a8
I:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = R
	p = base.B2i32(R&1 == 0)
	goto o
H:
	Q = f + 8
	goto I
q:
	m.StepsLeft = b - 1
	bb = Fn2657(m, g)
	a = m.M
	b = m.StepsLeft
	S = 1
	bc = m.G1
	if bc == S {
		E = g
		F = p
		G = k
		H = S
		goto a
	}
	T = bb
	goto r
s:
	U = 2
	u = U
	v = base.B2i32(d == U)
	goto t
u:
	if v != 0 {
		D = u
		goto b
	}
	if d&1 != 0 {
		goto J
	}
K:
	V = 0
	W = base.B2i32(e+1073741824 < V)
	if W == V {
		goto L
	}
	w = W
	goto v
J:
	if d>>1 < e {
		D = d
		goto b
	}
	goto K
L:
	X = 1
	m.StepsLeft = b
	return e<<(uint(X)%32) | X
w:
	x = 0
	bg = m.G1
	if bg == 2 {
		goto M
	}
	h = e
	Y = x
	Z = x
N:
	bo = m.G1
	if bo == 2 {
		goto O
	}
	z = x
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	q = Y
	A = Z
R:
	by = m.G1
	aa = 0
	if base.B2i32(by == aa)|base.B2i32(z == aa) != 0 {
		goto S
	}
	c = q
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
V:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(z == 1) != 0 {
		goto W
	}
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		E = w
		F = e
		G = v
		H = 2
		goto a
	}
	ak = aj
	goto x
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = bl
	Y = bn
	Z = bm
	goto N
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aj = 0
	goto d
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	z = bu
	goto P
Q:
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	q = bx
	A = bw
	goto R
S:
	m.StepsLeft = b - 1
	bz = Fn1440(m, q, A, 10, 20)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ah = q
		ai = 0
		goto e
	}
	c = bz
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bC&-253953 | 57344
	goto V
W:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bE = m.G1
	if bE == ab {
		ah = c
		ai = ab
		goto e
	}
	goto X
Y:
	ac = h >> 31
	ad = ac ^ h - ac
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&16384 != 0 {
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	af = B
	ag = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ag
	if h < 0 {
		goto ab
	}
ac:
	aj = c
	goto d
Z:
	ae = B&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
	ag = ad
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = af & -8193
	goto ac
y:
	m.StepsLeft = b
	return D
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, x, y, d int32
	var e, V, z, a2, a3, a4, a5, a6, a7, a8, h, a9, al, ba, bb, W int32
	var bc, bd, A, B, be, X, am, bf, bg, bh, bi, bj, i, bk, bl, bm int32
	var bn, bo, bp, C, Y, Z, an, D, ao, bq, br, bs, bt, bu, bv, bw int32
	var ap, bx, by, aa, bz, aq, bA, ab, ac, E, l, bB, ar, as, bC, bD int32
	var at, bE, bF, bG, bH, bI, bJ, bK, j, bL, bM, bN, au, av, bO, n int32
	var bP, aw, bQ, bR, ax, F, ad, ay, az, bS, o, G, p, bT, aA, bU int32
	var ae, bV, bW, bX, bY, bZ, aB, b0, b1, aC, aD, b2, b3, b4, b5, b6 int32
	var b7, b8, aE, b9, ca, cb, H, af, cc, aF, cd, ce, ag, cf, cg, ch int32
	var ci, cj, ck, cl, aG, cm, cn, co, aH, cp, f, cq, cr, cs, I, ct int32
	var ah, cu, cv, cw, cx, cy, J, cz, cA, cB, cC, c, K, ai, aI, cD int32
	var cE, cF, cG, cH, cI, cJ, q, cK, cL, L, cM, N, r, cN, O, cO int32
	var aJ, cP, cQ, s, cR, cS, cT, aK, cU, aL, aj, cV, cW, cX, ak, cY int32
	var P, cZ, c0, c1, aM, aN, c2, Q, R, S, c3, c4, c5, c6, c7, c8 int32
	var T, c9, da, db, aO, dc, aP, dd, aQ, t, u, v, w, de, df, dg int32
	var dh, di, dj, k, dk, dl, dm int32
	U = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	x = l0
	y = l1
	d = l2
	e = l3
	V = U
	z = U
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	h = U
k:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(h == al) != 0 {
		goto l
	}
	W = x
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	A = W
	B = V
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	n = B
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	G = A
	p = z
s:
	bT = m.G1
	aA = 0
	if p&base.B2i32(bT == aA) == aA {
		goto t
	}
	I = G
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 4) != 0 {
		goto v
	}
	aP = I
w:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = aW
	y = a1
	d = aX
	e = aY
	V = aZ
	z = a0
	goto i
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = w
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = a8
	goto k
l:
	m.StepsLeft = b - 1
	ba = Fn1043(m, x, 17109404)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		t = x
		u = V
		v = z
		w = 0
		goto a
	}
	W = ba
	goto m
n:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	A = bd
	B = y + 12
	goto o
p:
	X = 0
	am = 2
	bf = m.G1
	if bf == am {
		goto y
	}
	C = A
	Y = 1
	Z = B
	an = X
	D = am
	ao = X
z:
	bq = m.G1
	if bq == 2 {
		goto A
	}
	ap = X
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	ab = C
	ac = an
	E = D
	l = ao
D:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(ap == ar) != 0 {
		goto E
	}
	at = E
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bO = m.G1
	if bO == av {
		t = A
		u = B
		v = z
		w = av
		goto a
	}
	n = au
	goto q
y:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	C = bk
	Y = bl
	Z = bm
	an = bp
	D = bn
	ao = bo
	goto z
H:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = as
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	au = 0
	goto d
A:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto B
C:
	by = m.G0
	aa = by - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = C
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	if D != 2 {
		goto I
	}
	aq = 0
J:
	bA = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ab = bA
	ac = bz
	E = aq
	l = aa
	goto D
I:
	aq = D
	goto J
E:
	as = 0
	m.StepsLeft = b - 1
	bC = Fn5116(m, ac, ab, Y, Z, as, E)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto H
	}
	at = bC
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	au = at
	goto d
r:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&8192 != 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = bQ
	F = bR
L:
	ad = 2
	if F == 0 {
		o = ad
		goto c
	}
	if e < 0 {
		goto M
	}
	if F <= e {
		o = ad
		goto c
	}
	az = e
N:
	bS = *(*int32)(unsafe.Add(a, uint32(ax+az<<2)))
	o = bS
c:
	G = o
	p = base.B2i32(o != 2)
	goto s
K:
	ax = d + 8
	F = int32(uint32(aw)>>15) & 127
	goto L
M:
	ay = F + e
	if 0 <= ay {
		az = ay
		goto N
	}
	o = ad
	goto c
t:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	f = G
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	I = f
	goto u
O:
	ae = 0
	bV = m.G1
	if bV == 2 {
		goto U
	}
	aC = ae
	aD = ae
V:
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	aE = ae
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	H = aC
	af = aD
Z:
	cc = m.G1
	aF = 0
	if base.B2i32(cc == aF)|base.B2i32(aE == aF) != 0 {
		goto aa
	}
	ag = H
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		t = G
		u = n
		v = p
		w = 2
		goto a
	}
	f = aH
	goto P
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = b0
	aD = b1
	goto V
ad:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = H
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = af
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	aH = 0
	goto e
W:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = b8
	goto X
Y:
	ca = *(*int32)(unsafe.Add(a, _consts[4]))
	cb = *(*int32)(unsafe.Add(a, _consts[10]))
	H = cb
	af = ca
	goto Z
aa:
	m.StepsLeft = b - 1
	cd = Fn1440(m, H, af, 8, 48)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ad
	}
	ag = cd
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = 2
	aH = ag
	goto e
Q:
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
f:
	goto R
S:
	m.StepsLeft = b - 1
	Fn181(m, d, e, f)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = f
		u = n
		v = p
		w = 3
		goto a
	}
	goto T
v:
	ah = 0
	cu = m.G1
	if cu == 2 {
		goto ae
	}
	c = I
	K = n
	ai = ah
	aI = ah
af:
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	q = ah
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	N = ai
	r = aI
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	O = N
al:
	cO = m.G1
	aJ = 0
	if base.B2i32(cO == aJ)|base.B2i32(q == aJ) != 0 {
		goto am
	}
	s = O
an:
	cR = m.G1
	if base.B2i32(cR == 0)&base.B2i32(s != -1) != 0 {
		aN = s
		goto ao
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	aL = s
aq:
	aj = aL
ar:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 2) != 0 {
		goto as
	}
	ak = c
at:
	cY = m.G1
	if cY != 0 {
		goto au
	}
	P = r + 8
av:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(q == 3) != 0 {
		goto aw
	}
	aM = P
ax:
	aN = aM
ao:
	c2 = m.G1
	if c2 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		t = I
		u = n
		v = p
		w = 4
		goto a
	}
	aP = aO
	goto w
ae:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = cz
	K = cC
	ai = cA
	aI = cB
	goto af
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = S
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	aO = 0
	goto g
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	q = cJ
	goto ah
ai:
	cL = m.G0
	L = cL - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = cM & 128
	r = L
	goto aj
ak:
	if N != 0 {
		aj = N
		goto ar
	}
	O = r + 8
	goto al
am:
	m.StepsLeft = b - 1
	cP = Fn1640(m, c, K, 1026, O)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Q = c
		R = O
		S = 0
		goto b
	}
	s = cP
	goto an
ap:
	m.StepsLeft = b - 1
	cT = Fn1638(m, c)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cU = m.G1
	if cU == aK {
		Q = c
		R = s
		S = aK
		goto b
	}
	aL = cT
	goto aq
as:
	m.StepsLeft = b - 1
	cW = Fn1638(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		Q = c
		R = aj
		S = 2
		goto b
	}
	ak = cW
	goto at
au:
	P = aj
	goto av
aw:
	m.StepsLeft = b - 1
	c0 = Fn3956(m, ak, K, 1026, P)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		Q = ak
		R = P
		S = 3
		goto b
	}
	aM = c0
	goto ax
ay:
	m.G0 = r + 16
	aO = aN
	goto g
x:
	if aP != 0 {
		goto az
	}
	aQ = y
aA:
	m.StepsLeft = b
	return aQ
az:
	aQ = 0
	goto aA
}
func Fn1045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, al, am, an, ao, ap, i, aq, ar, as, at, d, j, P, Q, au int32
	var av, aw, ax, ay, az, aA, k, aB, aC, v, aD, f, e, l, aE, R int32
	var aF, S, w, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, o, x, y int32
	var z, aP, aQ, aR, aS, aT, aU, aV, aW, T, U, aX, aY, V, aZ, a0 int32
	var a1, a2, a3, a4, a5, p, a6, a7, a8, W, a9, A, ba, X, bb, q int32
	var bc, Y, bd, be, bf, bg, bh, g, bi, bj, bk, bl, bm, r, B, C int32
	var D, E, bn, bo, bp, bq, br, bs, bt, bu, Z, bv, bw, aa, bx, by int32
	var bz, bA, bB, bC, bD, h, bE, bF, bG, ab, ac, bH, ad, c, bI, F int32
	var G, bJ, bK, ae, af, bL, H, I, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var s, bU, bV, bW, bX, bY, bZ, b0, b1, ag, b2, b3, ah, b4, b5, b6 int32
	var b7, b8, b9, ai, ca, cb, cc, cd, ce, aj, cf, ak, J, cg, K, L int32
	var N, O, ch, ci, cj, ck, cl, cm, t, cn, co, cp int32
	u = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	j = l1
	P = u
	Q = u
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	k = u
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	f = j
	e = P
	l = Q
l:
	aE = m.G1
	if f != 0 {
		goto m
	}
	R = 1
n:
	if R != 0 {
		goto o
	}
	X = f
p:
	bb = m.G1
	if bb != 0 {
		goto q
	}
	q = l + 12
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	ad = q
t:
	c = ad
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	F = d
	G = e
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	I = F
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ak = I
A:
	J = ak
c:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aq
	j = at
	P = ar
	Q = as
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	m.StepsLeft = b
	return 0
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto j
k:
	aC = m.G0
	v = aC - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	f = base.B2i32(j != 2)
	e = aD
	l = v
	goto l
m:
	R = aE
	goto n
o:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(k == S) != 0 {
		goto C
	}
	A = f
D:
	ba = m.G1
	if ba == 0 {
		c = A
		goto u
	}
	X = A
	goto p
C:
	w = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	o = d
	x = e
	y = w
	z = w
F:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	T = w
H:
	if base.B2i32(aP == 0)|base.B2i32(T == 0) != 0 {
		goto I
	}
	V = o
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		K = d
		L = f
		N = e
		O = 0
		goto a
	}
	A = W
	goto D
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aL
	x = aM
	y = aN
	z = aO
	goto F
L:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = U
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	W = 0
	goto d
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = aW
	goto H
I:
	U = 0
	m.StepsLeft = b - 1
	aX = Fn4928(m, o, x, y, z, 10, U)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto L
	}
	V = aX
	goto J
K:
	W = V
	goto d
q:
	q = X
	goto r
s:
	Y = 1
	bd = m.G1
	if bd == 2 {
		goto M
	}
	r = d
	B = e
	C = Y
	D = q
	E = Y
N:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(bn == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	aa = r
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = 1
	bH = m.G1
	if bH == ac {
		K = d
		L = q
		N = e
		O = ac
		goto a
	}
	ad = ab
	goto t
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = bi
	B = bj
	C = bk
	D = bl
	E = bm
	goto N
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	ab = 0
	goto e
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Z = bu
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn4928(m, r, B, C, D, 10, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	aa = bv
	goto R
S:
	ab = aa
	goto e
v:
	F = 2
	G = base.B2i32(c == 10)
	goto w
x:
	if G != 0 {
		J = F
		goto c
	}
	bK = base.B2i32(c == 0)
	if c == 0 {
		H = bK
		goto b
	}
	ae = c & 3
	if ae != 0 {
		H = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = base.B2i32(af&31 != 5)
	if af&31 != 5 {
		H = bL
		goto b
	}
	J = c
	goto c
b:
	I = H
	goto y
z:
	bN = m.G1
	if bN == 2 {
		goto U
	}
	s = c
V:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto W
	}
	ag = 0
X:
	if base.B2i32(bU == 0)|base.B2i32(ag == 0) != 0 {
		goto Y
	}
	ah = s
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		K = I
		L = c
		N = G
		O = 2
		goto a
	}
	ak = aj
	goto A
U:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	s = bT
	goto V
ab:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + ai
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = s
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + ai
	aj = 0
	goto f
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ag = b1
	goto X
Y:
	m.StepsLeft = b - 1
	b2 = Fn2847(m, s, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ab
	}
	ah = b2
	goto Z
aa:
	aj = ah
	goto f
B:
	m.G0 = l + 16
	m.StepsLeft = b
	return J
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, n, ay, az, aA, aB, aC, d, e, r, S int32
	var T, aD, aE, aF, aG, aH, aI, aJ, s, aK, t, k, aL, u, v, aM int32
	var U, V, aN, aO, aP, aQ, aR, W, aS, aT, c, X, aU, aV, aW, aX int32
	var aY, aZ, a0, Y, a1, a2, A, a3, Z, B, a4, a5, f, a6, aa, a7 int32
	var ab, w, a8, a9, ba, bb, bc, bd, ac, be, bf, bg, o, bh, p, bi int32
	var ad, ae, af, h, i, l, j, bj, bk, bl, bm, bn, bo, ag, bp, bq int32
	var x, C, br, bs, bt, bu, bv, bw, bx, by, ah, ai, bz, bA, aj, bB int32
	var bC, bD, bE, bF, bG, bH, ak, bI, bJ, bK, al, am, bL, an, bM, bN int32
	var D, bO, E, bP, bQ, bR, bS, bT, F, bU, bV, bW, g, G, H, bX int32
	var bY, bZ, b0, b1, b2, b3, y, b4, I, b5, J, ao, ap, aq, b6, b7 int32
	var ar, b8, b9, as, ca, cb, cc, cd, ce, K, cf, cg, ch, ci, cj, ck int32
	var L, cl, cm, cn, co, cp, N, O, P, Q, R, cq, cr, cs, ct, cu int32
	var cv, q, cw, cx, cy int32
	z = 0
	at = m.G1
	if at == 2 {
		goto k
	}
	d = l0
	e = l1
	r = l2
	S = z
	T = z
l:
	aD = m.G1
	if aD == 2 {
		goto m
	}
	s = z
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	t = S
	k = T
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	v = t
r:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(s == U) != 0 {
		goto s
	}
	p = v
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	ad = d
	ae = e
	af = k
v:
	h = ad
	i = ae
	l = p
	j = af
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	an = h
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	D = an
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(s == 2) != 0 {
		goto A
	}
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = ay
	e = aC
	r = az
	S = aA
	T = aB
	goto l
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = R
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return 0
m:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = aJ
	goto n
o:
	t = base.B2i32(d <= 0)
	k = 1
	goto p
q:
	if t != 0 {
		h = d
		i = e
		l = t
		j = k
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	switch u {
	case 0:
		goto D
	default:
	case 6:
		goto E
	}
	v = u
	goto r
D:
	h = d - 1
	i = e + 4
	l = u
	j = 3
	goto b
E:
	h = d - 1
	i = e + 4
	l = u
	j = k
	goto b
s:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	c = v
	X = V
G:
	aU = m.G1
	if aU == 2 {
		goto H
	}
	Y = V
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	A = X
K:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(Y == Z) != 0 {
		goto L
	}
	f = c
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bh = m.G1
	if bh == 1 {
		N = d
		O = e
		P = v
		Q = k
		R = 0
		goto d
	}
	p = o
	goto t
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = aS
	X = aT
	goto G
O:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = c
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	o = 0
	goto a
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto I
J:
	if c&1 != 0 {
		goto P
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 10 {
		goto e
	}
	o = c
	goto a
P:
	o = c
	goto a
e:
	A = 2
	goto K
L:
	B = 0
	m.StepsLeft = b - 1
	a4 = Fn5042(m, c, 3233, B, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	f = a4
	goto M
N:
	if f == 10 {
		w = A
		goto f
	}
	if f&1 != 0 {
		goto Q
	}
	aa = 2
	if f == 0 {
		w = aa
		goto f
	}
	if f&2 != 0 {
		w = aa
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7&31 != 10 {
		goto R
	}
	ab = f
S:
	w = ab
f:
	o = w
	goto a
Q:
	o = f
	goto a
R:
	ab = 2
	goto S
u:
	if p == 2 {
		h = d
		i = e
		l = p
		j = k
		goto b
	}
	ad = d - 1
	ae = e + 4
	af = p
	goto v
w:
	bk = m.G1
	if bk == 2 {
		goto T
	}
	x = h
	C = i
U:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto V
	}
	ah = 0
W:
	if base.B2i32(br == 0)|base.B2i32(ah == 0) != 0 {
		goto X
	}
	aj = x
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = 1
	bL = m.G1
	if bL == am {
		N = h
		O = i
		P = l
		Q = j
		R = am
		goto d
	}
	an = al
	goto x
T:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = bp
	C = bq
	goto U
aa:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ai
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = x
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = C
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	al = 0
	goto i
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ah = by
	goto W
X:
	ai = 0
	m.StepsLeft = b - 1
	bz = Fn5036(m, x, C, ai)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aa
	}
	aj = bz
	goto Y
Z:
	al = aj
	goto i
y:
	bN = *(*int32)(unsafe.Add(a, _consts[24]))
	D = bN
	goto z
A:
	E = 0
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	g = r
	G = D
	H = j
ac:
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	y = E
ae:
	b4 = m.G1
	if b4 != 0 {
		goto af
	}
	I = base.B2i32(g == 0)
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	ap = I
	aq = E
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
ak:
	b7 = m.G1
	ar = 0
	if base.B2i32(b7 == ar)|base.B2i32(y == ar) != 0 {
		goto al
	}
g:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(y == 1) != 0 {
		goto am
	}
an:
	cb = m.G1
	if cb == 0 {
		goto j
	}
c:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(y == 2) != 0 {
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
j:
	co = m.G1
	if co == 1 {
		N = D
		O = i
		P = l
		Q = j
		R = 2
		goto d
	}
	goto B
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g = bU
	G = bV
	H = bW
	goto ac
h:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto j
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	y = b3
	goto ae
af:
	I = E
	goto ag
ah:
	if I != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = J & 31
	if ao == 27 {
		goto c
	}
	if J&2048 != 0 {
		goto c
	}
	ap = J
	aq = base.B2i32(ao != 5)
	goto ai
aj:
	if aq != 0 {
		goto g
	}
	if ap&49152 == 0 {
		goto g
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = 0
		goto h
	}
	goto g
am:
	m.StepsLeft = b - 1
	Fn4817(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	as = 1
	ca = m.G1
	if ca == as {
		K = as
		goto h
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		K = 2
		goto h
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b
	return r
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, l, W, X, Y, e, g, h, Z, aa, ab, ac int32
	var ad, ae, af, D, ag, E, ah, ai, F, i, n, aj, G, ak, al, am int32
	var o, j, an, H, f, I, ao, p, q, c, ap, aq, J, r, ar, s int32
	var t, as, K, u, at, au, av, aw, ax, v, ay, az, aA, d, w, x int32
	var aB, aC, aD, aE, aF, aG, aH, k, aI, y, aJ, z, L, N, O, aK int32
	var aL, P, aM, aN, Q, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX int32
	var aY, B, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, C, a9, ba, bb int32
	R = m.G1
	if R == 2 {
		goto j
	}
	e = l0
	g = l1
	h = l2
k:
	Z = m.G1
	if Z == 2 {
		goto l
	}
	D = 0
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	q = e
	c = h
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	s = q
	t = c
q:
	as = m.G1
	K = 0
	if base.B2i32(as == K)|base.B2i32(D == K) != 0 {
		goto r
	}
f:
	m.StepsLeft = b
	return
j:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = W
	g = X
	h = Y
	goto k
s:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = t
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	m.StepsLeft = b
	return
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = af
	goto m
n:
	if h == 10 {
		goto t
	}
	p = h
u:
	q = base.B2i32(g == p)
	c = p
	goto o
t:
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = ah + ai<<2
	if uint32(E) < uint32(F) {
		goto v
	}
w:
	f = 0
b:
	if f != 0 {
		goto x
	}
	I = e + 60
y:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	p = ao
	goto u
v:
	i = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj&128 != 0 {
		goto c
	}
	G = 8
	ak = *(*int32)(unsafe.Add(a, uint32(i+G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+G)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	switch am - 4 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
c:
	H = i + 28
	if uint32(H) < uint32(F) {
		i = H
		goto z
	}
	goto w
B:
	o = n - 12
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an&31 == 26 {
		goto c
	}
	f = o
	goto b
A:
	f = n - 12
	goto b
g:
	if j&1 == 0 {
		f = o
		goto b
	}
	goto c
x:
	I = f
	goto y
p:
	if q != 0 {
		goto f
	}
	if c == 0 {
		r = c
		goto h
	}
	if c&3 != 0 {
		r = c
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 == 26 {
		goto C
	}
	J = c
D:
	r = J
h:
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	s = ar
	t = r
	goto q
C:
	J = 2
	goto D
r:
	u = 0
	at = m.G1
	if at == 2 {
		goto E
	}
	d = g
	w = s
	x = t
F:
	aB = m.G1
	if aB == 2 {
		goto G
	}
	k = u
H:
	aI = m.G1
	if aI != 0 {
		goto I
	}
	y = base.B2i32(d == 0)
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	N = y
	O = u
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
N:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(k == P) != 0 {
		goto O
	}
d:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 1) != 0 {
		goto P
	}
Q:
	aP = m.G1
	if aP == 0 {
		goto i
	}
a:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 2) != 0 {
		goto R
	}
S:
	aS = m.G1
	if aS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G1
	if a2 == 1 {
		goto s
	}
	goto f
E:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d = ay
	w = az
	x = aA
	goto F
e:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = A
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	goto i
G:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = aH
	goto H
I:
	y = u
	goto J
K:
	if y != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	L = z & 31
	if L == 27 {
		goto a
	}
	if z&2048 != 0 {
		goto a
	}
	N = z
	O = base.B2i32(L != 5)
	goto L
M:
	if O != 0 {
		goto d
	}
	if N&49152 == 0 {
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		A = 0
		goto e
	}
	goto d
P:
	m.StepsLeft = b - 1
	Fn4817(m, d, w, x)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aO = m.G1
	if aO == Q {
		A = Q
		goto e
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		A = 2
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, o, I, J, h, p, K, L, N, O, P, Q int32
	var R, i, S, d, T, U, q, r, e, j, V, s, W, X, Y, k int32
	var f, Z, t, c, u, v, l, w, aa, ab, g, ac, x, y, ad, ae int32
	var n, af, z, ag, A, B, ah, ai, aj, ak, al, am, C, an, ao, ap int32
	D = m.G1
	if D == 2 {
		goto f
	}
	h = l0
	p = l1
g:
	K = m.G1
	if K == 2 {
		goto h
	}
	i = 0
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	l = p
	w = l2
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	g = h
m:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(i == x) != 0 {
		goto n
	}
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	n = g
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
c:
	m.StepsLeft = b
	return
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = I
	p = J
	goto g
d:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	m.StepsLeft = b
	return
h:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = R
	goto i
j:
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = T + U<<2
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(r) < uint32(q) {
		goto s
	}
t:
	c = 0
a:
	if c != 0 {
		goto u
	}
	u = d + 60
v:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	l = v
	w = base.B2i32(v != 2)
	goto k
s:
	e = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V&128 != 0 {
		goto b
	}
	s = 8
	W = *(*int32)(unsafe.Add(a, uint32(e+s)))
	X = *(*int32)(unsafe.Add(a, uint32(W+s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	switch Y - 4 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	t = e + 28
	if uint32(t) < uint32(q) {
		e = t
		goto w
	}
	goto t
y:
	k = j - 12
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z&31 == 26 {
		goto b
	}
	c = k
	goto a
x:
	c = j - 12
	goto a
e:
	if f&1 == 0 {
		c = k
		goto a
	}
	goto b
u:
	u = c
	goto v
l:
	if w != 0 {
		n = h
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	g = ab
	goto m
n:
	y = 0
	m.StepsLeft = b - 1
	Fn1016(m, g, 16789309, y)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		A = g
		B = y
		goto d
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn1152(m, l, n)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		A = n
		B = z
		goto d
	}
	goto c
	goto c
}
func Fn1210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, az, aA, aB, aC, aD, q, aE, aF, aG, aH, r, e, L, N, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, X, O, aQ, aR, aS, aT, aU, s int32
	var aV, aW, aX, aY, f, c, d, Y, aZ, a0, a1, a2, a3, a4, a5, j int32
	var a6, Z, aa, k, a7, P, l, a8, ab, ac, a9, ba, n, bb, bc, o int32
	var p, bd, ad, be, ae, bf, t, bg, u, bh, af, bi, bj, Q, bk, ag int32
	var ah, R, ai, bl, aj, ak, al, am, bm, bn, S, bo, bp, bq, v, w int32
	var x, y, z, br, bs, bt, bu, bv, bw, A, bx, by, bz, T, bA, g int32
	var bB, an, bC, bD, ao, h, ap, bE, bF, bG, aq, bH, ar, B, bI, bJ int32
	var bK, C, bL, bM, bN, D, bO, bP, bQ, bR, bS, bT, as, bU, bV, E int32
	var U, bW, bX, bY, bZ, b0, b1, b2, V, b3, at, b4, b5, W, b6, au int32
	var b7, b8, av, aw, b9, ca, cb, cc, cd, ce, ax, cf, cg, ch, ci, cj int32
	var ay, ck, F, G, H, I, cl, cm, cn, co, cp, cq, J, cr, cs, ct int32
	K = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	r = l0
	e = l1
	L = K
	N = K
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	i = K
i:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(i == X) != 0 {
		goto j
	}
	g = L
k:
	bB = m.G1
	if bB != 0 {
		goto l
	}
	an = g + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if bC&2 == 0 {
		goto m
	}
	ao = an
n:
	h = ao
	ap = base.B2i32(e&1 == 0)
o:
	bE = m.G1
	if ap|bE != 0 {
		goto p
	}
	B = e >> 1
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	C = B
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	D = h
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	ay = D
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aE
	e = aH
	L = aF
	N = aG
	goto g
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = I
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = N
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto i
j:
	O = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	f = r
	c = 12
	d = 17110624
	Y = O
D:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	j = O
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	aa = O
	k = Y
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	l = k
J:
	a8 = m.G1
	ab = 0
	if base.B2i32(a8 == ab)|base.B2i32(j == ab) != 0 {
		goto K
	}
	n = d
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	o = n
	p = l
d:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto N
	}
	t = o
O:
	bg = m.G1
	if bg != 0 {
		goto P
	}
	u = t + 16
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	Q = c
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
U:
	ag = u
	ah = Q
	R = t
	ai = p
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	aj = ag
	ak = ah
	al = R
	am = ai
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	S = aj
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto aa
	}
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		F = r
		G = e
		H = L
		I = 0
		goto a
	}
	g = T
	goto k
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = aV
	c = aW
	d = aX
	Y = aY
	goto D
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = z
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	T = 0
	goto c
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	j = a5
	goto F
G:
	Z = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aa = base.B2i32(Z&2 == 0)
	k = Z
	goto H
I:
	if aa != 0 {
		o = d
		p = k
		goto d
	}
	if k&1 == 0 {
		aj = f
		ak = c
		al = d
		am = k
		goto X
	}
	P = c + 16
	if 320 < uint32(P) {
		o = d
		p = P
		goto d
	}
	l = P
	goto J
K:
	ac = 0
	m.StepsLeft = b - 1
	a9 = Fn1446(m, f, 2, ac, d, l)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		v = f
		w = c
		x = d
		y = l
		z = ac
		goto b
	}
	n = a9
	goto L
M:
	bc = base.B2i32(c == 0)
	if c == 0 {
		ag = bc
		ah = c
		R = n
		ai = l
		goto V
	}
	base.MemoryFill(m, n+16, int32(0), c)
	T = n
	goto c
N:
	ad = 0
	m.StepsLeft = b - 1
	be = Fn1446(m, f, ad, ad, o, 20)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bf = m.G1
	if bf == ae {
		v = f
		w = c
		x = o
		y = p
		z = ae
		goto b
	}
	t = be
	goto O
P:
	u = f
	goto Q
R:
	af = 1
	m.StepsLeft = b - 1
	bi = Fn1441(m, af, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == af {
		v = u
		w = c
		x = t
		y = p
		z = 2
		goto b
	}
	Q = bi
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	goto U
W:
	T = R
	goto c
Y:
	bn = *(*int32)(unsafe.Add(a, _consts[15]))
	S = bn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		v = S
		w = ak
		x = al
		y = am
		z = 3
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = r
	ap = N
	goto o
m:
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bD
	goto n
p:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 1) != 0 {
		goto ad
	}
	ar = e
ae:
	B = ar
	goto q
ad:
	m.StepsLeft = b - 1
	bG = Fn2657(m, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		F = h
		G = e
		H = g
		I = aq
		goto a
	}
	ar = bG
	goto ae
r:
	m.StepsLeft = b - 1
	bJ = Fn4419(m, 778, B, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = h
		G = B
		H = g
		I = 2
		goto a
	}
	C = bJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	goto u
v:
	if C != 0 {
		ay = h
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, _consts[26]))
	D = bN
	goto w
x:
	bP = m.G1
	if bP == 2 {
		goto af
	}
	E = D
	U = 16808445
ag:
	bW = m.G1
	if bW == 2 {
		goto ah
	}
	V = 0
ai:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(V == at) != 0 {
		goto aj
	}
	W = E
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(V == 1) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
ao:
	ci = m.G1
	if ci == 1 {
		F = D
		G = C
		H = g
		I = 3
		goto a
	}
	goto y
af:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	bV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = bU
	U = bV
	goto ag
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aw
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	goto ao
ah:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto ai
aj:
	m.StepsLeft = b - 1
	b4 = Fn1108(m, E, U)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		av = E
		aw = 0
		goto e
	}
	W = b4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1138(m, W)
	a = m.M
	b = m.StepsLeft
	au = 1
	b7 = m.G1
	if b7 == au {
		av = W
		aw = au
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 2
	m.StepsLeft = b
	return g
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, e, u, I, v int32
	var J, ak, al, am, an, ao, ap, aq, i, ar, as, at, l, w, au, K int32
	var x, y, av, L, aw, ax, f, ay, N, O, n, P, az, aA, aB, aC int32
	var j, aD, z, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP int32
	var o, A, B, C, D, Q, R, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var T, aY, aZ, U, E, F, G, a0, V, a1, a2, W, a3, a4, a5, a6 int32
	var a7, a8, a9, d, ba, bb, bc, X, Y, bd, g, be, bf, bg, H, bh int32
	var bi, bj, Z, bk, p, q, r, s, bl, bm, bn, bo, bp, bq, k, br int32
	var bs, bt int32
	t = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	e = l0
	u = l1
	I = l2
	v = t
	J = t
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	i = t
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	l = I
	w = J
h:
	au = m.G1
	if l != 0 {
		goto i
	}
	K = 1
j:
	if K != 0 {
		goto k
	}
	n = l
	P = v
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	j = P
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	g = n
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	H = e
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	Z = H
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = af
	u = aj
	I = ag
	v = ah
	J = ai
	goto d
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = b
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = aq
	goto f
g:
	as = *(*int32)(unsafe.Add(a, _consts[27]))
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	l = at
	w = as
	goto h
i:
	K = au
	goto j
k:
	x = l
	y = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(i == L) != 0 {
		goto w
	}
	f = x
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	O = y
z:
	n = f
	P = O
	goto l
w:
	m.StepsLeft = b - 1
	aw = Fn4342(m, 16821699, 4)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = e
		q = x
		r = y
		s = 0
		goto a
	}
	f = aw
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	N = base.B2i32(f == 0)
	if f == 0 {
		x = f
		y = N
		goto v
	}
	O = N
	goto z
m:
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aC = Fn4895(m, aB)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(aC != 0)
	goto n
o:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto A
	}
	o = w
	A = n
	B = e
	C = u
	D = j
	Q = z
	R = z
B:
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	S = z
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	E = D
	F = Q
	G = R
F:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(S == V) != 0 {
		goto G
	}
	W = o
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bd = m.G1
	if bd == Y {
		p = e
		q = n
		r = j
		s = Y
		goto a
	}
	g = X
	goto p
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = aJ
	A = aK
	B = aL
	C = aM
	D = aN
	Q = aP
	R = aO
	goto B
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
	X = 0
	goto b
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = aW
	goto D
E:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	aY = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if D != 0 {
		goto K
	}
	U = 1
L:
	E = U
	F = aZ
	G = T
	goto F
K:
	U = 4
	goto L
G:
	m.StepsLeft = b - 1
	a1 = Fn5048(m, G, o, A, B, C, E, F)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto J
	}
	W = a1
	goto H
I:
	X = W
	goto b
q:
	m.StepsLeft = b - 1
	bf = Fn1043(m, g, 17110624)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = e
		q = g
		r = j
		s = 2
		goto a
	}
	H = bf
	goto r
s:
	m.StepsLeft = b - 1
	bi = Fn1161(m, 779, g, 767, g)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		p = H
		q = g
		r = j
		s = 3
		goto a
	}
	Z = bi
	goto t
u:
	m.StepsLeft = b
	return Z
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, e, u, I, v int32
	var J, ak, al, am, an, ao, ap, aq, i, ar, as, at, l, w, au, K int32
	var x, y, av, L, aw, ax, f, ay, N, O, n, P, az, aA, aB, aC int32
	var j, aD, z, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP int32
	var o, A, B, C, D, Q, R, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var T, aY, aZ, U, E, F, G, a0, V, a1, a2, W, a3, a4, a5, a6 int32
	var a7, a8, a9, d, ba, bb, bc, X, Y, bd, g, be, bf, bg, H, bh int32
	var bi, bj, Z, bk, p, q, r, s, bl, bm, bn, bo, bp, bq, k, br int32
	var bs, bt int32
	t = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	e = l0
	u = l1
	I = l2
	v = t
	J = t
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	i = t
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	l = I
	w = J
h:
	au = m.G1
	if l != 0 {
		goto i
	}
	K = 1
j:
	if K != 0 {
		goto k
	}
	n = l
	P = v
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	j = P
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	g = n
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	H = e
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	Z = H
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = af
	u = aj
	I = ag
	v = ah
	J = ai
	goto d
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = b
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = aq
	goto f
g:
	as = *(*int32)(unsafe.Add(a, _consts[27]))
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	l = at
	w = as
	goto h
i:
	K = au
	goto j
k:
	x = l
	y = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(i == L) != 0 {
		goto w
	}
	f = x
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	O = y
z:
	n = f
	P = O
	goto l
w:
	m.StepsLeft = b - 1
	aw = Fn4342(m, 16821699, 4)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = e
		q = x
		r = y
		s = 0
		goto a
	}
	f = aw
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	N = base.B2i32(f == 0)
	if f == 0 {
		x = f
		y = N
		goto v
	}
	O = N
	goto z
m:
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aC = Fn4895(m, aB)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(aC != 0)
	goto n
o:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto A
	}
	o = w
	A = n
	B = e
	C = u
	D = j
	Q = z
	R = z
B:
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	S = z
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	E = D
	F = Q
	G = R
F:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(S == V) != 0 {
		goto G
	}
	W = o
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bd = m.G1
	if bd == Y {
		p = e
		q = n
		r = j
		s = Y
		goto a
	}
	g = X
	goto p
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = aJ
	A = aK
	B = aL
	C = aM
	D = aN
	Q = aP
	R = aO
	goto B
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
	X = 0
	goto b
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = aW
	goto D
E:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	aY = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if D != 0 {
		goto K
	}
	U = 1
L:
	E = U
	F = aZ
	G = T
	goto F
K:
	U = 4
	goto L
G:
	m.StepsLeft = b - 1
	a1 = Fn5048(m, G, o, A, B, C, E, F)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto J
	}
	W = a1
	goto H
I:
	X = W
	goto b
q:
	m.StepsLeft = b - 1
	bf = Fn1043(m, g, 17110624)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = e
		q = g
		r = j
		s = 2
		goto a
	}
	H = bf
	goto r
s:
	m.StepsLeft = b - 1
	bi = Fn1161(m, 762, g, 767, g)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		p = H
		q = g
		r = j
		s = 3
		goto a
	}
	Z = bi
	goto t
u:
	m.StepsLeft = b
	return Z
}
func Fn1229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bF, bG, bH, bI, bJ, C, bK, bL, bM, bN, aH, ae, aI, D, bO int32
	var bP, bQ, bR, bS, bT, bU, f, bV, aJ, aK, af, l, bW, aL, g, bX int32
	var bY, bZ, b0, b1, E, b2, b3, b4, b5, aM, aN, aO, aP, b6, b7, b8 int32
	var b9, ca, cb, cc, aQ, cd, ce, ag, F, aR, ah, ai, n, aj, aS, cf int32
	var G, cg, aT, ch, ci, ak, cj, aU, aV, aW, aX, aY, al, ck, cl, cm int32
	var aZ, cn, co, cp, cq, cr, cs, H, ct, cu, cv, a0, cw, o, cx, cy int32
	var a1, c, cz, am, cA, cB, cC, cD, cE, an, cF, cG, cH, ao, ap, a2 int32
	var cI, cJ, cK, cL, cM, cN, cO, a3, cP, cQ, I, aq, cR, a4, cS, cT int32
	var a5, cU, cV, cW, cX, cY, cZ, c0, ar, c1, c2, c3, a6, a7, c4, p int32
	var c5, q, c6, d, c7, c8, c9, da, db, h, dc, dd, de, df, dg, dh int32
	var a8, as, J, at, a9, r, di, dj, dk, dl, dm, dn, do, s, dp, ba int32
	var bb, K, t, dq, bc, bd, dr, ds, e, dt, L, du, dv, be, dw, N int32
	var dx, dy, O, dz, u, i, P, bf, dA, au, j, av, dB, dC, dD, Q int32
	var dE, bg, bh, bi, aw, bj, bk, bl, dF, bm, bn, ax, bo, dG, dH, dI int32
	var dJ, R, S, T, U, V, W, dK, dL, dM, dN, dO, dP, k, dQ, dR int32
	var dS, bp, dT, v, dU, dV, X, dW, dX, dY, dZ, d0, Y, d1, d2, d3 int32
	var d4, Z, ay, az, aA, d5, d6, d7, d8, d9, ea, eb, aB, ec, ed, aa int32
	var ee, bq, br, ef, eg, w, eh, ei, ej, ek, aC, aD, aE, el, em, bs int32
	var en, bt, eo, bu, bv, bw, bx, by, ep, eq, er, es, et, eu, ab, ev int32
	var ew, ex, bz, ey, aF, ez, bA, aG, bB, bC, eA, bD, ac, eB, eC, eD int32
	var bE, eE, x, y, z, A, eF, eG, eH, eI, eJ, eK, ad, eL, eM, eN int32
	B = 0
	bF = m.G1
	if bF == 2 {
		goto h
	}
	aH = l0
	ae = B
	aI = B
	D = B
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	f = B
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	af = aH
	l = aI
m:
	bW = m.G1
	aL = 0
	if base.B2i32(bW == aL)|base.B2i32(f == aL) != 0 {
		goto n
	}
	o = af
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	c = ae
q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	p = o
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	q = D
u:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	v = p
w:
	dU = m.G1
	if dU == 0 {
		goto x
	}
y:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aF = v
A:
	ez = m.G1
	if ez == 0 {
		goto B
	}
	ac = c
C:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	bE = ac
E:
	eE = m.G1
	if eE == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aH = bK
	ae = bN
	aI = bL
	D = bM
	goto i
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = A
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = z
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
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
	f = bU
	goto k
l:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	af = aJ
	l = aK
	goto m
n:
	g = 0
	bX = m.G1
	if bX == 2 {
		goto G
	}
	aM = g
	aN = g
	aO = g
	aP = g
H:
	b6 = m.G1
	if b6 == 2 {
		goto I
	}
	aQ = g
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
	ah = aM
	ai = aN
	n = aO
	aj = aP
	aS = g
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	G = ah
N:
	cg = m.G1
	aT = 0
	if base.B2i32(cg == aT)|base.B2i32(aQ == aT) != 0 {
		goto O
	}
	ak = G
P:
	cj = m.G1
	if cj == 0 {
		goto Q
	}
	aY = ak
R:
	al = aY
S:
	ck = m.G1
	if ck == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		x = af
		y = ae
		z = D
		A = 0
		goto a
	}
	o = a0
	goto o
G:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aM = b2
	aN = b5
	aO = b3
	aP = b4
	goto H
U:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ai
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a0 = 0
	goto c
I:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto J
K:
	ce = m.G0
	ag = ce - 16
	m.G0 = ag
	F = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = F
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = F
	ai = aR
	n = ag
	aj = F
	aS = base.B2i32(aR == F)
	goto L
M:
	if aS != 0 {
		al = ah
		goto S
	}
	G = n + 12
	goto N
O:
	m.StepsLeft = b - 1
	ch = Fn3944(m, ai, 16822849, G)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto U
	}
	ak = ch
	goto P
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = 0
	if aV < aU {
		goto V
	}
	aW = aV
W:
	if ak != 0 {
		goto X
	}
	aX = 0
Y:
	aY = aX
	goto R
V:
	aW = aU
	goto W
X:
	aX = aW & 16777215
	goto Y
T:
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	if al < cl {
		goto Z
	}
	aZ = aj
aa:
	m.G0 = n + 16
	a0 = aZ
	goto c
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(al*12)+uint32(_consts[17])))
	aZ = cm
	goto aa
p:
	if o == 0 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o+68)))
	a1 = cy & 16777215
ac:
	c = a1
	goto q
ab:
	a1 = 0
	goto ac
r:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto ad
	}
	ao = 8
	ap = am
	a2 = am
ae:
	cI = m.G1
	if cI == 2 {
		goto af
	}
	a3 = am
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	I = ao
	aq = a2
ai:
	cR = m.G1
	a4 = 0
	if base.B2i32(cR == a4)|base.B2i32(a3 == a4) != 0 {
		goto aj
	}
	a5 = I
ak:
	cU = m.G1
	if cU == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = 1
	c4 = m.G1
	if c4 == a7 {
		x = o
		y = c
		z = D
		A = a7
		goto a
	}
	p = a6
	goto s
ad:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cF
	ap = cG
	a2 = cH
	goto ae
am:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	a6 = 0
	goto d
af:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a3 = cO
	goto ag
ah:
	cQ = *(*int32)(unsafe.Add(a, _consts[10]))
	I = ao<<12 | 26
	aq = cQ
	goto ai
aj:
	m.StepsLeft = b - 1
	cS = Fn1440(m, aq, ap, I, 20)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto am
	}
	a5 = cS
	goto ak
al:
	a6 = a5
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	q = p + 8
	goto u
v:
	d = 0
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	a8 = d
	as = d
	J = d
	at = d
	a9 = d
	r = d
ao:
	di = m.G1
	if di == 2 {
		goto ap
	}
	s = d
aq:
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	K = a8
	t = a9
as:
	dq = m.G1
	bc = 0
	if base.B2i32(dq == bc)|base.B2i32(s == bc) != 0 {
		goto at
	}
	e = at
au:
	dt = m.G1
	if dt == 0 {
		goto av
	}
	L = as
aw:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(s == 1) != 0 {
		goto ax
	}
	N = K
ay:
	dx = m.G1
	if dx == 0 {
		goto az
	}
	O = J
aA:
	dz = m.G1
	if dz == 0 {
		goto aB
	}
	u = r
aC:
	i = N
	P = L
	bf = O
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA == 0 {
		goto aE
	}
	j = P
	av = bf
aF:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(s == 2) != 0 {
		goto aG
	}
	Q = i
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	bi = av
aJ:
	aw = Q
	bj = j
	bk = bi
	bl = u
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	bm = aw
	bn = bj
	ax = bk
	bo = bl
aM:
	dG = m.G1
	if dG == 0 {
		goto aN
	}
aO:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(s == 3) != 0 {
		goto aP
	}
aQ:
	dJ = m.G1
	if dJ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dT = m.G1
	if dT == 1 {
		x = p
		y = c
		z = q
		A = 2
		goto a
	}
	v = bp
	goto w
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = dc
	as = dd
	J = de
	at = dh
	a9 = df
	r = dg
	goto ao
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = W
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = V
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bp = 0
	goto e
ap:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	s = do
	goto aq
ar:
	ba = m.G0
	bb = ba - 16
	m.G0 = bb
	K = ba
	t = bb
	goto as
at:
	bd = 0
	m.StepsLeft = b - 1
	dr = Fn1861(m, 8, bd)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		R = K
		S = as
		T = J
		U = at
		V = r
		W = bd
		goto b
	}
	e = dr
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	L = 200
	goto aw
ax:
	m.StepsLeft = b - 1
	dv = Fn1509(m, 200)
	a = m.M
	b = m.StepsLeft
	be = 1
	dw = m.G1
	if dw == be {
		R = K
		S = L
		T = J
		U = e
		V = r
		W = be
		goto b
	}
	N = dv
	goto ay
az:
	m.StepsLeft = b - 1
	dy = Fn5924(m, N, 200)
	a = m.M
	b = m.StepsLeft
	O = dy
	goto aA
aB:
	if O != 0 {
		aw = N
		bj = L
		bk = O
		bl = r
		goto aK
	}
	u = e + 8
	goto aC
aE:
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au != 68 {
		bm = i
		bn = P
		ax = au
		bo = u
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	j = P << 1
	av = au
	goto aF
aG:
	m.StepsLeft = b - 1
	dC = Fn1545(m, i, j)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		R = i
		S = j
		T = av
		U = e
		V = u
		W = 2
		goto b
	}
	Q = dC
	goto aH
aI:
	m.StepsLeft = b - 1
	bg = Fn5924(m, Q, j)
	a = m.M
	b = m.StepsLeft
	bh = base.B2i32(bg == 0)
	if bg == 0 {
		i = Q
		P = j
		bf = bh
		goto aD
	}
	bi = bh
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	m.G0 = t + 16
	bp = aw
	goto e
aN:
	m.StepsLeft = b - 1
	Fn1864(m, t+12)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1111(m, ax, 16852707)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		R = bm
		S = bn
		T = ax
		U = e
		V = bo
		W = 3
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	goto y
z:
	X = 0
	dW = m.G1
	if dW == 2 {
		goto aS
	}
	Z = v
	ay = X
	az = X
	aA = X
aT:
	d5 = m.G1
	if d5 == 2 {
		goto aU
	}
	aB = X
aV:
	ec = m.G1
	if ec == 0 {
		goto aW
	}
	aa = Z
aX:
	ee = m.G1
	bq = 0
	if base.B2i32(ee == bq)|base.B2i32(aB == bq) != 0 {
		goto aY
	}
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	w = aa
a1:
	eh = m.G1
	if eh == 0 {
		goto a2
	}
	aC = ay
	aD = az
	aE = aA
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aB == 1) != 0 {
		goto a4
	}
	bt = w
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ey = m.G1
	if ey == 1 {
		x = v
		y = c
		z = q
		A = 3
		goto a
	}
	aF = bz
	goto A
aS:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = d1
	ay = d4
	az = d2
	aA = d3
	goto aT
g:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = by
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bv
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	bz = 0
	goto f
aU:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aB = eb
	goto aV
aW:
	if Z != 0 {
		w = Z
		goto a1
	}
	ed = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = ed
	goto aX
aY:
	br = 0
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16820794, br)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bu = aa
		bv = ay
		bw = az
		bx = aA
		by = br
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ei = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	ej = Fn6046(m, w)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[30]))
	aC = ej
	aD = ek
	aE = ei
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn3998(m, aE, w, aC, aD)
	a = m.M
	b = m.StepsLeft
	bs = 1
	en = m.G1
	if en == bs {
		bu = w
		bv = aC
		bw = aD
		bx = aE
		by = bs
		goto g
	}
	bt = em
	goto a5
a6:
	bz = bt
	goto f
B:
	bA = l + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	if aG != 0 {
		goto a7
	}
a8:
	if c != 2 {
		goto a9
	}
	bD = 0
ba:
	ac = bD
	goto C
a7:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = bB
	bC = aG + 8
	eA = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	m.StepsLeft = b - 1
	Fn1451(m, eA)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	bD = c
	goto ba
D:
	m.StepsLeft = b - 1
	eC = Fn626(m, aF, ac)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		x = aF
		y = ac
		z = q
		A = 4
		goto a
	}
	bE = eC
	goto E
F:
	m.G0 = l + 16
	m.StepsLeft = b
	return bE
}
func Fn1279(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, af, ag, ah, ai, aj, t, ak, al, am, c, H, I, an, ao, ap int32
	var aq, ar, as, at, f, au, av, J, u, e, aw, K, ax, ay, k, az int32
	var L, v, aA, N, aB, aC, g, aD, h, aE, w, aF, aG, aH, aI, aJ int32
	var i, aK, aL, aM, aN, aO, l, x, y, z, A, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, O, P, aX, aY, Q, aZ, a0, a1, a2, a3, a4, a5, j int32
	var a6, a7, a8, R, S, a9, B, ba, n, bb, C, bc, bd, be, bf, bg int32
	var T, bh, bi, o, U, bj, bk, bl, bm, bn, bo, bp, V, bq, W, d int32
	var X, br, bs, bt, Y, bu, bv, D, bw, Z, bx, by, bz, bA, bB, bC int32
	var bD, aa, bE, bF, bG, ab, bH, ac, bI, bJ, ad, E, F, bK, bL, bM int32
	var ae, bN, p, q, r, bO, bP, bQ, bR, bS, bT, G, bU, bV, bW int32
	s = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	c = l0
	H = s
	I = s
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	f = s
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	u = H
	e = I
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	k = u
m:
	az = m.G1
	if k != 0 {
		goto n
	}
	L = 1
o:
	if L != 0 {
		goto p
	}
	h = k
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	B = c
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	n = B
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	ac = n
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	ad = ac
y:
	E = ad
	F = h
z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ae = F
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+8))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = ak
	H = am
	I = al
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = r
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	m.StepsLeft = b
	return 0
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto i
j:
	av = m.G0
	J = av - 16
	m.G0 = J
	u = base.B2i32(c == 0)
	e = J
	goto k
l:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(K&31 == 5)
	if K&31 == 5 {
		E = c
		F = ax
		goto z
	}
b:
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	k = ay
	goto m
n:
	L = az
	goto o
p:
	v = k
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(f == N) != 0 {
		goto E
	}
	g = v
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
H:
	h = g
	goto q
E:
	m.StepsLeft = b - 1
	aB = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		p = c
		q = v
		r = 0
		goto a
	}
	g = aB
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[31])) = g
	if g == 0 {
		v = g
		goto D
	}
	goto H
r:
	w = 0
	aF = m.G1
	if aF == 2 {
		goto I
	}
	l = c
	x = h
	y = w
	z = w
	A = c
J:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	O = w
L:
	if base.B2i32(aP == 0)|base.B2i32(O == 0) != 0 {
		goto M
	}
	Q = l
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	a9 = m.G1
	if a9 == S {
		p = c
		q = h
		r = S
		goto a
	}
	B = R
	goto s
I:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = aK
	x = aL
	y = aM
	z = aN
	A = aO
	goto J
P:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	R = 0
	goto c
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto L
M:
	P = 0
	m.StepsLeft = b - 1
	aX = Fn4928(m, l, x, y, z, A, P)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto P
	}
	Q = aX
	goto N
O:
	R = Q
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	n = e + 12
	goto u
v:
	C = 0
	bc = m.G1
	if bc == 2 {
		goto Q
	}
	o = n
	U = C
R:
	bj = m.G1
	if bj == 2 {
		goto S
	}
	V = C
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	d = U
	X = C
V:
	br = m.G1
	if br == 0 {
		goto W
	}
X:
	bt = m.G1
	Y = 0
	if base.B2i32(bt == Y)|base.B2i32(V == Y) != 0 {
		goto Y
	}
	D = d
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
ab:
	Z = D
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		p = n
		q = h
		r = 2
		goto a
	}
	ac = ab
	goto w
Q:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = bh
	U = bi
	goto R
ae:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	ab = 0
	goto d
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	V = bp
	goto T
U:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	d = W
	X = base.B2i32(W == 0)
	goto V
W:
	if X != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 == 5 {
		Z = d
		goto ac
	}
e:
	goto X
Y:
	m.StepsLeft = b - 1
	bu = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ae
	}
	D = bu
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	goto ab
ad:
	ab = Z
	goto d
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = bJ
	goto y
A:
	m.StepsLeft = b - 1
	bL = Fn1278(m, E)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		p = E
		q = F
		r = 3
		goto a
	}
	ae = bL
	goto B
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
}
func Fn1289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, z, aJ, aK, aL, d, A, B, aM, aN, aO int32
	var aP, aQ, aR, aS, g, aT, U, i, aU, aV, aW, aX, aY, aZ, a0, f int32
	var a1, a2, a3, a4, a5, a6, a7, a8, V, a9, ba, W, C, bb, D, X int32
	var E, F, bc, Y, bd, Z, j, be, bf, bg, bh, bi, aa, bj, bk, bl int32
	var bm, bn, G, bo, c, bp, s, bq, br, t, bs, u, bt, ab, v, bu int32
	var H, h, ac, ad, ae, af, I, ag, ah, ai, J, aj, ak, bv, k, al int32
	var e, bw, bx, am, by, bz, an, bA, bB, ao, bC, l, bD, bE, bF, bG int32
	var bH, K, bI, bJ, bK, ap, aq, ar, bL, bM, bN, bO, bP, bQ, bR, as int32
	var bS, bT, L, N, at, O, P, n, au, bU, w, bV, av, bW, bX, Q int32
	var bY, aw, ax, ay, az, aA, aB, bZ, b0, b1, b2, b3, b4, b5, R, b6 int32
	var b7, b8, aC, b9, x, ca, cb, cc, cd, aD, ce, cf, S, cg, ch, ci int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, T, cp, cq, cr int32
	_, _ = bx, cb
	y = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	A = y
	B = y
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	g = y
k:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(g == U) != 0 {
		goto l
	}
	c = B
m:
	bp = m.G1
	if bp != 0 {
		goto n
	}
	s = base.B2i32(c == 0)
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	e = s
q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
u:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	x = e
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	aD = x
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	S = d
C:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = aJ
	A = aL
	B = aK
	goto i
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	g = aS
	goto k
l:
	i = 0
	aU = m.G1
	if aU == 2 {
		goto G
	}
	f = 16877611
H:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	V = i
J:
	if base.B2i32(a1 == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		o = d
		p = A
		q = B
		r = 0
		goto a
	}
	c = G
	goto m
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f = a0
	goto H
N:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + aa
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + aa
	G = 0
	goto e
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	V = a8
	goto J
K:
	m.StepsLeft = b - 1
	Fn5922(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto N
	}
	goto L
M:
	m.StepsLeft = b - 1
	W = Fn6040(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == W {
		goto O
	}
	C = W - f
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	if bb != 0 {
		j = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	if D == 0 {
		j = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X == 0 {
		j = i
		goto b
	}
	E = X
	F = D + 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bc = Fn6047(m, f, E, C)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto Q
	}
R:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if Z != 0 {
		E = Z
		F = F + 4
		goto P
	}
	j = i
b:
	G = j
	goto e
O:
	G = 0
	goto e
S:
	j = Y + 1
	goto b
Q:
	Y = E + C
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bd == 61 {
		goto S
	}
	goto R
n:
	s = A
	goto o
p:
	if s != 0 {
		aD = s
		goto A
	}
	if c&3 == 0 {
		h = c
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 0 {
		goto T
	}
	t = c + 1
	if t&3 == 0 {
		h = t
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bs == 0 {
		k = t
		goto d
	}
	u = c + 2
	if u&3 == 0 {
		h = u
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bt == 0 {
		k = u
		goto d
	}
	ab = 3
	v = c + ab
	if v&ab == 0 {
		h = v
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bu == 0 {
		k = v
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		k = H
		goto d
	}
	h = H
c:
	ac = h - 5
	ad = h - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	I = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = I
		goto U
	}
	ai = af
	J = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bv != 0 {
		ai = ak
		J = J + aj
		goto V
	}
	k = ak
d:
	al = k - c
W:
	e = al
	goto q
T:
	al = 0
	goto W
r:
	m.StepsLeft = b - 1
	bx = Fn3980(m, d, e)
	a = m.M
	b = m.StepsLeft
	am = 1
	by = m.G1
	if by == am {
		o = d
		p = e
		q = c
		r = am
		goto a
	}
	goto s
t:
	an = d + 12
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bA&32 != 0 {
		goto X
	}
	ao = an
Y:
	if e == 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, ao, c, e)
f:
	goto u
X:
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bB
	goto Y
v:
	l = 0
	bD = m.G1
	if bD == 2 {
		goto Z
	}
	ap = l
	aq = l
	ar = l
aa:
	bL = m.G1
	if bL == 2 {
		goto ab
	}
	as = l
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	O = ap
	P = aq
	n = ar
	au = l
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
	w = O
ag:
	bV = m.G1
	av = 0
	if base.B2i32(bV == av)|base.B2i32(as == av) != 0 {
		goto ah
	}
	Q = w
ai:
	bY = m.G1
	if bY == 0 {
		goto aj
	}
	aA = Q
ak:
	aB = aA
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		o = d
		p = e
		q = c
		r = 2
		goto a
	}
	x = aC
	goto w
Z:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ap = bI
	aq = bK
	ar = bJ
	goto aa
an:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aC = 0
	goto g
ab:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	as = bR
	goto ac
ad:
	bT = m.G0
	L = bT - 16
	m.G0 = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	O = N
	P = at
	n = L
	au = base.B2i32(at == N)
	goto ae
af:
	if au != 0 {
		aB = O
		goto al
	}
	w = n + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	bW = Fn3944(m, P, 16822849, w)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto an
	}
	Q = bW
	goto ai
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = 0
	if ax < aw {
		goto ao
	}
	ay = ax
ap:
	if Q != 0 {
		goto aq
	}
	az = 0
ar:
	aA = az
	goto ak
ao:
	ay = aw
	goto ap
aq:
	az = ay
	goto ar
am:
	m.G0 = n + 16
	aC = aB
	goto g
x:
	m.StepsLeft = b - 1
	cb = Fn626(m, d, x)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = d
		p = x
		q = c
		r = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return d
B:
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	S = cf
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16909128, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		o = S
		p = aD
		q = c
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, ah, ai, aj, ak, p, al, am, an, ao, d, c, x, y, ap int32
	var aq, ar, as, at, au, av, e, aw, G, ax, ay, i, az, aA, H, I int32
	var aB, j, aC, aD, aE, aF, aG, z, aH, aI, aJ, J, K, L, aK, aL int32
	var aM, aN, aO, aP, aQ, N, aR, aS, A, B, O, C, D, k, P, aT int32
	var q, aU, Q, aV, aW, E, aX, R, S, T, U, V, W, aY, aZ, a0 int32
	var a1, a2, a3, a4, F, a5, a6, a7, X, Y, a8, Z, r, a9, ba, bb int32
	var aa, bc, bd, s, be, bf, bg, ab, bh, ac, l, ad, n, ae, af, t int32
	var o, u, bi, bj, bk, bl, bm, bn, f, g, h, bo, bp, bq, br, bs int32
	var bt, v, bu, bv, bw int32
	w = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	d = l0
	c = l1
	x = w
	y = w
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	e = w
i:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(e == G) != 0 {
		goto j
	}
	i = x
k:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto l
	}
	H = i & -3
m:
	if H != 0 {
		goto n
	}
	I = 1
o:
	if I != 0 {
		goto p
	}
	r = i
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	aa = r
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	s = aa
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	ab = s
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	o = c
	u = ab
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
A:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = al
	c = ao
	x = am
	y = an
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = h
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	m.StepsLeft = b
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto i
j:
	m.StepsLeft = b - 1
	ax = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		f = c
		g = x
		h = 0
		goto a
	}
	i = ax
	goto k
l:
	H = y
	goto m
n:
	I = az
	goto o
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	Z = i
G:
	r = Z
	goto q
F:
	j = 0
	aC = m.G1
	if aC == 2 {
		goto H
	}
	J = j
	K = j
	L = j
I:
	aK = m.G1
	if aK == 2 {
		goto J
	}
	N = j
K:
	aR = m.G1
	if aR == 0 {
		goto L
	}
	C = J
	D = K
	k = L
	P = j
M:
	aT = m.G1
	if aT == 0 {
		goto N
	}
	q = C
O:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(N == Q) != 0 {
		goto P
	}
	E = q
Q:
	aX = m.G1
	if aX == 0 {
		goto R
	}
	V = E
S:
	W = V
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	a8 = m.G1
	if a8 == Y {
		f = c
		g = i
		h = Y
		goto a
	}
	Z = X
	goto G
H:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	J = aH
	K = aJ
	L = aI
	goto I
V:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto d
J:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	N = aQ
	goto K
L:
	aS = m.G0
	A = aS - 16
	m.G0 = A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	C = B
	D = O
	k = A
	P = base.B2i32(O == B)
	goto M
N:
	if P != 0 {
		W = C
		goto T
	}
	q = k + 12
	goto O
P:
	m.StepsLeft = b - 1
	aV = Fn3944(m, D, 16822849, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto V
	}
	E = aV
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	S = 0
	if S < R {
		goto W
	}
	T = S
X:
	if E != 0 {
		goto Y
	}
	U = 0
Z:
	V = U
	goto S
W:
	T = R
	goto X
Y:
	U = T
	goto Z
U:
	m.G0 = k + 16
	X = W
	goto d
r:
	m.StepsLeft = b - 1
	ba = Fn626(m, d, r)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = c
		g = r
		h = 2
		goto a
	}
	aa = ba
	goto s
t:
	bd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	s = bd
	goto u
v:
	m.StepsLeft = b - 1
	bf = Fn3980(m, d, s)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		f = c
		g = s
		h = 3
		goto a
	}
	ab = bf
	goto w
x:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	l = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad != 0 {
		goto aa
	}
ab:
	t = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	o = t
	u = base.B2i32(t == 0)
	goto y
e:
	switch c {
	case 0:
		l = 17863916
		goto b
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	ac = 17865128
ag:
	l = ac
	goto b
ae:
	l = 17863912
	goto b
ad:
	l = 17863908
	goto b
af:
	ac = 17863836
	goto ag
aa:
	n = ad
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(n&3 == 0)&base.B2i32(ae&8223 == 8194) != 0 {
		goto ai
	}
	if ae&31 != 28 {
		t = n
		goto ac
	}
ai:
	af = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if af != 0 {
		n = af
		goto ah
	}
	goto ab
z:
	if u != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn1499(m, d, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = o
		g = u
		h = 4
		goto a
	}
	goto c
C:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = o
		g = u
		h = 5
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return d
}
func Fn1354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, af, ag, ah, ai, aj, s, ak, al, am, H, c, I, an, ao, ap int32
	var aq, ar, as, at, f, au, av, J, t, e, aw, K, ax, ay, j, az int32
	var L, u, aA, N, aB, aC, g, aD, k, aE, v, aF, aG, aH, aI, aJ int32
	var h, aK, aL, aM, aN, aO, l, w, x, y, z, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, O, P, aX, aY, Q, aZ, a0, a1, a2, a3, a4, a5, i int32
	var a6, a7, a8, R, S, a9, A, ba, n, bb, B, bc, bd, be, bf, bg int32
	var T, bh, bi, o, U, bj, bk, bl, bm, bn, bo, bp, V, bq, W, d int32
	var X, br, bs, bt, Y, bu, bv, C, bw, Z, bx, by, bz, bA, bB, bC int32
	var bD, aa, bE, bF, bG, ab, bH, ac, bI, bJ, ad, D, E, bK, bL, bM int32
	var ae, bN, p, q, r, bO, bP, bQ, bR, bS, bT, F, bU, bV, bW int32
	G = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	H = l0
	c = l1
	I = G
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	f = G
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	t = H
	e = I
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	j = t
m:
	az = m.G1
	if j != 0 {
		goto n
	}
	L = 1
o:
	if L != 0 {
		goto p
	}
	k = j
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	A = k
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	n = A
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	ac = n
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	ad = c
y:
	D = ac
	E = ad
z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ae = D
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = ak
	c = am
	I = al
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = r
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	m.StepsLeft = b
	return 0
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto i
j:
	av = m.G0
	J = av - 16
	m.G0 = J
	t = base.B2i32(c == 0)
	e = J
	goto k
l:
	if t != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(K&31 == 5)
	if K&31 == 5 {
		D = ax
		E = c
		goto z
	}
b:
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	j = ay
	goto m
n:
	L = az
	goto o
p:
	u = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(f == N) != 0 {
		goto E
	}
	g = u
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
H:
	k = g
	goto q
E:
	m.StepsLeft = b - 1
	aB = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		p = u
		q = c
		r = 0
		goto a
	}
	g = aB
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[31])) = g
	if g == 0 {
		u = g
		goto D
	}
	goto H
r:
	v = 0
	aF = m.G1
	if aF == 2 {
		goto I
	}
	l = c
	w = k
	x = v
	y = v
	z = c
J:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	O = v
L:
	if base.B2i32(aP == 0)|base.B2i32(O == 0) != 0 {
		goto M
	}
	Q = l
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	a9 = m.G1
	if a9 == S {
		p = k
		q = c
		r = S
		goto a
	}
	A = R
	goto s
I:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	l = aK
	w = aL
	x = aM
	y = aN
	z = aO
	goto J
P:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	R = 0
	goto c
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto L
M:
	P = 0
	m.StepsLeft = b - 1
	aX = Fn4928(m, l, w, x, y, z, P)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto P
	}
	Q = aX
	goto N
O:
	R = Q
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	n = e + 12
	goto u
v:
	B = 0
	bc = m.G1
	if bc == 2 {
		goto Q
	}
	o = n
	U = B
R:
	bj = m.G1
	if bj == 2 {
		goto S
	}
	V = B
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	d = U
	X = B
V:
	br = m.G1
	if br == 0 {
		goto W
	}
X:
	bt = m.G1
	Y = 0
	if base.B2i32(bt == Y)|base.B2i32(V == Y) != 0 {
		goto Y
	}
	C = d
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
ab:
	Z = C
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		p = n
		q = c
		r = 2
		goto a
	}
	ac = ab
	goto w
Q:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = bh
	U = bi
	goto R
ae:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	ab = 0
	goto d
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	V = bp
	goto T
U:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	d = W
	X = base.B2i32(W == 0)
	goto V
W:
	if X != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 == 5 {
		Z = d
		goto ac
	}
e:
	goto X
Y:
	m.StepsLeft = b - 1
	bu = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ae
	}
	C = bu
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	goto ab
ad:
	ab = Z
	goto d
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = bJ
	goto y
A:
	m.StepsLeft = b - 1
	bL = Fn1278(m, E)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		p = D
		q = E
		r = 3
		goto a
	}
	ae = bL
	goto B
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
}
func Fn1428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, I, J, K, L, e, N, O, P, Q, R, S, T, U, c int32
	var r, s, t, u, v, w, x, V, W, X, Y, Z, aa, ab, y, ac int32
	var z, A, ad, j, k, ae, B, l, n, o, p, C, D, af, ag, ah int32
	var ai, g, q, h, aj, E, ak, al, F, am, an, ao, i, G, ap, aq int32
	var ar, as, at, au, av, aw, f, ax, ay, az int32
	d = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	c = l0
	r = d
	s = d
	t = d
	u = d
	v = d
	w = d
	x = d
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	y = d
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	j = r
	k = t
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	B = j
	l = u
	n = v
	o = w
i:
	p = B
	C = s
	D = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = m.G1
	if af == 0 {
		goto k
	}
	g = p
	q = C
	h = D
l:
	aj = m.G1
	E = 0
	if base.B2i32(aj == E)|base.B2i32(y == E) != 0 {
		goto m
	}
	F = g
n:
	am = m.G1
	if am == 0 {
		goto o
	}
a:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 32
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = N
	r = U
	s = O
	t = P
	u = Q
	v = R
	w = S
	x = T
	goto c
q:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 32
	m.StepsLeft = b
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto e
f:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = c + 4
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	j = base.B2i32(ad <= z)
	k = A
	goto g
h:
	if j != 0 {
		goto a
	}
	B = 0
	l = c + 20
	n = c + 16
	o = c + 12
	goto i
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(l+p<<3)))
	g = ai
	q = ag
	h = ah
	goto l
m:
	m.StepsLeft = b - 1
	ak = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, q)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto q
	}
	F = ak
	goto n
o:
	if F < 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = base.B2i32(i < G)
	if i < G {
		p = i
		C = ap
		D = h
		goto j
	}
	goto a
r:
	an = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = an
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
}
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, F, G, H, I, J, f, K, L, N, O, P, g, b, s, t int32
	var u, Q, R, S, T, U, V, W, v, X, Y, n, h, Z, aa, ab int32
	var k, w, ac, x, o, p, q, d, ad, y, ae, af, r, ag, l, z int32
	var A, B, C, D, ah, ai, E, c, aj, ak, al, am, an, ao, ap, i int32
	var aq, ar, as int32
	j = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	g = l0
	b = l1
	s = j
	t = j
	u = j
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	v = j
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	n = s
	h = u
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	o = g
	p = n
	q = t
	d = h
i:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(v == y) != 0 {
		goto j
	}
	r = o
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	E = d
m:
	c = E
a:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = K
	b = L
	s = N
	t = P
	u = O
	goto c
o:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = e
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = W
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(g+444)))
	n = base.B2i32(uint32(b) < uint32(Y))
	h = 0
	goto g
h:
	if n != 0 {
		c = h
		goto a
	}
	aa = base.I32_rem_u_s(b, int32(20))
	if aa != 0 {
		c = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if uint32(ab) < uint32(b) {
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+432)))
	w = 0
	if k != 0 {
		goto p
	}
	x = w
q:
	o = k
	p = x
	q = k + 8
	d = w
	goto i
p:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	x = ac
	goto q
j:
	m.StepsLeft = e - 1
	ae = Fn6027(m, b, q, p, 4, 939)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto o
	}
	r = ae
	goto k
l:
	if r == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if l == 0 {
		c = d
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	if z == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if uint32(b) < uint32(A) {
		c = d
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(A+z*B) <= uint32(b) {
		c = d
		goto a
	}
	C = 65532
	D = b & C
	ah = base.I32_rem_u_s(D, int32(20))
	ai = base.I32_rem_u_s((D-ah)&C, B)
	E = base.B2i32(ai == 0)
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn1506(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var n, o, c, J, p, q, d, r, s, e, K, t, u, f, v, w int32
	var g, L, x, y, h, z, A, i, B, N, C, D, j, E, F, k int32
	var O, G, H, l, I int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == n {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		p = J + 32
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		if q != 0 {
			d = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				r = *(*int32)(unsafe.Add(a, uint32(d+4)))
				if r != 0 {
					d = r
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(d+4))) = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(p))) = c
		}
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	s = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		t = K + 32
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		if u != 0 {
			f = u
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = *(*int32)(unsafe.Add(a, uint32(f+4)))
				if v != 0 {
					f = v
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(f+4))) = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(t))) = e
		}
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	w = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		x = L + 32
		y = *(*int32)(unsafe.Add(a, uint32(x)))
		if y != 0 {
			h = y
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				z = *(*int32)(unsafe.Add(a, uint32(h+4)))
				if z != 0 {
					h = z
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(h+4))) = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(x))) = g
		}
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	A = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
	} else {
		B = 32
		N = *(*int32)(unsafe.Add(a, uint32(l0+B)))
		C = N + B
		D = *(*int32)(unsafe.Add(a, uint32(C)))
		if D != 0 {
			j = D
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				E = *(*int32)(unsafe.Add(a, uint32(j+4)))
				if E != 0 {
					j = E
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(j+4))) = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(C))) = i
		}
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	F = l0 + 36
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if k == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		G = O + 32
		H = *(*int32)(unsafe.Add(a, uint32(G)))
		if H != 0 {
			l = H
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				I = *(*int32)(unsafe.Add(a, uint32(l+4)))
				if I != 0 {
					l = I
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l+4))) = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(G))) = k
		}
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	m.StepsLeft = b
	return
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, at, au, av, aw, ax, q, ay, az, aA, aB, Y, d, Z, r, aC int32
	var aD, aE, aF, aG, aH, aI, s, aJ, aK, aa, g, h, aL, i, t, j int32
	var u, aM, ab, H, aN, ac, k, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	var aW, aX, c, ad, ae, I, J, aY, aZ, a0, a1, a2, a3, a4, v, a5 int32
	var af, w, x, a6, ag, a7, ah, a8, a9, e, ba, y, K, z, A, bb int32
	var ai, aj, B, C, bc, ak, bd, be, al, bf, am, L, bg, bh, an, bi int32
	var ao, ap, N, O, bj, bk, bl, bm, aq, f, bn, P, Q, R, S, T int32
	var bo, bp, bq, br, bs, bt, n, bu, bv, bw, bx, U, by, bz, bA, bB int32
	var D, E, bC, bD, ar, bE, bF, as, o, p, bG, bH, bI, V, W, X int32
	var bJ, bK, bL, bM, bN, bO, F, bP, bQ, bR int32
	_ = bD
	G = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	Y = l0
	d = l1
	Z = G
	r = G
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	s = G
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	g = Y
	h = Z
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	j = g
	u = r
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	H = j
p:
	aN = m.G1
	ac = 0
	if base.B2i32(aN == ac)|base.B2i32(s == ac) != 0 {
		goto q
	}
r:
	U = H
e:
	by = m.G1
	if by == 0 {
		goto s
	}
	D = U
	E = u
t:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	o = D
	p = E
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Y = ay
	d = az
	Z = aB
	r = aA
	goto h
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto j
k:
	aK = m.G0
	aa = aK - 16
	m.G0 = aa
	g = base.B2i32(d == 0)
	h = aa
	goto l
m:
	if g != 0 {
		o = g
		p = r
		goto b
	}
	if d&3 != 0 {
		o = g
		p = r
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = i & 31
	if t == 27 {
		o = i
		p = t
		goto b
	}
	if i&2048 != 0 {
		o = i
		p = t
		goto b
	}
	j = i
	u = base.B2i32(t != 5)
	goto n
o:
	if u != 0 {
		U = j
		goto e
	}
	ab = base.B2i32(j&49152 == 0)
	if j&49152 == 0 {
		U = ab
		goto e
	}
	H = ab
	goto p
q:
	k = 0
	aO = m.G1
	if aO == 2 {
		goto A
	}
	c = d
	ad = k
	ae = k
	I = k
	J = k
B:
	aY = m.G1
	if aY == 2 {
		goto C
	}
	v = k
D:
	a5 = m.G1
	if a5 == 0 {
		goto E
	}
	w = ad
	x = ae
F:
	a6 = m.G1
	if x != 0 {
		goto G
	}
	ag = 1
H:
	if ag == 0 {
		f = w
		goto a
	}
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(v == ah) != 0 {
		goto I
	}
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	y = w
	K = x
	z = I
	A = J
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	B = y
	C = K
N:
	bc = m.G1
	if C != 0 {
		goto O
	}
	ak = 1
P:
	if ak != 0 {
		goto Q
	}
	L = B
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	ao = L
	ap = C
T:
	N = ao
	O = ap
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(v == 2) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	aq = N
Y:
	f = aq
a:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
f:
	bx = m.G1
	if bx == 1 {
		V = H
		W = u
		X = 0
		goto c
	}
	goto r
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aT
	ad = aX
	ae = aU
	I = aW
	J = aV
	goto B
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = T
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	goto f
C:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	v = a4
	goto D
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	w = af
	x = base.B2i32(af&1074321408 == 0)
	goto F
G:
	ag = a6
	goto H
I:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		P = w
		Q = x
		R = I
		S = J
		T = 0
		goto d
	}
	goto J
K:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	if c == 0 {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	if e&31 == 27 {
		f = e
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = e
	K = 1
	z = base.B2i32(uint32(e&532676608) < 12582912)
	A = ba
	goto L
M:
	if z != 0 {
		N = y
		O = K
		goto U
	}
	ai = 127
	aj = int32(uint32(y)>>22) & ai
	B = aj
	C = base.B2i32(aj != ai)
	goto N
O:
	ak = bc
	goto P
Q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(v == 1) != 0 {
		goto aa
	}
	am = B
ab:
	L = am
	goto R
aa:
	m.StepsLeft = b - 1
	be = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bf = m.G1
	if bf == al {
		P = B
		Q = C
		R = z
		S = A
		T = al
		goto d
	}
	am = be
	goto ab
S:
	m.StepsLeft = b - 1
	bh = Fn611(m, L)
	a = m.M
	b = m.StepsLeft
	an = bh + 12
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = an
	ap = bi
	goto T
V:
	m.StepsLeft = b - 1
	Fn3975(m, c, A, 0, O)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		P = N
		Q = O
		R = z
		S = A
		T = 2
		goto d
	}
	goto W
X:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bm
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto f
s:
	bz = *(*int32)(unsafe.Add(a, _consts[33]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+552)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+464)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	D = bB
	E = h + 12
	goto t
u:
	m.StepsLeft = b - 1
	bD = Fn3954(m, D, E, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		V = D
		W = E
		X = ar
		goto c
	}
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 27 {
		goto ac
	}
ad:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = as & -129
	goto ad
x:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		V = o
		W = p
		X = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1608(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var o, W, X, Y, Z, aa, p, ab, ac, ad, d, h, y, ae, af, ag int32
	var ah, ai, aj, ak, z, al, am, A, an, B, g, ao, e, ap, C, aq int32
	var ar, as, D, E, F, at, au, G, av, aw, q, H, I, ax, ay, J int32
	var K, az, i, b, aA, r, L, N, aB, aC, O, P, aD, j, c, aE int32
	var s, aF, Q, R, aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, t, u int32
	var l, S, aP, aQ, aR, aS, aT, aU, aV, T, aW, aX, v, w, aY, U int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, bc, V int32
	var bd, be, bf, bg, bh, bi, bj, bk, x, bl, bm, bn int32
	_ = aZ
	o = 0
	W = m.G1
	if W == 2 {
		goto i
	}
	d = l0
	h = l1
	y = o
j:
	ae = m.G1
	if ae == 2 {
		goto k
	}
	z = o
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	B = o
	g = y
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	s = d
p:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(z == Q) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
c:
	be = m.G1
	if be == 0 {
		goto t
	}
u:
	m.StepsLeft = f
	return
i:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = ab
	h = ac
	y = ad
	goto j
v:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	m.StepsLeft = f
	return
k:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	z = ak
	goto l
m:
	am = m.G0
	A = am - 16
	m.G0 = A
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = an & 32
	g = A
	goto n
o:
	if B != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	C = e & 65535
	aq = base.I32_div_u_s(C, int32(640))
	ar = *(*int32)(unsafe.Add(a, uint32(ap+aq<<2+1692)))
	as = base.I32_div_u_s(C, int32(20))
	if int32(uint32(ar)>>(uint(as)%32))&1 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	E = d & 65535
	F = base.I32_div_u_s(E, int32(640))
	at = *(*int32)(unsafe.Add(a, uint32(D+F<<2+1692)))
	au = base.I32_div_u_s(E, int32(20))
	G = int32(1) << (uint(au) % 32)
	if at&G != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(F<<2+D+868)))
	if av&G != 0 {
		goto c
	}
	if e == 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	H = aw & 31
w:
	switch H {
	case 0:
		i = 16877528
		goto d
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 13:
		goto J
	case 14:
		goto K
	case 15:
		goto L
	default:
	case 17:
		goto M
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 21:
		goto Q
	case 22:
		goto R
	case 26:
		goto S
	case 28:
		goto T
	case 29:
		goto U
	case 30:
		goto V
	}
	b = 16815667
a:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	L = aA & 31
W:
	switch L {
	case 0:
		j = 16877528
		goto e
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	case 11:
		goto ah
	case 12:
		goto ai
	case 13:
		goto aj
	case 14:
		goto ak
	case 15:
		goto al
	default:
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	case 22:
		goto ar
	case 26:
		goto as
	case 28:
		goto at
	case 29:
		goto au
	case 30:
		goto av
	}
	c = 16815667
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	s = aE
	goto p
d:
	b = i
	goto a
aw:
	az = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[35])))
	i = az
	goto d
f:
	q = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&1) != 0 {
		goto aw
	}
	H = e&1 | 20
	goto w
I:
	I = 16884055
	if e == 0 {
		i = I
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if 2 < uint32(ax-1) {
		i = I
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if J != 0 {
		goto ax
	}
	K = 16884055
ay:
	b = K
	goto a
U:
	b = 16878078
	goto a
V:
	b = 16882896
	goto a
T:
	b = 16870844
	goto a
S:
	b = 16872727
	goto a
R:
	b = 16876676
	goto a
Q:
	b = 16874004
	goto a
P:
	b = 16874114
	goto a
O:
	b = 16877245
	goto a
N:
	b = 16877065
	goto a
M:
	b = 16874449
	goto a
L:
	b = 16875018
	goto a
K:
	b = 16868700
	goto a
J:
	b = 16875593
	goto a
H:
	b = 16877853
	goto a
G:
	b = 16874013
	goto a
F:
	b = 16870322
	goto a
E:
	b = 16875545
	goto a
D:
	b = 16868561
	goto a
C:
	b = 16872547
	goto a
B:
	b = 16876164
	goto a
A:
	b = 16870347
	goto a
z:
	b = 16877780
	goto a
y:
	b = 16870799
	goto a
x:
	b = 16870331
	goto a
ax:
	K = J
	goto ay
e:
	c = j
	goto b
az:
	aD = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[35])))
	j = aD
	goto e
g:
	r = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(r) <= 5)&(int32(base.Ui32(int32(43))>>(uint(r)%32))&1) != 0 {
		goto az
	}
	L = d&1 | 20
	goto W
ai:
	N = 16884055
	if d == 0 {
		j = N
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 < uint32(aB-1) {
		j = N
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = *(*int32)(unsafe.Add(a, uint32(aC)))
	if O != 0 {
		goto aA
	}
	P = 16884055
aB:
	c = P
	goto b
au:
	c = 16878078
	goto b
av:
	c = 16882896
	goto b
at:
	c = 16870844
	goto b
as:
	c = 16872727
	goto b
ar:
	c = 16876676
	goto b
aq:
	c = 16874004
	goto b
ap:
	c = 16874114
	goto b
ao:
	c = 16877245
	goto b
an:
	c = 16877065
	goto b
am:
	c = 16874449
	goto b
al:
	c = 16875018
	goto b
ak:
	c = 16868700
	goto b
aj:
	c = 16875593
	goto b
ah:
	c = 16877853
	goto b
ag:
	c = 16874013
	goto b
af:
	c = 16870322
	goto b
ae:
	c = 16875545
	goto b
ad:
	c = 16868561
	goto b
ac:
	c = 16872547
	goto b
ab:
	c = 16876164
	goto b
aa:
	c = 16870347
	goto b
Z:
	c = 16877780
	goto b
Y:
	c = 16870799
	goto b
X:
	c = 16870331
	goto b
aA:
	P = O
	goto aB
q:
	R = 0
	aG = m.G1
	if aG == 2 {
		goto aC
	}
	t = s
	u = 16926047
	l = g
	S = R
aD:
	aP = m.G1
	if aP == 2 {
		goto aE
	}
	T = R
aF:
	aW = m.G1
	if aW == 0 {
		goto aG
	}
	w = S
aH:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(T == U) != 0 {
		goto aI
	}
aJ:
	a1 = m.G1
	if a1 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = m.G1
	if bb == 1 {
		goto v
	}
	goto r
aC:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = aL
	u = aM
	l = aN
	S = aO
	goto aD
aL:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto h
aE:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	T = aV
	goto aF
aG:
	aX = m.G0
	v = aX - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	w = v
	goto aH
aI:
	m.StepsLeft = f - 1
	aZ = Fn5876(m, t, u, l)
	a = m.M
	f = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto aL
	}
	goto aJ
aK:
	m.G0 = w + 16
	goto h
s:
	V = h + 4
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
	goto c
t:
	m.G0 = g + 16
	goto u
}
func Fn1724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, f, D, E, F int32
	var G, ah, ai, aj, ak, al, am, an, j, ao, ap, H, aq, r, I, ar int32
	var k, l, n, s, as, J, K, at, au, av, aw, ax, g, ay, az, aA int32
	var aB, aC, t, u, v, w, L, aD, aE, aF, aG, aH, aI, aJ, N, aK int32
	var x, O, aL, P, Q, y, z, aM, R, o, S, aN, aO, T, aP, aQ int32
	var aR, aS, aT, aU, aV, h, aW, aX, aY, U, aZ, c, a0, p, a1, q int32
	var a2, a3, V, a4, a5, a6, W, a7, a8, a9, A, B, C, ba, bb, bc int32
	var bd, be, bf, i, bg, bh, bi int32
	_ = a3
	d = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	f = l0
	D = d
	E = d
	F = d
	G = d
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = d
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	k = D
	l = E
	n = F
	s = G
h:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(j == J) != 0 {
		goto i
	}
	c = k
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	p = l
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	q = p
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	W = q
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ac
	D = ag
	E = ad
	F = ae
	G = af
	goto d
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	m.StepsLeft = b
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	j = an
	goto f
g:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&32768 == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	r = aq
x:
	if 4 < uint32(r) {
		goto y
	}
	I = 48
z:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	k = ar
	l = ap
	n = r
	s = I
	goto h
w:
	r = int32(uint32(H)>>16) & 15
	goto x
y:
	I = 44
	goto z
i:
	K = 0
	at = m.G1
	if at == 2 {
		goto A
	}
	t = k
	u = l
	v = 8
	w = s
	L = K
B:
	aD = m.G1
	if aD == 2 {
		goto C
	}
	N = K
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	y = t
	z = L
F:
	aM = m.G1
	R = 0
	if base.B2i32(aM == R)|base.B2i32(N == R) != 0 {
		goto G
	}
	T = y
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		A = k
		B = l
		C = 0
		goto a
	}
	c = U
	goto j
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = ay
	u = az
	v = aA
	w = aB
	L = aC
	goto B
J:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	U = 0
	goto b
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto D
E:
	x = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if x != 0 {
		goto K
	}
	P = x
	Q = 0
L:
	y = P
	z = Q
	goto F
K:
	O = x + 12
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	P = O
	Q = aL
	goto L
G:
	o = 0
	S = 1
	m.StepsLeft = b - 1
	aN = Fn1438(m, z, u, v, o, o, o, S, w)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == S {
		goto J
	}
	T = aN
	goto H
I:
	U = T
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	p = base.B2i32(uint32(n) < 5)
	goto l
m:
	if p != 0 {
		W = p
		goto s
	}
	q = c + 12
	goto n
o:
	m.StepsLeft = b - 1
	a3 = Fn3934(m, q, 17111240, n)
	a = m.M
	b = m.StepsLeft
	V = 1
	a4 = m.G1
	if a4 == V {
		A = c
		B = q
		C = V
		goto a
	}
	goto p
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 | 32768
	goto r
t:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1148, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		A = c
		B = W
		C = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
}
func Fn1730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ae, af, ag, ah, ai, o, aj, ak, al, am, e, y, z, A, an int32
	var ao, ap, aq, ar, as, at, g, au, I, av, aw, d, ax, J, h, i int32
	var ay, K, az, L, B, aA, N, aB, aC, aD, p, aE, j, aF, aG, aH int32
	var aI, aJ, k, aK, aL, aM, aN, aO, c, O, P, Q, R, aP, aQ, aR int32
	var aS, aT, aU, aV, C, aW, aX, S, T, U, aY, q, D, E, F, aZ int32
	var V, a0, a1, G, a2, r, a3, a4, W, a5, f, a6, a7, X, a8, Y int32
	var a9, ba, Z, bb, bc, bd, aa, be, ab, ac, ad, bf, bg, bh, bi, bj int32
	var bk, l, bl, bm, bn, bo, bp, H, bq, br, bs, bt, bu, bv, s, t int32
	var u, v, w, bw, bx, by, bz, bA, bB, x, bC, bD, bE int32
	_ = bt
	n = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	e = l0
	y = n
	z = n
	A = n
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	g = n
h:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(g == I) != 0 {
		goto i
	}
	d = y
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	h = z
	i = A
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	B = e
n:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	p = B
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	H = p
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
a:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aj
	y = am
	z = ak
	A = al
	goto f
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = b
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto h
i:
	m.StepsLeft = b - 1
	av = Fn1634(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		s = e
		t = y
		u = z
		v = A
		w = 0
		goto b
	}
	d = av
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	h = J & 32768
	i = J
	goto l
m:
	if h == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if az == 0 {
		H = e
		goto v
	}
	L = e
B:
	B = L
	goto n
A:
	K = i & 983040
	if K != 0 {
		L = K
		goto B
	}
	goto a
o:
	m.StepsLeft = b - 1
	Fn1626(m, d, 1155, d)
	a = m.M
	b = m.StepsLeft
	N = 1
	aB = m.G1
	if aB == N {
		s = B
		t = d
		u = h
		v = i
		w = N
		goto b
	}
	goto p
q:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&-33521664 != 32768 {
		goto a
	}
	p = d + 12
	goto r
s:
	j = 0
	aF = m.G1
	if aF == 2 {
		goto C
	}
	c = p
	O = j
	P = j
	Q = j
	R = j
D:
	aP = m.G1
	if aP == 2 {
		goto E
	}
	C = j
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	q = O
	D = P
	E = Q
	F = R
H:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(C == V) != 0 {
		goto I
	}
	G = E
J:
	a2 = m.G1
	if a2 != 0 {
		goto K
	}
	r = q << 1
L:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(C == 1) != 0 {
		goto M
	}
	f = r
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
c:
	bo = m.G1
	if bo == 1 {
		s = p
		t = d
		u = h
		v = i
		w = 2
		goto b
	}
	goto t
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aK
	O = aO
	P = aL
	Q = aM
	R = aN
	goto D
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	goto c
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	C = aV
	goto F
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = int32(1) << (uint(aX) % 32)
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(S) < uint32(U<<2) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = U
	D = aY
	E = S
	F = T
	goto H
I:
	m.StepsLeft = b - 1
	a0 = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		ab = q
		ac = E
		ad = 0
		goto d
	}
	G = a0
	goto J
K:
	r = q
	goto L
M:
	m.StepsLeft = b - 1
	a4 = Fn3934(m, G, D, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a5 = m.G1
	if a5 == W {
		ab = r
		ac = G
		ad = W
		goto d
	}
	f = a4
	goto N
O:
	m.StepsLeft = b - 1
	Fn3950(m, f, c)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a7)
	X = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(a8)
	Y = c + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1451(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	Z = c + 28
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn1451(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc
	m.StepsLeft = b - 1
	Fn1451(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bd
	aa = c + 4
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = be + X
	goto c
u:
	m.StepsLeft = b
	return d
w:
	br = *(*int32)(unsafe.Add(a, uint32(H+20)))
	if br != 17111232 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	bt = Fn1679(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		s = H
		t = d
		u = h
		v = i
		w = 3
		goto b
	}
	goto a
z:
	m.StepsLeft = b
	return d
}
func Fn1735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn2845(m, i, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+24)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+24)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) < uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn1626(m, e, 1160, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn1736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn2845(m, i, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+24)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+24)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) <= uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn1626(m, e, 1160, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn1737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn2845(m, i, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+24)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) < uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1160, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn1738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn2845(m, i, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+24)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) <= uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1160, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn1794(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, af, ag, ah, ai, aj, v, ak, al, am, c, I, J, an, ao, ap int32
	var aq, ar, as, at, d, au, K, w, e, av, aw, g, ax, L, ay, az int32
	var aA, aB, aC, N, aD, aE, h, x, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var O, aN, aO, P, aP, aQ, aR, aS, aT, aU, aV, Q, aW, aX, aY, R int32
	var aZ, y, a0, S, i, T, a1, j, z, A, a2, U, a3, a4, k, f int32
	var V, a5, W, X, Y, Z, l, aa, B, a6, ab, a7, n, o, a8, a9 int32
	var ba, bb, bc, bd, C, be, bf, bg, D, E, F, bh, bi, bj, bk, bl int32
	var bm, bn, bo, ac, bp, bq, br, bs, bt, bu, bv, G, bw, bx, by, bz int32
	var p, ad, ae, bA, bB, bC, q, r, s, t, bD, bE, bF, bG, bH, bI int32
	var H, bJ, bK, bL int32
	_ = bB
	u = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	I = u
	J = u
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	d = u
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	w = I
	e = J
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	g = w
l:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(d == L) != 0 {
		goto m
	}
	y = g
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	j = c
	z = y
	A = e
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	k = j
	f = z
	V = A
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	Y = f
	Z = V
v:
	l = k
	aa = Y
	B = Z
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	n = aa
	o = B
y:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	p = l
	ad = n
	ae = o
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = ak
	I = am
	J = al
	goto f
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = t
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = s
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	d = at
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	w = K
	e = base.B2i32(uint32(K) < 4261412864)
	goto j
k:
	if e != 0 {
		k = c
		f = w
		V = e
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	g = aw
	goto l
m:
	ay = m.G1
	if ay == 2 {
		goto D
	}
	h = c
	x = g
E:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto F
	}
	O = 0
G:
	if base.B2i32(aF == 0)|base.B2i32(O == 0) != 0 {
		goto H
	}
	P = h
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		q = c
		r = g
		s = e
		t = 0
		goto a
	}
	y = R
	goto n
D:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = aD
	x = aE
	goto E
K:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	R = 0
	goto c
F:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto G
H:
	m.StepsLeft = b - 1
	aN = Fn4807(m, h, x, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto K
	}
	P = aN
	goto I
J:
	R = P
	goto c
o:
	S = 1
	i = y>>(uint(S)%32) + S
	T = base.B2i32(uint32(i) < 1073741824)
	if uint32(i) < 1073741824 {
		l = c
		aa = T
		B = i
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[37]))
	j = a1
	z = T
	A = i
	goto p
q:
	m.StepsLeft = b - 1
	Fn1016(m, j, 16796168, 0)
	a = m.M
	b = m.StepsLeft
	U = 1
	a3 = m.G1
	if a3 == U {
		q = j
		r = z
		s = A
		t = U
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = f + 33554432
	W = 127
	X = base.B2i32(uint32(f) < 4227858432)
	if uint32(f) < 4227858432 {
		p = k
		ad = X
		ae = W
		goto B
	}
	Y = X
	Z = W
	goto v
x:
	ab = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[36]))
	n = a7
	o = B<<(uint(ab)%32) | ab
	goto y
z:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	D = l
	E = n
	F = o
M:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto N
	}
	ac = 0
O:
	if base.B2i32(bh == 0)|base.B2i32(ac == 0) != 0 {
		goto P
	}
d:
	bz = m.G1
	if bz == 1 {
		q = l
		r = n
		s = o
		t = 2
		goto a
	}
	goto A
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = be
	E = bf
	F = bg
	goto M
Q:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	goto d
N:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ac = bo
	goto O
P:
	m.StepsLeft = b - 1
	Fn4817(m, D, E, F)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto Q
	}
	goto d
C:
	m.StepsLeft = b - 1
	bB = Fn1161(m, 1167, p, 1011, p)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = p
		r = ad
		s = ae
		t = 3
		goto a
	}
	goto b
	goto b
}
func Fn1811(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a1, a2, a3, a4, a5, z, a6, a7, a8, a9, j, af, ag, k, ba int32
	var bb, bc, bd, be, bf, bg, e, bh, bi, ah, bj, A, l, bk, B, bl int32
	var ai, f, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, J, aj int32
	var ak, al, am, an, bx, by, bz, bA, bB, bC, bD, ao, bE, ap, aq, bF int32
	var bG, n, ar, o, p, bH, bI, as, at, bJ, bK, K, au, bL, L, N int32
	var O, bM, bN, av, bO, aw, P, Q, bP, ax, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, ay, bY, az, bZ, b0, b1, b2, b3, b4, h, b5, b6, b7, b8 int32
	var R, b9, q, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl int32
	var cm, cn, co, aA, cp, cq, aB, S, cr, T, aC, U, V, cs, aD, ct int32
	var aE, r, cu, cv, cw, cx, cy, aF, cz, cA, cB, cC, cD, W, aG, cE int32
	var c, cF, cG, C, cH, D, cI, aH, E, cJ, X, i, aI, aJ, aK, aL int32
	var Y, aM, aN, aO, Z, aP, aQ, cK, s, aR, t, cL, aa, cM, cN, cO int32
	var cP, cQ, aS, cR, cS, ab, aT, cT, F, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, aU, c2, c3, ac, c4, aV, c5, c6, ad, c7, c8, c9, da, db, dc int32
	var aW, dd, de, df, aX, dg, G, dh, di, dj, H, dk, dl, dm, aY, dn int32
	var do, aZ, ae, dp, a0, dq, u, v, w, x, dr, ds, dt, du, dv, dw int32
	var I, dx, dy, dz int32
	_, _ = bQ, dl
	y = 0
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	j = l0
	af = y
	ag = y
	k = y
m:
	ba = m.G1
	if ba == 2 {
		goto n
	}
	e = y
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	A = af
	l = ag
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	B = A
s:
	bl = m.G1
	ai = 0
	if base.B2i32(bl == ai)|base.B2i32(e == ai) != 0 {
		goto t
	}
u:
	R = B
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	c = j
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	t = R
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	G = k
B:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	H = c
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	aY = H
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = a6
	af = a7
	ag = a8
	k = a9
	goto m
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	m.StepsLeft = b
	return 0
n:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto o
p:
	bi = m.G0
	ah = bi - 16
	m.G0 = ah
	bj = *(*int32)(unsafe.Add(a, _consts[38]))
	A = bj
	l = ah
	goto q
r:
	if A != 0 {
		R = A
		goto v
	}
	B = l + 12
	goto s
t:
	f = 0
	bm = m.G1
	if bm == 2 {
		goto I
	}
	J = B
	aj = f
	ak = f
	al = f
	am = f
	an = f
J:
	bx = m.G1
	if bx == 2 {
		goto K
	}
	ao = f
L:
	bE = m.G1
	if bE == 0 {
		goto M
	}
	n = aj
	ar = ak
	o = am
	p = an
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	L = n
	N = ar
	O = p
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	P = N
	Q = al
R:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(ao == ax) != 0 {
		goto S
	}
T:
	bS = m.G1
	if bS == 0 {
		goto U
	}
h:
	bW = m.G1
	if bW == 0 {
		goto V
	}
b:
	bX = m.G1
	if bX == 0 {
		goto W
	}
i:
	b8 = m.G1
	if b8 == 1 {
		u = j
		v = B
		w = k
		x = 0
		goto a
	}
	goto u
I:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = br
	aj = bs
	ak = bt
	al = bw
	am = bu
	an = bv
	goto J
X:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	goto i
K:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto L
M:
	ap = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = ap + 32
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	bG = *(*int32)(unsafe.Add(a, _consts[38]))
	n = bG
	ar = aq
	o = ap
	p = bF
	goto N
O:
	if n == 0 {
		goto Y
	}
	if n != p {
		K = n
		goto f
	}
	goto b
f:
	au = o + 45
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	L = K
	N = base.B2i32(bL != 1)
	O = au
	goto P
Z:
	at = as + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if p == bJ {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	K = bK
	goto f
Y:
	bI = *(*int32)(unsafe.Add(a, _consts[10]))
	as = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if as != 0 {
		goto Z
	}
	if p != 0 {
		K = 0
		goto f
	}
	goto b
Q:
	if N != 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	av = bN + 28
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39]))) = 0
	P = aw + 88
	Q = av
	goto R
S:
	m.StepsLeft = b - 1
	bQ = Fn5860(m, P)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto X
	}
	goto T
U:
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bU+80)
	a = m.M
	b = m.StepsLeft
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bV != 0 {
		goto aa
	}
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(o+32))) = L
	goto b
W:
	ay = o + 36
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bY + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	goto i
w:
	q = 0
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	d = j
ac:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ad
	}
	aA = q
ae:
	if base.B2i32(ch == 0)|base.B2i32(aA == 0) != 0 {
		goto af
	}
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = 1
	cE = m.G1
	if cE == aG {
		u = j
		v = R
		w = k
		x = aG
		goto a
	}
	c = W
	goto x
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	d = cg
	goto ac
ai:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aF
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = d
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aF
	W = 0
	goto g
ad:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aA = co
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5922(m)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ai
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	aB = Fn6040(m, d, 61)
	a = m.M
	b = m.StepsLeft
	if d == aB {
		goto aj
	}
	S = aB - d
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(S+d))))
	if cr != 0 {
		r = q
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	if T == 0 {
		r = q
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == 0 {
		r = q
		goto c
	}
	U = aC
	V = T + 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cs = Fn6047(m, d, U, S)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto al
	}
am:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if aE != 0 {
		U = aE
		V = V + 4
		goto ak
	}
	r = q
c:
	W = r
	goto g
aj:
	W = 0
	goto g
an:
	r = aD + 1
	goto c
al:
	aD = U + S
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ct == 61 {
		goto an
	}
	goto am
y:
	if c == 0 {
		goto ao
	}
	if c&3 == 0 {
		i = c
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cG == 0 {
		goto ap
	}
	C = c + 1
	if C&3 == 0 {
		i = C
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cH == 0 {
		s = C
		goto e
	}
	D = c + 2
	if D&3 == 0 {
		i = D
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cI == 0 {
		s = D
		goto e
	}
	aH = 3
	E = c + aH
	if E&aH == 0 {
		i = E
		goto d
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cJ == 0 {
		s = E
		goto e
	}
	X = c + 4
	if X&3 != 0 {
		s = X
		goto e
	}
	i = X
d:
	aI = i - 5
	aJ = i - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 4
	aL = aI + aK
	Y = aJ + aK
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = Y
		goto aq
	}
	aO = aL
	Z = Y
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	aQ = aO + aP
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cK != 0 {
		aO = aQ
		Z = Z + aP
		goto ar
	}
	s = aQ
e:
	aR = s - c
as:
	t = aR
	goto z
ao:
	aY = 2
	goto G
ap:
	aR = 0
	goto as
A:
	aa = 0
	cM = m.G1
	if cM == 2 {
		goto at
	}
	ab = aa
	aT = aa
au:
	cT = m.G1
	if cT != 0 {
		goto av
	}
	F = 0
aw:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	aU = aa
ay:
	if base.B2i32(cU == 0)|base.B2i32(aU == 0) != 0 {
		goto az
	}
	ac = ab
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dg = m.G1
	if dg == 1 {
		u = c
		v = t
		w = k
		x = 2
		goto a
	}
	G = aX
	goto B
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ab
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = F
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	aX = 0
	goto j
at:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ab = cR
	aT = cS
	goto au
av:
	F = aT
	goto aw
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aU = c1
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn642(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	ac = c2
	goto aA
aB:
	if ac < 0 {
		ad = F
		goto k
	}
	aV = ac & 16777215
	c5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c5 <= aV {
		ad = F
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aV*12)+uint32(_consts[17])))
	ad = c6
k:
	aX = ad
	goto j
C:
	m.StepsLeft = b - 1
	di = Fn4022(m, c, t, G)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		u = c
		v = t
		w = G
		x = 3
		goto a
	}
	H = di
	goto D
E:
	m.StepsLeft = b - 1
	dl = Fn2812(m, H)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		u = H
		v = t
		w = G
		x = 4
		goto a
	}
	goto F
H:
	do = *(*int32)(unsafe.Add(a, _consts[38]))
	if do == 0 {
		goto aD
	}
aE:
	m.G0 = l + 16
	m.StepsLeft = b
	return aY
aD:
	aZ = *(*int32)(unsafe.Add(a, _consts[33]))
	ae = aZ + 36
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = dp - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	*(*int32)(unsafe.Add(a, uint32(l+12))) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dq == 0 {
		goto aF
	}
aG:
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(aZ+32))) = 0
	goto aG
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, as, at, au, av, aw, i, ax, ay, az, aA, aB, ab, d, f, O int32
	var j, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, x, aL, ac, aM, aN int32
	var g, aO, l, aP, n, y, o, p, aQ, aR, q, aS, aT, aU, aV, aW int32
	var r, aX, aY, aZ, a0, a1, c, ad, ae, P, Q, a2, a3, a4, a5, a6 int32
	var a7, a8, z, a9, af, A, B, ba, ag, bb, ah, bc, bd, e, be, C int32
	var R, D, E, bf, ai, aj, F, G, bg, ak, bh, bi, al, bj, am, S int32
	var bk, bl, an, bm, ao, ap, T, U, bn, bo, bp, bq, aq, h, br, V int32
	var W, X, Y, Z, bs, bt, bu, bv, bw, bx, s, by, bz, bA, ar, bB int32
	var bC, H, bD, bE, bF, bG, t, u, v, bH, bI, bJ, I, J, K, L int32
	var N, bK, bL, bM, bN, bO, bP, w, bQ, bR, bS int32
	aa = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	ab = l0
	d = l1
	f = l2
	O = l3
	j = aa
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	k = aa
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = ab
m:
	aL = m.G1
	ac = 0
	if base.B2i32(aL == ac)|base.B2i32(k == ac) != 0 {
		goto n
	}
	g = x
o:
	aO = m.G1
	if aO != 0 {
		goto p
	}
	l = base.B2i32(f == 0)
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	o = l
	p = j
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
d:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	H = d
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
e:
	bG = m.G1
	if bG == 0 {
		goto B
	}
	t = H
	u = o
	v = p
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = ax
	d = aB
	f = ay
	O = az
	j = aA
	goto i
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = N
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = L
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto k
l:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aK
	goto m
n:
	m.StepsLeft = b - 1
	aM = Fn5057(m, x)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		I = x
		J = d
		K = O
		L = j
		N = 0
		goto c
	}
	g = aM
	goto o
p:
	l = O
	goto q
r:
	if l != 0 {
		t = d
		u = l
		v = j
		goto b
	}
	if f&3 != 0 {
		t = d
		u = l
		v = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	y = n & 31
	if y == 27 {
		t = d
		u = n
		v = y
		goto b
	}
	if n&2048 != 0 {
		t = d
		u = n
		v = y
		goto b
	}
	o = n
	p = base.B2i32(y != 5)
	goto s
t:
	if p != 0 {
		goto d
	}
	if o&49152 == 0 {
		goto d
	}
	goto u
v:
	q = 0
	aS = m.G1
	if aS == 2 {
		goto F
	}
	c = f
	ad = q
	ae = q
	P = q
	Q = q
G:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	z = q
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	A = ad
	B = ae
K:
	ba = m.G1
	if B != 0 {
		goto L
	}
	ag = 1
M:
	if ag == 0 {
		h = A
		goto a
	}
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(z == ah) != 0 {
		goto N
	}
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	C = A
	R = B
	D = P
	E = Q
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	F = C
	G = R
S:
	bg = m.G1
	if G != 0 {
		goto T
	}
	ak = 1
U:
	if ak != 0 {
		goto V
	}
	S = F
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	ao = S
	ap = G
Y:
	T = ao
	U = ap
Z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 2) != 0 {
		goto aa
	}
ab:
	bp = m.G1
	if bp == 0 {
		goto ac
	}
	aq = T
ad:
	h = aq
a:
	br = m.G1
	if br == 0 {
		goto ae
	}
g:
	ar = 1
	bB = m.G1
	if bB == ar {
		I = g
		J = d
		K = o
		L = p
		N = ar
		goto c
	}
	goto d
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aX
	ad = a1
	ae = aY
	P = a0
	Q = aZ
	goto G
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = X
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	goto g
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	z = a8
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	A = af
	B = base.B2i32(af&1074321408 == 0)
	goto K
L:
	ag = ba
	goto M
N:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		V = A
		W = B
		X = P
		Y = Q
		Z = 0
		goto f
	}
	goto O
P:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		h = e
		goto a
	}
	if e&1073745920 == 0 {
		h = e
		goto a
	}
	if c == 0 {
		h = e
		goto a
	}
	if c&3 != 0 {
		h = e
		goto a
	}
	if e&31 == 27 {
		h = e
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = e
	R = 1
	D = base.B2i32(uint32(e&532676608) < 12582912)
	E = be
	goto Q
R:
	if D != 0 {
		T = C
		U = R
		goto Z
	}
	ai = 127
	aj = int32(uint32(C)>>22) & ai
	F = aj
	G = base.B2i32(aj != ai)
	goto S
T:
	ak = bg
	goto U
V:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto af
	}
	am = F
ag:
	S = am
	goto W
af:
	m.StepsLeft = b - 1
	bi = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		V = F
		W = G
		X = D
		Y = E
		Z = al
		goto f
	}
	am = bi
	goto ag
X:
	m.StepsLeft = b - 1
	bl = Fn611(m, S)
	a = m.M
	b = m.StepsLeft
	an = bl + 12
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = an
	ap = bm
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn3975(m, c, E, 0, U)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		V = T
		W = U
		X = D
		Y = E
		Z = 2
		goto f
	}
	goto ab
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bq
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -3145729
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	H = base.B2i32(g == 0)
	goto x
y:
	if H != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1499(m, f, g)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		I = g
		J = H
		K = o
		L = p
		N = 2
		goto c
	}
	goto e
B:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	Fn1119(m, f)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		I = g
		J = t
		K = u
		L = v
		N = 3
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1892(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, R, S, c, T, U, V, W, X, Y, Z int32
	var d, aa, l, ab, ac, ad, ae, af, r, s, n, ag, t, u, ah, ai int32
	var aj, ak, g, al, v, am, an, o, ao, h, ap, aq, ar, as, at, au int32
	var av, w, aw, ax, ay, az, aA, aB, aC, x, aD, y, z, A, B, aE int32
	var C, D, i, j, aF, aG, aH, E, aI, aJ, F, aK, aL, G, H, aM int32
	var aN, aO, aP, aQ, aR, aS, I, aT, aU, aV, aW, aX, aY, aZ, a0, k int32
	var a1, a2, a3, J, a4, a5, p, a6, a7, a8, e, f, a9, ba, bb, bc int32
	var bd, K, be, bf, bg, bh, bi int32
	_ = aM
	q = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	d = q
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	l = base.B2i32(c == 0)
h:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto i
	}
	if l != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad < 0 {
		o = c
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if ae&2 == 0 {
		J = c
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+56)))
	r = base.B2i32(af == 0)
m:
	if r != 0 {
		goto n
	}
	s = 1
o:
	n = 0
	ag = m.G1
	if base.B2i32(ag == n)|base.B2i32(d == n) != 0 {
		goto p
	}
	t = n
q:
	if t != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
j:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	g = c
v:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	o = g
k:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	k = o
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	J = k
l:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	p = J
H:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	c = S
	goto d
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = f
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + K
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = e
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + K
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = Z
	goto f
g:
	l = q
	goto h
i:
	r = l
	goto m
n:
	s = ab
	goto o
p:
	t = s
	goto q
r:
	u = 1
	m.StepsLeft = b - 1
	Fn1893(m, c, u)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == u {
		e = c
		f = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return
u:
	ak = *(*int32)(unsafe.Add(a, _consts[40]))
	g = ak
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	am = m.G1
	if am == v {
		e = g
		f = v
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h = 0
	ap = m.G1
	if ap == 2 {
		goto L
	}
	w = h
M:
	aw = m.G1
	if aw == 2 {
		goto N
	}
	x = h
O:
	aD = m.G1
	if aD == 0 {
		goto P
	}
	D = h
	i = w
	j = h
Q:
	aF = m.G1
	if aF == 0 {
		goto R
	}
S:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(x == G) != 0 {
		goto T
	}
b:
	aY = m.G1
	if aY == 1 {
		e = o
		f = 2
		goto a
	}
	goto A
L:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	w = av
	goto M
U:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + I
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = i
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + I
	goto b
N:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = aC
	goto O
P:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(y+28)))
	A = *(*int32)(unsafe.Add(a, uint32(z+72)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B&8192 != 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A+8)))
	C = aE
W:
	D = C
	i = z
	j = y
	goto Q
V:
	C = int32(uint32(B)>>15) & 127
	goto W
R:
	if D == 0 {
		goto X
	}
	E = i + 52
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aJ = aI & 191
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aJ)
	F = j + 16
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aK | 2
Y:
	goto S
X:
	aG = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if aG&(aH^-1) != 0 {
		goto Y
	}
	goto b
T:
	H = 1
	m.StepsLeft = b - 1
	aM = Fn4380(m, i, H)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == H {
		goto U
	}
	goto b
B:
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	k = a0
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, k, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		e = k
		f = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[40]))
	p = a5
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16830356, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		e = p
		f = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1949(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ab, ac, ad, ae, af, n, ag, ah, ai, aj, x, H, I, f, ak int32
	var al, am, an, ao, ap, aq, o, ar, as, p, at, au, av, J, K, aw int32
	var ax, L, N, O, b, q, g, ay, P, Q, az, aA, aB, r, d, aC int32
	var R, S, aD, aE, aF, aG, aH, y, aI, aJ, aK, h, z, T, aL, aM int32
	var aN, aO, aP, aQ, aR, U, aS, i, aT, V, W, aU, aV, s, aW, X int32
	var aX, aY, t, aZ, a0, a1, a2, a3, a4, A, a5, a6, a7, B, a8, u int32
	var a9, ba, v, bb, bc, Y, bd, Z, be, e, j, k, bf, C, bg, aa int32
	var bh, bi, bj, D, E, F, G, bk, bl, bm, bn, bo, bp, w, bq, br int32
	var bs int32
	_ = bh
	l = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	x = l0
	H = l
	I = l
	f = l
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	o = l
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	b = x
	q = H
	g = I
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	r = q
	d = f
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(o == R) != 0 {
		goto n
	}
	u = r
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	v = u
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	Z = b
s:
	be = m.G1
	if be == 0 {
		goto e
	}
	e = Z
	j = v
	k = d
a:
	bf = m.G1
	if bf != 0 {
		goto t
	}
	C = g + 8
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
e:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = ag
	H = aj
	I = ah
	f = ai
	goto g
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = G
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = F
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = c
	return 0
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	o = aq
	goto i
j:
	as = m.G0
	p = as - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	at = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at
	au = *(*int32)(unsafe.Add(a, _consts[38]))
	if au != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, uint32(av+28)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	if K == ax {
		goto y
	}
	L = K + 188
z:
	N = L
A:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	b = O
	q = base.B2i32(O == 0)
	g = p
	goto k
x:
	N = 17860516
	goto A
y:
	L = 17860516
	goto z
l:
	if q != 0 {
		e = b
		j = q
		k = f
		goto a
	}
	P = b & 3
	if P != 0 {
		e = b
		j = P
		k = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	az = base.B2i32(Q&31 != 11)
	if Q&31 != 11 {
		e = b
		j = az
		k = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[42]))
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = aB
	d = aA
	goto m
n:
	S = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	h = r
	z = d
	T = S
C:
	aL = m.G1
	if aL == 2 {
		goto D
	}
	U = S
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	i = T
G:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(U == V) != 0 {
		goto H
	}
	s = h
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		D = b
		E = r
		F = d
		G = 0
		goto b
	}
	u = B
	goto o
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	h = aI
	z = aJ
	T = aK
	goto C
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = W
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	B = 0
	goto c
D:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	U = aR
	goto E
F:
	if h != 0 {
		i = 0
		goto G
	}
	B = 1
	goto c
H:
	W = 0
	m.StepsLeft = c - 1
	aU = Fn4915(m, h, z, W)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto K
	}
	s = aU
	goto I
J:
	if s == 0 {
		t = i
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if X == 0 {
		t = i
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aX&15 == 7 {
		t = i
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(uint32(aY)>>18) & 1
d:
	B = t
	goto c
p:
	ba = base.B2i32(u == 0)
	if u == 0 {
		e = b
		j = ba
		k = d
		goto a
	}
	v = g + 8
	goto q
r:
	m.StepsLeft = c - 1
	bc = Fn1948(m, 2, v, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	bd = m.G1
	if bd == Y {
		D = b
		E = v
		F = d
		G = Y
		goto b
	}
	Z = bc
	goto s
t:
	C = j
	goto u
v:
	aa = 2
	m.StepsLeft = c - 1
	bh = Fn1947(m, e, aa, C)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		D = e
		E = C
		F = k
		G = aa
		goto b
	}
	goto e
w:
	m.G0 = g + 16
	m.StepsLeft = c
	return 2
}
func Fn1952(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Z, aa, ab, ac, ad, g, ae, af, ag, ah, c, A, B, C, ai int32
	var aj, ak, al, am, an, ao, n, ap, aq, o, ar, as, D, E, at, au int32
	var F, G, H, I, p, J, d, q, av, K, aw, L, ax, N, ay, az int32
	var aA, O, aB, h, f, i, aC, P, Q, aD, aE, r, aF, s, R, t int32
	var aG, aH, u, v, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ, aR, w int32
	var x, y, z, aS, aT, aU, aV, aW, aX, aY, aZ, S, T, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, k, a9, ba, bb, U, bc, bd, V, W, X int32
	var Y, be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	_ = a0
	e = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	A = e
	B = e
	C = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	n = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = A
	J = e
	d = B
	q = C
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	h = c
	f = p
	i = q
k:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(n == P) != 0 {
		goto l
	}
	r = h
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	s = r
	R = f
	t = i
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	u = s
	v = R
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
a:
	bd = m.G1
	if bd == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ae
	A = ah
	B = af
	C = ag
	goto e
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Y
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto g
h:
	aq = m.G0
	o = aq - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	ar = *(*int32)(unsafe.Add(a, _consts[38]))
	if ar != 0 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, uint32(as+28)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	at = *(*int32)(unsafe.Add(a, uint32(D+16)))
	au = *(*int32)(unsafe.Add(a, uint32(at+20)))
	if E == au {
		goto v
	}
	F = E + 192
w:
	G = F
x:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	p = I
	J = base.B2i32(H == I)
	d = o
	q = H
	goto i
u:
	G = 17860520
	goto x
v:
	F = 17860520
	goto w
j:
	if J == 0 {
		goto y
	}
z:
	N = c + 12
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if az&32 != 0 {
		goto A
	}
	O = N
B:
	aB = *(*int32)(unsafe.Add(a, _consts[34]))
	h = aB
	f = ay
	i = O
	goto k
y:
	K = 8
	aw = *(*int32)(unsafe.Add(a, uint32(p+K)))
	L = *(*int32)(unsafe.Add(a, uint32(aw+K)))
	ax = base.B2i32(0 <= L)
	if 0 <= L {
		s = c
		R = ax
		t = q
		goto o
	}
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA
	goto B
l:
	Q = 1
	m.StepsLeft = b - 1
	aD = Fn6017(m, i, Q, f, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == Q {
		V = h
		W = f
		X = i
		Y = 0
		goto b
	}
	r = aD
	goto m
n:
	if uint32(f) <= uint32(r) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
	u = aH
	v = d + 12
	goto q
r:
	aJ = m.G1
	if aJ == 2 {
		goto C
	}
	w = t
	x = u
	y = 1
	z = v
D:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto E
	}
	S = 0
F:
	if base.B2i32(aS == 0)|base.B2i32(S == 0) != 0 {
		goto G
	}
H:
	a2 = m.G1
	if a2 == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	bc = m.G1
	if bc == U {
		V = u
		W = v
		X = t
		Y = U
		goto b
	}
	goto a
C:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = aO
	x = aP
	y = aQ
	z = aR
	goto D
I:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	goto c
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = aZ
	goto F
G:
	T = 1
	m.StepsLeft = b - 1
	a0 = Fn4948(m, w, x, y, z, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == T {
		goto I
	}
	goto H
s:
	m.G0 = d + 16
	goto t
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, d, W, X, Y, Z, aa, ab, c, h, w int32
	var I, x, y, ac, ad, ae, af, ag, ah, ai, n, aj, o, ak, J, al int32
	var am, an, ao, i, p, j, ap, aq, K, ar, as, q, at, L, e, f int32
	var au, z, av, A, N, aw, r, B, s, ax, ay, O, az, C, aA, k int32
	var t, u, v, aB, P, Q, aC, aD, D, E, F, G, H, aE, aF, aG int32
	var aH, aI, aJ, g, aK, aL, aM int32
	l = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	h = l1
	w = l2
	I = l
	x = l
	y = l
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	n = l
g:
	aj = m.G1
	if aj != 0 {
		goto h
	}
	o = base.B2i32(c <= 0)
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	i = o
	p = x
	j = y
k:
	ap = m.G1
	if ap|p == 0 {
		goto l
	}
	aq = m.G1
	K = 0
	if base.B2i32(aq == K)|base.B2i32(n == K) != 0 {
		goto m
	}
	q = p
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	e = c
	f = q
c:
	au = m.G1
	if au == 0 {
		goto p
	}
	r = e
	B = i
	s = j
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	C = r
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	k = C
	t = B
	u = f
	v = s
a:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = W
	h = ab
	w = X
	I = Y
	x = Z
	y = aa
	goto e
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 24
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	n = ai
	goto g
h:
	o = I
	goto i
j:
	if o != 0 {
		k = c
		t = o
		u = x
		v = y
		goto a
	}
	J = 2
	al = *(*int32)(unsafe.Add(a, uint32(c<<(uint(J)%32)+h-4)))
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	ao = Fn4895(m, an)
	a = m.M
	b = m.StepsLeft
	i = al
	p = ao
	j = J
	goto k
l:
	e = c
	f = 2
	goto c
m:
	m.StepsLeft = b - 1
	ar = Fn1634(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		D = c
		E = i
		F = p
		G = j
		H = 0
		goto b
	}
	q = ar
	goto n
o:
	L = c - 1
	if L != 0 {
		e = L
		f = q
		goto c
	}
	k = 0
	t = i
	u = q
	v = j
	goto a
p:
	z = 1
	if 2 <= uint32(e) {
		goto x
	}
	A = j
	N = z
y:
	if N != e {
		k = e
		t = z
		u = f
		v = A
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	r = aw
	B = z
	s = A
	goto q
x:
	av = *(*int32)(unsafe.Add(a, uint32(h+4)))
	A = av
	N = 2
	goto y
r:
	m.StepsLeft = b - 1
	ay = Fn2106(m, w, r, s, f)
	a = m.M
	b = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		D = r
		E = B
		F = f
		G = s
		H = O
		goto b
	}
	C = ay
	goto s
t:
	m.StepsLeft = b
	return C
u:
	P = 1
	Q = 2
	m.StepsLeft = b - 1
	Fn4903(m, k, P, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == P {
		D = k
		E = t
		F = u
		G = v
		H = Q
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2028(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ad, ae, af, ag, ah, i, ai, aj, ak, al, d, J, K, L, am int32
	var an, ao, ap, aq, ar, as, j, at, au, N, O, k, c, l, av, aw int32
	var e, ax, P, ay, Q, az, aA, f, aB, n, aC, aD, aE, aF, o, p int32
	var q, aG, C, aH, aI, aJ, aK, aL, r, aM, aN, aO, aP, s, t, u int32
	var R, aQ, S, aR, aS, aT, aU, aV, aW, aX, D, aY, T, aZ, a0, g int32
	var a1, a2, v, U, a3, a4, V, a5, w, a6, a7, a8, a9, ba, bb, bc int32
	var W, X, Y, bd, be, bf, bg, bh, bi, x, bj, bk, bl, Z, bm, bn int32
	var y, z, A, bo, aa, ab, ac, bp, bq, E, br, bs, bt, F, G, H int32
	var I, bu, bv, bw, bx, by, bz, B, bA, bB, bC int32
	h = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	d = l0
	J = h
	K = h
	L = h
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	j = h
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	k = J
	c = K
	l = L
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	e = k
l:
	ax = m.G1
	if e != 0 {
		goto m
	}
	P = 1
n:
	if P == 0 {
		y = d
		z = e
		A = c
		goto a
	}
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(j == Q) != 0 {
		goto o
	}
	f = d
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	o = f
	p = e
	q = c
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
v:
	y = o
	z = p
	A = q
a:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	aa = y
	ab = z
	ac = A
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	E = aa
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ai
	J = al
	K = aj
	L = ak
	goto f
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = I
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = F
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = as
	goto h
i:
	au = m.G0
	N = au - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = O
	c = base.B2i32(O == 0)
	l = N
	goto j
k:
	if c != 0 {
		aa = d
		ab = k
		ac = c
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = base.B2i32(aw < 0)
	goto l
m:
	P = ax
	goto n
o:
	m.StepsLeft = b - 1
	az = Fn1924(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		F = d
		G = e
		H = c
		I = 0
		goto b
	}
	f = az
	goto p
q:
	if f == 0 {
		y = f
		z = e
		A = c
		goto a
	}
	n = f + 16
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if aC == 0 {
		y = n
		z = e
		A = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	*(*int32)(unsafe.Add(a, uint32(aE+36))) = 2
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	o = n
	p = aF
	q = l + 12
	goto r
s:
	C = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	s = p
	t = q
	u = C
	R = C
E:
	aQ = m.G1
	if aQ != 0 {
		goto F
	}
	S = 0
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	D = C
I:
	aY = m.G1
	T = 0
	if base.B2i32(aY == T)|base.B2i32(D == T) != 0 {
		goto J
	}
	g = u
K:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto L
	}
	v = base.B2i32(g == 2)
M:
	if v != 0 {
		goto N
	}
	U = 1
O:
	if U != 0 {
		goto P
	}
Q:
	bc = m.G1
	if bc == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	bm = m.G1
	if bm == Z {
		F = o
		G = p
		H = q
		I = Z
		goto b
	}
	goto t
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = aM
	t = aP
	u = aN
	R = aO
	goto E
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
F:
	S = R
	goto G
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = aX
	goto I
J:
	m.StepsLeft = b - 1
	aZ = Fn3041(m, s, u)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		W = s
		X = u
		Y = 0
		goto d
	}
	g = aZ
	goto K
L:
	v = s
	goto M
N:
	U = a1
	goto O
P:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(D == 1) != 0 {
		goto R
	}
	w = v
S:
	a6 = m.G1
	if a6 == 0 {
		goto T
	}
U:
	goto Q
R:
	m.StepsLeft = b - 1
	a4 = Fn1043(m, g, 17120428)
	a = m.M
	b = m.StepsLeft
	V = 1
	a5 = m.G1
	if a5 == V {
		W = v
		X = g
		Y = V
		goto d
	}
	w = a4
	goto S
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if t != 0 {
		goto V
	}
W:
	if a7 == -1 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	*(*int32)(unsafe.Add(a, uint32(bb+36))) = g
	goto U
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	goto W
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*int32)(unsafe.Add(a, _consts[26])) = a9
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto v
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
y:
	bq = *(*int32)(unsafe.Add(a, _consts[40]))
	E = bq
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		F = E
		G = ab
		H = ac
		I = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, s, t, u, v, w, x, y, d, z, A, B, C, D, E, F int32
	var G, i, H, I, J, K, L, j, N, O, b, k, P, Q, R, S int32
	var T, U, V, l, W, X, Y, n, e, Z, aa, f, o, ab, ac, g int32
	var ad, p, ae, af, ag, ah, ai, aj, ak, q, al, am, an, ao, ap, aq int32
	var ar, as, at, r, au, av, aw, ax, ay int32
	h = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
c:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(z == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = c
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto c
h:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + r
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + r
	m.StepsLeft = c
	return
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto e
f:
	H = m.G1
	if H == 2 {
		goto i
	}
	b = d
	k = 0
j:
	P = m.G1
	if P == 2 {
		goto k
	}
	l = h
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	f = k
	o = h
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	g = f
p:
	ad = m.G1
	p = 0
	if base.B2i32(ad == p)|base.B2i32(l == p) != 0 {
		goto q
	}
a:
	ao = m.G1
	if ao == 1 {
		goto h
	}
	goto g
i:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = N
	k = O
	goto j
r:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
	goto a
k:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto l
m:
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	if X == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = b
	f = e
	o = base.B2i32(b == 0)
	goto n
s:
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	e = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	if e != aa {
		goto u
	}
	goto t
o:
	if o != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ac
	goto p
q:
	m.StepsLeft = c - 1
	Fn1499(m, g, b)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto r
	}
	goto a
	goto a
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aD, aE, aF, aG, aH, j, aI, aJ, aK, aL, aM, c, g, P, Q int32
	var C, aN, aO, aP, aQ, aR, aS, aT, h, aU, aV, R, aW, e, d, aX int32
	var S, T, aY, aZ, a0, a1, a2, D, a3, a4, a5, w, E, U, a6, a7 int32
	var a8, a9, ba, bb, bc, V, bd, be, F, bf, W, X, bg, bh, Y, bi int32
	var bj, bk, bl, bm, bn, bo, G, bp, bq, br, Z, bs, x, bt, bu, i int32
	var bv, bw, bx, by, bz, bA, bB, bC, k, bD, bE, bF, bG, bH, bI, bJ int32
	var aa, bK, ab, y, bL, ac, ad, bM, bN, ae, bO, bP, bQ, bR, bS, bT int32
	var af, bU, bV, bW, bX, bY, ag, ah, bZ, l, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, n, b8, b9, ca, cb, cc, cd, ce, ai, cf, aj, z, cg, ak int32
	var al, ch, ci, am, cj, ck, cl, cm, cn, co, an, cp, cq, cr, cs, ct int32
	var ao, cu, A, cv, ap, o, aq, p, ar, as, H, I, cw, cx, cy, J int32
	var at, au, av, cz, K, cA, cB, cC, cD, cE, aw, cF, cG, f, ax, cH int32
	var cI, cJ, cK, cL, cM, cN, ay, cO, cP, cQ, az, L, cR, cS, N, aA int32
	var cT, cU, O, cV, aB, cW, cX, cY, cZ, c0, c1, c2, aC, c3, c4, c5 int32
	var c6, c7, q, r, s, t, u, c8, c9, da, db, dc, dd, v, de, df int32
	var dg int32
	B = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	g = l1
	P = l2
	Q = B
	C = B
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	h = B
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	e = P
	d = Q
m:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(h == S) != 0 {
		goto n
	}
	x = C
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	i = x
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	l = g
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	A = d
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	I = c
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	J = I
	at = l
	au = A
	av = i
A:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
C:
	c7 = m.G1
	if c7 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aI
	g = aM
	P = aJ
	Q = aK
	C = aL
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = u
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto k
l:
	aV = m.G0
	R = aV - 16
	m.G0 = R
	aW = *(*int32)(unsafe.Add(a, _consts[42]))
	e = R
	d = aW
	goto m
n:
	T = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	w = c
	E = d
	U = T
G:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	V = T
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	F = U
K:
	bf = m.G1
	W = 0
	if base.B2i32(bf == W)|base.B2i32(V == W) != 0 {
		goto L
	}
	Y = w
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		q = c
		r = g
		s = d
		t = C
		u = 0
		goto a
	}
	x = Z
	goto o
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	w = a3
	E = a4
	U = a5
	goto G
O:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = X
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(G))) = w
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	Z = 0
	goto d
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	V = bc
	goto I
J:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	F = be
	goto K
L:
	X = 0
	m.StepsLeft = b - 1
	bg = Fn4926(m, F, w, E, X)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto O
	}
	Y = bg
	goto M
N:
	Z = Y
	goto d
p:
	if x != 0 {
		J = c
		at = g
		au = d
		av = x
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	i = bu
	goto q
r:
	bw = m.G1
	if bw == 2 {
		goto P
	}
	k = g
Q:
	bD = m.G1
	if bD == 2 {
		goto R
	}
	aa = 0
S:
	bK = m.G1
	if bK == 0 {
		goto T
	}
	y = k
U:
	bL = m.G1
	ac = 0
	if base.B2i32(bL == ac)|base.B2i32(aa == ac) != 0 {
		goto V
	}
	ae = y
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 1
	bZ = m.G1
	if bZ == ah {
		q = c
		r = g
		s = d
		t = i
		u = ah
		goto a
	}
	l = ag
	goto s
P:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	k = bC
	goto Q
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ad
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + af
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + af
	ag = 0
	goto e
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aa = bJ
	goto S
T:
	if 170 < uint32(k) {
		goto Z
	}
	ab = k
aa:
	y = ab
	goto U
Z:
	ab = int32(uint32(k) >> 4)
	goto aa
V:
	ad = 0
	m.StepsLeft = b - 1
	bM = Fn4333(m, y, ad)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ae = bM
	goto W
X:
	ag = ae
	goto e
t:
	b1 = m.G1
	if b1 == 2 {
		goto ab
	}
	n = d
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	ai = 0
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	z = n
ag:
	cg = m.G1
	ak = 0
	if base.B2i32(cg == ak)|base.B2i32(ai == ak) != 0 {
		goto ah
	}
	am = z
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		q = c
		r = l
		s = d
		t = i
		u = 2
		goto a
	}
	A = ao
	goto u
ab:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	n = b7
	goto ac
ak:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = al
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + an
	ao = 0
	goto f
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ai = ce
	goto ae
af:
	if 170 < uint32(n) {
		goto al
	}
	aj = n
am:
	z = aj
	goto ag
al:
	aj = int32(uint32(n) >> 4)
	goto am
ah:
	al = 0
	m.StepsLeft = b - 1
	ch = Fn4333(m, z, al)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ak
	}
	am = ch
	goto ai
aj:
	ao = am
	goto f
v:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	o = c + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if aq != 0 {
		goto an
	}
ao:
	H = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	I = H
	goto w
g:
	switch c {
	case 0:
		o = 17863916
		goto c
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if c&1 != 0 {
		goto as
	}
	ap = 17865128
at:
	o = ap
	goto c
ar:
	o = 17863912
	goto c
aq:
	o = 17863908
	goto c
as:
	ap = 17863836
	goto at
an:
	p = aq
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(p&3 == 0)&base.B2i32(ar&8223 == 8194) != 0 {
		goto av
	}
	if ar&31 != 28 {
		H = p
		goto ap
	}
av:
	as = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if as != 0 {
		p = as
		goto au
	}
	goto ao
x:
	m.StepsLeft = b - 1
	Fn1016(m, i, 16821331, e)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		q = I
		r = l
		s = A
		t = i
		u = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	K = 0
	cA = m.G1
	if cA == 2 {
		goto aw
	}
	f = J
	ax = K
ax:
	cH = m.G1
	if cH == 2 {
		goto ay
	}
	ay = K
az:
	cO = m.G1
	if cO == 0 {
		goto aA
	}
	N = ax
	aA = K
aB:
	cT = m.G1
	if cT == 0 {
		goto aC
	}
	O = N
aD:
	cV = m.G1
	aB = 0
	if base.B2i32(cV == aB)|base.B2i32(ay == aB) != 0 {
		goto aE
	}
b:
	c6 = m.G1
	if c6 == 1 {
		q = J
		r = at
		s = au
		t = av
		u = 4
		goto a
	}
	goto C
aw:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	cG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = cF
	ax = cG
	goto ax
aF:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = O
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	goto b
ay:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ay = cN
	goto az
aA:
	cP = *(*int32)(unsafe.Add(a, _consts[38]))
	if cP == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(L+188))) = f
	N = L
	aA = base.B2i32(f == 0)
	goto aB
aG:
	cQ = *(*int32)(unsafe.Add(a, _consts[10]))
	az = *(*int32)(unsafe.Add(a, uint32(cQ+28)))
	L = *(*int32)(unsafe.Add(a, uint32(az+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(az+16)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+20)))
	if L != cS {
		goto aI
	}
	goto aH
aC:
	if aA != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	O = cU
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1499(m, O, f)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aF
	}
	goto b
D:
	m.G0 = e + 16
	goto E
}
func Fn2076(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ac, ad, ae, af, ag, x, ah, ai, aj, f, y, g, ak, al, am int32
	var an, ao, ap, aq, h, ar, L, as, at, z, au, l, av, aw, N, ax int32
	var c, i, ay, az, aA, aB, O, aC, aD, P, aE, aF, aG, n, o, aH int32
	var j, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, p, A int32
	var B, C, D, Q, R, aU, aV, aW, aX, aY, aZ, a0, S, a1, T, a2 int32
	var a3, U, E, F, G, a4, V, a5, a6, W, a7, a8, a9, ba, bb, bc int32
	var bd, e, be, bf, bg, X, Y, bh, H, bi, k, q, r, bj, bk, bl int32
	var I, bm, Z, aa, ab, bn, bo, J, bp, bq, br, s, t, u, v, bs int32
	var bt, bu, bv, bw, bx, K, by, bz, bA int32
	w = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	f = l0
	y = w
	g = w
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	h = w
h:
	ar = m.G1
	L = 0
	if base.B2i32(ar == L)|base.B2i32(h == L) != 0 {
		goto i
	}
	z = y
j:
	au = m.G1
	if au != 0 {
		goto k
	}
	l = base.B2i32(z == 0)
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	c = f
	i = l
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	n = i
	o = g
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	H = c
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	k = H
	q = n
	r = o
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	I = k
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	Z = I
	aa = q
	ab = r
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	J = Z
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	br = m.G1
	if br == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = ah
	y = aj
	g = ai
	goto f
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = v
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	h = aq
	goto h
i:
	m.StepsLeft = b - 1
	as = Fn1958(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = f
		t = y
		u = g
		v = 0
		goto a
	}
	z = as
	goto j
k:
	l = z
	goto l
m:
	if l != 0 {
		Z = f
		aa = l
		ab = g
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	N = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = *(*int32)(unsafe.Add(a, _consts[44]))
	c = N
	i = base.B2i32(N != ax)
	goto n
o:
	if i != 0 {
		k = c
		q = i
		r = g
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 == 11 {
		k = c
		q = i
		r = g
		goto b
	}
c:
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	O = Fn4907(m, aB)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto C
	}
	P = 0
D:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	aG = Fn4895(m, aF)
	a = m.M
	b = m.StepsLeft
	n = P
	o = base.B2i32(aG != 0)
	goto p
C:
	aC = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+20)))
	P = aD
	goto D
q:
	j = 0
	aI = m.G1
	if aI == 2 {
		goto E
	}
	p = c
	A = n
	B = j
	C = j
	D = o
	Q = j
	R = j
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	S = j
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	E = D
	F = Q
	G = R
J:
	a4 = m.G1
	V = 0
	if base.B2i32(a4 == V)|base.B2i32(S == V) != 0 {
		goto K
	}
	W = p
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bh = m.G1
	if bh == Y {
		s = c
		t = n
		u = o
		v = Y
		goto a
	}
	H = X
	goto r
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p = aN
	A = aO
	B = aP
	C = aQ
	D = aR
	Q = aT
	R = aS
	goto F
N:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 28
	X = 0
	goto d
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	S = a0
	goto H
I:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	a2 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	if D != 0 {
		goto O
	}
	U = 0
P:
	E = U
	F = a3
	G = T
	goto J
O:
	U = 3
	goto P
K:
	m.StepsLeft = b - 1
	a5 = Fn5048(m, G, p, A, B, C, E, F)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto N
	}
	W = a5
	goto L
M:
	X = W
	goto d
s:
	m.StepsLeft = b
	return H
t:
	m.StepsLeft = b - 1
	bk = Fn2022(m, k)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = k
		t = q
		u = r
		v = 2
		goto a
	}
	I = bk
	goto u
v:
	m.StepsLeft = b
	return I
x:
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	J = bo
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, J, 16823673, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		s = J
		t = aa
		u = ab
		v = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ad, ae, af, ag, ah, u, ai, aj, ak, e, v, D, al, am, an int32
	var ao, ap, aq, ar, f, as, at, i, j, c, au, E, w, av, aw, ax int32
	var ay, az, F, aA, aB, k, G, aC, aD, aE, aF, aG, aH, aI, H, aJ int32
	var I, d, J, aK, aL, aM, K, aN, aO, x, aP, L, aQ, aR, aS, aT int32
	var aU, aV, aW, N, aX, aY, aZ, O, a0, P, a1, a2, a3, a4, l, a5 int32
	var a6, Q, n, o, a7, a8, R, a9, y, ba, p, S, bb, bc, q, bd int32
	var T, be, bf, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, bq, br int32
	var U, bs, bt, bu, V, W, z, bv, X, A, bw, bx, Y, by, bz, bA int32
	var bB, bC, bD, Z, bE, bF, bG, bH, bI, aa, bJ, h, bK, bL, bM, bN int32
	var ab, ac, bO, r, s, t, bP, bQ, bR, bS, bT, bU, B, bV, bW, bX int32
	C = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	e = l0
	v = l1
	D = C
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	f = C
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	j = v
	c = D
j:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(f == E) != 0 {
		goto k
	}
	P = j
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	l = P
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	n = e
	o = l
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	y = o
r:
	ba = m.G1
	if ba == 0 {
		ac = y
		goto s
	}
	p = n
	S = y
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	q = S
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	h = q
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ab = h
B:
	ac = ab
s:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = ai
	v = ak
	D = aj
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = t
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ar
	goto h
i:
	at = m.G0
	i = at - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	j = i + 28
	c = i
	goto j
k:
	w = 0
	av = m.G1
	if av == 2 {
		goto D
	}
	k = j
	G = w
E:
	aC = m.G1
	if aC == 2 {
		goto F
	}
	H = w
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	d = G
	J = w
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
K:
	aM = m.G1
	K = 0
	if base.B2i32(aM == K)|base.B2i32(H == K) != 0 {
		goto L
	}
	x = d
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
O:
	L = x
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = m.G1
	if a0 == 1 {
		r = e
		s = j
		t = 0
		goto a
	}
	P = O
	goto l
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = aA
	G = aB
	goto E
R:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	O = 0
	goto b
F:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	H = aI
	goto G
H:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I
	J = base.B2i32(I == 0)
	goto I
J:
	if J != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 == 5 {
		L = d
		goto P
	}
c:
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto R
	}
	x = aN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto O
Q:
	O = L
	goto b
m:
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	a4 = Fn4896(m, a3)
	a = m.M
	b = m.StepsLeft
	l = base.B2i32(base.B2i32(a4 != 0) == 0)
	goto n
o:
	if l != 0 {
		p = e
		S = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	Q = c + 12
	n = Q
	o = Q
	goto p
q:
	m.StepsLeft = b - 1
	a8 = Fn1161(m, 1417, n, 1418, o)
	a = m.M
	b = m.StepsLeft
	R = 1
	a9 = m.G1
	if a9 == R {
		r = n
		s = o
		t = R
		goto a
	}
	y = a8
	goto r
u:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = bc
	goto v
w:
	T = 0
	be = m.G1
	if be == 2 {
		goto S
	}
	g = q
T:
	bl = m.G1
	if bl == 2 {
		goto U
	}
	U = T
V:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto W
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	V = bu & 8
X:
	if V != 0 {
		goto Y
	}
	W = 1
Z:
	z = 0
	bv = m.G1
	if base.B2i32(bv == z)|base.B2i32(U == z) != 0 {
		goto aa
	}
	X = z
ab:
	if X != 0 {
		goto ac
	}
	Y = g
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		r = p
		s = q
		t = 2
		goto a
	}
	h = aa
	goto x
S:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	g = bk
	goto T
af:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = A
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + Z
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = g
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + Z
	aa = 0
	goto d
U:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	U = br
	goto V
W:
	V = T
	goto X
Y:
	W = bs
	goto Z
aa:
	X = W
	goto ab
ac:
	A = 0
	m.StepsLeft = b - 1
	bw = Fn3985(m, A, g, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto af
	}
	Y = bw
	goto ad
ae:
	aa = Y
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn2175(m, p, h, 128)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		r = p
		s = h
		t = 3
		goto a
	}
	ab = bM
	goto B
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return ac
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, S, T, U, V, W, f, X, Y, Z, aa, ab, c, d, g, C int32
	var l, ac, ad, ae, af, ag, ah, ai, h, aj, ak, e, D, al, E, am int32
	var an, i, ao, ap, n, aq, ar, as, at, au, av, aw, ax, o, ay, az int32
	var aA, aB, aC, aD, aE, aF, F, aG, aH, G, aI, aJ, aK, aL, aM, aN int32
	var H, aO, aP, aQ, aR, aS, I, J, aT, j, aU, K, aV, aW, L, aX int32
	var p, q, r, s, aY, aZ, a0, A, a1, B, N, O, P, Q, a2, R int32
	var a3, a4, t, u, v, w, x, y, a5, a6, a7, a8, a9, ba, k, bb int32
	var bc, bd int32
	z = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	d = l1
	g = l2
	C = z
	l = z
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	h = z
f:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(uint32(c-5) <= 4294967291)
h:
	if e != 0 {
		goto i
	}
	D = 1
j:
	if D != 0 {
		goto k
	}
	B = c
	N = d
	O = g
	P = e
	Q = l
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 3) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = X
	d = ab
	g = Y
	C = Z
	l = aa
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = ai
	goto f
g:
	e = C
	goto h
i:
	D = aj
	goto j
k:
	al = m.G1
	E = 0
	if base.B2i32(al == E)|base.B2i32(h == E) != 0 {
		goto p
	}
	i = l
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	n = g
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	j = n
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	p = c
	q = d
	r = j
	s = e
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	A = p
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	B = A
	N = q
	O = r
	P = s
	Q = i
	goto l
p:
	m.StepsLeft = b - 1
	am = Fn1043(m, g, 17112008)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		t = c
		u = d
		v = g
		w = e
		x = l
		y = 0
		goto a
	}
	i = am
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ap
	goto s
t:
	ar = m.G1
	if ar == 2 {
		goto A
	}
	o = n
B:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto C
	}
	F = 0
D:
	if base.B2i32(ay == 0)|base.B2i32(F == 0) != 0 {
		goto E
	}
	G = o
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = 1
	aT = m.G1
	if aT == J {
		t = c
		u = d
		v = n
		w = e
		x = i
		y = J
		goto a
	}
	j = I
	goto u
A:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	o = ax
	goto B
H:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + H
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = o
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + H
	I = 0
	goto b
C:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = aF
	goto D
E:
	m.StepsLeft = b - 1
	aG = Fn2845(m, o, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto H
	}
	G = aG
	goto F
G:
	I = G
	goto b
v:
	K = j + 12
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aV&32 != 0 {
		goto I
	}
	L = K
J:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	p = c - 1
	q = d + 4
	r = aX
	s = L
	goto w
I:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aW
	goto J
x:
	m.StepsLeft = b - 1
	aZ = Fn2237(m, i, s, r, p, q)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		t = p
		u = q
		v = r
		w = s
		x = i
		y = 2
		goto a
	}
	A = aZ
	goto y
z:
	m.StepsLeft = b
	return A
m:
	R = 1
	m.StepsLeft = b - 1
	Fn4903(m, B, R, 4)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == R {
		t = B
		u = N
		v = O
		w = P
		x = Q
		y = 3
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aG, aH, aI, aJ, aK, t, aL, aM, aN, d, S, T, aO, aP, aQ int32
	var aR, aS, aT, aU, u, aV, aW, U, V, aX, W, c, l, aY, X, Y int32
	var Z, aa, aZ, v, n, ab, a0, w, ac, x, y, a1, ad, o, a2, a3 int32
	var a4, a5, a6, g, a7, a8, a9, ba, bb, z, p, ae, A, af, bc, bd int32
	var be, bf, bg, bh, bi, B, bj, ag, C, D, E, bk, ah, bl, bm, e int32
	var bn, ai, bo, bp, aj, F, bq, ak, br, bs, al, am, an, bt, bu, bv int32
	var bw, bx, by, h, bz, bA, bB, ao, bC, G, bD, H, I, bE, bF, bG int32
	var q, bH, r, bI, bJ, bK, bL, bM, i, bN, bO, bP, bQ, bR, J, s int32
	var ap, K, aq, bS, bT, bU, bV, bW, bX, bY, L, bZ, ar, N, O, P int32
	var b0, as, b1, b2, f, b3, at, b4, b5, au, Q, b6, av, b7, b8, aw int32
	var ax, ay, b9, ca, cb, cc, cd, ce, j, cf, cg, ch, az, aA, ci, aB int32
	var aC, cj, aD, aE, aF, ck, cl, cm, cn, co, cp, R, cq, cr, cs int32
	k = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = l0
	S = k
	T = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	u = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	W = k
	c = S
	l = T
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	x = d
	y = l
m:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(u == ad) != 0 {
		goto n
	}
	G = x
o:
	bD = m.G1
	if bD == 0 {
		aC = G
		goto p
	}
	H = G
	I = y
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	q = H
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	aB = q
u:
	aC = aB
p:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = aL
	S = aN
	T = aM
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aF
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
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
	u = aU
	goto i
j:
	aW = m.G0
	U = aW - 32
	m.G0 = U
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(V+112)))
	W = base.B2i32(aX == 0)
	c = U
	l = V
	goto k
l:
	if W == 0 {
		goto w
	}
	w = l
x:
	ac = *(*int32)(unsafe.Add(a, uint32(w+60)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	x = ac
	y = w
	goto m
w:
	X = *(*int32)(unsafe.Add(a, uint32(l+116)))
	if d != X {
		goto y
	}
	ab = d
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	w = a0
	goto x
y:
	Y = d
	Z = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = base.B2i32(aZ == 2) + Z
	n = *(*int32)(unsafe.Add(a, uint32(aa+112)))
	if X != n {
		Y = n
		Z = v
		goto A
	}
	if v != 1 {
		H = n
		I = v
		goto q
	}
	ab = n
	goto z
n:
	o = 0
	a2 = m.G1
	if a2 == 2 {
		goto B
	}
	z = 16922333
	p = c
	ae = o
	A = o
	af = o
C:
	bc = m.G1
	if bc == 2 {
		goto D
	}
	B = o
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	D = ae
	E = af
G:
	bk = m.G1
	ah = 0
	if base.B2i32(bk == ah)|base.B2i32(B == ah) != 0 {
		goto H
	}
	e = D
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	F = A
K:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(B == 1) != 0 {
		goto L
	}
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		aD = x
		aE = y
		aF = 0
		goto a
	}
	G = ao
	goto o
B:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = a7
	p = bb
	ae = a8
	A = a9
	af = ba
	goto C
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	ao = 0
	goto b
D:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = bi
	goto E
F:
	ag = m.G0
	C = ag - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	D = ag
	E = C
	goto G
H:
	m.StepsLeft = b - 1
	bl = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		al = D
		am = A
		an = 0
		goto c
	}
	e = bl
	goto I
J:
	ai = e + 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bo&32 != 0 {
		goto O
	}
	aj = ai
P:
	F = aj
	goto K
O:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bp
	goto P
L:
	m.StepsLeft = b - 1
	Fn3923(m, e, F, z, p)
	a = m.M
	b = m.StepsLeft
	ak = 1
	br = m.G1
	if br == ak {
		al = e
		am = F
		an = ak
		goto c
	}
	goto M
N:
	m.G0 = E + 16
	ao = e
	goto b
r:
	bF = *(*int32)(unsafe.Add(a, uint32(H+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	q = c + 16
	goto s
t:
	r = 0
	bI = m.G1
	if bI == 2 {
		goto Q
	}
	J = 16922347
	s = q
	ap = r
	K = r
	aq = r
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	L = r
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	O = ap
	P = aq
V:
	b0 = m.G1
	as = 0
	if base.B2i32(b0 == as)|base.B2i32(L == as) != 0 {
		goto W
	}
	f = O
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	Q = K
Z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(L == 1) != 0 {
		goto aa
	}
ab:
	b8 = m.G1
	if b8 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	ci = m.G1
	if ci == aA {
		aD = q
		aE = I
		aF = aA
		goto a
	}
	aB = az
	goto u
Q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = bN
	s = bR
	ap = bO
	K = bP
	aq = bQ
	goto R
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ay
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	az = 0
	goto d
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	L = bY
	goto T
U:
	ar = m.G0
	N = ar - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = s
	O = ar
	P = N
	goto V
W:
	m.StepsLeft = b - 1
	b1 = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aw = O
		ax = K
		ay = 0
		goto e
	}
	f = b1
	goto X
Y:
	at = f + 12
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b4&32 != 0 {
		goto ad
	}
	au = at
ae:
	Q = au
	goto Z
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = b5
	goto ae
aa:
	m.StepsLeft = b - 1
	Fn3923(m, f, Q, J, s)
	a = m.M
	b = m.StepsLeft
	av = 1
	b7 = m.G1
	if b7 == av {
		aw = f
		ax = Q
		ay = av
		goto e
	}
	goto ab
ac:
	m.G0 = P + 16
	az = f
	goto d
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return aC
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, F, G, H, I, g, J, K, L, N, O, k, c, l, n int32
	var d, P, Q, R, S, T, U, V, p, W, X, r, o, Y, s, Z int32
	var t, h, e, u, aa, v, w, ab, x, ac, ad, y, z, f, ae, q int32
	var af, ag, A, ah, ai, B, C, D, aj, ak, al, am, an, ao, i, ap int32
	var aq, ar int32
	j = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	k = l0
	c = l1
	l = l2
	n = j
	d = j
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	p = j
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	h = l
	e = n
	u = j
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
k:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(p == x) != 0 {
		goto l
	}
	y = e
m:
	z = c
	f = y
n:
	ae = m.G1
	if ae != 0 {
		goto o
	}
	q = base.B2i32(f == 0)
p:
	af = m.G1
	if af == 0 {
		goto q
	}
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
a:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = J
	c = K
	l = L
	n = N
	d = O
	goto e
c:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
	m.StepsLeft = b
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	p = V
	goto g
h:
	if d != 0 {
		goto u
	}
	r = l
	o = n
v:
	Y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = Y + 168
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
	if o&8291 != 0 {
		goto w
	}
	t = o | 16
x:
	h = r
	e = t
	u = base.B2i32(32767 < uint32(c))
	goto i
u:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	r = X + l
	o = n | 32
	goto v
w:
	t = o
	goto x
j:
	if u != 0 {
		goto b
	}
	if 8191 < uint32(e) {
		goto b
	}
	if d != 0 {
		goto b
	}
	if !(7 < uint32(h)) {
		v = 1
		w = c<<17 | e<<4 | h<<(uint(v)%32)
		z = w
		f = w | v
		goto n
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	ac = Fn4936(m, c, e, h, d)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		B = c
		C = e
		D = 0
		goto c
	}
	y = ac
	goto m
o:
	q = z
	goto p
q:
	if q != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn1499(m, k, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ah = m.G1
	if ah == A {
		B = q
		C = f
		D = A
		goto c
	}
	goto a
t:
	m.StepsLeft = b
	return f
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, af, ag, ah, ai, aj, b, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, e, j, n, o, p, q, r, s, t, u, au, av, aw, ax, ay int32
	var az, aA, v, aB, D, E, aC, aD, aE, aF, aG, F, aH, aI, w, x int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, G, H, aR, aS, k, aT, I, aU int32
	var aV, f, J, aW, aX, aY, aZ, a0, a1, a2, K, a3, a4, a5, L, a6 int32
	var y, a7, N, a8, O, a9, g, P, ba, Q, bb, R, bc, h, S, bd int32
	var T, be, U, V, bf, bg, bh, bi, l, z, A, B, C, bj, bk, W int32
	var bl, X, bm, Y, Z, aa, ab, ac, ad, ae, bn, bo, bp, bq, br, bs int32
	var c, bt, bu, bv int32
	i = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	e = l0
	j = l1
	n = l2
	o = l3
	p = l4
	q = l5
	r = i
	s = i
	t = i
	u = i
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	v = i
h:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(v == D) != 0 {
		goto i
	}
	y = s
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	l = e
	z = j
	A = r
	B = t
	C = u
l:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(v == 1) != 0 {
		goto m
	}
	X = l
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 40
	aj = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = ak
	j = at
	n = al
	o = am
	p = an
	q = ao
	r = ap
	s = aq
	t = ar
	u = as
	goto f
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = d
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = aA
	goto h
i:
	E = 0
	aC = m.G1
	if aC == 2 {
		goto p
	}
	w = j
	x = E
q:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto r
	}
	G = E
s:
	if base.B2i32(aJ == 0)|base.B2i32(G == 0) != 0 {
		goto t
	}
	k = x
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		Y = e
		Z = j
		aa = r
		ab = s
		ac = t
		ad = u
		ae = 0
		goto a
	}
	y = L
	goto j
p:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w = aH
	x = aI
	goto q
w:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = H
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	L = 0
	goto b
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	G = aQ
	goto s
t:
	H = 0
	m.StepsLeft = d - 1
	aR = Fn1447(m, H, 20, 17206180)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto w
	}
	k = aR
	goto u
v:
	I = k + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	if aU&2 == 0 {
		goto x
	}
	f = I
y:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(f+17))) = uint16(J)
	aW = 15
	*(*uint8)(unsafe.Add(a, uint32(f+16))) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = w
	*(*uint8)(unsafe.Add(a, uint32(f+19))) = uint8(J)
	L = k
	goto b
x:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	f = aV
	goto y
k:
	N = e + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(a8 - -64)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = *(*int32)(unsafe.Add(a, uint32(a9+52)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if P&31 == 5 {
		R = g
		goto z
	}
c:
	if P&8192 != 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+16)))
	Q = ba
B:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bb
z:
	bc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = *(*int32)(unsafe.Add(a, uint32(bc+52)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	if S&31 == 5 {
		U = h
		goto C
	}
d:
	if S&8192 != 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+16)))
	T = bd
E:
	be = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = be
C:
	if O != 0 {
		goto F
	}
	V = 0
G:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+76)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+132)))
	l = bi
	z = V
	A = bg
	B = R
	C = U
	goto l
A:
	Q = g + 8
	goto B
D:
	T = h + 8
	goto E
F:
	V = O + 1
	goto G
m:
	m.StepsLeft = d - 1
	bk = Fn2438(m, y, n, B, C, q, o, z, p, A, l)
	a = m.M
	d = m.StepsLeft
	W = 1
	bl = m.G1
	if bl == W {
		Y = l
		Z = z
		aa = A
		ab = y
		ac = B
		ad = C
		ae = W
		goto a
	}
	X = bk
	goto n
o:
	m.StepsLeft = d
	return X
}
func Fn2401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, av, aw, ax, ay, az, s, aA, aB, aC, t, H, u, aD, aE, aF int32
	var aG, aH, aI, aJ, c, aK, aL, I, J, K, L, aM, g, d, h, N int32
	var aN, aO, v, O, P, w, i, aP, Q, aQ, aR, aS, aT, aU, aV, aW int32
	var R, aX, aY, aZ, a0, a1, a2, a3, S, a4, a5, x, a6, T, U, a7 int32
	var a8, a9, ba, bb, bc, bd, V, be, bf, bg, bh, bi, bj, W, bk, X int32
	var j, bl, bm, k, bn, Y, bo, bp, Z, e, bq, l, br, aa, bs, bt int32
	var bu, bv, bw, ab, bx, by, n, ac, bz, y, bA, bB, bC, bD, bE, bF int32
	var bG, bH, ad, bI, bJ, z, bK, ae, af, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, bR, bS, ai, bT, bU, bV, aj, bW, A, bX, ak, bY, bZ, b0, b1 int32
	var b2, al, b3, b4, o, am, b5, b6, b7, b8, b9, ca, cb, an, cc, cd int32
	var ao, f, ce, cf, B, ap, cg, C, aq, D, ch, ar, ci, cj, E, ck int32
	var cl, cm, cn, co, cp, cq, as, cr, cs, ct, at, cu, au, cv, p, q int32
	var r, cw, cx, cy, cz, cA, cB, F, cC, cD, cE int32
	G = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	t = l0
	H = l1
	u = l2
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	c = G
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	g = t
	d = H
	h = u
	N = G
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	w = g
	i = h
l:
	aP = m.G1
	Q = 0
	if base.B2i32(aP == Q)|base.B2i32(c == Q) != 0 {
		goto m
	}
	W = w
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	X = W
	j = i
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	k = X
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	Z = k
	e = j
v:
	bq = m.G1
	if bq != 0 {
		goto w
	}
	l = e + 8
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	A = l
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	au = e
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = aA
	H = aB
	u = aC
	goto f
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = r
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	c = aJ
	goto h
i:
	aL = m.G0
	I = aL - 16
	m.G0 = I
	J = 4
	K = (u-1)&-4 + J
	L = *(*int32)(unsafe.Add(a, uint32(t+40)))
	aM = *(*int32)(unsafe.Add(a, uint32(L+J)))
	g = L
	d = I
	h = K
	N = base.B2i32(uint32(aM) <= uint32(K))
	goto j
k:
	if N != 0 {
		X = g
		j = h
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	v = h + aO
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = base.B2i32(O == 0)
	if O == 0 {
		Z = P
		e = v
		goto v
	}
	w = P
	i = v
	goto l
m:
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	R = i
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	S = 0
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	x = R
I:
	a6 = m.G1
	T = 0
	if base.B2i32(a6 == T)|base.B2i32(S == T) != 0 {
		goto J
	}
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = m.G1
	if bj == 1 {
		p = w
		q = i
		r = 0
		goto a
	}
	W = 0
	goto n
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto E
N:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + V
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = x
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + V
	goto M
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	S = a3
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	x = a5
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	Fn1016(m, x, 16856359, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bm = *(*int32)(unsafe.Add(a, _consts[46]))
	k = bm
	goto r
s:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16852565, d)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bo = m.G1
	if bo == Y {
		p = k
		q = j
		r = Y
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = Z
	goto x
y:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto O
	}
	n = l
	ac = aa
P:
	bz = m.G1
	if bz != 0 {
		goto Q
	}
	y = 0
R:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto S
	}
	ad = aa
T:
	if base.B2i32(bA == 0)|base.B2i32(ad == 0) != 0 {
		goto U
	}
	z = n
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = m.G1
	if bW == 1 {
		p = l
		q = e
		r = 2
		goto a
	}
	A = aj
	goto z
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	aj = 0
	goto b
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	n = bx
	ac = by
	goto P
Q:
	y = ac
	goto R
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ad = bH
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn605(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto X
	}
	z = bI
	goto V
W:
	ae = 0
	if ae < z {
		goto Y
	}
	af = ae
Z:
	ag = af & 16777215
	bL = *(*int32)(unsafe.Add(a, _consts[16]))
	if ag < bL {
		goto aa
	}
	ah = y
ab:
	aj = ah
	goto b
Y:
	af = z
	goto Z
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(ag*12)+uint32(_consts[17])))
	ah = bM
	goto ab
A:
	ak = 0
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	o = A
	am = ak
ad:
	b5 = m.G1
	if b5 == 2 {
		goto ae
	}
	an = ak
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	f = am
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	D = o
aj:
	ch = m.G1
	ar = 0
	if base.B2i32(ch == ar)|base.B2i32(an == ar) != 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	E = D
c:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		p = A
		q = e
		r = 3
		goto a
	}
	au = at
	goto B
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	b4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = b3
	am = b4
	goto ad
ao:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = D
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	at = 0
	goto d
ae:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	an = cb
	goto af
ag:
	cd = m.G0
	ao = cd - 16
	m.G0 = ao
	f = ao
	goto ah
ai:
	if o == 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o+68)))
	B = cf & 16777215
	ap = base.B2i32(255 < uint32(B))
	if ap == 0 {
		goto aq
	}
	aq = ap
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	D = aq
	goto aj
ap:
	E = 2
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	C = Fn193(m, cg, B)
	a = m.M
	b = m.StepsLeft
	if C != 2 {
		E = C
		goto c
	}
	aq = C
	goto ar
ak:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, f)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = f + 16
	at = E
	goto d
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return au
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, S, T, U, V, W, c, X, Y, Z, aa, ab, ac, ad, ae, g int32
	var u, k, v, w, x, y, z, af, ag, ah, ai, aj, ak, al, h, am int32
	var F, A, an, ao, ap, aq, ar, G, as, at, l, H, au, av, aw, ax int32
	var ay, az, aA, I, aB, B, J, aC, n, aD, aE, aF, K, aG, aH, aI int32
	var aJ, aK, aL, aM, L, aN, aO, aP, N, aQ, C, aR, O, aS, aT, i int32
	var e, j, aU, aV, aW, P, o, aX, aY, Q, aZ, p, a0, a1, a2, D int32
	var a3, E, a4, a5, R, a6, q, r, s, t, a7, a8, a9, ba, bb, bc int32
	var d, bd, be, bf int32
	_ = a1
	f = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	g = l0
	u = l1
	k = l2
	v = l3
	w = f
	x = f
	y = f
	z = f
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = f
g:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(h == F) != 0 {
		goto h
	}
	C = w
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	i = C
	e = x
	j = z
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = i
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	p = o
o:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	D = p
b:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 3) != 0 {
		goto r
	}
	R = g
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 32
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = X
	u = ae
	k = Y
	v = Z
	w = ab
	x = ac
	y = aa
	z = ad
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = t
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 32
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = al
	goto g
h:
	A = 0
	an = m.G1
	if an == 2 {
		goto u
	}
	l = g
	H = A
v:
	au = m.G1
	if au == 2 {
		goto w
	}
	I = A
x:
	aB = m.G1
	if aB != 0 {
		goto y
	}
	B = 0
	J = base.B2i32(l == 2)
z:
	aC = m.G1
	n = 0
	aD = m.G1
	if base.B2i32(J&base.B2i32(aC == n) == n)&(base.B2i32(aD == n)|base.B2i32(I == n)) != 0 {
		goto A
	}
	K = B
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G1
	if aQ == 1 {
		q = w
		r = x
		s = z
		t = 0
		goto a
	}
	C = N
	goto i
u:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = as
	H = at
	goto v
D:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	N = 0
	goto c
w:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	I = aA
	goto x
y:
	B = H
	J = A
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn1043(m, l, 17206180)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto D
	}
	K = aE
	goto B
C:
	N = K
	goto c
j:
	O = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+540)))
	i = O
	e = aT
	j = base.B2i32(O < 0)
	goto k
l:
	if j != 0 {
		D = i
		goto b
	}
	if e&-3 == 0 {
		D = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+548)))
	if aW&8 != 0 {
		goto E
	}
	P = i
F:
	o = P
	goto m
E:
	P = 0
	goto F
n:
	m.StepsLeft = b - 1
	aY = Fn4534(m, o)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aZ = m.G1
	if aZ == Q {
		q = o
		r = e
		s = j
		t = Q
		goto a
	}
	p = aY
	goto o
p:
	m.StepsLeft = b - 1
	a1 = Fn1661(m, e, k, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = p
		r = e
		s = j
		t = 2
		goto a
	}
	goto q
r:
	E = 0
	m.StepsLeft = b - 1
	a4 = Fn2438(m, g, u, k, v, E, y, E, E, 17841784, 2)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		q = D
		r = e
		s = j
		t = 3
		goto a
	}
	R = a4
	goto s
t:
	m.StepsLeft = b
	return R
}
func Fn2477(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, t, ah, ai, aj, i, u, v, ak, al, am int32
	var an, ao, ap, aq, d, ar, H, as, at, w, au, I, J, av, e, j int32
	var f, aw, K, ax, L, ay, az, aA, N, g, aB, aC, k, aD, x, O int32
	var l, aE, y, aF, aG, aH, aI, aJ, z, aK, aL, aM, h, P, Q, aN int32
	var aO, aP, aQ, aR, aS, aT, A, aU, aV, aW, n, B, aX, R, aY, aZ int32
	var c, a0, a1, a2, S, a3, a4, T, U, C, V, a5, W, X, Y, Z int32
	var a6, a7, a8, a9, ba, bb, D, bc, bd, be, aa, bf, E, bg, ab, bh int32
	var bi, F, bj, bk, bl, o, p, q, r, bm, bn, bo, bp, bq, br, G int32
	var bs, bt, bu int32
	s = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	i = l0
	u = s
	v = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = s
g:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(d == H) != 0 {
		goto h
	}
	w = i
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	e = w
	j = u
	f = v
k:
	aw = m.G1
	if e != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
	g = e
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	k = j
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	l = g
s:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	E = l
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	ab = E
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	F = ab
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = ah
	u = aj
	v = ai
	goto e
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = r
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	d = aq
	goto g
h:
	m.StepsLeft = b - 1
	as = Fn1043(m, i, 17117908)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = i
		p = u
		q = v
		r = 0
		goto a
	}
	w = as
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = I + 8
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	e = av
	j = I
	f = J
	goto k
l:
	K = aw
	goto m
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	az = m.G1
	if az != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aA
F:
	g = N
	goto o
C:
	m.StepsLeft = b - 1
	Fn2265(m, j)
	a = m.M
	b = m.StepsLeft
	L = 1
	ay = m.G1
	if ay == L {
		o = e
		p = j
		q = f
		r = L
		goto a
	}
	goto D
E:
	N = e
	goto F
p:
	aC = *(*int32)(unsafe.Add(a, uint32(g+60)))
	k = base.B2i32(aC == 0)
	goto q
r:
	if k != 0 {
		ab = g
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	if !(0 <= x+1073741824) {
		l = x
		goto s
	}
	O = 1
	m.StepsLeft = b
	return x<<(uint(O)%32) | O
t:
	y = 0
	aF = m.G1
	if aF == 2 {
		goto G
	}
	h = l
	P = y
	Q = y
H:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	A = y
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	n = P
	B = Q
L:
	aX = m.G1
	R = 0
	if base.B2i32(aX == R)|base.B2i32(A == R) != 0 {
		goto M
	}
	c = n
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
P:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(A == 1) != 0 {
		goto Q
	}
R:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bf = m.G1
	if bf == 1 {
		o = l
		p = k
		q = f
		r = 2
		goto a
	}
	E = aa
	goto u
G:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = aK
	P = aM
	Q = aL
	goto H
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	aa = 0
	goto b
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = aT
	goto J
K:
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	n = aW
	B = aV
	goto L
M:
	m.StepsLeft = b - 1
	aY = Fn1440(m, n, B, 10, 20)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = n
		Z = 0
		goto c
	}
	c = aY
	goto N
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1&-253953 | 57344
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		Y = c
		Z = S
		goto c
	}
	goto R
S:
	T = h >> 31
	U = T ^ h - T
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&16384 != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	W = C
	X = 1
U:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = X
	if h < 0 {
		goto V
	}
W:
	aa = c
	goto b
T:
	V = C&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	W = V
	X = U
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = W & -8193
	goto W
v:
	m.StepsLeft = b
	return E
x:
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bi
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		o = F
		p = k
		q = f
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bu, bv, bw, bx, by, B, bz, bA, bB, bC, aE, i, f, Z, bD int32
	var bE, bF, bG, bH, bI, bJ, j, bK, bL, aF, C, bM, aG, D, bN, bO int32
	var bP, bQ, bR, aH, bS, bT, aI, aJ, bU, bV, bW, bX, bY, bZ, b0, E int32
	var b1, aa, b2, b3, aK, aL, F, ab, ac, b4, G, aM, b5, ad, b6, aN int32
	var b7, ae, H, b8, aO, aP, b9, ca, af, aQ, cb, aR, I, k, cc, cd int32
	var aS, ce, cf, p, aT, aU, cg, ch, aV, ci, aW, ag, cj, aX, ck, cl int32
	var cm, ah, ai, aj, cn, co, cp, cq, cr, cs, aY, ct, cu, cv, aZ, cw int32
	var J, cx, l, cy, cz, a0, a1, g, cA, cB, K, cC, a2, cD, cE, e int32
	var cF, cG, ak, cH, cI, cJ, cK, cL, al, cM, cN, cO, c, a3, a4, cP int32
	var cQ, cR, cS, cT, cU, cV, q, cW, cX, a5, am, r, cY, cZ, a6, a7 int32
	var a8, L, c0, a9, c1, c2, an, c3, n, ba, c4, bb, c5, h, s, c6 int32
	var c7, bc, c8, N, c9, ao, O, da, db, dc, bd, ap, be, dd, aq, bf int32
	var de, df, ar, dg, dh, di, P, Q, R, dj, dk, dl, dm, dn, do, as int32
	var dp, dq, dr, bg, ds, S, dt, at, du, dv, dw, dx, dy, au, dz, dA int32
	var dB, d, bh, bi, dC, dD, dE, dF, dG, dH, dI, t, dJ, dK, bj, av int32
	var o, dL, bk, dM, dN, T, dO, bl, aw, dP, bm, dQ, dR, u, dS, v int32
	var dT, bn, dU, bo, dV, ax, dW, U, dX, dY, dZ, bp, d0, d1, bq, ay int32
	var az, d2, d3, d4, br, d5, V, W, X, d6, d7, d8, d9, ea, eb, aA int32
	var ec, ed, ee, bs, ef, aB, eg, bt, eh, aC, ei, ej, ek, w, x, y int32
	var z, A, el, em, en, eo, ep, eq, Y, er, es, et int32
	aD = 0
	bu = m.G1
	if bu == 2 {
		goto j
	}
	aE = l0
	i = l1
	f = l2
	Z = aD
k:
	bD = m.G1
	if bD == 2 {
		goto l
	}
	j = aD
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	C = aE
o:
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(j == aG) != 0 {
		goto p
	}
	J = Z
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	g = J
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	K = C
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	e = K
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
A:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	S = i
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	aB = f
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	aC = aB
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	ek = m.G1
	if ek == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = bz
	i = bC
	f = bA
	Z = bB
	goto k
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = A
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = w
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
l:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	j = bJ
	goto m
n:
	bL = m.G0
	aF = bL - 16
	m.G0 = aF
	C = aF
	goto o
p:
	D = 0
	bN = m.G1
	if bN == 2 {
		goto K
	}
	aI = D
	aJ = D
L:
	bU = m.G1
	if bU == 2 {
		goto M
	}
	E = D
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	F = aI
	ab = aJ
	ac = D
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	ae = F
	H = ab
R:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(E == aO) != 0 {
		goto S
	}
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
	af = ae
	aQ = H
V:
	cb = m.G1
	if cb == 0 {
		goto W
	}
	I = af
	k = aQ
X:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto Y
	}
	if I != 0 {
		aX = I
		goto Z
	}
	aS = 8
	ce = *(*int32)(unsafe.Add(a, uint32(k+aS)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	p = ce
	aT = base.B2i32(cf&aS == 0)
aa:
	if aT != 0 {
		goto ab
	}
	aU = 1
ac:
	if aU != 0 {
		goto ad
	}
	ag = p
ae:
	cj = m.G1
	if cj == 0 {
		goto af
	}
	aX = ag
Z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(E == 2) != 0 {
		goto ag
	}
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		w = C
		x = i
		y = f
		z = Z
		A = 0
		goto a
	}
	J = aZ
	goto q
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bT
	aJ = bS
	goto L
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aj
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aZ = 0
	goto f
M:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	E = b0
	goto N
O:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	aK = b2 + b3<<2
	aL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	F = base.B2i32(uint32(aK) <= uint32(aL))
	ab = aL
	ac = aK
	goto P
Q:
	if F == 0 {
		goto aj
	}
	aN = F
ak:
	b7 = *(*int32)(unsafe.Add(a, _consts[37]))
	ae = aN
	H = b7
	goto R
aj:
	G = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G+16)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if b5&128 == 0 {
		af = aM
		aQ = G
		goto V
	}
	ad = G + 28
	b6 = base.B2i32(uint32(ad) < uint32(ac))
	if uint32(ad) < uint32(ac) {
		G = ad
		goto al
	}
	aN = b6
	goto ak
S:
	aP = 0
	m.StepsLeft = b - 1
	Fn1016(m, H, 16861317, aP)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		ah = ae
		ai = H
		aj = aP
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	aR = Fn4908(m, af)
	a = m.M
	b = m.StepsLeft
	I = base.B2i32(aR == 0)
	k = aR
	goto X
Y:
	p = I
	aT = k
	goto aa
ab:
	aU = cc
	goto ac
ad:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(E == 1) != 0 {
		goto am
	}
	aW = p
an:
	ag = aW
	goto ae
am:
	m.StepsLeft = b - 1
	ch = Fn502(m, p)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ci = m.G1
	if ci == aV {
		ah = p
		ai = k
		aj = aV
		goto d
	}
	aW = ch
	goto an
af:
	aZ = ag
	goto f
ag:
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ah = aX
		ai = k
		aj = 2
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if J != 0 {
		goto ao
	}
ap:
	a1 = 0
aq:
	g = a1
	goto s
ao:
	l = J
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l&3 == 0 {
		goto as
	}
at:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if cz&31 != 28 {
		a1 = l
		goto aq
	}
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0 != 0 {
		l = a0
		goto ar
	}
	goto ap
as:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if cy&8223 == 8194 {
		goto au
	}
	goto at
t:
	if g != 0 {
		e = C
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, _consts[15]))
	K = cB
	goto u
v:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16794061, 0)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cD = m.G1
	if cD == a2 {
		w = K
		x = i
		y = f
		z = g
		A = a2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto A
B:
	ak = 0
	cH = m.G1
	if cH == 2 {
		goto av
	}
	c = i
	a3 = ak
	a4 = ak
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	q = ak
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	am = a3
	r = a4
aA:
	cY = m.G1
	if cY|am == 0 {
		goto aB
	}
	L = am
aC:
	c0 = m.G1
	a9 = 0
	if base.B2i32(c0 == a9)|base.B2i32(q == a9) != 0 {
		goto aD
	}
	an = c
aE:
	c3 = m.G1
	if c3 == 0 {
		ap = an
		be = L
		goto aF
	}
	n = an
	ba = L
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	h = n
	s = ba
e:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(q == 1) != 0 {
		goto aI
	}
	N = s
aJ:
	c9 = m.G1
	if base.B2i32(c9 == 0)&base.B2i32(N == 2) != 0 {
		aq = h
		bf = N
		goto aK
	}
	ao = h
	O = N
aL:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(q == 2) != 0 {
		goto aM
	}
	bd = ao
aN:
	ap = bd
	be = O
aF:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
	aq = ap
	bf = be
aK:
	de = m.G1
	if de == 0 {
		goto aP
	}
	ar = aq
aQ:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(q == 3) != 0 {
		goto aR
	}
aS:
	di = m.G1
	if di == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		w = e
		x = i
		y = f
		z = g
		A = 2
		goto a
	}
	S = bg
	goto C
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c = cM
	a3 = cO
	a4 = cN
	goto aw
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = R
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(as))) = P
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = r
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bg = 0
	goto g
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	q = cV
	goto ay
az:
	cX = m.G0
	a5 = cX - 16
	m.G0 = a5
	am = base.B2i32(c&255 == 14)
	r = a5
	goto aA
aB:
	cZ = base.B2i32(c == 0)
	if c == 0 {
		h = c
		s = cZ
		goto e
	}
	a6 = c & 3
	if a6 != 0 {
		h = c
		s = a6
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = base.B2i32(a7&31 != 20)
	if a7&31 != 20 {
		n = c
		ba = a8
		goto aG
	}
	L = a8
	goto aC
aD:
	m.StepsLeft = b - 1
	c1 = Fn4335(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		P = c
		Q = L
		R = 0
		goto b
	}
	an = c1
	goto aE
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	c5 = base.B2i32(bb&31 != 5)
	if bb&31 != 5 {
		h = n
		s = c5
		goto e
	}
	ao = n
	O = n
	goto aL
aI:
	m.StepsLeft = b - 1
	c7 = Fn2847(m, h, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c8 = m.G1
	if c8 == bc {
		P = h
		Q = s
		R = bc
		goto b
	}
	N = c7
	goto aJ
aM:
	m.StepsLeft = b - 1
	db = Fn4344(m, O)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		P = ao
		Q = O
		R = 2
		goto b
	}
	bd = db
	goto aN
aO:
	m.G0 = r + 16
	bg = ap
	goto g
aP:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = df
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1016(m, ar, 16831385, r)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		P = ar
		Q = bf
		R = 3
		goto b
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	at = 0
	du = m.G1
	if du == 2 {
		goto aU
	}
	d = f
	bh = at
	bi = at
aV:
	dC = m.G1
	if dC == 2 {
		goto aW
	}
	t = at
aX:
	dJ = m.G1
	if dJ == 0 {
		goto aY
	}
	av = bh
	o = bi
aZ:
	dL = m.G1
	if dL == 0 {
		goto a0
	}
	T = av
a1:
	dO = m.G1
	if T != 0 {
		goto a2
	}
	bl = 1
a3:
	if bl != 0 {
		goto a4
	}
	v = T
a5:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(t == 1) != 0 {
		goto a6
	}
	ax = d
a7:
	dW = m.G1
	if dW == 0 {
		goto a8
	}
	U = ax
a9:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(t == 2) != 0 {
		goto ba
	}
	bp = U
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	bq = bp
bd:
	ay = bq
	az = v
be:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(t == 3) != 0 {
		goto bf
	}
	br = az
bg:
	d5 = m.G1
	if d5 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		w = e
		x = S
		y = f
		z = g
		A = 3
		goto a
	}
	aB = bs
	goto E
aU:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	dA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = dz
	bh = dB
	bi = dA
	goto aV
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = X
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = o
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	bs = 0
	goto h
aW:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	t = dI
	goto aX
aY:
	dK = m.G0
	bj = dK - 16
	m.G0 = bj
	av = base.B2i32(d == 0)
	o = bj
	goto aZ
a0:
	if av != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	dM = base.B2i32(bk&31 == 5)
	if bk&31 == 5 {
		ay = d
		az = dM
		goto be
	}
i:
	dN = *(*int32)(unsafe.Add(a, _consts[31]))
	T = dN
	goto a1
a2:
	bl = dO
	goto a3
a4:
	aw = T
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	bm = 0
	if base.B2i32(dP == bm)|base.B2i32(t == bm) != 0 {
		goto bj
	}
	u = aw
bk:
	dS = m.G1
	if dS == 0 {
		goto bl
	}
bm:
	v = u
	goto a5
bj:
	m.StepsLeft = b - 1
	dQ = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		V = d
		W = aw
		X = 0
		goto c
	}
	u = dQ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[31])) = u
	if u == 0 {
		aw = u
		goto bi
	}
	goto bm
a6:
	bn = 0
	m.StepsLeft = b - 1
	dU = Fn5043(m, d, v, bn, bn, d)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dV = m.G1
	if dV == bo {
		V = d
		W = v
		X = bo
		goto c
	}
	ax = dU
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ax
	U = o + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	dY = Fn4050(m, U)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		V = U
		W = v
		X = 2
		goto c
	}
	bp = dY
	goto bb
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = d1
	goto bd
bf:
	m.StepsLeft = b - 1
	d3 = Fn1278(m, ay)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		V = ay
		W = az
		X = 3
		goto c
	}
	br = d3
	goto bg
bh:
	m.G0 = o + 16
	bs = br
	goto h
F:
	bt = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = aB
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = eh
	goto G
H:
	m.StepsLeft = b - 1
	Fn4827(m, g, S, aC)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		w = e
		x = S
		y = aC
		z = g
		A = 4
		goto a
	}
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
}
func Fn2607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, r, al, am, s, t, an, ao, ap, aq, ar, as int32
	var at, j, au, L, av, aw, k, ax, ay, l, az, N, aA, aB, u, aC int32
	var O, n, aD, v, aE, aF, aG, aH, aI, w, aJ, aK, P, Q, aL, aM int32
	var aN, aO, aP, aQ, aR, x, aS, aT, aU, o, y, aV, R, aW, aX, g int32
	var aY, aZ, S, a0, a1, T, U, a2, a3, a4, a5, a6, a7, z, a8, a9 int32
	var ba, V, bb, W, bc, A, B, bd, be, bf, bg, bh, bi, C, bj, bk int32
	var bl int32
	var bm, D, bn, c, h, d, E, p, X, Y, Z, e, aa, ab, F, ac float64
	var G, f, ad, q, ae, bo, bp, H, I, bq, J, K float64
	var i, af int64
	ag = m.G1
	if ag == 2 {
		goto i
	}
	s = l0
	t = l1
	D = float64(0)
j:
	an = m.G1
	if an == 2 {
		goto k
	}
	j = 0
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(j == L) != 0 {
		goto m
	}
	c = D
n:
	aw = m.G1
	if aw != 0 {
		goto o
	}
	k = base.B2i32(base.F64_lt(c, float64(1)) == 0)
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	l = k
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	u = l
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	I = c
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	W = u
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*float64)(unsafe.Add(a, uint32(r)+8))
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = al
	t = am
	D = bm
	goto j
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = K
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
k:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto l
m:
	m.StepsLeft = b - 1
	bn = Fn2868(m, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		A = s
		K = D
		B = 0
		goto a
	}
	c = bn
	goto n
o:
	k = s
	goto p
q:
	if k != 0 {
		u = k
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	l = ay
	goto r
s:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16828835, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	aA = m.G1
	if aA == N {
		A = l
		K = c
		B = N
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	O = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & 2047
	if uint32(O) <= 1023 {
		goto B
	}
	if uint32(O) <= 1048 {
		goto C
	}
	m.StepsLeft = b - 1
	bp = Fn5986(m, c)
	a = m.M
	b = m.StepsLeft
	H = base.F64_add(bp, float64(0.6931471805599453))
c:
	I = H
	goto x
B:
	h = base.F64_add(c, float64(-1))
	d = base.F64_add(h, base.F64_sqrt(base.F64_add(base.F64_mul(h, h), base.F64_add(h, h))))
	E = float64(0)
	i = base.I64_reinterpret_f64(d)
	if i <= 4601133429810003967 {
		goto D
	}
	if uint64(i) <= 9218868437227405311 {
		goto d
	}
	q = d
b:
	H = q
	goto c
e:
	q = ad
	goto b
f:
	F = base.F64_div(e, base.F64_add(e, float64(2)))
	ac = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	G = base.F64_mul(F, F)
	f = base.F64_mul(G, G)
	ad = base.F64_add(base.F64_mul(aa, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(F, base.F64_add(ac, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(G, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), ab), ac)))
	goto e
d:
	p = base.F64_add(d, float64(1))
	af = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(int64(uint64(af)>>32)) + 614242
	if uint32(n) <= 1129316351 {
		goto E
	}
	Y = E
F:
	Z = base.F64_convert_i32_s(int32(uint32(n)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(af&4294967295|base.I64_extend_i32_u(n&1048575+1072079006)<<32), float64(-1))
	aa = Z
	ab = base.F64_add(base.F64_mul(Z, float64(1.9082149292705877e-10)), Y)
	goto f
D:
	if 13830554455654793216 <= uint64(i) {
		goto G
	}
	if uint32(base.I32_wrap_i64(int64(uint64(i)>>31))) < 2034237440 {
		goto H
	}
	if 13822319959671308288 <= uint64(i) {
		goto d
	}
	e = d
	aa = E
	ab = E
	goto f
G:
	if base.F64_eq(d, float64(-1)) != 0 {
		ad = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	q = base.F64_div(base.F64_sub(d, d), float64(0))
	goto b
H:
	q = d
	goto b
E:
	if 1074790399 < uint32(n) {
		goto I
	}
	X = base.F64_sub(d, base.F64_add(p, float64(-1)))
J:
	Y = base.F64_div(X, p)
	goto F
I:
	X = base.F64_add(base.F64_sub(d, p), float64(1))
	goto J
C:
	ae = float64(-1)
	m.StepsLeft = b - 1
	bo = Fn5986(m, base.F64_add(base.F64_add(c, c), base.F64_div(ae, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), ae))))))
	a = m.M
	b = m.StepsLeft
	H = bo
	goto c
y:
	v = 0
	aE = m.G1
	if aE == 2 {
		goto K
	}
	J = I
	P = v
	Q = v
L:
	aL = m.G1
	if aL == 2 {
		goto M
	}
	x = v
N:
	aS = m.G1
	if aS == 0 {
		goto O
	}
	o = P
	y = Q
P:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(x == R) != 0 {
		goto Q
	}
	g = o
R:
	aY = m.G1
	if aY == 0 {
		goto S
	}
T:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G1
	if bb == 1 {
		A = u
		K = I
		B = 2
		goto a
	}
	W = V
	goto z
K:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	bq = *(*float64)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	J = bq
	P = aK
	Q = aJ
	goto L
h:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = U
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(z))) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	V = 0
	goto g
M:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	o = aU
	y = aT
	goto P
Q:
	m.StepsLeft = b - 1
	aW = Fn1440(m, o, y, 4, 16)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		T = o
		U = 0
		goto h
	}
	g = aW
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(g+8))) = J
	goto T
U:
	m.StepsLeft = b - 1
	Fn4765(m, g)
	a = m.M
	b = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		T = g
		U = S
		goto h
	}
	goto V
W:
	V = g
	goto g
A:
	m.StepsLeft = b
	return W
}
func Fn2684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, v, aG, aH, aI, g, S, T, aJ, aK, aL int32
	var aM, aN, aO, aP, k, aQ, aR, U, l, f, aS, V, W, X, Y, Z int32
	var w, n, aT, aa, x, aU, aV, aW, aX, aY, y, aZ, a0, a1, h, ab int32
	var ac, a2, a3, a4, a5, a6, a7, a8, z, a9, ba, bb, o, A, bc, ad int32
	var bd, be, c, bf, bg, bh, ae, bi, bj, af, ag, B, ah, bk, ai, aj int32
	var ak, al, bl, bm, bn, bo, bp, bq, C, br, bs, bt, am, bu, D, bv int32
	var d, an, bw, p, bx, ao, ap, aq, E, by, bz, ar, bA, F, bB, e int32
	var q, bC, G, bD, as, bE, bF, bG, bH, bI, i, bJ, bK, bL, bM, bN int32
	var r, H, s, I, J, bO, bP, bQ, bR, bS, bT, bU, K, bV, at, bW int32
	var bX, L, bY, bZ, N, b0, b1, au, b2, av, b3, aw, ax, ay, b4, b5 int32
	var b6, b7, b8, b9, j, ca, cb, cc, az, cd, aA, t, ce, O, P, Q int32
	var cf, cg, ch, ci, cj, ck, R, cl, cm, cn int32
	u = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = l0
	S = u
	T = u
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	k = u
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	l = S
	f = T
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	w = g
	n = l
o:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(k == aa) != 0 {
		goto p
	}
	D = w
q:
	bv = m.G1
	if bv == 0 {
		t = D
		goto a
	}
	d = D
	an = n
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	p = base.B2i32(d == 0)
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	E = p
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	F = d
x:
	bB = m.G1
	if bB == 0 {
		t = F
		goto a
	}
	e = F
	q = E
b:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	G = q
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aA = e
B:
	t = aA
a:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = aG
	S = aI
	T = aH
	goto i
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto k
l:
	aR = m.G0
	U = aR - 16
	m.G0 = U
	l = base.B2i32(g&1 == 0)
	f = U
	goto m
n:
	if l != 0 {
		d = g
		an = l
		goto r
	}
	V = 1
	W = g >> (uint(V) % 32)
	X = W + V
	Y = base.B2i32(W == 1073741823)
	if Y != 0 {
		w = Y
		n = X
		goto o
	}
	Z = 1
	t = X<<(uint(Z)%32) | Z
	goto a
p:
	x = 0
	aU = m.G1
	if aU == 2 {
		goto D
	}
	h = n
	ab = x
	ac = x
E:
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	z = x
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	o = ab
	A = ac
I:
	bc = m.G1
	ad = 0
	if base.B2i32(bc == ad)|base.B2i32(z == ad) != 0 {
		goto J
	}
	c = o
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto N
	}
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		O = w
		P = n
		Q = 0
		goto c
	}
	D = am
	goto q
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = aZ
	ab = a1
	ac = a0
	goto E
e:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = al
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	am = 0
	goto d
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	z = a8
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	o = bb
	A = ba
	goto I
J:
	m.StepsLeft = b - 1
	bd = Fn1440(m, o, A, 10, 20)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		ak = o
		al = 0
		goto e
	}
	c = bd
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg&-253953 | 57344
	goto M
N:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		ak = c
		al = ae
		goto e
	}
	goto O
P:
	af = h >> 31
	ag = af ^ h - af
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&16384 != 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	ai = B
	aj = 1
R:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aj
	if h < 0 {
		goto S
	}
T:
	am = c
	goto d
Q:
	ah = B&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = ah
	aj = ag
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai & -8193
	goto T
s:
	p = an
	goto t
u:
	if p != 0 {
		e = d
		q = p
		goto b
	}
	ao = d & 2
	if ao != 0 {
		e = d
		q = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		e = d
		q = aq
		goto b
	}
	E = aq
	goto v
w:
	m.StepsLeft = b - 1
	bz = Fn397(m, d, 3)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bA = m.G1
	if bA == ar {
		O = d
		P = E
		Q = ar
		goto c
	}
	F = bz
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 43
	G = f + 8
	goto z
A:
	as = 0
	bE = m.G1
	if bE == 2 {
		goto U
	}
	r = 1633
	H = 3
	s = e
	I = G
	J = as
V:
	bO = m.G1
	if bO == 2 {
		goto W
	}
	K = as
X:
	bV = m.G1
	at = 0
	if base.B2i32(bV == at)|base.B2i32(K == at) != 0 {
		goto Y
	}
	L = s
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	N = J
ab:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
	av = r
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		O = e
		P = G
		Q = 2
		goto c
	}
	aA = az
	goto B
U:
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
	r = bJ
	H = bN
	s = bK
	I = bL
	J = bM
	goto V
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ay
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ax
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	az = 0
	goto f
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	K = bU
	goto X
Y:
	m.StepsLeft = b - 1
	bW = Fn1459(m, s)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aw = s
		ax = J
		ay = 0
		goto g
	}
	L = bW
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	N = bZ
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn4446(m, r, H, L, I, 0, N)
	a = m.M
	b = m.StepsLeft
	au = 1
	b2 = m.G1
	if b2 == au {
		aw = L
		ax = N
		ay = au
		goto g
	}
	av = b1
	goto ad
ae:
	az = av
	goto f
C:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
}
func Fn2687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, G, H, I, J, p, K, L, N, c, f, g, O, P, Q int32
	var R, S, T, U, d, V, W, w, x, X, y, Y, z, Z, aa, q int32
	var ab, A, ac, B, k, e, ad, l, ae, af, C, ag, r, ah, n, ai int32
	var aj, ak, o, al, am, an, s, ao, t, D, ap, E, aq, ar, h, i int32
	var j, as, at, au, av, aw, ax, u, ay, az, aA int32
	v = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	d = v
e:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	D = f
k:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = K
	f = L
	g = N
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	m.StepsLeft = b
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto e
f:
	w = v
	goto g
h:
	x = V
	goto i
j:
	X = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	A = c
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	k = A
	e = f
t:
	ad = m.G1
	if ad == 0 {
		goto u
	}
	l = k
v:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ah = m.G1
	if ah == 0 {
		goto y
	}
	n = r
z:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ao = m.G1
	if ao == 0 {
		goto E
	}
	t = s
	D = e
	goto k
o:
	y = X
	goto p
q:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ab = m.G1
	if ab == 0 {
		goto H
	}
	A = q
	goto r
F:
	m.StepsLeft = b - 1
	Z = Fn2688(m, g, 10)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		h = c
		i = f
		j = 0
		goto a
	}
	q = Z
	goto G
H:
	m.StepsLeft = b
	return q
s:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	k = B
	e = base.B2i32(B&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	af = Fn2688(m, g, l)
	a = m.M
	b = m.StepsLeft
	C = 1
	ag = m.G1
	if ag == C {
		h = l
		i = e
		j = C
		goto a
	}
	r = af
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	aj = Fn2657(m, n)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = aj
	goto B
C:
	m.StepsLeft = b - 1
	am = Fn2688(m, g, o)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = am
	goto D
E:
	m.StepsLeft = b
	return s
l:
	E = 1
	m.StepsLeft = b - 1
	Fn4903(m, t, 0, E)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == E {
		h = t
		i = D
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2717(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, aF, aG, aH, aI, aJ, v, aK, aL, aM, b, c, N, aN, aO, aP int32
	var aQ, aR, aS, aT, w, aU, x, O, aV, P, y, aW, z, aX, Q, A int32
	var aY, B, p, R, S, aZ, T, a0, U, V, C, a1, W, X, a2, a3 int32
	var a4, a5, a6, a7, a8, Y, a9, ba, bb, bc, bd, be, bf, Z, bg, e int32
	var g, D, aa, bh, ab, ac, bi, ad, bj, ae, E, bk, af, ag, bl, ah int32
	var f, F, bm, ai, bn, bo, bp, bq, br, bs, bt, aj, bu, bv, bw, bx int32
	var by, ak, bz, G, bA, q, r, bB, s, bC, bD, bE, bF, bG, h, bH int32
	var bI, bJ, bK, bL, i, j, al, am, an, bM, bN, bO, bP, bQ, bR, bS int32
	var H, bT, bU, ao, t, u, k, bV, ap, bW, aq, bX, bY, l, bZ, I int32
	var b0, b1, J, b2, b3, ar, K, b4, as, at, au, b5, av, aw, ax, b6 int32
	var b7, b8, b9, ca, cb, n, cc, cd, ce, ay, az, cf, aA, aB, cg, aC int32
	var aD, aE, ch, ci, cj, ck, cl, cm, L, cn, co, cp int32
	o = 0
	aF = m.G1
	if aF == 2 {
		goto j
	}
	b = l0
	c = l1
	N = o
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	w = o
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	p = N
	R = o
	S = o
o:
	aZ = m.G1
	T = 0
	if R&base.B2i32(aZ == T) == T {
		goto p
	}
	aB = p
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b = aK
	c = aL
	N = aM
	goto k
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aE
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aD
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	m.StepsLeft = d
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	w = aT
	goto m
n:
	x = 0
	O = base.B2i32(b == x) | base.B2i32(b&3 != x)
	if O == x {
		goto s
	}
	P = 1
	y = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(y) <= 5)&(int32(base.Ui32(int32(43))>>(uint(y)%32))&P) == 0 {
		z = b&P | 20
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[50])))
	z = aW
c:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aX & 31
e:
	p = 0
	R = base.B2i32(z != B)
	S = O
	goto o
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	z = aV & 31
	goto c
d:
	Q = 1
	A = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(A) <= 5)&(int32(base.Ui32(int32(43))>>(uint(A)%32))&Q) == 0 {
		B = c&Q | 20
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[50])))
	B = aY
	goto e
p:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	C = p
u:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(w == W) != 0 {
		goto v
	}
	G = b
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	q = G
	r = C
f:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(w == 1) != 0 {
		goto y
	}
	aA = r
z:
	aB = aA
	goto q
t:
	if S != 0 {
		q = b
		r = p
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(U&31 != 10)
	if U&31 != 10 {
		q = b
		r = V
		goto f
	}
	C = V
	goto u
v:
	X = 0
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	Y = X
B:
	a9 = m.G1
	if a9 == 2 {
		goto C
	}
	Z = X
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	F = Y
F:
	bm = m.G1
	ai = 0
	if base.B2i32(bm == ai)|base.B2i32(Z == ai) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G1
	if bz == 1 {
		aC = b
		aD = C
		aE = 0
		goto b
	}
	G = ak
	goto w
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Y = a8
	goto B
J:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + aj
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + aj
	ak = 0
	goto g
C:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Z = bf
	goto D
E:
	e = 0
	if c == e {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 != 10 {
		f = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if (g^D)&8192 != 0 {
		f = e
		goto a
	}
	aa = D & 16384
	if aa == 0 {
		goto K
	}
	ab = int32(uint32(D)>>15) & 7
L:
	ac = g & 16384
	if ac == 0 {
		goto M
	}
	ad = int32(uint32(g)>>15) & 7
N:
	if ab != ad {
		f = e
		goto a
	}
	if aa != 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ae = bj
P:
	if ac != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741824 <= uint32(E) {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = E
	ag = bk
S:
	m.StepsLeft = d - 1
	bl = Fn5854(m, ae, ag, af<<2)
	a = m.M
	d = m.StepsLeft
	if bl != 0 {
		goto T
	}
	ah = 6
U:
	f = ah
a:
	ak = f
	goto g
R:
	F = E
	goto F
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = bh
	goto L
M:
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ad = bi
	goto N
O:
	ae = b + 8
	goto P
Q:
	af = int32(uint32(g)>>15) & 7
	ag = c + 8
	goto S
T:
	ah = 0
	goto U
G:
	m.StepsLeft = d - 1
	Fn1543(m, 4, F)
	a = m.M
	d = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto J
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = d
	return G
y:
	s = 0
	bC = m.G1
	if bC == 2 {
		goto V
	}
	i = q
	j = c
	al = s
	am = s
	an = s
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	H = s
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	t = al
	u = am
	k = an
aa:
	bV = m.G1
	if u != 0 {
		goto ab
	}
	ap = 1
ac:
	if ap != 0 {
		goto ad
	}
	au = t
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 1
	cf = m.G1
	if cf == az {
		aC = q
		aD = r
		aE = az
		goto b
	}
	aA = ay
	goto z
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bH
	j = bL
	al = bI
	am = bJ
	an = bK
	goto W
i:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	ay = 0
	goto h
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	H = bS
	goto Y
Z:
	bU = m.G0
	ao = bU - 16
	m.G0 = ao
	t = 6
	u = base.B2i32(i == j)
	k = ao
	goto aa
ab:
	ap = bV
	goto ac
ad:
	bW = m.G1
	aq = 0
	if base.B2i32(bW == aq)|base.B2i32(H == aq) != 0 {
		goto ag
	}
	l = t
ah:
	bZ = m.G1
	if bZ != 0 {
		goto ai
	}
	I = base.B2i32(l != 10)
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
al:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	ar = l
an:
	K = ar
ao:
	b4 = m.G1
	if b4 != 0 {
		goto ap
	}
	if K&-3 != 0 {
		goto aq
	}
	as = 0
ar:
	at = as
as:
	au = at
	goto ae
ag:
	m.StepsLeft = d - 1
	bX = Fn4917(m, i, j)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		av = t
		aw = u
		ax = 0
		goto i
	}
	l = bX
	goto ah
ai:
	I = u
	goto aj
ak:
	if I != 0 {
		K = l
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto al
am:
	J = 1
	m.StepsLeft = d - 1
	b2 = Fn5050(m, i, 140, J, k)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == J {
		av = l
		aw = I
		ax = J
		goto i
	}
	ar = b2
	goto an
ap:
	at = K
	goto as
aq:
	as = 6
	goto ar
af:
	m.G0 = k + 16
	ay = au
	goto h
r:
	m.StepsLeft = d
	return aB
}
func Fn2739(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, v, aG, aH, aI, g, S, T, aJ, aK, aL int32
	var aM, aN, aO, aP, k, aQ, aR, U, l, f, aS, V, W, X, Y, Z int32
	var w, n, aT, aa, x, aU, aV, aW, aX, aY, y, aZ, a0, a1, h, ab int32
	var ac, a2, a3, a4, a5, a6, a7, a8, z, a9, ba, bb, o, A, bc, ad int32
	var bd, be, c, bf, bg, bh, ae, bi, bj, af, ag, B, ah, bk, ai, aj int32
	var ak, al, bl, bm, bn, bo, bp, bq, C, br, bs, bt, am, bu, D, bv int32
	var d, an, bw, p, bx, ao, ap, aq, E, by, bz, ar, bA, F, bB, e int32
	var q, bC, G, bD, as, bE, bF, bG, bH, bI, i, bJ, bK, bL, bM, bN int32
	var r, H, s, I, J, bO, bP, bQ, bR, bS, bT, bU, K, bV, at, bW int32
	var bX, L, bY, bZ, N, b0, b1, au, b2, av, b3, aw, ax, ay, b4, b5 int32
	var b6, b7, b8, b9, j, ca, cb, cc, az, cd, aA, t, ce, O, P, Q int32
	var cf, cg, ch, ci, cj, ck, R, cl, cm, cn int32
	u = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = l0
	S = u
	T = u
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	k = u
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	l = S
	f = T
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	w = g
	n = l
o:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(k == aa) != 0 {
		goto p
	}
	D = w
q:
	bv = m.G1
	if bv == 0 {
		t = D
		goto a
	}
	d = D
	an = n
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	p = base.B2i32(d == 0)
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	E = p
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	F = d
x:
	bB = m.G1
	if bB == 0 {
		t = F
		goto a
	}
	e = F
	q = E
b:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	G = q
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aA = e
B:
	t = aA
a:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = aG
	S = aI
	T = aH
	goto i
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = f
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto k
l:
	aR = m.G0
	U = aR - 16
	m.G0 = U
	l = base.B2i32(g&1 == 0)
	f = U
	goto m
n:
	if l != 0 {
		d = g
		an = l
		goto r
	}
	V = 1
	W = g >> (uint(V) % 32)
	X = W - V
	Y = base.B2i32(W < -1073741823)
	if Y != 0 {
		w = Y
		n = X
		goto o
	}
	Z = 1
	t = X<<(uint(Z)%32) | Z
	goto a
p:
	x = 0
	aU = m.G1
	if aU == 2 {
		goto D
	}
	h = n
	ab = x
	ac = x
E:
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	z = x
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	o = ab
	A = ac
I:
	bc = m.G1
	ad = 0
	if base.B2i32(bc == ad)|base.B2i32(z == ad) != 0 {
		goto J
	}
	c = o
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto N
	}
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		O = w
		P = n
		Q = 0
		goto c
	}
	D = am
	goto q
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = aZ
	ab = a1
	ac = a0
	goto E
e:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = al
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	am = 0
	goto d
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	z = a8
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	o = bb
	A = ba
	goto I
J:
	m.StepsLeft = b - 1
	bd = Fn1440(m, o, A, 10, 20)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		ak = o
		al = 0
		goto e
	}
	c = bd
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg&-253953 | 57344
	goto M
N:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		ak = c
		al = ae
		goto e
	}
	goto O
P:
	af = h >> 31
	ag = af ^ h - af
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&16384 != 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	ai = B
	aj = 1
R:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aj
	if h < 0 {
		goto S
	}
T:
	am = c
	goto d
Q:
	ah = B&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = ah
	aj = ag
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai & -8193
	goto T
s:
	p = an
	goto t
u:
	if p != 0 {
		e = d
		q = p
		goto b
	}
	ao = d & 2
	if ao != 0 {
		e = d
		q = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		e = d
		q = aq
		goto b
	}
	E = aq
	goto v
w:
	m.StepsLeft = b - 1
	bz = Fn402(m, d, 3)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bA = m.G1
	if bA == ar {
		O = d
		P = E
		Q = ar
		goto c
	}
	F = bz
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 45
	G = f + 8
	goto z
A:
	as = 0
	bE = m.G1
	if bE == 2 {
		goto U
	}
	r = 1633
	H = 3
	s = e
	I = G
	J = as
V:
	bO = m.G1
	if bO == 2 {
		goto W
	}
	K = as
X:
	bV = m.G1
	at = 0
	if base.B2i32(bV == at)|base.B2i32(K == at) != 0 {
		goto Y
	}
	L = s
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	N = J
ab:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
	av = r
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		O = e
		P = G
		Q = 2
		goto c
	}
	aA = az
	goto B
U:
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
	r = bJ
	H = bN
	s = bK
	I = bL
	J = bM
	goto V
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ay
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ax
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	az = 0
	goto f
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	K = bU
	goto X
Y:
	m.StepsLeft = b - 1
	bW = Fn1459(m, s)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aw = s
		ax = J
		ay = 0
		goto g
	}
	L = bW
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	N = bZ
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn4446(m, r, H, L, I, 0, N)
	a = m.M
	b = m.StepsLeft
	au = 1
	b2 = m.G1
	if b2 == au {
		aw = L
		ax = N
		ay = au
		goto g
	}
	av = b1
	goto ad
ae:
	az = av
	goto f
C:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn2663(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn2663(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn2657(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn2663(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn4903(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn2670(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn2670(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn2657(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn2670(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn4903(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, s, T, U, V, t, u, A, W, X, Y int32
	var Z, aa, ab, ac, f, ad, ae, i, j, e, af, B, C, ag, ah, v int32
	var ai, aj, c, k, ak, al, l, am, an, D, ao, n, ap, E, w, aq int32
	var ar, as, F, x, G, at, d, H, au, av, I, g, J, h, K, L int32
	var N, y, aw, ax, ay, o, p, q, az, aA, aB, aC, aD, aE, z, aF int32
	var aG, aH int32
	r = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	t = l0
	u = r
	A = r
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	f = r
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	j = t
	e = A
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(f == B) != 0 {
		goto j
	}
	v = u
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	c = j
	k = v
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	l = k
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	n = l
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	w = n
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	F = c
u:
	x = F
	G = w
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	d = x
	H = G
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	y = H
z:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(s)+8))
	V = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = T
	u = V
	A = U
	goto e
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto g
h:
	ae = m.G0
	i = ae - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	j = i + 12
	e = i
	goto i
j:
	C = 1
	m.StepsLeft = b - 1
	ag = Fn2862(m, j, C)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == C {
		o = j
		p = u
		q = 0
		goto a
	}
	v = ag
	goto k
l:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = aj
	k = base.B2i32(v == 4)
	goto m
n:
	if k != 0 {
		x = c
		G = k
		goto v
	}
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	l = al
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn2825(m, c, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ao = m.G1
	if ao == D {
		o = c
		p = l
		q = D
		goto a
	}
	n = an
	goto q
r:
	E = base.B2i32(n == 0)
	if n == 0 {
		d = c
		H = E
		goto x
	}
	w = E
	goto s
t:
	m.StepsLeft = b - 1
	ar = Fn2845(m, c, 4, 16791325, 3393)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		o = c
		p = w
		q = 2
		goto a
	}
	F = ar
	goto u
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
y:
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	g = d + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 0 {
		goto D
	}
E:
	N = 0
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	y = av
	goto z
c:
	switch d {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if d&1 != 0 {
		goto I
	}
	I = 17865128
J:
	g = I
	goto b
H:
	g = 17863912
	goto b
G:
	g = 17863908
	goto b
I:
	I = 17863836
	goto J
D:
	h = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(K&8223 == 8194) != 0 {
		goto L
	}
	if K&31 != 28 {
		N = h
		goto F
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if L != 0 {
		h = L
		goto K
	}
	goto E
A:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16791301, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		o = d
		p = y
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, l, n, G, ad, aR int32
	var aS, aT, aU, aV, aW, aX, o, aY, aZ, ae, f, a0, af, ag, a1, a2 int32
	var a3, a4, a5, ah, a6, a7, c, ai, a8, a9, ba, bb, bc, bd, be, i int32
	var bf, bg, H, bh, aj, I, bi, ak, al, bj, bk, p, bl, am, bm, bn int32
	var an, bo, q, bp, bq, r, br, bs, bt, s, bu, bv, bw, t, bx, u int32
	var v, w, by, bz, bA, bB, bC, bD, ao, bE, bF, bG, ap, bH, d, bI int32
	var x, y, bJ, bK, aq, bL, J, bM, bN, bO, ar, K, as, at, au, bP int32
	var bQ, av, bR, L, z, bS, A, bT, bU, bV, bW, bX, g, bY, bZ, b0 int32
	var b1, b2, b3, N, B, O, j, P, aw, b4, b5, b6, b7, b8, b9, ca int32
	var Q, cb, cc, e, R, C, S, D, cd, ax, T, ce, ay, az, cf, cg int32
	var U, ch, ci, V, W, cj, ck, aA, cl, aB, cm, aC, aD, aE, aF, cn int32
	var co, cp, cq, cr, cs, h, ct, cu, cv, aG, cw, X, cx, Y, cy, aH int32
	var cz, cA, Z, aa, ab, ac, cB, cC, cD, cE, cF, cG, E, cH, cI, cJ int32
	F = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	l = l0
	n = l1
	G = F
	ad = F
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	o = F
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	f = ad
m:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(o == af) != 0 {
		goto n
	}
	d = n
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	x = l
	y = G
q:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	J = y
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	L = x
	z = d
u:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	X = z
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aN
	n = aQ
	G = aO
	ad = aP
	goto i
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ac
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = aX
	goto k
l:
	aZ = m.G0
	ae = aZ - 16
	m.G0 = ae
	f = ae
	goto m
n:
	ag = 0
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	c = n
	ai = ag
z:
	a8 = m.G1
	if a8 == 2 {
		goto A
	}
	i = ag
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	H = ai
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	I = H
F:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(i == ak) != 0 {
		goto G
	}
	p = I
H:
	bl = m.G1
	if p != 0 {
		goto I
	}
	am = 1
J:
	if am == 0 {
		t = c
		goto d
	}
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 1) != 0 {
		goto K
	}
	q = c
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	r = p
N:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	s = q
P:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	t = s
d:
	bx = m.G1
	if bx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		Z = l
		aa = n
		ab = G
		ac = 0
		goto c
	}
	d = ap
	goto o
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c = a6
	ai = a7
	goto z
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = u
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	ap = 0
	goto e
A:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto B
C:
	m.StepsLeft = b - 1
	bg = Fn1042(m, c, 17120188)
	a = m.M
	b = m.StepsLeft
	H = bg
	goto D
E:
	if H != 0 {
		t = c
		goto d
	}
	m.StepsLeft = b - 1
	aj = Fn1042(m, c, 17120260)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		t = c
		goto d
	}
	I = aj
	goto F
G:
	al = 1
	m.StepsLeft = b - 1
	bj = Fn5007(m, c, 3457, al)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == al {
		u = c
		v = I
		w = 0
		goto b
	}
	p = bj
	goto H
I:
	am = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = Fn3987(m, 16857097, 27)
	a = m.M
	b = m.StepsLeft
	an = 1
	bo = m.G1
	if bo == an {
		u = c
		v = p
		w = an
		goto b
	}
	q = bn
	goto L
M:
	bq = *(*int32)(unsafe.Add(a, _consts[15]))
	r = bq
	goto N
O:
	m.StepsLeft = b - 1
	bs = Fn1020(m, r, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = q
		v = r
		w = 2
		goto b
	}
	s = bs
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1138(m, s)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		u = s
		v = r
		w = 3
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ap = t
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	x = 2
	y = f + 8
	goto q
r:
	m.StepsLeft = b - 1
	bK = Fn172(m, 0, 2, y)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bL = m.G1
	if bL == aq {
		Z = x
		aa = d
		ab = y
		ac = aq
		goto c
	}
	J = bK
	goto s
t:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN&31 != 12 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 < uint32(bO-1) {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar == 0 {
		goto a
	}
	K = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17120188 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if as != 0 {
		K = as
		goto U
	}
a:
	at = 0
W:
	if at != 0 {
		goto X
	}
	av = x
Y:
	bR = *(*int32)(unsafe.Add(a, _consts[52]))
	L = av
	z = bR
	goto u
V:
	at = 1
	goto W
X:
	au = 16
	bP = *(*int32)(unsafe.Add(a, uint32(d+au)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+au))))
	av = bQ & 2
	goto Y
v:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto Z
	}
	N = z
	B = 3089
	O = A
	j = 1915
	P = J
	aw = A
aa:
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	Q = A
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
	C = N
	S = O
	D = aw
ae:
	cd = m.G1
	if C != 0 {
		goto af
	}
	ax = 1
ag:
	T = 0
	ce = m.G1
	if base.B2i32(ce == T)|base.B2i32(Q == T) != 0 {
		goto ah
	}
	ay = T
ai:
	if ay != 0 {
		goto aj
	}
	U = S
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	V = C
	W = B
am:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(Q == 1) != 0 {
		goto an
	}
	aB = j
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		Z = L
		aa = z
		ab = J
		ac = 2
		goto c
	}
	X = aG
	goto w
Z:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 24
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	N = bY
	B = bZ
	O = b0
	j = b1
	P = b2
	aw = b3
	goto aa
g:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aF
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	aG = 0
	goto f
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	Q = ca
	goto ac
ad:
	cc = m.G0
	e = cc - 32
	m.G0 = e
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	C = base.B2i32(j == R)
	S = R
	D = e
	goto ae
af:
	ax = cd
	goto ag
ah:
	ay = ax
	goto ai
aj:
	az = 0
	m.StepsLeft = b - 1
	cf = Fn2940(m, j, P, az, -1)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aC = C
		aD = B
		aE = S
		aF = az
		goto g
	}
	U = cf
	goto ak
al:
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	V = D + 12
	W = ci
	goto am
an:
	m.StepsLeft = b - 1
	ck = Fn5061(m, 2859, V, U, W)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cl = m.G1
	if cl == aA {
		aC = V
		aD = W
		aE = U
		aF = aA
		goto g
	}
	aB = ck
	goto ao
ap:
	m.G0 = D + 32
	aG = aB
	goto f
x:
	Y = 16
	cy = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	aH = cy + Y
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cA = cz&253 | L
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cA)
	m.G0 = f + Y
	m.StepsLeft = b
	return X
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, u, N, O, P, g, d, y, Q, R, S, T int32
	var U, V, W, e, X, o, Y, z, p, v, Z, aa, c, f, ab, ac int32
	var A, B, ad, ae, af, h, ag, q, ah, C, ai, aj, r, ak, al, am int32
	var D, s, t, i, an, ao, ap, w, E, F, aq, G, ar, as, j, k int32
	var l, n, at, au, av, aw, ax, ay, x, az, aA, aB int32
	H = m.G1
	if H == 2 {
		goto c
	}
	g = l0
	d = l1
	y = l2
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = 0
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	o = base.B2i32(2 <= uint32(g))
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	p = g
	v = o
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	c = p
	f = v
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(e == A) != 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	af = m.G1
	if af != 0 {
		goto s
	}
	h = base.B2i32(c&1 == 0)
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
	q = c
v:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	aj = m.G1
	if aj == 0 {
		goto y
	}
	r = q
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	D = f
B:
	s = r
	t = h
	i = D
b:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	w = s
	E = t
	F = i
F:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	as = m.G1
	if as == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	g = N
	d = O
	y = P
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
	goto f
g:
	o = y
	goto h
i:
	if o != 0 {
		w = g
		E = d
		F = o
		goto F
	}
	z = 1
	p = base.B2i32(g != z)
	v = z
	goto j
k:
	if p != 0 {
		s = p
		t = d
		i = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aa
	f = 0
	goto l
m:
	switch c {
	case 0:
	default:
		goto r
	case 6:
		s = c
		t = d
		i = f
		goto b
	}
	goto n
o:
	B = 1
	m.StepsLeft = b - 1
	Fn5889(m, B)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == B {
		j = c
		k = d
		l = f
		n = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h = d
	goto t
u:
	if h != 0 {
		r = c
		goto z
	}
	q = c >> 1
	goto v
w:
	m.StepsLeft = b - 1
	Fn5889(m, q)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		j = q
		k = h
		l = f
		n = C
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	al = Fn2657(m, r)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		j = r
		k = h
		l = f
		n = 2
		goto a
	}
	D = al
	goto B
C:
	m.StepsLeft = b - 1
	Fn5889(m, i)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		j = s
		k = t
		l = i
		n = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	G = 1
	m.StepsLeft = b - 1
	Fn4903(m, w, 0, G)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == G {
		j = w
		k = E
		l = F
		n = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3188(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, U, V, W, X, Y, g, Z, aa, ab, ac, o, D, E, p, ad int32
	var ae, af, ag, ah, ai, aj, q, ak, al, F, am, an, G, c, b, r int32
	var ao, ap, h, aq, H, ar, as, s, at, t, au, I, i, u, v, av int32
	var J, aw, ax, ay, az, aA, j, aB, aC, aD, aE, w, x, y, K, aF int32
	var aG, aH, aI, aJ, aK, aL, L, aM, aN, e, z, A, aO, N, B, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, a0, O, a1, a2, a3 int32
	var f, a4, P, C, a5, Q, R, S, T, a6, a7, a8, a9, ba, bb, l int32
	var bc, bd, be int32
	_ = aP
	n = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	o = l0
	D = l1
	E = n
	p = n
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	q = n
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	c = o
	b = D
	r = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	h = r
l:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(q == H) != 0 {
		goto m
	}
	s = c
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	i = s
	u = h
	v = p
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	f = i
a:
	a4 = m.G1
	if a4 != 0 {
		goto u
	}
	P = 6
v:
	C = P
b:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = Z
	D = ac
	E = aa
	p = ab
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	q = aj
	goto h
i:
	al = m.G0
	F = al - 32
	m.G0 = F
	am = *(*int32)(unsafe.Add(a, uint32(o+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+16)))
	G = *(*int32)(unsafe.Add(a, uint32(an-12)))
	c = G
	b = F
	r = base.B2i32(G == 0)
	goto j
k:
	if r != 0 {
		f = c
		goto a
	}
	if c&3 != 0 {
		f = c
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ap&1 != 0 {
		f = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2006
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2007
	h = b + 16
	goto l
m:
	m.StepsLeft = d - 1
	ar = Fn3149(m, c, h)
	a = m.M
	d = m.StepsLeft
	as = m.G1
	if as == 1 {
		Q = c
		R = h
		S = p
		T = 0
		goto c
	}
	s = ar
	goto n
o:
	if s != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = base.B2i32(t == 0)
	if t == 0 {
		f = au
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2008
	i = I
	u = t
	v = b + 8
	goto p
x:
	C = 0
	goto b
q:
	J = 0
	aw = m.G1
	if aw == 2 {
		goto y
	}
	w = u
	x = 2009
	y = v
	K = J
z:
	aF = m.G1
	if aF == 2 {
		goto A
	}
	L = J
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	z = x
	A = K
D:
	aO = m.G1
	N = 0
	if base.B2i32(aO == N)|base.B2i32(L == N) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	a1 = m.G1
	if a1 == O {
		Q = i
		R = u
		S = v
		T = O
		goto c
	}
	goto r
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = aB
	x = aC
	y = aD
	K = aE
	goto z
H:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	goto d
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = aL
	goto B
C:
	aN = m.G0
	e = aN - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	z = e + 8
	A = e
	goto D
E:
	B = 0
	m.StepsLeft = d - 1
	aP = Fn3958(m, w, 2338, B, z, B)
	a = m.M
	d = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto H
	}
	goto F
G:
	m.G0 = A + 16
	goto d
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 != 0 {
		C = i
		goto b
	}
	goto t
u:
	P = f
	goto v
w:
	m.G0 = b + 32
	m.StepsLeft = d
	return C
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, l, an, ao, ap, aq, e, f, E, F, ar, as int32
	var at, au, av, aw, ax, g, ay, G, h, n, az, aA, H, aB, aC, I int32
	var d, aD, o, aE, aF, i, aG, aH, J, aI, K, aJ, j, p, L, aK int32
	var aL, w, aM, aN, aO, aP, aQ, x, aR, aS, aT, k, N, O, aU, aV int32
	var aW, aX, aY, aZ, a0, y, a1, a2, a3, q, z, a4, P, a5, a6, c int32
	var a7, a8, a9, Q, ba, bb, R, S, A, T, bc, U, V, W, X, bd int32
	var be, bf, bg, bh, bi, B, bj, bk, bl, Y, bm, Z, C, bn, aa, ab int32
	var ac, bo, ad, bp, bq, br, bs, bt, bu, bv, ae, bw, bx, by, bz, bA int32
	var bB, bC, af, bD, bE, D, bF, ag, bG, bH, bI, bJ, bK, bL, bM, ah int32
	var bN, bO, bP, bQ, bR, bS, bT, r, s, t, u, bU, bV, bW, bX, bY int32
	var bZ, v, b0, b1, b2 int32
	ai = m.G1
	if ai == 2 {
		goto d
	}
	e = l0
	f = l1
	E = l2
	F = l3
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = 0
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	h = E
	n = F
i:
	az = m.G1
	if az|n == 0 {
		d = h >> 1
		goto j
	}
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(g == H) != 0 {
		goto k
	}
	I = h
l:
	d = I
j:
	aD = m.G1
	if aD != 0 {
		goto m
	}
	o = base.B2i32(d <= 0)
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	i = o
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	K = e
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	j = K
	p = d
t:
	L = 1
	aK = m.G1
	if aK|p == 0 {
		C = j<<(uint(L)%32) | L
		goto u
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	Z = p
w:
	C = Z
u:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	aa = j
	ab = C
	ac = i
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = an
	f = ao
	E = ap
	F = aq
	goto e
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = u
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	h = G
	n = base.B2i32(G&1 == 0)
	goto i
k:
	m.StepsLeft = b - 1
	aB = Fn2657(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		r = e
		s = h
		t = n
		u = 0
		goto a
	}
	I = aB
	goto l
m:
	o = n
	goto n
o:
	if o != 0 {
		aa = e
		ab = d
		ac = o
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = aF
	goto p
q:
	m.StepsLeft = b - 1
	aH = Fn183(m, i, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		r = e
		s = d
		t = i
		u = J
		goto a
	}
	K = aH
	goto r
s:
	j = d - 1
	p = base.B2i32(1073741824 < uint32(d))
	goto t
v:
	w = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	k = j
	N = w
	O = w
D:
	aU = m.G1
	if aU == 2 {
		goto E
	}
	y = w
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	q = N
	z = O
H:
	a4 = m.G1
	P = 0
	if base.B2i32(a4 == P)|base.B2i32(y == P) != 0 {
		goto I
	}
	c = q
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
L:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(y == 1) != 0 {
		goto M
	}
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		r = j
		s = p
		t = i
		u = 2
		goto a
	}
	Z = Y
	goto w
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = aR
	N = aT
	O = aS
	goto D
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	Y = 0
	goto b
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = a0
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	q = a3
	z = a2
	goto H
I:
	m.StepsLeft = b - 1
	a5 = Fn1440(m, q, z, 10, 20)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		W = q
		X = 0
		goto c
	}
	c = a5
	goto J
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8&-253953 | 57344
	goto L
M:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	ba = m.G1
	if ba == Q {
		W = c
		X = Q
		goto c
	}
	goto N
O:
	R = k >> 31
	S = R ^ k - R
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = S
	U = A
	V = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = V
	if k < 0 {
		goto R
	}
S:
	Y = c
	goto b
P:
	T = A&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = T
	V = S
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = U & -8193
	goto S
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b
	return 2
z:
	ad = 0
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ae = ad
U:
	bw = m.G1
	if bw == 2 {
		goto V
	}
	af = ad
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	D = ae
Y:
	bF = m.G1
	ag = 0
	if base.B2i32(bF == ag)|base.B2i32(af == ag) != 0 {
		goto Z
	}
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
ac:
	bS = m.G1
	if bS == 1 {
		r = aa
		s = ab
		t = ac
		u = 3
		goto a
	}
	goto A
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = bv
	goto U
ad:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ah
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = D
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ah
	goto ac
V:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	af = bC
	goto W
X:
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	D = bE
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5134(m, D, 2)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3369(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, a3, a4, a5, a6, a7, Z, a8, a9, ba, j, aa, ab, bb, bc, bd int32
	var be, bf, bg, bh, g, bi, ax, ay, bj, bk, bl, bm, bn, ac, bo, bp int32
	var bq, I, ad, az, br, bs, bt, bu, bv, bw, bx, aA, by, bz, ae, bA int32
	var aB, bB, bC, aC, bD, bE, bF, bG, bH, bI, bJ, af, bK, bL, bM, aD int32
	var bN, e, bO, bP, J, bQ, ag, bR, bS, bT, bU, bV, ah, bW, bX, bY int32
	var K, L, z, bZ, b0, b1, b2, b3, b4, b5, h, b6, aE, ai, b7, b8 int32
	var N, b9, ca, aF, cb, c, cc, cd, A, ce, aG, cf, cg, ch, aH, x int32
	var ci, cj, aj, ck, aI, aJ, O, cl, cm, cn, P, co, B, ak, cp, cq int32
	var cr, C, cs, ct, al, cu, cv, cw, am, cx, aK, aL, aM, cy, cz, cA int32
	var aN, Q, cB, k, l, n, o, cC, cD, cE, cF, cG, cH, an, cI, cJ int32
	var cK, aO, aP, cL, f, cM, aQ, cN, cO, cP, cQ, R, cR, ao, cS, cT int32
	var cU, cV, cW, ap, cX, cY, cZ, S, T, D, c0, c1, c2, c3, c4, c5 int32
	var c6, i, c7, aR, aq, c8, c9, U, da, db, aS, dc, d, dd, de, E int32
	var df, aT, dg, dh, di, aU, y, dj, dk, ar, dl, aV, aW, V, dm, dn int32
	var do, W, dp, F, as, dq, dr, ds, G, dt, du, at, dv, dw, dx, au int32
	var dy, aX, aY, aZ, dz, dA, dB, a0, X, dC, p, q, r, s, dD, dE int32
	var dF, dG, dH, dI, av, dJ, dK, dL, a1, dM, H, dN, dO, dP, dQ, dR int32
	var dS, dT, a2, dU, dV, dW, t, u, v, w, dX, dY, dZ, d0, d1, d2 int32
	var aw, d3, d4, d5 int32
	_, _, _, _ = cN, dO, dR, dU
	Y = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	j = l0
	aa = Y
	ab = Y
j:
	bb = m.G1
	if bb == 2 {
		goto k
	}
	g = Y
l:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(g == ax) != 0 {
		goto m
	}
	e = ab
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	J = aa
p:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	f = J
r:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	R = j
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	H = R
x:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto y
	}
z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 5) != 0 {
		goto A
	}
B:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto C
	}
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j = a8
	aa = ba
	ab = a9
	goto j
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = w
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = t
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = v
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	m.StepsLeft = b
	return 0
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto l
m:
	ay = 0
	bj = m.G1
	if bj == 2 {
		goto F
	}
	I = 16909121
	ad = 1
	az = ay
G:
	br = m.G1
	if br == 2 {
		goto H
	}
	aA = ay
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	ae = az
K:
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(aA == aB) != 0 {
		goto L
	}
	aC = I
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		t = j
		u = aa
		v = ab
		w = 0
		goto a
	}
	e = aD
	goto n
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	I = bo
	ad = bp
	az = bq
	goto G
O:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	aD = 0
	goto f
H:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aA = bx
	goto I
J:
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = bz
	goto K
L:
	m.StepsLeft = b - 1
	bB = Fn4007(m, ae, I, ad, 2)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto O
	}
	aC = bB
	goto M
N:
	aD = aC
	goto f
o:
	bP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	J = bP
	goto p
q:
	ag = 0
	bR = m.G1
	if bR == 2 {
		goto P
	}
	K = J
	L = ag
	z = ag
Q:
	bZ = m.G1
	if bZ == 2 {
		goto R
	}
	h = ag
S:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(h == aE) != 0 {
		goto T
	}
	N = K
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
	c = N
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	A = L
Y:
	ce = m.G1
	if A != 0 {
		goto Z
	}
	aG = 1
aa:
	if aG != 0 {
		goto ab
	}
	x = A
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	aj = z
ae:
	ck = m.G1
	if ck|aj == 0 {
		goto af
	}
	O = aj
ag:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	P = x
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	B = P
	ak = O
ak:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 4) != 0 {
		goto al
	}
	C = ak
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
	al = B
ao:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
	am = al
aq:
	cx = m.G1
	if am != 0 {
		goto ar
	}
	aK = 1
as:
	if aK == 0 {
		Q = c
		goto d
	}
	aL = am
	aM = C
at:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	aN = c
av:
	Q = aN
d:
	cB = m.G1
	if cB == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = 1
	cL = m.G1
	if cL == aP {
		t = j
		u = J
		v = e
		w = aP
		goto a
	}
	f = aO
	goto r
P:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = bW
	L = bY
	z = bX
	goto Q
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = o
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aO = 0
	goto g
R:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	h = b5
	goto S
T:
	ai = 0
	m.StepsLeft = b - 1
	b7 = Fn5004(m, K, 2801, ai, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = K
		l = L
		n = z
		o = ai
		goto b
	}
	N = b7
	goto U
V:
	m.StepsLeft = b - 1
	ca = Fn4036(m, N)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cb = m.G1
	if cb == aF {
		k = N
		l = L
		n = z
		o = aF
		goto b
	}
	c = ca
	goto W
X:
	m.StepsLeft = b - 1
	cd = Fn650(m)
	a = m.M
	b = m.StepsLeft
	A = cd
	goto Y
Z:
	aG = ce
	goto aa
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
	aH = A
ay:
	x = aH
	goto ac
ax:
	m.StepsLeft = b - 1
	cg = Fn646(m)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = c
		l = A
		n = z
		o = 2
		goto b
	}
	aH = cg
	goto ay
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aj = base.B2i32(cj != 1)
	goto ae
af:
	m.StepsLeft = b - 1
	aI = Fn601(m, x)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(aI == 0)
	if aI == 0 {
		B = x
		ak = aJ
		goto ak
	}
	O = aJ
	goto ag
ah:
	m.StepsLeft = b - 1
	cm = Fn3995(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = x
		n = O
		o = 3
		goto b
	}
	P = cm
	goto ai
aj:
	if P == 0 {
		aL = P
		aM = O
		goto at
	}
	Q = c
	goto d
al:
	m.StepsLeft = b - 1
	cq = Fn606(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = c
		l = B
		n = ak
		o = 4
		goto b
	}
	C = cq
	goto am
an:
	ct = base.B2i32(B == C)
	if B == C {
		Q = c
		goto d
	}
	al = ct
	goto ao
ap:
	m.StepsLeft = b - 1
	cv = Fn3995(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		k = c
		l = al
		n = C
		o = 5
		goto b
	}
	am = cv
	goto aq
ar:
	aK = cx
	goto as
au:
	m.StepsLeft = b - 1
	cz = Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = c
		l = aL
		n = aM
		o = 6
		goto b
	}
	aN = cz
	goto av
aw:
	aO = Q
	goto g
s:
	aQ = 1
	m.StepsLeft = b - 1
	cN = Fn4020(m, f, 16892359, aQ)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aQ {
		t = j
		u = f
		v = e
		w = 2
		goto a
	}
	goto t
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	R = cQ
	goto v
w:
	ao = 0
	cS = m.G1
	if cS == 2 {
		goto az
	}
	S = R
	T = ao
	D = ao
aA:
	c0 = m.G1
	if c0 == 2 {
		goto aB
	}
	i = ao
aC:
	c7 = m.G1
	aR = 0
	if base.B2i32(c7 == aR)|base.B2i32(i == aR) != 0 {
		goto aD
	}
	U = S
aE:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 1) != 0 {
		goto aF
	}
	d = U
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	E = T
aI:
	df = m.G1
	if E != 0 {
		goto aJ
	}
	aT = 1
aK:
	if aT != 0 {
		goto aL
	}
	y = E
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	ar = D
aO:
	dl = m.G1
	if dl|ar == 0 {
		goto aP
	}
	V = ar
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 3) != 0 {
		goto aR
	}
	W = y
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	F = W
	as = V
aU:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(i == 4) != 0 {
		goto aV
	}
	G = as
aW:
	dt = m.G1
	if dt == 0 {
		goto aX
	}
	at = F
aY:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto aZ
	}
	au = at
a0:
	dy = m.G1
	if au != 0 {
		goto a1
	}
	aX = 1
a2:
	if aX == 0 {
		X = d
		goto e
	}
	aY = au
	aZ = G
a3:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 6) != 0 {
		goto a4
	}
	a0 = d
a5:
	X = a0
e:
	dC = m.G1
	if dC == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		t = R
		u = f
		v = e
		w = 3
		goto a
	}
	H = a1
	goto x
az:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	S = cX
	T = cZ
	D = cY
	goto aA
c:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = s
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = r
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	a1 = 0
	goto h
aB:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	i = c6
	goto aC
aD:
	aq = 0
	m.StepsLeft = b - 1
	c8 = Fn5004(m, S, 2801, aq, aq)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = S
		q = T
		r = D
		s = aq
		goto c
	}
	U = c8
	goto aE
aF:
	m.StepsLeft = b - 1
	db = Fn4036(m, U)
	a = m.M
	b = m.StepsLeft
	aS = 1
	dc = m.G1
	if dc == aS {
		p = U
		q = T
		r = D
		s = aS
		goto c
	}
	d = db
	goto aG
aH:
	m.StepsLeft = b - 1
	de = Fn650(m)
	a = m.M
	b = m.StepsLeft
	E = de
	goto aI
aJ:
	aT = df
	goto aK
aL:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(i == 2) != 0 {
		goto a7
	}
	aU = E
a8:
	y = aU
	goto aM
a7:
	m.StepsLeft = b - 1
	dh = Fn646(m)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		p = d
		q = E
		r = D
		s = 2
		goto c
	}
	aU = dh
	goto a8
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ar = base.B2i32(dk != 1)
	goto aO
aP:
	m.StepsLeft = b - 1
	aV = Fn601(m, y)
	a = m.M
	b = m.StepsLeft
	aW = base.B2i32(aV == 0)
	if aV == 0 {
		F = y
		as = aW
		goto aU
	}
	V = aW
	goto aQ
aR:
	m.StepsLeft = b - 1
	dn = Fn3995(m, d)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		p = d
		q = y
		r = V
		s = 3
		goto c
	}
	W = dn
	goto aS
aT:
	if W == 0 {
		aY = W
		aZ = V
		goto a3
	}
	X = d
	goto e
aV:
	m.StepsLeft = b - 1
	dr = Fn606(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		p = d
		q = F
		r = as
		s = 4
		goto c
	}
	G = dr
	goto aW
aX:
	du = base.B2i32(F == G)
	if F == G {
		X = d
		goto e
	}
	at = du
	goto aY
aZ:
	m.StepsLeft = b - 1
	dw = Fn3995(m, d)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		p = d
		q = at
		r = G
		s = 5
		goto c
	}
	au = dw
	goto a0
a1:
	aX = dy
	goto a2
a4:
	m.StepsLeft = b - 1
	dA = Fn4104(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		p = d
		q = aY
		r = aZ
		s = 6
		goto c
	}
	a0 = dA
	goto a5
a6:
	a1 = X
	goto h
y:
	m.StepsLeft = b - 1
	dO = Fn4082(m, f, H)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		t = H
		u = f
		v = e
		w = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	dR = Fn4082(m, e, f)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		t = H
		u = f
		v = e
		w = 5
		goto a
	}
	goto B
C:
	a2 = 1
	m.StepsLeft = b - 1
	dU = Fn4020(m, e, 16909086, a2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == a2 {
		t = H
		u = f
		v = e
		w = 6
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return e
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ar, as, at, au, av, j, aw, ax, ay, az, O, e, P, f, aA int32
	var aB, aC, aD, aE, aF, aG, w, aH, g, aI, c, aJ, aK, aL, aM, Q int32
	var aN, aO, x, aP, R, aQ, y, aR, aS, S, k, aT, T, U, z, aU int32
	var aV, l, n, h, d, aW, V, aX, A, aY, W, B, X, Y, C, D int32
	var Z, aZ, a0, o, p, E, q, a1, aa, a2, a3, a4, a5, a6, F, a7 int32
	var a8, a9, r, G, s, ba, bb, bc, bd, be, bf, bg, H, bh, ab, bi int32
	var bj, t, bk, ac, bl, bm, ad, ae, bn, bo, bp, bq, br, bs, I, bt int32
	var bu, bv, af, bw, ag, J, K, u, L, bx, ah, ai, aj, ak, by, bz int32
	var N, bA, al, bB, bC, am, an, ao, ap, aq, bD, bE, bF, bG, bH, bI int32
	var v, bJ, bK, bL int32
	i = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	O = l0
	e = l1
	P = i
	f = i
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	w = i
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	n = O
	h = P
	d = i
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	o = n
	p = e
	E = h
	q = f
o:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(w == aa) != 0 {
		goto p
	}
	ag = E
q:
	J = o
	K = p
	u = ag
	L = q
b:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	ah = J
	ai = K
	aj = u
	ak = L
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	N = ah
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = aw
	e = az
	P = ax
	f = ay
	goto i
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aq
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ap
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	m.StepsLeft = b
	return 0
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	goto k
l:
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = aI
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ != 0 {
		goto z
	}
A:
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM&2147418113 == 1717960705 {
		goto B
	}
	Q = c + 28
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(Q) < uint32(aN+aO<<2) {
		c = Q
		goto y
	}
d:
	T = g + 52
C:
	U = 2
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if z == 0 {
		l = U
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU&61440 != 8192 {
		l = U
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z+12)))
	l = aV
e:
	n = base.B2i32(l == 2)
	h = 2
	d = l
	goto m
a:
	aT = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if aT == k {
		goto d
	}
	T = k - 8
	goto C
B:
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if S == 0 {
		goto d
	}
	k = S
	goto a
D:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aP&2 != 0 {
		k = x
		goto a
	}
	R = x
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R-4)))
	y = aQ & -4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aR&2 == 0 {
		R = y
		goto E
	}
	k = y
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK != 0 {
		goto D
	}
	goto A
n:
	if n != 0 {
		J = n
		K = e
		u = h
		L = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aX = base.B2i32(V == 0)
	if V == 0 {
		ah = aX
		ai = e
		aj = h
		ak = f
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if aY == -1 {
		J = A
		K = e
		u = h
		L = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+20)))
	B = W << 2
	X = W
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = B - 4
	C = X - 1
	D = *(*int32)(unsafe.Add(a, uint32(B+(A-4))))
	if D != -1 {
		goto G
	}
	if 0 < C {
		B = Y
		X = C
		goto F
	}
G:
	if !(C <= 0) {
		Z = *(*int32)(unsafe.Add(a, uint32(d+28)))
		aZ = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
		a0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
		o = a0
		p = aZ - D
		E = Z
		q = D
		goto o
	}
	m.StepsLeft = b
	return 2
p:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	r = o
	G = q
	s = p
I:
	ba = m.G1
	if ba == 2 {
		goto J
	}
	H = 0
K:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(H == ab) != 0 {
		goto L
	}
	t = s
M:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bw = m.G1
	if bw == 1 {
		am = o
		an = p
		ao = E
		ap = q
		aq = 0
		goto c
	}
	ag = af
	goto q
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	r = a7
	G = a8
	s = a9
	goto I
g:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	af = 0
	goto f
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn4066(m, r, G, s)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		ad = s
		ae = 0
		goto g
	}
	t = bi
	goto M
N:
	m.StepsLeft = b - 1
	Fn4052(m, t, r)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bl = m.G1
	if bl == ac {
		ad = t
		ae = ac
		goto g
	}
	goto O
P:
	af = t
	goto f
r:
	m.StepsLeft = b
	return u
t:
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	N = bz
	goto u
v:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	bB = m.G1
	if bB == al {
		am = N
		an = ai
		ao = aj
		ap = ak
		aq = al
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, G, H, I, J, K, g, L, N, O, P, Q, c, j, h, d int32
	var t, R, S, T, U, V, W, X, n, Y, Z, k, aa, u, ab, ac int32
	var b, ad, o, ae, v, af, p, q, ag, w, ah, r, ai, aj, x, ak int32
	var f, al, y, z, l, am, A, B, an, C, D, E, F, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	s = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	j = l1
	h = l2
	d = l3
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	n = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	k = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(n == u) != 0 {
		goto i
	}
	b = j
j:
	ad = m.G1
	if ad != 0 {
		goto k
	}
	o = base.B2i32(uint32(h) <= uint32(b))
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	p = o
	q = k
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	r = p
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	f = c
r:
	al = m.G1
	if al != 0 {
		goto s
	}
	if uint32(d) < uint32(f+b) {
		goto t
	}
	y = f
u:
	if 0 < f {
		l = y
		goto a
	}
	if f <= -2 {
		l = d - b
		goto a
	}
	z = base.B2i32(uint32(b) < uint32(d))
v:
	l = z
a:
	am = m.G1
	if am != 0 {
		goto w
	}
	A = l + b
x:
	B = A
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = L
	j = Q
	h = N
	d = O
	t = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c+56)))
	k = Z
	goto h
i:
	m.StepsLeft = e - 1
	ab = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, h, d, c)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = j
		D = h
		E = k
		F = 0
		goto b
	}
	b = ab
	goto j
k:
	o = h
	goto l
m:
	if o != 0 {
		B = b
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = v
	q = base.B2i32(v != af)
	goto n
o:
	if uint32(b) < uint32(d) {
		goto A
	}
	w = 0
B:
	if q == 0 {
		l = w
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ah
	goto p
A:
	w = p
	goto B
q:
	m.StepsLeft = e - 1
	aj = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, d, c)
	a = m.M
	e = m.StepsLeft
	x = 1
	ak = m.G1
	if ak == x {
		C = b
		D = r
		E = q
		F = x
		goto b
	}
	f = aj
	goto r
s:
	z = f
	goto v
t:
	y = d - b
	goto u
w:
	A = b
	goto x
z:
	m.StepsLeft = e
	return B
}
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, O, P, c, Q, R, S, T, U, V, W, t, j int32
	var k, u, v, w, x, X, Y, Z, aa, ab, ac, ad, q, ae, af, y int32
	var d, z, f, A, B, C, ag, D, ah, l, g, n, ai, E, F, aj int32
	var ak, o, al, p, am, r, an, ao, h, ap, G, aq, H, s, ar, I int32
	var J, as, at, au, av, aw, ax, e, ay, az, aA int32
	i = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	t = l0
	j = l1
	k = l2
	u = l3
	v = i
	w = i
	x = i
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	q = i
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = t
	z = u
h:
	f = z
	A = v
	B = w
	C = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto j
	}
	l = A
	g = B
	n = C
k:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(q == E) != 0 {
		goto l
	}
	o = l
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	p = o
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	h = p
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
s:
	aq = m.G1
	if aq != 0 {
		goto t
	}
	H = 0
u:
	s = H
a:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 28
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = Q
	j = W
	k = R
	u = S
	v = T
	w = U
	x = V
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	q = ad
	goto f
g:
	af = m.G0
	y = af - 16
	m.G0 = y
	d = y
	z = -208
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	l = d + 12
	g = ah
	n = D
	goto k
l:
	F = 1
	m.StepsLeft = b - 1
	aj = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l, F, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == F {
		I = l
		J = 0
		goto b
	}
	o = aj
	goto m
n:
	if o != 0 {
		s = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	p = d + 12
	goto o
p:
	r = 1
	m.StepsLeft = b - 1
	an = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, r, k)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == r {
		I = p
		J = r
		goto b
	}
	h = an
	goto q
r:
	if h != 0 {
		s = h
		goto a
	}
	G = f + 8
	if G != 0 {
		f = G
		A = h
		B = g
		C = n
		goto i
	}
	goto s
t:
	H = h
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, A, B, C, D, E, e, F, G, H, I, J, K, h, b, i int32
	var c, p, q, L, N, O, P, Q, R, S, r, T, k, U, s, t int32
	var l, u, n, V, v, W, o, j, X, w, Y, Z, x, aa, ab, y int32
	var ac, z, ad, ae, af, ag, ah, ai, aj, ak, al, f, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	h = l0
	b = l1
	i = l2
	c = l3
	p = g
	q = g
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	r = g
e:
	T = m.G1
	if T != 0 {
		goto f
	}
	k = base.B2i32(b == 0)
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	l = p
	u = g
	n = k
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	o = l
	j = n
k:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(r == w) != 0 {
		goto l
	}
	x = h
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	y = j
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
q:
	z = y
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
a:
	af = m.G1
	if af == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h = F
	b = G
	i = H
	c = I
	p = K
	q = J
	goto c
u:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 24
	m.StepsLeft = d
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = S
	goto e
f:
	k = q
	goto g
h:
	if k != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(s)>>8) & 127
	l = t
	u = base.B2i32(uint32(t-24) < 7)
	n = s
	goto i
j:
	if u != 0 {
		y = n
		goto o
	}
	if l != 103 {
		goto a
	}
	v = b + 32
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	o = W
	j = v
	goto k
l:
	m.StepsLeft = d - 1
	Y = Fn3725(m, h, o, i, c)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	x = Y
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aq
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ab
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = as
	goto q
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z&32767 | ae<<15
	goto a
t:
	m.StepsLeft = d
	return b
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, B, C, D, E, c, F, G, H, I, J, K, h, o, p int32
	var g, s, t, L, N, O, P, Q, R, S, q, T, U, i, d, V int32
	var u, j, k, r, W, v, X, Y, Z, e, aa, ab, w, ac, l, ad int32
	var ae, af, x, ag, y, z, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	n = 0
	A = m.G1
	if A == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	g = l3
	s = n
	t = n
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	q = n
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	j = p
	k = s
	r = t
i:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(q == v) != 0 {
		goto j
	}
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	e = r
m:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	l = j
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = F
	o = G
	p = H
	g = I
	s = K
	t = J
	goto e
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 24
	m.StepsLeft = b
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	q = S
	goto g
h:
	U = m.G0
	i = U - 16
	m.G0 = i
	d = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&32512 != 4608 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if u != 0 {
		d = u
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	j = i + 12
	k = i
	r = d
	goto i
j:
	m.StepsLeft = b - 1
	Fn3784(m, h, j)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		y = r
		z = 0
		goto a
	}
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn3664(m, h, o, e, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	ac = m.G1
	if ac == w {
		y = e
		z = w
		goto a
	}
	l = ab
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae&32767 | af<<15
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(x)>>8)&127 - 19 {
	case 0, 2:
		goto r
	default:
	}
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
r:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x&32767 | ag<<15
	goto c
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, k int32
	var l, f, h, i, o, G, H, I, J, K, L, N, p, O, P, j int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag, ah, ai, aj, ak int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	k = l1
	l = l2
	f = l3
	h = l4
	i = l5
	o = n
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	p = n
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	j = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 28
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = z
	k = A
	l = B
	f = C
	h = D
	i = E
	o = F
	goto b
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 28
	m.StepsLeft = e
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(g+172)))
	j = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn2626(m, j, 6, 64)
	a = m.M
	e = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1536
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	r = g + 176
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ak
	m.StepsLeft = e
	return b
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, z, A, B, C, D, c, E, F, G, H, I, J, K, L, N int32
	var f, g, k, l, n, o, h, r, s, O, P, Q, R, S, T, U int32
	var t, V, W, u, X, p, q, i, Y, v, Z, aa, b, ab, w, x int32
	var ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var y, an, ao int64
	j = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	f = l0
	g = l1
	k = l2
	l = l3
	n = l4
	o = l5
	h = l6
	r = j
	s = j
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	t = j
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	p = g
	q = r
	i = s
f:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(t == v) != 0 {
		goto g
	}
	b = p
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 36
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = E
	g = F
	k = G
	l = H
	n = I
	o = J
	h = K
	r = N
	s = L
	goto b
j:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 36
	m.StepsLeft = e
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	t = U
	goto d
e:
	W = base.B2i32(g == 150)
	if g == 150 {
		goto k
	}
	u = 36
l:
	X = *(*int32)(unsafe.Add(a, uint32(f+172)))
	p = W
	q = X
	i = u
	goto f
k:
	u = 40
	goto l
g:
	m.StepsLeft = e - 1
	Z = Fn2626(m, q, i, 36)
	a = m.M
	e = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto j
	}
	b = Z
	goto h
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i << 8 & 32512
	an = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	w = f + 176
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac&32767 | ad<<15
	m.StepsLeft = e
	return b
}
func Fn3771(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, j, at, au, av, aw, ax, d, v, L, N int32
	var O, ay, az, aA, aB, aC, aD, aE, w, aF, aG, g, P, x, aH, aI int32
	var Q, o, h, p, q, aJ, R, i, aK, aL, aM, aN, aO, e, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, b, k, y, r, z, S, T, U, A int32
	var aY, aZ, a0, a1, a2, a3, a4, B, a5, a6, V, a7, a8, a9, W, X int32
	var ba, bb, s, t, C, D, bc, Y, bd, be, Z, bf, aa, bg, ab, bh int32
	var bi, bj, u, E, F, G, bk, bl, ac, bm, ad, bn, ae, af, ag, ah int32
	var ai, bo, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, H, bA int32
	var bB, bC, I, J, K, bD, aj, bE, bF, ak, al, am, an, bG, bH, bI int32
	var bJ, bK, bL, l, bM, bN, bO int32
	n = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	d = l0
	v = l1
	L = n
	N = n
	O = n
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	w = n
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	o = v
	h = L
	p = N
	q = O
j:
	aJ = m.G1
	R = 0
	if base.B2i32(aJ == R)|base.B2i32(w == R) != 0 {
		goto k
	}
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	H = o
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = d
	J = H
	K = q
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
a:
	bF = m.G1
	if bF == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = at
	v = au
	L = av
	N = ax
	O = aw
	goto f
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = an
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = p
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = c
	return
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto h
i:
	aG = m.G0
	g = aG - 32
	m.G0 = g
	P = d + 116
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	aH = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+40)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aI - Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aH - Q
	o = g + 16
	h = g
	p = x
	q = P
	goto j
k:
	i = 0
	aK = m.G1
	if aK == 2 {
		goto t
	}
	b = d
	k = o
	y = 16804314
	r = h
	z = i
	S = i
	T = i
	U = i
	A = i
u:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	B = i
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	s = k
	t = S
	C = T
	D = U
y:
	bc = m.G1
	Y = 0
	if base.B2i32(bc == Y)|base.B2i32(B == Y) != 0 {
		goto z
	}
	Z = s
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	u = b
	E = Z
	F = z
	G = A
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
	ad = u
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
c:
	bx = m.G1
	if bx == 1 {
		ak = d
		al = o
		am = q
		an = 0
		goto b
	}
	goto l
t:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aP
	k = aX
	y = aQ
	r = aR
	z = aS
	S = aT
	T = aU
	U = aV
	A = aW
	goto u
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	goto c
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	B = a4
	goto w
x:
	a6 = m.G0
	V = a6 - 16
	m.G0 = V
	if k != 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	W = a8 - a9
	X = b + 116
H:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+148)))
	s = bb
	t = V
	C = W
	D = ba
	goto y
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	W = a7
	X = k + 8
	goto H
z:
	m.StepsLeft = c - 1
	bd = Fn1903(m, s)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		ae = b
		af = s
		ag = z
		ah = A
		ai = 0
		goto d
	}
	Z = bd
	goto A
B:
	aa = b + 208
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg | 512
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ab = b + 212
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+124)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+128)))
	u = bj
	E = ab
	F = bh
	G = bi
	goto C
D:
	m.StepsLeft = c - 1
	bl = Fn1015(m, F, G, D, C, u, y, r)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bm = m.G1
	if bm == ac {
		ae = u
		af = E
		ag = F
		ah = G
		ai = ac
		goto d
	}
	ad = bl
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	m.G0 = t + 16
	goto c
m:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	H = base.B2i32(p != bz)
	goto n
o:
	if H != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+212)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+28)))
	I = bC
	J = bB
	K = h + 16
	goto p
q:
	m.StepsLeft = c - 1
	Fn3778(m, h, J, K, p, I)
	a = m.M
	c = m.StepsLeft
	aj = 1
	bE = m.G1
	if bE == aj {
		ak = I
		al = J
		am = K
		an = aj
		goto b
	}
	goto a
r:
	m.G0 = h + 32
	goto s
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, I, J, c, f, d, t, K, k, u, L, v, w, N, g int32
	var x, O, y, l, n, P, o, Q, z, A, p, B, C, h, D, E int32
	var F, R, G, q, S, H, T, r, s, U, e int32
	i = *(*int32)(unsafe.Add(b, uint32(l0+100)))
	j = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if 2 <= uint32(j) {
		goto g
	}
	z = j
h:
	A = 0
	if z != 1 {
		e = A
		goto a
	}
	if uint32(l1) < 3728 {
		goto c
	}
	if l1&14 != 0 {
		goto c
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-242) {
		e = A
		goto a
	}
c:
	p = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0+204)))
	if B == p {
		r = p
		goto d
	}
	C = B
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(C+8)))
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	E = 4
	if base.B2i32(uint32(E) <= uint32(D-E))&base.B2i32(D != 2) != 0 {
		r = p
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(h+148)))
	if F == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(h+104)))
	G = F
	q = R
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(q)))
	if l1 != S {
		goto k
	}
	r = 1
d:
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return e
l:
	s = 1
	if l2 == 0 {
		e = s
		goto a
	}
	if c == 0 {
		e = s
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = U + g
	e = s
	goto a
g:
	I = *(*int32)(unsafe.Add(b, uint32(i+8)))
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	c = I
	f = j
	d = J
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < 2 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if t <= 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	k = K
	u = t
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	if l1 == L {
		goto o
	}
	v = u - 1
	if v != 0 {
		k = k + 4
		u = v
		goto n
	}
e:
	w = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if 0 < w {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(b, uint32(f+12)))
	n = 0
	if l2 == n {
		o = n
		goto f
	}
	if c == 0 {
		o = n
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(c+12)))
	o = P
f:
	Q = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if 1 < uint32(l) {
		c = o
		f = l
		d = Q
		goto m
	}
	z = l
	goto h
o:
	m.StepsLeft = a
	return 1
p:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = 0
	x = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g+N)))
	if O == l1 {
		goto l
	}
	y = x - 1
	if y != 0 {
		g = g + 4
		x = y
		goto r
	}
	goto q
b:
	T = *(*int32)(unsafe.Add(b, uint32(h+112)))
	C = T
	goto i
k:
	H = G - 1
	if H != 0 {
		G = H
		q = q + 4
		goto j
	}
	goto b
	goto b
}
func Fn3787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, at, au, av, aw, ax, i, ay, az, aA, aB, aC, g, f, T, p int32
	var U, aD, aE, aF, aG, aH, aI, aJ, q, aK, aL, V, r, j, aM, W int32
	var k, X, A, B, aN, Y, h, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c, l, C, s, D, Z, aa, ab, E, a2 int32
	var a3, a4, a5, a6, a7, a8, F, a9, ba, ac, bb, bc, bd, ad, ae, be int32
	var bf, t, u, G, H, bg, af, bh, bi, ag, bj, ah, bk, ai, bl, bm int32
	var bn, v, I, J, K, bo, bp, aj, bq, ak, br, al, am, an, ao, ap int32
	var bs, bt, bu, bv, bw, bx, e, by, bz, bA, bB, w, x, bC, aq, bD int32
	var bE, y, z, bF, ar, bG, bH, bI, as, L, N, bJ, bK, O, bL, bM int32
	var bN, P, Q, R, S, bO, bP, bQ, bR, bS, bT, n, bU, bV, bW int32
	o = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	g = l0
	f = l1
	T = o
	p = o
	U = o
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	q = o
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	r = T
	j = U
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	A = r
	B = p
m:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(q == Y) != 0 {
		goto n
	}
o:
	w = A
	x = B
a:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	y = w
	z = x
q:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	L = f
	N = y
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	O = N
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
c:
	bN = m.G1
	if bN == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g = ay
	f = az
	T = aA
	p = aC
	U = aB
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = S
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = aJ
	goto i
j:
	aL = m.G0
	V = aL - 16
	m.G0 = V
	r = base.B2i32(uint32(f) < 3728)
	j = V
	goto k
l:
	if r != 0 {
		w = r
		x = p
		goto a
	}
	W = f & 14
	if W != 0 {
		w = W
		x = p
		goto a
	}
	k = int32(uint32(f)>>4) - 232
	X = base.B2i32(9 < uint32(k))
	if 9 < uint32(k) {
		w = k
		x = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	A = k
	B = X
	goto m
n:
	h = 0
	aO = m.G1
	if aO == 2 {
		goto A
	}
	c = g
	l = h
	C = 16809880
	s = j
	D = h
	Z = h
	aa = h
	ab = h
	E = h
B:
	a2 = m.G1
	if a2 == 2 {
		goto C
	}
	F = h
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	t = l
	u = Z
	G = aa
	H = ab
F:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(F == af) != 0 {
		goto G
	}
	ag = t
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	v = c
	I = ag
	J = D
	K = E
J:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
	ak = v
L:
	br = m.G1
	if br == 0 {
		goto M
	}
d:
	bB = m.G1
	if bB == 1 {
		P = f
		Q = A
		R = B
		S = 0
		goto b
	}
	goto o
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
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
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	l = a1
	C = aU
	s = aV
	D = aW
	Z = aX
	aa = aY
	ab = aZ
	E = a0
	goto B
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	goto d
C:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	F = a8
	goto D
E:
	ba = m.G0
	ac = ba - 16
	m.G0 = ac
	if l != 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ad = bc - bd
	ae = c + 116
O:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+148)))
	t = bf
	u = ac
	G = ad
	H = be
	goto F
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ad = bb
	ae = l + 8
	goto O
G:
	m.StepsLeft = b - 1
	bh = Fn1903(m, t)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		al = c
		am = t
		an = D
		ao = E
		ap = 0
		goto e
	}
	ag = bh
	goto H
I:
	ah = c + 208
	bk = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk | 512
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	ai = c + 212
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bn = *(*int32)(unsafe.Add(a, uint32(c+128)))
	v = bn
	I = ai
	J = bl
	K = bm
	goto J
K:
	m.StepsLeft = b - 1
	bp = Fn1015(m, J, K, H, G, v, C, s)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bq = m.G1
	if bq == aj {
		al = v
		am = I
		an = J
		ao = K
		ap = aj
		goto e
	}
	ak = bp
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	m.G0 = u + 16
	goto d
p:
	aq = g + 100
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	y = aq
	z = bE
	goto q
r:
	m.StepsLeft = b - 1
	Fn3776(m, g, 15032, 16795766, z, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bG = m.G1
	if bG == ar {
		P = f
		Q = y
		R = z
		S = ar
		goto b
	}
	goto s
t:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	L = as
	N = base.B2i32(as == 0)
	goto u
v:
	if N != 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g+116)))
	O = bK
	goto w
x:
	m.StepsLeft = b - 1
	Fn3776(m, g, 15034, 16857569, L, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		P = L
		Q = O
		R = z
		S = 2
		goto b
	}
	goto c
y:
	m.G0 = j + 16
	goto z
}
func Fn3797(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, d, t int32
	var P, Q, R, S, u, aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, T int32
	var aR, aS, k, l, aT, U, aU, V, w, x, aV, W, i, aW, aX, aY int32
	var aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9, b, n, y, o int32
	var z, X, Y, Z, A, ba, bb, bc, bd, be, bf, bg, B, bh, bi, aa int32
	var bj, bk, bl, ab, ac, bm, bn, p, q, C, D, bo, ad, bp, bq, ae int32
	var br, af, bs, ag, bt, bu, bv, r, E, F, G, bw, bx, ah, by, ai int32
	var bz, aj, ak, al, am, an, bA, bB, bC, bD, bE, bF, f, bG, bH, bI int32
	var bJ, bK, H, I, ao, bL, bM, bN, J, K, L, N, O, bO, ap, bP int32
	var s, bQ, aq, ar, as, at, au, av, bR, bS, bT, bU, bV, bW, j, bX int32
	var bY, bZ int32
	g = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	t = g
	P = g
	Q = g
	R = g
	S = g
	u = g
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	v = g
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	k = P
	l = Q
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	w = R
	x = S
l:
	aV = m.G1
	W = 0
	if base.B2i32(aV == W)|base.B2i32(v == W) != 0 {
		goto m
	}
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	J = t
	K = k
	L = w
	N = x
	O = u
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	s = L
a:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d = aB
	t = aH
	P = aC
	Q = aD
	R = aE
	S = aF
	u = aG
	goto f
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = av
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
	m.StepsLeft = c
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto h
i:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	aR = *(*int32)(unsafe.Add(a, uint32(d+100)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	k = aS
	l = T
	goto j
k:
	if k != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(d+120)))
		aU = *(*int32)(unsafe.Add(a, uint32(k)))
		V = aU >> 15
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
		*(*int32)(unsafe.Add(a, uint32(l))) = U
		w = U
		x = V
		goto l
	}
	s = 0
	goto a
m:
	i = 0
	aW = m.G1
	if aW == 2 {
		goto t
	}
	b = d
	n = i
	y = 16840544
	o = l
	z = i
	X = i
	Y = i
	Z = i
	A = i
u:
	ba = m.G1
	if ba == 2 {
		goto v
	}
	B = i
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	p = n
	q = X
	C = Y
	D = Z
y:
	bo = m.G1
	ad = 0
	if base.B2i32(bo == ad)|base.B2i32(B == ad) != 0 {
		goto z
	}
	ae = p
A:
	br = m.G1
	if br == 0 {
		goto B
	}
	r = b
	E = ae
	F = z
	G = A
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
	ai = r
E:
	bz = m.G1
	if bz == 0 {
		goto F
	}
c:
	bJ = m.G1
	if bJ == 1 {
		aq = t
		ar = k
		as = w
		at = x
		au = u
		av = 0
		goto b
	}
	goto n
t:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a1
	n = a9
	y = a2
	o = a3
	z = a4
	X = a5
	Y = a6
	Z = a7
	A = a8
	goto u
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	goto c
v:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	B = bg
	goto w
x:
	bi = m.G0
	aa = bi - 16
	m.G0 = aa
	if n != 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ab = bk - bl
	ac = b + 116
H:
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+148)))
	p = bn
	q = aa
	C = ab
	D = bm
	goto y
G:
	bj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ab = bj
	ac = n + 8
	goto H
z:
	m.StepsLeft = c - 1
	bp = Fn1903(m, p)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aj = b
		ak = p
		al = z
		am = A
		an = 0
		goto d
	}
	ae = bp
	goto A
B:
	af = b + 208
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bs | 512
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	ag = b + 212
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+124)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+128)))
	r = bv
	E = ag
	F = bt
	G = bu
	goto C
D:
	m.StepsLeft = c - 1
	bx = Fn1015(m, F, G, D, C, r, y, o)
	a = m.M
	c = m.StepsLeft
	ah = 1
	by = m.G1
	if by == ah {
		aj = r
		ak = E
		al = F
		am = G
		an = ah
		goto d
	}
	ai = bx
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	m.G0 = q + 16
	goto c
o:
	H = 1
	I = k + 4
	if I == 0 {
		s = H
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+116)))
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao != bL {
		s = H
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+212)))
	bN = *(*int32)(unsafe.Add(a, uint32(d+28)))
	J = bN
	K = I
	L = H
	N = ao
	O = bM
	goto p
q:
	m.StepsLeft = c - 1
	Fn3778(m, d, O, K, N, J)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bP = m.G1
	if bP == ap {
		aq = J
		ar = K
		as = L
		at = N
		au = O
		av = ap
		goto b
	}
	goto r
s:
	m.G0 = l + 16
	m.StepsLeft = c
	return s
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, T, g, k, c, e, d, f, h, n, s, i, U, z, t, A int32
	var V, B, C, W, D, X, Y, E, Z, u, aa, o, F, G, ab, p int32
	var ac, q, ad, H, r, ae, v, j, I, J, K, L, w, N, O, P int32
	var x, Q, R, af, l, S int32
	y = 0
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if T != 34 {
		goto a
	}
	k = y
	e = y
	f = l1
	g = k
	c = e
	d = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = d + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch n - 34 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9:
		u = h
		goto e
	case 5:
		goto i
	case 10:
		goto a
	default:
	}
	if n == 92 {
		goto j
	}
	if n != 0 {
		u = h
		goto e
	}
a:
	if l0 != 0 {
		goto k
	}
	if l1&3 == 0 {
		j = l1
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ab == 0 {
		goto l
	}
	p = l1 + 1
	if p&3 == 0 {
		j = p
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ac == 0 {
		l = p
		goto d
	}
	q = l1 + 2
	if q&3 == 0 {
		j = q
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ad == 0 {
		l = q
		goto d
	}
	H = 3
	r = l1 + H
	if r&H == 0 {
		j = r
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ae == 0 {
		l = r
		goto d
	}
	v = l1 + 4
	if v&3 != 0 {
		l = v
		goto d
	}
	j = v
c:
	I = j - 5
	J = j - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 4
	L = I + K
	w = J + K
	N = *(*int32)(unsafe.Add(b, uint32(w)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = w
		goto m
	}
	P = L
	x = w
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	R = P + Q
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if af != 0 {
		P = R
		x = x + Q
		goto n
	}
	l = R
d:
	S = l - l1
o:
	m.StepsLeft = a
	return S
h:
	if l0 != 0 {
		goto p
	}
q:
	m.StepsLeft = a
	return c
e:
	if l0 != 0 {
		goto r
	}
s:
	e = c + 1
	f = u
	c = e
	d = f
	goto b
j:
	E = d + 2
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if Z != 92 {
		goto a
	}
	u = E
	goto e
i:
	if g == 0 {
		goto t
	}
	z = d + 2
	t = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = t + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(t+z))))
	if V == 39 {
		t = A
		goto u
	}
	if A == g {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if B == 0 {
		goto a
	}
	if B == 39 {
		goto a
	}
	C = d + 3
	W = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if W != 39 {
		goto a
	}
	if l0 != 0 {
		goto w
	}
x:
	e = c + 3
	f = C
	c = e
	d = f
	goto b
t:
	s = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = s + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(s+d+2))))
	if U == 39 {
		s = i
		goto y
	}
	if l0 == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+c, h, i)
f:
	k = i
	e = i + c
	f = i + d
	g = k
	c = e
	d = f
	goto b
v:
	if l0 == 0 {
		goto g
	}
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+c, h, g)
g:
	k = 0
	e = g + c
	f = g + d
	g = k
	c = e
	d = f
	goto b
w:
	D = l0 + c
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	*(*uint8)(unsafe.Add(b, uint32(D)+2)) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(Y)
	goto x
r:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(n)
	goto s
p:
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(aa)
	goto q
k:
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l1+o))))
	*(*uint8)(unsafe.Add(b, uint32(l0+o))) = uint8(F)
	G = o + 1
	if F != 0 {
		o = G
		goto z
	}
	m.StepsLeft = a
	return G - 1
l:
	S = 0
	goto o
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, e, s int32
	var j, t, G, u, k, af, ag, ah, ai, aj, ak, al, l, am, an, v int32
	var f, ao, H, n, ap, aq, ar, as, at, w, au, av, aw, x, y, o int32
	var ax, ay, az, aA, aB, aC, aD, z, aE, aF, I, aG, aH, p, aI, J int32
	var K, aJ, aK, q, aL, aM, L, aN, N, aO, O, P, aP, aQ, aR, aS int32
	var aT, aU, A, aV, aW, aX, Q, aY, g, aZ, a0, R, a1, h, a2, a3 int32
	var r, B, a4, a5, a6, S, a7, C, D, E, F, a8, a9, ba, bb, bc int32
	var bd, d, be, bf, bg int32
	i = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	s = l1
	j = l2
	t = l3
	G = i
	u = i
	k = i
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	l = i
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	f = G
i:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(l == H) != 0 {
		goto j
	}
	g = u
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	h = e
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	r = h
	B = k
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	S = r
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = Y
	s = ae
	j = Z
	t = aa
	G = ab
	u = ac
	k = ad
	goto e
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = F
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 28
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = al
	goto g
h:
	an = m.G0
	v = an - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	f = v
	goto i
j:
	n = 0
	ap = m.G1
	if ap == 2 {
		goto s
	}
	x = n
	y = n
	o = 17206180
t:
	ax = m.G1
	if ax == 2 {
		goto u
	}
	z = n
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	I = n
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	p = x
z:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(z == J) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	q = p
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(z == 1) != 0 {
		goto E
	}
	N = q
F:
	aO = m.G1
	if aO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		C = e
		D = u
		E = k
		F = 0
		goto a
	}
	g = Q
	goto k
s:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = au
	y = av
	o = aw
	goto t
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	Q = 0
	goto b
u:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = aD
	goto v
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o+32))))
	I = base.B2i32(aF&2 == 0)
	goto x
y:
	if I != 0 {
		q = x
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	p = aH
	goto z
A:
	K = 0
	m.StepsLeft = b - 1
	Fn1016(m, p, 16865465, K)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		O = p
		P = K
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	aM = Fn1446(m, q, 0, y, o, 20)
	a = m.M
	b = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		O = q
		P = L
		goto c
	}
	N = aM
	goto F
G:
	Q = N
	goto b
l:
	m.StepsLeft = b - 1
	a0 = Fn1043(m, e, 17206144)
	a = m.M
	b = m.StepsLeft
	R = 1
	a1 = m.G1
	if a1 == R {
		C = e
		D = g
		E = k
		F = R
		goto a
	}
	h = a0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	r = a3
	B = g + 16
	goto o
p:
	m.StepsLeft = b - 1
	a5 = Fn3848(m, r, 2312, s, j, t)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		C = r
		D = g
		E = B
		F = 2
		goto a
	}
	S = a5
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, I, J, K, L, N, d, O, P, Q, R, S, T, u, b, v int32
	var j, k, l, U, V, W, X, Y, Z, aa, n, ab, w, ac, o, g int32
	var ad, ae, h, af, x, y, ag, ah, f, ai, aj, ak, al, am, an, i int32
	var p, q, r, s, ao, ap, z, aq, A, ar, as, at, au, B, C, D int32
	var E, F, G, H, av, aw, ax, ay, az, aA, e, aB, aC, aD int32
	t = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	u = l0
	b = l1
	v = l2
	j = l3
	k = l4
	l = t
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	n = t
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	o = u
	g = v
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	h = o
i:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(n == x) != 0 {
		goto j
	}
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	f = h
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	i = b
	p = g
	q = j
	r = k
	s = l
o:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	A = i
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = O
	b = P
	v = Q
	j = R
	k = S
	l = T
	goto c
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = H
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
	m.StepsLeft = c
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = aa
	goto e
f:
	w = b + 20
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	o = w
	g = ac
	goto g
h:
	if g != 0 {
		f = o
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[37]))
	h = ae
	goto i
j:
	y = 0
	m.StepsLeft = c - 1
	Fn1016(m, h, 16915118, y)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		B = h
		C = b
		D = g
		E = j
		F = k
		G = l
		H = y
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = an
	p = aj
	q = ak
	r = al
	s = am
	goto o
p:
	m.StepsLeft = c - 1
	ap = Fn4419(m, p, q, r, s, i)
	a = m.M
	c = m.StepsLeft
	z = 1
	aq = m.G1
	if aq == z {
		B = f
		C = i
		D = p
		E = q
		F = r
		G = s
		H = z
		goto a
	}
	A = ap
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	at = *(*int32)(unsafe.Add(a, _consts[26]))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(au+4))) = at
	m.StepsLeft = c
	return 2
}
func Fn3904(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, z, A, B, C, D, c, E, F, G, H, I, J, K int32
	var l, L, N, n, O, P, Q, R, S, i, T, U, V, d, o, p int32
	var W, X, Y, Z, aa, ab, ac, j, ad, q, ae, f, g, af, ag, h int32
	var ah, r, ai, aj, s, ak, t, al, am, u, v, an, ao, ap, aq, ar int32
	var as, k, at, au, av, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF int32
	var aG int32
	e = 0
	x = m.G1
	if x == 2 {
		goto e
	}
	c = l0
f:
	E = m.G1
	if E == 2 {
		goto g
	}
	l = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
j:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(l == n) != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto f
m:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + w
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + w
	m.StepsLeft = b
	return
g:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto h
i:
	if 65 <= uint32(c) {
		goto n
	}
	switch c - 9 {
	case 0, 10:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[55]))) = 0
b:
	goto j
n:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	goto b
k:
	O = m.G1
	if O == 2 {
		goto p
	}
	d = c
	o = e
	p = e
q:
	W = m.G1
	if W == 2 {
		goto r
	}
	j = e
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	f = o
	g = p
u:
	af = m.G1
	if af == 0 {
		goto v
	}
	h = g
w:
	ah = m.G1
	r = 0
	if base.B2i32(ah == r)|base.B2i32(j == r) != 0 {
		goto x
	}
y:
	aj = m.G1
	if aj == 0 {
		goto a
	}
	s = h
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
c:
	am = m.G1
	if am == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = T
	o = V
	p = U
	goto q
a:
	aw = m.G1
	if aw == 1 {
		goto m
	}
	goto l
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	goto a
r:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	j = ac
	goto s
t:
	if !(65 <= uint32(d)) {
		q = d << 2
		ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
		f = ae
		g = q
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	goto a
v:
	if f != 0 {
		s = g
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	h = ag
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = h
		v = 0
		goto d
	}
	goto y
A:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	al = m.G1
	if al == t {
		u = s
		v = t
		goto d
	}
	goto c
	goto c
}
func Fn3969(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, c, U, V, W int32
	var X, a8, a9, ba, bb, bc, bd, be, B, bf, bg, Y, Z, aa, bh, s int32
	var C, D, E, bi, ab, ac, bj, bk, bl, bm, bn, ad, bo, bp, f, ae int32
	var bq, br, bs, bt, bu, bv, bw, t, bx, u, by, bz, bA, i, bB, af int32
	var bC, bD, j, bE, F, G, bF, ag, bG, bH, ah, ai, bI, bJ, bK, H int32
	var I, J, bL, bM, bN, bO, bP, bQ, aj, bR, bS, bT, ak, bU, K, bV int32
	var v, bW, bX, al, bY, d, bZ, am, an, ao, b0, ap, b1, aq, k, b2 int32
	var l, L, n, b3, N, b4, ar, b5, b6, w, as, at, au, e, b7, b8 int32
	var b9, ca, x, av, y, aw, cb, ax, ay, az, cc, cd, aA, z, aB, aC int32
	var o, aD, O, aE, aF, P, aG, ce, aH, A, aI, aJ, p, aK, Q, aL int32
	var aM, R, aN, cf, aO, aP, q, aQ, S, aR, aS, T, aT, cg, aU, ch int32
	var aV, aW, aX, ci, cj, ck, cl, cm, cn, r, co, cp, cq int32
	var cr int64
	g = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	c = l0
	U = g
	V = g
	W = g
	X = g
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	B = g
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	s = U
	C = V
	D = W
	E = X
o:
	bi = m.G1
	ab = 0
	if base.B2i32(bi == ab)|base.B2i32(B == ab) != 0 {
		goto p
	}
	K = D
q:
	bV = m.G1
	if bV != 0 {
		goto r
	}
	v = s << 1
s:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(B == 1) != 0 {
		goto t
	}
	d = v
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
g:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a3
	U = a7
	V = a4
	W = a5
	X = a6
	goto k
h:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aX
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto m
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = int32(1) << (uint(bg) % 32)
	Z = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Y) < uint32(aa<<2) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = aa
	C = bh
	D = Y
	E = Z
	goto o
p:
	ac = 0
	bj = m.G1
	if bj == 2 {
		goto w
	}
	f = 32
	ae = ac
x:
	bq = m.G1
	if bq == 2 {
		goto y
	}
	t = ac
z:
	bx = m.G1
	if bx != 0 {
		goto A
	}
	u = base.B2i32(f < 0)
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	i = u
D:
	bB = m.G1
	af = 0
	if base.B2i32(bB == af)|base.B2i32(t == af) != 0 {
		goto E
	}
	j = f
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	F = j
	G = i
H:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	ah = F
	ai = G
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bU = m.G1
	if bU == 1 {
		aV = s
		aW = D
		aX = 0
		goto h
	}
	K = ak
	goto q
w:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f = bo
	ae = bp
	goto x
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ak = 0
	goto i
y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	t = bw
	goto z
A:
	u = ae
	goto B
C:
	if u != 0 {
		F = f
		G = u
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, _consts[33]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+552)))
	i = bA
	goto D
E:
	m.StepsLeft = b - 1
	bC = Fn1430(m, i, f)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		H = f
		I = i
		J = 0
		goto b
	}
	j = bC
	goto F
G:
	if j == 0 {
		ah = j
		ai = i
		goto L
	}
	ak = j
	goto i
I:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bG = m.G1
	if bG == ag {
		H = F
		I = G
		J = ag
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		H = ah
		I = ai
		J = 2
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = s
	goto s
t:
	m.StepsLeft = b - 1
	bX = Fn3934(m, K, C, v)
	a = m.M
	b = m.StepsLeft
	al = 1
	bY = m.G1
	if bY == al {
		aV = v
		aW = K
		aX = al
		goto h
	}
	d = bX
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if uint32(am) < uint32(an) {
		goto P
	}
Q:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cc)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(cd)
	aA = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(aA)))
	if z == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	if aB != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn6053(m, z)
	a = m.M
	b = m.StepsLeft
c:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	aH = c + 28
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	if aI != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn6053(m, A)
	a = m.M
	b = m.StepsLeft
d:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf
	if d == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = cg
	aU = c + 4
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ch + 1
	goto g
P:
	ao = 28
	b0 = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	ap = d + 2
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = d + 16
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+ao)))
	l = 0
	L = am
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = b0 + L*12
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b3 != -1 {
		goto V
	}
	ay = l
W:
	az = L + 1
	if az != an {
		l = ay
		L = az
		goto U
	}
	goto Q
V:
	N = b2 + l*12
	if n != N {
		goto X
	}
Y:
	if k == 0 {
		goto a
	}
	ar = -1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = as
	au = as
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = at & int32(int64(ar<<(uint(b5)%32))^int64(ar))
	switch b6 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w+e<<2)))
	x = ca
f:
	if 2 <= uint32(x) {
		goto ad
	}
	y = l + 2
	switch b1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = y
a:
	aw = d + 12
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + ax
	ay = l + ax
	goto W
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b4
	cr = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cr
	goto Y
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(w+e<<2)))
	x = b9
	goto f
ab:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(w+e<<1))))
	x = b8
	goto f
aa:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	x = b7
	goto f
ad:
	av = int32(uint32(au) >> 11)
	at = av + e*5 + 1
	au = av
	goto Z
ag:
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = y
	goto a
af:
	*(*uint16)(unsafe.Add(a, uint32(k+e<<1))) = uint16(y)
	goto a
ae:
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(y)
	goto a
R:
	aC = *(*int32)(unsafe.Add(a, uint32(aB+552)))
	m.StepsLeft = b - 1
	o = Fn6057(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, z)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto c
	}
	aD = aC + 4
	O = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(O) < uint32(o) {
		goto ah
	}
	aE = o
ai:
	*(*int32)(unsafe.Add(a, uint32(aD))) = O - aE
	aF = aC + 632
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(P) < uint32(o) {
		goto aj
	}
	aG = o
ak:
	*(*int32)(unsafe.Add(a, uint32(aF))) = P - aG
	goto c
ah:
	aE = O
	goto ai
aj:
	aG = P
	goto ak
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+552)))
	m.StepsLeft = b - 1
	p = Fn6057(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, A)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	aK = aJ + 4
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(Q) < uint32(p) {
		goto al
	}
	aL = p
am:
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q - aL
	aM = aJ + 632
	R = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(R) < uint32(p) {
		goto an
	}
	aN = p
ao:
	*(*int32)(unsafe.Add(a, uint32(aM))) = R - aN
	goto d
al:
	aL = Q
	goto am
an:
	aN = R
	goto ao
T:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+552)))
	m.StepsLeft = b - 1
	q = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto e
	}
	aQ = aP + 4
	S = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(S) < uint32(q) {
		goto ap
	}
	aR = q
aq:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = S - aR
	aS = aP + 632
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(T) < uint32(q) {
		goto ar
	}
	aT = q
as:
	*(*int32)(unsafe.Add(a, uint32(aS))) = T - aT
	goto e
ap:
	aR = S
	goto aq
ar:
	aT = T
	goto as
}
func Fn3977(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, f, ab, ac, ad, ae, c, w, x, n, af int32
	var ag, ah, ai, aj, ak, al, o, am, p, an, g, d, ao, y, ap, z int32
	var aq, q, A, h, ar, B, C, i, r, as, D, s, at, E, au, av int32
	var j, aw, t, F, ax, ay, u, G, az, H, I, J, v, K, aA, aB int32
	var k, L, N, O, aC, aD, P, aE, Q, aF, R, S, T, U, V, aG int32
	var aH, aI, aJ, aK, aL, l, aM, aN, aO int32
	e = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	w = e
	x = e
	n = e
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	o = e
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	g = w
	d = x
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	q = g
	A = e
	h = n
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	i = q
	r = d
l:
	as = m.G1
	if i != 0 {
		goto m
	}
	D = 1
n:
	s = 0
	at = m.G1
	if base.B2i32(at == s)|base.B2i32(o == s) != 0 {
		goto o
	}
	E = s
p:
	if E != 0 {
		goto q
	}
	j = r
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	H = c
	I = i
t:
	J = H
	v = I
	K = j
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	k = J
	L = v
	N = K
	O = h
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	Q = k
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = ab
	w = ac
	x = ad
	n = ae
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = V
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(p < 0) {
		g = base.B2i32(p&65536 == 0)
		d = p
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b
	return an
i:
	if g != 0 {
		k = c
		L = g
		N = d
		O = n
		goto w
	}
	y = c + 12
	if d&8192 != 0 {
		goto A
	}
	z = y
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = 1
	A = base.B2i32(uint32(d&532676608) < 12582912)
	h = z + aq
	goto j
A:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ap
	goto B
k:
	if A != 0 {
		J = c
		v = q
		K = d
		goto u
	}
	B = 127
	C = int32(uint32(d)>>22) & B
	i = base.B2i32(C != B)
	r = C
	goto l
m:
	D = as
	goto n
o:
	E = D
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		R = c
		S = i
		T = r
		U = h
		V = 0
		goto a
	}
	j = au
	goto r
s:
	t = 0
	if j < t {
		u = t
		goto b
	}
	F = j & 16777215
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	if ax <= F {
		u = t
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F*12)+uint32(_consts[17])))
	u = ay
b:
	G = u + 12
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	I = az
	goto t
v:
	aB = *(*int32)(unsafe.Add(a, uint32(v+h)))
	m.StepsLeft = b
	return aB
x:
	m.StepsLeft = b - 1
	aD = Fn3978(m, k)
	a = m.M
	b = m.StepsLeft
	P = 1
	aE = m.G1
	if aE == P {
		R = k
		S = L
		T = N
		U = O
		V = P
		goto a
	}
	Q = aD
	goto y
z:
	m.StepsLeft = b
	return Q
}
func Fn4060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, p, H, I, J, d, u, v, K, L, N int32
	var O, P, Q, R, e, S, T, w, x, c, y, f, U, V, W, z int32
	var X, Y, q, Z, i, aa, g, ab, ac, A, ad, j, ae, B, af, k int32
	var ag, ah, ai, r, aj, s, ak, al, am, l, n, o, an, ao, ap, aq int32
	var ar, as, t, at, au, av int32
	h = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	d = l0
	u = h
	v = h
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	e = h
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = u
	y = h
	f = v
h:
	U = m.G1
	if U == 0 {
		goto i
	}
j:
	W = m.G1
	z = 0
	if base.B2i32(W == z)|base.B2i32(e == z) != 0 {
		goto k
	}
	q = c
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
n:
	i = q
o:
	aa = m.G1
	if aa != 0 {
		goto p
	}
	g = f + 12
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	j = i
s:
	ae = m.G1
	if ae == 0 {
		goto t
	}
	k = j
u:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	r = k
y:
	aj = m.G1
	if aj == 0 {
		goto z
	}
	s = r
A:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	am = m.G1
	if am == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = H
	u = I
	v = J
	goto d
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = o
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto f
g:
	T = m.G0
	w = T - 16
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = x
	y = base.B2i32(x == 0)
	f = w
	goto h
i:
	if y != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 == 5 {
		i = c
		goto o
	}
b:
	goto j
k:
	m.StepsLeft = b - 1
	X = Fn2845(m, c, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		l = d
		n = c
		o = 0
		goto a
	}
	q = X
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto n
p:
	g = d
	goto q
r:
	m.StepsLeft = b - 1
	ac = Fn4059(m, i, g)
	a = m.M
	b = m.StepsLeft
	A = 1
	ad = m.G1
	if ad == A {
		l = g
		n = i
		o = A
		goto a
	}
	j = ac
	goto s
t:
	if j != 0 {
		r = j
		goto y
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		s = B
		goto A
	}
	k = B
	goto u
v:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		l = g
		n = k
		o = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
B:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		l = g
		n = s
		o = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4123(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, F, G, H, I, J, l, K, L, N, b, x, y, O, P, Q int32
	var R, S, T, U, e, V, W, z, f, d, X, g, Y, n, Z, A int32
	var aa, o, p, ab, B, ac, ad, h, ae, i, af, ag, C, ah, D, j int32
	var q, ai, r, E, aj, ak, s, al, am, an, t, u, v, ao, ap, aq int32
	var ar, as, at, w, au, av, aw int32
	k = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	b = l0
	x = k
	y = k
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	e = k
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	f = x
	d = y
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	g = f
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	p = g
m:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(e == B) != 0 {
		goto n
	}
	h = p
o:
	ae = m.G1
	if base.B2i32(ae == 0)&base.B2i32(h == 2) != 0 {
		r = b
		E = h
		goto p
	}
	i = h
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	D = b
s:
	j = D
	q = i
c:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	r = j
	E = q
p:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	s = r
v:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = K
	x = N
	y = L
	goto e
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = c
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto g
h:
	W = m.G0
	z = W - 16
	m.G0 = z
	f = base.B2i32(b&255 == 14)
	d = z
	goto i
j:
	if f != 0 {
		j = b
		q = f
		goto c
	}
	g = base.B2i32(b == 0)
	goto k
l:
	if g != 0 {
		o = g
		goto b
	}
	n = b & 3
	if n != 0 {
		o = n
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&31 == 20 {
		j = b
		q = n
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = base.B2i32(A&31 != 5)
	if A&31 != 5 {
		o = aa
		goto b
	}
	i = b
	goto q
b:
	p = o
	goto m
n:
	m.StepsLeft = c - 1
	ac = Fn2847(m, b, 5, 16831442, 3265)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		t = b
		u = p
		v = 0
		goto a
	}
	h = ac
	goto o
r:
	m.StepsLeft = c - 1
	ag = Fn4345(m, i)
	a = m.M
	c = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		t = b
		u = i
		v = C
		goto a
	}
	D = ag
	goto s
t:
	m.G0 = d + 16
	m.StepsLeft = c
	return j
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	s = ak
	goto v
w:
	m.StepsLeft = c - 1
	Fn1016(m, s, 16831385, d)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		t = s
		u = E
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ah, ai, aj, ak, al, l, am, an, ao, ap, g, h, e, O, aq int32
	var ar, as, at, au, av, aw, n, ax, ay, P, c, Q, az, aA, aB, R int32
	var aC, aD, aE, aF, S, i, aG, T, z, aH, U, aI, aJ, o, aK, aL int32
	var A, aM, B, aN, aO, aP, aQ, aR, p, aS, aT, aU, aV, f, C, j int32
	var V, aW, aX, aY, aZ, a0, a1, a2, q, a3, a4, k, W, a5, r, d int32
	var a6, s, a7, X, a8, a9, D, ba, Y, E, bb, bc, t, bd, u, be int32
	var Z, bf, aa, bg, bh, F, ab, bi, v, bj, bk, bl, ac, bm, G, ad int32
	var bn, bo, bp, ae, H, I, J, bq, br, bs, bt, bu, bv, w, bw, bx int32
	var by, af, bz, ag, bA, K, L, N, bB, bC, bD, bE, bF, bG, x, bH int32
	var bI, bJ int32
	_ = aC
	y = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	g = l0
	h = l1
	e = l2
	O = y
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	n = y
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	c = O
	Q = y
k:
	az = m.G1
	if az == 0 {
		goto l
	}
m:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(n == R) != 0 {
		goto n
	}
a:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	i = e
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	z = g
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	o = z
d:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	A = o
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	ag = i
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = am
	h = an
	e = ao
	O = ap
	goto g
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto i
j:
	ay = m.G0
	P = ay - 32
	m.G0 = P
	c = P
	Q = base.B2i32(e == 0)
	goto k
l:
	if Q != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aA != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	aC = Fn603(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		K = g
		L = e
		N = 0
		goto b
	}
	goto a
o:
	if e == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+68)))
	S = aF & 16777215
B:
	i = S
	goto p
A:
	S = 0
	goto B
q:
	if g != 0 {
		o = g
		goto d
	}
	T = 16938476
	if h == 0 {
		o = T
		goto d
	}
	z = T
	goto r
s:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	U = 1
	aI = m.G1
	if aI == U {
		K = z
		L = i
		N = U
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i<<22 | -1073733627
	A = c + 12
	goto w
x:
	B = 0
	aN = m.G1
	if aN == 2 {
		goto C
	}
	f = A
	C = 1
	j = B
	V = B
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	q = B
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	r = C
	d = V
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	s = r
J:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(q == X) != 0 {
		goto K
	}
	D = j
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	Y = s
	E = D
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	t = Y
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	u = t
S:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
U:
	aa = u
V:
	bg = m.G1
	if bg == 0 {
		goto W
	}
	F = aa
X:
	ab = E
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	v = ab
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(q == 2) != 0 {
		goto ab
	}
	ac = v
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	ad = ac
ae:
	bn = m.G1
	if bn == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bz = m.G1
	if bz == 1 {
		K = A
		L = i
		N = 2
		goto b
	}
	ag = af
	goto y
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aS
	C = aV
	j = aT
	V = aU
	goto D
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = J
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	af = 0
	goto e
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto F
G:
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(W)
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(C)
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	r = base.B2i32(W <= a5)
	d = k
	goto H
I:
	if r != 0 {
		Y = r
		E = j
		goto O
	}
	s = f + 16
	goto J
K:
	m.StepsLeft = b - 1
	a8 = Fn3978(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = s
		I = j
		J = 0
		goto c
	}
	D = a8
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	goto N
P:
	bc = *(*int32)(unsafe.Add(a, _consts[38]))
	t = bc
	goto Q
R:
	if t != 0 {
		aa = t
		goto V
	}
	u = d + 4
	goto S
T:
	m.StepsLeft = b - 1
	Fn5339(m, u)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bf = m.G1
	if bf == Z {
		H = u
		I = E
		J = Z
		goto c
	}
	goto U
W:
	m.StepsLeft = b - 1
	bh = Fn5170(m)
	a = m.M
	b = m.StepsLeft
	F = bh
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	v = d + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	bk = Fn3956(m, F, f, 2344, v)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		H = F
		I = v
		J = 2
		goto c
	}
	ac = bk
	goto ac
ad:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 10 {
		ab = G
		goto Y
	}
	ad = G
	goto ae
af:
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	if bo == 0 {
		goto ag
	}
	ae = ad
ah:
	m.G0 = d + 16
	af = ae
	goto e
ag:
	m.StepsLeft = b - 1
	Fn5342(m, d+4)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = bp
	goto ah
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return ag
}
func Fn4128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, l, an, ao, ap, aq, g, h, e, N, ar int32
	var as, at, au, av, aw, ax, n, ay, az, O, c, P, aA, aB, aC, Q int32
	var aD, aE, aF, aG, R, i, aH, S, z, aI, T, aJ, aK, o, aL, aM int32
	var A, aN, U, V, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, f, B int32
	var j, W, aX, aY, aZ, a0, a1, a2, a3, q, a4, a5, k, X, a6, r int32
	var d, a7, s, a8, Y, a9, ba, C, bb, Z, D, bc, bd, t, be, u int32
	var bf, aa, bg, ab, bh, bi, E, ac, bj, v, bk, bl, bm, ad, bn, F int32
	var ae, bo, bp, bq, af, G, H, I, br, bs, bt, bu, bv, bw, w, bx int32
	var by, bz, ag, bA, ah, bB, J, K, L, bC, bD, bE, bF, bG, bH, x int32
	var bI, bJ, bK int32
	_ = aD
	y = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	g = l0
	h = l1
	e = l2
	N = y
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	n = y
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	c = N
	P = y
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
m:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(n == Q) != 0 {
		goto n
	}
a:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	i = e
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	z = g
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	o = z
d:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	A = o
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	ah = i
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = an
	h = ao
	e = ap
	N = aq
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	n = ax
	goto i
j:
	az = m.G0
	O = az - 32
	m.G0 = O
	c = O
	P = base.B2i32(e == 0)
	goto k
l:
	if P != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aB != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	aD = Fn603(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		J = g
		K = e
		L = 0
		goto b
	}
	goto a
o:
	if e == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+68)))
	R = aG & 16777215
B:
	i = R
	goto p
A:
	R = 0
	goto B
q:
	if g != 0 {
		o = g
		goto d
	}
	S = 16938476
	if h == 0 {
		o = S
		goto d
	}
	z = S
	goto r
s:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	T = 1
	aJ = m.G1
	if aJ == T {
		J = z
		K = i
		L = T
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i<<22 | -1073733627
	A = c + 12
	goto w
x:
	U = 1
	V = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	f = A
	B = U
	j = U
	W = V
D:
	aX = m.G1
	if aX == 2 {
		goto E
	}
	q = V
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	r = B
	d = W
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	s = r
J:
	a8 = m.G1
	Y = 0
	if base.B2i32(a8 == Y)|base.B2i32(q == Y) != 0 {
		goto K
	}
	C = j
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
N:
	Z = s
	D = C
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	t = Z
Q:
	be = m.G1
	if be == 0 {
		goto R
	}
	u = t
S:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
U:
	ab = u
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	E = ab
X:
	ac = D
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	v = ac
aa:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(q == 2) != 0 {
		goto ab
	}
	ad = v
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	ae = ad
ae:
	bo = m.G1
	if bo == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		J = A
		K = i
		L = 2
		goto b
	}
	ah = ag
	goto y
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aT
	B = aW
	j = aU
	W = aV
	goto D
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = I
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ag = 0
	goto e
E:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	q = a3
	goto F
G:
	a5 = m.G0
	k = a5 - 16
	m.G0 = k
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(B)
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	r = base.B2i32(X <= a6)
	d = k
	goto H
I:
	if r != 0 {
		Z = r
		D = j
		goto O
	}
	s = f + 16
	goto J
K:
	m.StepsLeft = b - 1
	a9 = Fn3978(m, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		G = s
		H = j
		I = 0
		goto c
	}
	C = a9
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto N
P:
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	t = bd
	goto Q
R:
	if t != 0 {
		ab = t
		goto V
	}
	u = d + 4
	goto S
T:
	m.StepsLeft = b - 1
	Fn5339(m, u)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bg = m.G1
	if bg == aa {
		G = u
		H = D
		I = aa
		goto c
	}
	goto U
W:
	m.StepsLeft = b - 1
	bi = Fn5170(m)
	a = m.M
	b = m.StepsLeft
	E = bi
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	v = d + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	bl = Fn3956(m, E, f, 2344, v)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		G = E
		H = v
		I = 2
		goto c
	}
	ad = bl
	goto ac
ad:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 10 {
		ac = F
		goto Y
	}
	ae = F
	goto ae
af:
	bp = *(*int32)(unsafe.Add(a, _consts[38]))
	if bp == 0 {
		goto ag
	}
	af = ae
ah:
	m.G0 = d + 16
	ag = af
	goto e
ag:
	m.StepsLeft = b - 1
	Fn5342(m, d+4)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = bq
	goto ah
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return ah
}
func Fn4135(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, f, ad, ae, af, ag, b, x, y, n, ah int32
	var ai, aj, ak, al, am, an, o, ao, z, g, d, ap, A, aq, B, ar int32
	var p, C, h, as, D, E, i, q, at, F, r, au, G, av, aw, j int32
	var ax, s, H, ay, az, t, I, aA, J, K, L, u, N, aB, aC, k int32
	var O, P, Q, aD, aE, R, aF, S, v, aG, w, T, U, V, W, X int32
	var aH, aI, aJ, aK, aL, aM, l, aN, aO, aP int32
	e = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	b = l0
	x = e
	y = e
	n = e
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	o = e
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	g = x
	d = y
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	p = g
	C = e
	h = n
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	i = p
	q = d
l:
	at = m.G1
	if i != 0 {
		goto m
	}
	F = 1
n:
	r = 0
	au = m.G1
	if base.B2i32(au == r)|base.B2i32(o == r) != 0 {
		goto o
	}
	G = r
p:
	if G != 0 {
		goto q
	}
	j = q
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	J = b
	K = i
t:
	L = J
	u = K
	N = j
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	k = L
	O = u
	P = N
	Q = h
w:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	S = k
y:
	v = S
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = ad
	x = ae
	y = af
	n = ag
	goto d
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = X
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	m.StepsLeft = c
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	g = base.B2i32(z&65536 == 0)
	d = z
	goto h
i:
	if g != 0 {
		k = b
		O = g
		P = d
		Q = n
		goto w
	}
	A = b + 12
	if d&8192 != 0 {
		goto B
	}
	B = A
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = 1
	C = base.B2i32(uint32(d&532676608) < 12582912)
	h = B + ar
	goto j
B:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aq
	goto C
k:
	if C != 0 {
		L = b
		u = p
		N = d
		goto u
	}
	D = 127
	E = int32(uint32(d)>>22) & D
	i = base.B2i32(E != D)
	q = E
	goto l
m:
	F = at
	goto n
o:
	G = F
	goto p
q:
	m.StepsLeft = c - 1
	av = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		T = b
		U = i
		V = q
		W = h
		X = 0
		goto a
	}
	j = av
	goto r
s:
	s = 0
	if j < s {
		t = s
		goto b
	}
	H = j & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	if ay <= H {
		t = s
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(H*12)+uint32(_consts[17])))
	t = az
b:
	I = t + 12
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I
	K = aA
	goto t
v:
	aC = *(*int32)(unsafe.Add(a, uint32(u+h)))
	v = aC
	goto z
x:
	m.StepsLeft = c - 1
	aE = Fn3978(m, k)
	a = m.M
	c = m.StepsLeft
	R = 1
	aF = m.G1
	if aF == R {
		T = k
		U = O
		V = P
		W = Q
		X = R
		goto a
	}
	S = aE
	goto y
A:
	w = 1
	m.StepsLeft = c
	return (v&1073741823|int32(uint32(v)>>(uint(w)%32))&1073741824)<<(uint(w)%32) | w
}
func Fn4157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, L, N, O, P, Q, h, R, S, T, U, d, i, c, y, V int32
	var W, X, Y, Z, aa, ab, e, ac, j, ad, ae, z, A, B, af, ag int32
	var ah, ai, C, f, aj, ak, D, E, k, l, al, F, am, an, G, ao int32
	var H, n, ap, v, I, aq, ar, w, as, g, o, at, au, av, p, aw int32
	var ax, J, K, ay, az, aA, aB, q, r, s, t, aC, aD, aE, aF, aG int32
	var aH, u, aI, aJ, aK int32
	_ = az
	x = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	i = l1
	c = l2
	y = x
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	e = x
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	j = 2
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
j:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(e == z) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	C = j
p:
	f = C
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	k = d
	l = i
s:
	al = m.G1
	if l != 0 {
		goto t
	}
	F = 1
u:
	if F != 0 {
		goto v
	}
	n = k
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
	g = n
	o = l
y:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	p = f
A:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto B
	}
	J = base.B2i32(p == 2)
C:
	if J != 0 {
		goto D
	}
	K = 1
E:
	if K != 0 {
		goto F
	}
G:
	aB = m.G1
	if aB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = R
	i = U
	c = S
	y = T
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto f
g:
	j = y
	goto h
i:
	switch d {
	case 0:
		f = j
		goto q
	case 1:
		goto n
	default:
	}
	goto j
k:
	A = 0
	B = 1
	m.StepsLeft = b - 1
	Fn4903(m, d, A, B)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == B {
		q = d
		r = i
		s = j
		t = A
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	C = ai
	goto p
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	D = 127
	E = int32(uint32(ak)>>22) & D
	k = E
	l = base.B2i32(E != D)
	goto s
t:
	F = al
	goto u
v:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	H = k
J:
	n = H
	goto w
I:
	m.StepsLeft = b - 1
	an = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	ao = m.G1
	if ao == G {
		q = k
		r = l
		s = f
		t = G
		goto a
	}
	H = an
	goto J
x:
	v = 0
	if n < v {
		w = v
		goto b
	}
	I = n & 16777215
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	if aq <= I {
		w = v
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I*12)+uint32(_consts[17])))
	w = ar
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w
	o = as & 3145728
	goto y
z:
	m.StepsLeft = b - 1
	au = Fn4114(m, g, c, f, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		q = g
		r = o
		s = f
		t = 2
		goto a
	}
	p = au
	goto A
B:
	J = g
	goto C
D:
	K = aw
	goto E
F:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	goto G
K:
	m.StepsLeft = b - 1
	az = Fn4098(m, c, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = g
		r = o
		s = p
		t = 3
		goto a
	}
	goto L
H:
	m.StepsLeft = b
	return c
}
func Fn4160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ao, ap, aq, ar, as, J, at, au, av, g, K, L, aw, ax, ay int32
	var az, aA, aB, aC, h, aD, aE, aF, V, i, W, X, aG, Y, j, Z int32
	var aH, aI, aa, aJ, aK, ab, o, aL, ac, p, aM, k, aN, aO, aP, aQ int32
	var aR, d, aS, aT, aU, aV, aW, aX, N, e, q, ad, r, s, aY, aZ int32
	var a0, a1, a2, a3, a4, l, a5, a6, t, u, c, a7, ae, a8, a9, af int32
	var ba, bb, v, bc, ag, bd, be, O, ah, bf, bg, ai, aj, bh, w, x int32
	var y, bi, bj, bk, n, bl, P, bm, bn, z, bo, bp, bq, A, br, ak int32
	var B, C, D, E, F, bs, bt, bu, bv, bw, bx, f, by, bz, bA, al int32
	var am, bB, Q, bC, G, bD, an, bE, bF, R, bG, bH, S, bI, bJ, bK int32
	var H, I, bL, bM, bN, bO, bP, bQ, T, bR, bS, bT int32
	U = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	g = l0
	K = l2
	L = U
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = U
h:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto i
	}
	aF = m.G0
	V = aF - 16
	m.G0 = V
	i = V
	W = base.B2i32(2 <= uint32(g))
j:
	if W != 0 {
		goto k
	}
	X = 1
l:
	if X != 0 {
		goto m
	}
	G = g
n:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto o
	}
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	R = G
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	S = R
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 3) != 0 {
		goto u
	}
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+4))
	av = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g = at
	K = au
	L = av
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = H
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	m.StepsLeft = b
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto h
i:
	i = L
	W = L
	goto j
k:
	X = aD
	goto l
m:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Y
	Z = base.B2i32(Y&1 == 0)
z:
	aH = m.G1
	if Z|aH == 0 {
		goto A
	}
	aI = m.G1
	aa = 0
	if base.B2i32(aI == aa)|base.B2i32(h == aa) != 0 {
		goto B
	}
	ab = j
C:
	o = ab
D:
	aL = m.G1
	ac = 0
	if base.B2i32(aL == ac)&base.B2i32(o < ac) != 0 {
		R = o
		goto r
	}
	p = o
E:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	Q = p
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	G = Q
	goto n
x:
	j = g
	Z = l1
	goto z
y:
	p = 10
	goto E
A:
	o = j >> 1
	goto D
B:
	m.StepsLeft = b - 1
	aJ = Fn2657(m, j)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		H = j
		I = 0
		goto a
	}
	ab = aJ
	goto C
F:
	k = 0
	aN = m.G1
	if aN == 2 {
		goto I
	}
	N = K
	e = p
	q = k
	ad = k
	r = k
	s = k
J:
	aY = m.G1
	if aY == 2 {
		goto K
	}
	l = k
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	u = N
	c = ad
N:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(l == ae) != 0 {
		goto O
	}
	af = u
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	v = af
R:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	w = v
	x = r
	y = s
V:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(l == 2) != 0 {
		goto W
	}
	n = w
X:
	bl = m.G1
	if bl != 0 {
		goto Y
	}
	P = base.B2i32(q == 0)
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	z = n
ab:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	A = z
c:
	br = m.G1
	if br == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bB = m.G1
	if bB == am {
		H = p
		I = am
		goto a
	}
	Q = al
	goto G
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aS
	e = aX
	q = aT
	ad = aU
	r = aV
	s = aW
	goto J
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	al = 0
	goto d
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	l = a4
	goto L
M:
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	u = t + 12
	c = t
	goto N
O:
	m.StepsLeft = b - 1
	a8 = Fn4050(m, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = u
		C = e
		D = r
		E = s
		F = 0
		goto b
	}
	af = a8
	goto P
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = bb
	goto R
S:
	m.StepsLeft = b - 1
	Fn4054(m, v)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bd = m.G1
	if bd == ag {
		B = v
		C = e
		D = r
		E = s
		F = ag
		goto b
	}
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = O + 12
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if bf&32 != 0 {
		goto ag
	}
	ai = ah
ah:
	if q != 0 {
		goto ai
	}
	aj = c + 8
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(O+8)))
	w = bh
	x = ai
	y = aj
	goto V
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bg
	goto ah
ai:
	aj = 0
	goto aj
W:
	m.StepsLeft = b - 1
	bj = Fn371(m, x, w, y, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		B = w
		C = e
		D = x
		E = y
		F = 2
		goto b
	}
	n = bj
	goto X
Y:
	P = e
	goto Z
aa:
	if P != 0 {
		A = n
		goto c
	}
	if n != 2 {
		A = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bn
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn376(m, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = z
		C = P
		D = x
		E = y
		F = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = c + 16
	if A == 2 {
		goto ak
	}
	ak = A
al:
	al = ak
	goto d
ak:
	ak = 1
	goto al
H:
	m.G0 = i + 16
	m.StepsLeft = b
	return Q
o:
	an = 1
	m.StepsLeft = b - 1
	Fn4903(m, G, 0, an)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == an {
		H = G
		I = 2
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	S = bH
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16861966, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		H = S
		I = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4219(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, h, ai, aj, ak, al, am, c, L, j, k int32
	var l, an, ao, ap, aq, ar, as, at, n, au, av, aw, ax, o, ay, az int32
	var aA, N, aB, aC, O, p, aD, P, aE, aF, q, aG, r, aH, aI, aJ int32
	var aK, aL, d, aM, aN, aO, aP, aQ, aR, s, v, w, x, y, Q, aS int32
	var aT, aU, aV, aW, aX, aY, R, aZ, a0, z, a1, S, a2, a3, T, a4 int32
	var a5, a6, a7, a8, a9, ba, e, bb, bc, bd, U, V, be, A, bf, f int32
	var W, bg, X, bh, B, C, bi, t, Y, Z, u, bj, bk, bl, aa, bm int32
	var ab, D, bn, bo, bp, bq, E, ac, br, bs, F, G, H, I, J, K int32
	var bt, bu, bv, bw, bx, by, i, bz, bA, bB int32
	_ = bo
	g = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	L = g
	j = g
	k = g
	l = g
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	n = g
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	o = L
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	p = o
k:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(n == P) != 0 {
		goto l
	}
	q = p
m:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	A = c
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	f = A
	W = q
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	B = W
	C = l
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	t = B
	Y = k
u:
	Z = j
	u = Y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto w
	}
	D = Z
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
b:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ai
	L = am
	j = aj
	k = ak
	l = al
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = K
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	n = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	ax = Fn4896(m, aw)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(ax != 0)
	goto i
j:
	if o != 0 {
		f = c
		W = o
		goto q
	}
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	N = Fn4907(m, aA)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto C
	}
	O = 0
D:
	p = O
	goto k
C:
	aB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	O = aC
	goto D
l:
	m.StepsLeft = b - 1
	aE = Fn4347(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		F = c
		G = p
		H = j
		I = k
		J = l
		K = 0
		goto a
	}
	q = aE
	goto m
n:
	r = 0
	aH = m.G1
	if aH == 2 {
		goto E
	}
	s = c
	v = q
	w = r
	x = r
	y = 2492
	Q = r
F:
	aS = m.G1
	if aS == 2 {
		goto G
	}
	R = r
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	z = Q
J:
	a1 = m.G1
	S = 0
	if base.B2i32(a1 == S)|base.B2i32(R == S) != 0 {
		goto K
	}
	T = s
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	be = m.G1
	if be == V {
		F = c
		G = q
		H = j
		I = k
		J = l
		K = V
		goto a
	}
	A = U
	goto o
E:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	Q = aR
	goto F
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	U = 0
	goto c
G:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	R = aY
	goto H
I:
	m.StepsLeft = b - 1
	a0 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	z = a0
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn869(m, s, v, w, x, y, z)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto N
	}
	T = a2
	goto L
M:
	U = T
	goto c
p:
	m.StepsLeft = b
	return A
r:
	X = f + 8
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	B = base.B2i32(bh <= 0)
	C = X
	goto s
t:
	if B != 0 {
		goto b
	}
	t = f + 12
	Y = 0
	goto u
w:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bk&32 != 0 {
		goto O
	}
	aa = t
P:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aa+u))))
	ab = 1
	D = bm<<(uint(ab)%32) | ab
	goto x
O:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = bl
	goto P
y:
	m.StepsLeft = b - 1
	bo = Fn5057(m, D)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		F = f
		G = t
		H = D
		I = u
		J = C
		K = 2
		goto a
	}
	goto z
A:
	E = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	br = base.B2i32(E < ac)
	if E < ac {
		Z = br
		u = E
		goto v
	}
	goto b
B:
	m.StepsLeft = b
	return f
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, f, ap, aq, ar, as, at, c, g, j, x int32
	var P, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, Q, aE, aF, d int32
	var y, R, S, aG, T, l, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP int32
	var h, U, V, W, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, e, aZ int32
	var A, B, C, a0, X, Y, a1, a2, D, a3, E, a4, a5, a6, Z, aa int32
	var a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, p, bk int32
	var bl, bm, q, r, s, bn, bo, bp, bq, br, bs, t, bt, bu, bv, bw int32
	var u, F, G, H, bx, by, bz, bA, bB, bC, bD, bE, ab, ac, bF, bG int32
	var ad, bH, bI, bJ, bK, bL, bM, bN, v, bO, bP, bQ, ae, af, bR, I int32
	var bS, J, ag, ah, bT, ai, bU, bV, K, L, N, O, bW, bX, bY, bZ int32
	var b0, b1, i, b2, b3, b4 int32
	var aj int64
	_ = a4
	w = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	g = l1
	j = l2
	x = w
	P = w
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	k = w
h:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto i
	}
	aD = m.G0
	Q = aD - 16
	m.G0 = Q
	aE = *(*int32)(unsafe.Add(a, _consts[57]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	d = Q
	y = aE
	R = aF
j:
	if R != 0 {
		goto k
	}
	S = 1
l:
	if S != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	p = j
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	q = c
	r = g
	s = p
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	I = q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	J = I
	ag = r
	ah = s
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ap
	g = at
	j = aq
	x = ar
	P = as
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto h
i:
	d = x
	y = P
	R = x
	goto j
k:
	S = aB
	goto l
m:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(k == T) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
C:
	goto n
z:
	l = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	h = 16865122
	U = l
	V = l
	W = l
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	z = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	A = U
	B = V
	C = W
I:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(z == X) != 0 {
		goto J
	}
	D = h
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		K = c
		L = g
		N = j
		O = 0
		goto a
	}
	goto A
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aM
	U = aP
	V = aN
	W = aO
	goto E
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto b
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto G
H:
	aY = m.G0
	e = aY - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	m.StepsLeft = b - 1
	aZ = Fn6046(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Y = 0
	m.StepsLeft = b - 1
	a1 = Fn3986(m, B, h, C, Y)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		Z = h
		aa = Y
		goto c
	}
	D = a1
	goto K
L:
	E = 1
	m.StepsLeft = b - 1
	a4 = Fn2508(m, D, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == E {
		Z = D
		aa = E
		goto c
	}
	goto M
N:
	m.G0 = A + 32
	goto b
B:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(bi)
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto p
q:
	if p != 0 {
		J = c
		ag = g
		ah = p
		goto v
	}
	if c != 0 {
		goto O
	}
P:
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	q = c + 1
	r = bm
	s = d + 8
	goto r
O:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	goto P
s:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	u = r
	F = y
	G = q
	H = s
R:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto S
	}
	ab = 0
T:
	if base.B2i32(bx == 0)|base.B2i32(ab == 0) != 0 {
		goto U
	}
	ad = u
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	bR = m.G1
	if bR == af {
		K = q
		L = r
		N = s
		O = af
		goto a
	}
	I = ae
	goto t
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bt
	F = bu
	G = bv
	H = bw
	goto R
X:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	ae = 0
	goto d
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ab = bE
	goto T
U:
	ac = 1
	m.StepsLeft = b - 1
	bF = Fn4948(m, u, F, G, H, ac)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ac {
		goto X
	}
	ad = bF
	goto V
W:
	ae = ad
	goto d
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
w:
	ai = 1
	m.StepsLeft = b - 1
	Fn4903(m, J, 0, ai)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == ai {
		K = J
		L = ag
		N = ah
		O = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, f, ap, aq, ar, as, at, c, g, j, x int32
	var P, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, Q, aE, aF, d int32
	var y, R, S, aG, T, l, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP int32
	var h, U, V, W, aQ, aR, aS, aT, aU, aV, aW, z, aX, aY, e, aZ int32
	var A, B, C, a0, X, Y, a1, a2, D, a3, E, a4, a5, a6, Z, aa int32
	var a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, p, bk int32
	var bl, bm, q, r, s, bn, bo, bp, bq, br, bs, t, bt, bu, bv, bw int32
	var u, F, G, H, bx, by, bz, bA, bB, bC, bD, bE, ab, ac, bF, bG int32
	var ad, bH, bI, bJ, bK, bL, bM, bN, v, bO, bP, bQ, ae, af, bR, I int32
	var bS, J, ag, ah, bT, ai, bU, bV, K, L, N, O, bW, bX, bY, bZ int32
	var b0, b1, i, b2, b3, b4 int32
	var aj int64
	_ = a4
	w = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	g = l1
	j = l2
	x = w
	P = w
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	k = w
h:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto i
	}
	aD = m.G0
	Q = aD - 16
	m.G0 = Q
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	d = Q
	y = aE
	R = aF
j:
	if R != 0 {
		goto k
	}
	S = 1
l:
	if S != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	p = j
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	q = c
	r = g
	s = p
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	I = q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	J = I
	ag = r
	ah = s
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ap
	g = at
	j = aq
	x = ar
	P = as
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto h
i:
	d = x
	y = P
	R = x
	goto j
k:
	S = aB
	goto l
m:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(k == T) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
C:
	goto n
z:
	l = 0
	aH = m.G1
	if aH == 2 {
		goto D
	}
	h = 16865122
	U = l
	V = l
	W = l
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	z = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	A = U
	B = V
	C = W
I:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(z == X) != 0 {
		goto J
	}
	D = h
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		K = c
		L = g
		N = j
		O = 0
		goto a
	}
	goto A
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aM
	U = aP
	V = aN
	W = aO
	goto E
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto b
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto G
H:
	aY = m.G0
	e = aY - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	m.StepsLeft = b - 1
	aZ = Fn6046(m, h)
	a = m.M
	b = m.StepsLeft
	A = e
	B = e + 8
	C = aZ
	goto I
J:
	Y = 0
	m.StepsLeft = b - 1
	a1 = Fn3986(m, B, h, C, Y)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		Z = h
		aa = Y
		goto c
	}
	D = a1
	goto K
L:
	E = 1
	m.StepsLeft = b - 1
	a4 = Fn2508(m, D, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == E {
		Z = D
		aa = E
		goto c
	}
	goto M
N:
	m.G0 = A + 32
	goto b
B:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(bi)
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto p
q:
	if p != 0 {
		J = c
		ag = g
		ah = p
		goto v
	}
	if c != 0 {
		goto O
	}
P:
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	q = c + 1
	r = bm
	s = d + 8
	goto r
O:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	goto P
s:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	u = r
	F = y
	G = q
	H = s
R:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto S
	}
	ab = 0
T:
	if base.B2i32(bx == 0)|base.B2i32(ab == 0) != 0 {
		goto U
	}
	ad = u
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	bR = m.G1
	if bR == af {
		K = q
		L = r
		N = s
		O = af
		goto a
	}
	I = ae
	goto t
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bt
	F = bu
	G = bv
	H = bw
	goto R
X:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	ae = 0
	goto d
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ab = bE
	goto T
U:
	ac = 1
	m.StepsLeft = b - 1
	bF = Fn4948(m, u, F, G, H, ac)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == ac {
		goto X
	}
	ad = bF
	goto V
W:
	ae = ad
	goto d
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return I
w:
	ai = 1
	m.StepsLeft = b - 1
	Fn4903(m, J, 0, ai)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == ai {
		K = J
		L = ag
		N = ah
		O = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, an, ao, ap, aq, ar, n, as, at, au, av, o, c, E, O, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, aE, P, i, aF, Q, aG, aH, aI int32
	var aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, R, aU, aV, aW int32
	var S, p, aX, T, U, aY, aZ, V, a0, a1, a2, a3, a4, a5, W, a6 int32
	var a7, a8, a9, ba, F, bb, e, bc, j, bd, be, f, bf, bg, q, bh int32
	var X, bi, bj, r, bk, Y, bl, bm, bn, bo, bp, G, bq, br, bs, s int32
	var H, Z, bt, bu, bv, bw, bx, by, bz, I, bA, bB, t, u, v, bC int32
	var aa, J, bD, bE, k, bF, K, bG, bH, w, bI, bJ, ab, bK, ac, ad int32
	var bL, ae, af, bM, ag, ah, ai, bN, bO, bP, bQ, bR, bS, L, bT, bU int32
	var bV, aj, bW, N, bX, l, g, x, bY, bZ, ak, b0, b1, al, am, b2 int32
	var y, z, A, B, b3, b4, b5, b6, b7, b8, C, b9, ca, cb int32
	D = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	o = l0
	c = l1
	E = D
	O = D
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	h = D
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	i = O
l:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(h == Q) != 0 {
		goto m
	}
	e = o
n:
	bc = m.G1
	if bc != 0 {
		goto o
	}
	j = base.B2i32(c == 0)
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	f = j
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	q = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	r = q
x:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	N = c
z:
	bX = m.G1
	if bX == 0 {
		am = N
		goto A
	}
	l = r
	g = N
	x = f
b:
	bY = m.G1
	if bY == 0 {
		goto B
	}
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	al = g
E:
	am = al
A:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = as
	c = av
	E = at
	O = au
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = B
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	m.StepsLeft = b
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto j
k:
	aE = m.G0
	P = aE - 16
	m.G0 = P
	i = P
	goto l
m:
	aG = m.G1
	if aG == 2 {
		goto G
	}
	d = o
H:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	R = 0
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	p = d
L:
	aX = m.G1
	T = 0
	if base.B2i32(aX == T)|base.B2i32(R == T) != 0 {
		goto M
	}
	V = p
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		y = o
		z = c
		A = E
		B = 0
		goto a
	}
	e = F
	goto n
G:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d = aM
	goto H
P:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = U
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + W
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + W
	F = 0
	goto c
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = aT
	goto J
K:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV&31 == 20 {
		aW = *(*int32)(unsafe.Add(a, uint32(d+12)))
		F = aW
		goto c
	}
d:
	if 43775 < uint32(d) {
		goto Q
	}
	S = 8
R:
	p = int32(uint32(d) >> (uint(S) % 32))
	goto L
Q:
	S = 12
	goto R
M:
	U = 0
	m.StepsLeft = b - 1
	aY = Fn4333(m, p, U)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto P
	}
	V = aY
	goto N
O:
	F = V
	goto c
o:
	j = E
	goto p
q:
	if j != 0 {
		l = e
		g = c
		x = j
		goto b
	}
	if c&3 != 0 {
		l = e
		g = c
		x = j
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	f = be&31 - 5
	goto r
s:
	switch f {
	case 0:
	case 1:
		r = e
		goto x
	default:
		l = e
		g = c
		x = f
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	q = bg
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, q, 16820922, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	bi = m.G1
	if bi == X {
		y = q
		z = c
		A = f
		B = X
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Y = 0
	bl = m.G1
	if bl == 2 {
		goto S
	}
	s = c
	H = r
	Z = Y
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	I = Y
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	u = H
	v = Z
X:
	bC = m.G1
	aa = 0
	if base.B2i32(bC == aa)|base.B2i32(I == aa) != 0 {
		goto Y
	}
	k = u
Z:
	bF = m.G1
	if bF != 0 {
		goto aa
	}
	K = base.B2i32(0 <= k)
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	w = K
ad:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(I == 1) != 0 {
		goto ae
	}
	ac = w
af:
	ad = 1
	bL = m.G1
	if bL != 0 {
		goto ag
	}
	ae = ac<<(uint(ad)%32) | ad
ah:
	af = ae
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G1
	if bW == 1 {
		y = r
		z = c
		A = f
		B = 2
		goto a
	}
	N = aj
	goto z
S:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = bq
	H = bs
	Z = br
	goto T
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ai
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aj = 0
	goto e
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	I = bz
	goto V
W:
	bB = m.G0
	t = bB - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	u = t + 12
	v = t
	goto X
Y:
	J = 0
	m.StepsLeft = b - 1
	bD = Fn3412(m, s, u, J, J)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ag = s
		ah = u
		ai = J
		goto f
	}
	k = bD
	goto Z
aa:
	K = s
	goto ab
ac:
	if K == 0 {
		af = 2
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bH
	goto ad
ae:
	m.StepsLeft = b - 1
	bJ = Fn4064(m, w, k)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bK = m.G1
	if bK == ab {
		ag = w
		ah = k
		ai = ab
		goto f
	}
	ac = bJ
	goto af
ag:
	ae = k
	goto ah
aj:
	m.G0 = v + 16
	aj = af
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto C
D:
	ak = 1
	m.StepsLeft = b - 1
	b0 = Fn5050(m, g, 143, ak, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == ak {
		y = l
		z = g
		A = x
		B = 3
		goto a
	}
	al = b0
	goto E
F:
	m.G0 = i + 16
	m.StepsLeft = b
	return am
}
func Fn4301(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, T, U, V, W, X, f, Y, Z, aa, ab, d, e, H, I, ac int32
	var ad, ae, af, ag, ah, ai, g, aj, ak, J, c, h, al, i, K, am int32
	var r, L, j, s, k, an, N, ao, ap, l, n, t, aq, ar, as, at int32
	var au, av, u, aw, ax, ay, o, v, w, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, O, aH, aI, y, aJ, P, aK, aL, Q, R, aM, aN, aO, aP int32
	var aQ, aR, z, aS, aT, aU, S, aV, aW, A, B, C, aX, aY, aZ, a0 int32
	var D, E, F, G, a1, a2, a3, a4, a5, a6, p, a7, a8, a9 int32
	q = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	d = l0
	e = l1
	H = q
	I = q
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = q
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	c = H
	h = I
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	j = d
	s = e
	k = h
j:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(g == N) != 0 {
		goto k
	}
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	l = j
	n = s
	t = k
n:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	A = l
	B = n
	C = t
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Y
	e = Z
	H = ab
	I = aa
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = G
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto f
g:
	ak = m.G0
	J = ak - 32
	m.G0 = J
	c = J
	h = base.B2i32(e&1 == 0)
	goto h
i:
	if h != 0 {
		l = d
		n = e
		t = h
		goto n
	}
	i = e >> 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&1040384 != 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = am
y:
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	if i < 0 {
		A = r
		B = i
		C = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	j = c + 16
	s = i
	k = L
	goto j
x:
	r = int32(uint32(K)>>13) & 127
	goto y
k:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16905138, j)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		D = j
		E = s
		F = k
		G = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = m.G1
	if ar == 2 {
		goto z
	}
	o = 16789914
	v = l
	w = n
A:
	az = m.G1
	if az == 2 {
		goto B
	}
	x = 0
C:
	aG = m.G1
	O = 0
	if base.B2i32(aG == O)|base.B2i32(x == O) != 0 {
		goto D
	}
	y = o
E:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(x == 1) != 0 {
		goto F
	}
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
I:
	S = 1
	aV = m.G1
	if aV == S {
		D = l
		E = n
		F = t
		G = S
		goto a
	}
	goto p
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = aw
	v = ax
	w = ay
	goto A
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	goto I
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto C
D:
	m.StepsLeft = b - 1
	aH = Fn3989(m, o)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		Q = o
		R = 0
		goto b
	}
	y = aH
	goto E
F:
	m.StepsLeft = b - 1
	Fn1137(m, y, v, w)
	a = m.M
	b = m.StepsLeft
	P = 1
	aK = m.G1
	if aK == P {
		Q = y
		R = P
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16905096, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		D = A
		E = B
		F = C
		G = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, i, w, K, L int32
	var N, aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, P, aP, x, j, y int32
	var aQ, z, aR, Q, d, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1 int32
	var a2, A, R, S, T, U, V, a3, a4, a5, a6, a7, a8, a9, W, ba int32
	var X, Y, bb, bc, k, Z, l, n, bd, be, aa, ab, bf, bg, B, ac int32
	var bh, C, D, E, bi, bj, ad, bk, ae, F, G, bl, af, bm, bn, bo int32
	var bp, bq, br, bs, bt, ag, bu, ah, bv, bw, bx, by, bz, bA, f, bB int32
	var bC, bD, bE, bF, bG, o, g, ai, bH, aj, ak, al, bI, bJ, am, s int32
	var H, an, ao, bK, c, t, ap, bL, bM, aq, u, I, ar, as, bN, p int32
	var at, v, bO, au, J, bP, av, bQ, bR, bS, bT, bU, bV, bW, q, bX int32
	var bY, bZ int32
	_ = bm
	r = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	i = l0
	w = l1
	K = r
	L = r
	N = r
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	O = r
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	x = K
	j = L
	y = N
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	z = x
p:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(O == Q) != 0 {
		goto q
	}
f:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = aB
	w = aC
	K = aD
	L = aF
	N = aE
	goto j
s:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	m.StepsLeft = b
	return 0
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	O = aM
	goto l
m:
	aO = m.G0
	P = aO - 16
	m.G0 = P
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	x = aP
	j = P
	y = 0
	goto n
o:
	if x != 0 {
		goto f
	}
	z = j + 12
	goto p
q:
	d = 0
	aS = m.G1
	if aS == 2 {
		goto t
	}
	A = z
	R = d
	S = d
	T = d
	U = d
	V = d
u:
	a3 = m.G1
	if a3 == 2 {
		goto v
	}
	W = d
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	k = R
	Z = S
	l = U
	n = V
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	C = k
	D = Z
	E = n
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
	F = D
	G = T
C:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(W == af) != 0 {
		goto D
	}
E:
	bo = m.G1
	if bo == 0 {
		goto F
	}
g:
	bs = m.G1
	if bs == 0 {
		goto G
	}
a:
	bt = m.G1
	if bt == 0 {
		goto H
	}
h:
	bE = m.G1
	if bE == 1 {
		goto s
	}
	goto f
t:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 24
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = aX
	R = aY
	S = aZ
	T = a2
	U = a0
	V = a1
	goto u
I:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	goto h
v:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = a9
	goto w
x:
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = X + 32
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	bc = *(*int32)(unsafe.Add(a, _consts[38]))
	k = bc
	Z = Y
	l = X
	n = bb
	goto y
z:
	if k == 0 {
		goto J
	}
	if k != n {
		B = k
		goto b
	}
	goto a
b:
	ac = l + 45
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	C = B
	D = base.B2i32(bh != 1)
	E = ac
	goto A
K:
	ab = aa + 12
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == bf {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = bg
	goto b
J:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if aa != 0 {
		goto K
	}
	if n != 0 {
		B = 0
		goto b
	}
	goto a
B:
	if D != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = bj + 28
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39]))) = 0
	F = ae + 88
	G = ad
	goto C
D:
	m.StepsLeft = b - 1
	bm = Fn5860(m, F)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto I
	}
	goto E
F:
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bq+80)
	a = m.M
	b = m.StepsLeft
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if br != 0 {
		goto L
	}
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = C
	goto a
H:
	ag = l + 36
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bu + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	goto h
r:
	bG = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(bG) <= uint32(i-1) {
		v = y
		goto c
	}
	o = int32(uint32(i) >> 9)
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai&8192 != 0 {
		goto M
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aj = bH
N:
	ak = 0
	if uint32(aj) <= uint32(o) {
		v = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al&8192 != 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	am = bI
	s = bJ
P:
	H = 2
	if s == 0 {
		c = H
		goto d
	}
	if o < 0 {
		goto Q
	}
	if s <= o {
		c = H
		goto d
	}
	ao = o
R:
	bK = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	c = bK
d:
	if c == 2 {
		v = ak
		goto c
	}
	t = w | i<<1&1022
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 != 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = bL
	u = bM
T:
	I = 2
	if u == 0 {
		p = I
		goto e
	}
	if t < 0 {
		goto U
	}
	if u <= t {
		p = I
		goto e
	}
	as = t
V:
	bN = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	p = bN
e:
	if p == 2 {
		goto W
	}
	at = p
X:
	v = at
c:
	bO = *(*int32)(unsafe.Add(a, _consts[38]))
	if bO == 0 {
		goto Y
	}
Z:
	m.G0 = j + 16
	m.StepsLeft = b
	return v
M:
	aj = int32(uint32(ai)>>15) & 127
	goto N
O:
	am = g + 8
	s = int32(uint32(al)>>15) & 127
	goto P
Q:
	an = s + o
	if 0 <= an {
		ao = an
		goto R
	}
	c = H
	goto d
S:
	aq = c + 8
	u = int32(uint32(ap)>>15) & 127
	goto T
U:
	ar = u + t
	if 0 <= ar {
		as = ar
		goto V
	}
	p = I
	goto e
W:
	at = 0
	goto X
Y:
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	J = au + 36
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	av = bP - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	*(*int32)(unsafe.Add(a, uint32(j+12))) = av
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if bQ == 0 {
		goto aa
	}
ab:
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(au+32))) = 0
	goto ab
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, af, f, u, v int32
	var C, D, E, ag, ah, ai, aj, ak, al, am, i, an, F, w, G, ao int32
	var H, x, c, d, ap, I, aq, ar, J, n, y, K, L, as, g, z int32
	var at, N, au, av, aw, ax, ay, az, aA, o, aB, aC, aD, aE, aF, aG int32
	var aH, aI, O, P, aJ, aK, Q, aL, aM, aN, aO, aP, aQ, R, aR, aS int32
	var aT, aU, aV, S, aW, p, aX, T, aY, j, aZ, U, A, k, a0, a1 int32
	var a2, B, a3, a4, q, r, s, t, a5, a6, a7, a8, a9, ba, h, bb int32
	var bc, bd int32
	l = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	f = l0
	u = l1
	v = l2
	C = l
	D = l
	E = l
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	i = l
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	x = C
	c = D
	d = E
j:
	ap = m.G1
	if ap|x == 0 {
		goto k
	}
	z = x
l:
	at = m.G1
	N = 0
	if base.B2i32(at == N)|base.B2i32(i == N) != 0 {
		goto m
	}
	p = z
n:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	j = p
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	A = f
	k = c
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	a2 = m.G1
	if a2 != 0 {
		goto v
	}
	B = k | 1
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
c:
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aa
	u = af
	v = ab
	C = ac
	D = ad
	E = ae
	goto f
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = t
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	goto h
i:
	F = int32(uint32(f) >> 9)
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G&8192 != 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w+8)))
	H = ao
z:
	x = base.B2i32(uint32(H) <= uint32(F))
	c = F
	d = w
	goto j
y:
	H = int32(uint32(G)>>15) & 127
	goto z
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&8192 != 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = aq
	n = ar
B:
	y = 2
	if n == 0 {
		g = y
		goto b
	}
	if c < 0 {
		goto C
	}
	if n <= c {
		g = y
		goto b
	}
	L = c
D:
	as = *(*int32)(unsafe.Add(a, uint32(J+L<<2)))
	g = as
b:
	if g != 2 {
		j = g
		goto q
	}
	z = g
	goto l
A:
	J = d + 8
	n = int32(uint32(I)>>15) & 127
	goto B
C:
	K = n + c
	if 0 <= K {
		L = K
		goto D
	}
	g = y
	goto b
m:
	au = m.G1
	if au == 2 {
		goto E
	}
	o = 1024
F:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto G
	}
	O = 0
H:
	if base.B2i32(aB == 0)|base.B2i32(O == 0) != 0 {
		goto I
	}
	Q = o
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		q = f
		r = z
		s = c
		t = 0
		goto a
	}
	p = S
	goto n
E:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto F
L:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = P
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + R
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + R
	S = 0
	goto d
G:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = aI
	goto H
I:
	P = 0
	m.StepsLeft = b - 1
	aJ = Fn169(m, P, o)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto L
	}
	Q = aJ
	goto J
K:
	S = Q
	goto d
o:
	m.StepsLeft = b - 1
	Fn181(m, d, c, p)
	a = m.M
	b = m.StepsLeft
	T = 1
	aY = m.G1
	if aY == T {
		q = f
		r = p
		s = c
		t = T
		goto a
	}
	goto p
r:
	U = f << 1
	A = U
	k = U & 1022
	goto s
t:
	m.StepsLeft = b - 1
	Fn181(m, j, k, u)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		q = A
		r = j
		s = k
		t = 2
		goto a
	}
	goto u
v:
	B = A
	goto w
x:
	m.StepsLeft = b - 1
	Fn181(m, j, B, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		q = B
		r = j
		s = k
		t = 3
		goto a
	}
	goto c
	goto c
}
func Fn4509(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, E, F, G, H, h, I, J, K, L, d, u, n, v, N int32
	var O, P, Q, R, S, T, i, U, w, x, o, f, V, y, W, X int32
	var c, Y, Z, z, A, e, j, aa, ab, ac, k, ad, B, ae, af, p int32
	var ag, ah, ai, aj, q, r, s, t, ak, al, am, an, ao, ap, l, aq int32
	var ar, as int32
	var C, at int64
	_ = ah
	g = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	u = g
	n = g
	v = g
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	i = g
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	o = u
	f = v
h:
	V = m.G1
	y = 0
	if base.B2i32(V == y)|base.B2i32(i == y) != 0 {
		goto i
	}
	c = o
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	e = c
	j = n
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	k = d
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	p = k
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = I
	u = L
	n = J
	v = K
	goto d
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto f
g:
	w = m.G0
	x = w - 16
	m.G0 = x
	o = w
	f = x
	goto h
i:
	m.StepsLeft = b - 1
	W = Fn1043(m, d, 17208756)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		q = d
		r = o
		s = n
		t = 0
		goto a
	}
	c = W
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	C = *(*int64)(unsafe.Add(a, uint32(Z+152)))
	z = c + 8
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	if C != at {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = A
	j = base.B2i32(A == 0)
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(z))) = C
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto w
m:
	if j != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab&31 == 7 {
		p = d
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	k = ac
	goto n
o:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16855760, f)
	a = m.M
	b = m.StepsLeft
	B = 1
	ae = m.G1
	if ae == B {
		q = k
		r = e
		s = j
		t = B
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	ah = Fn224(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		q = p
		r = e
		s = j
		t = 2
		goto a
	}
	goto t
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return p
}
func Fn4515(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, v, w, x, y, z, l, A, B, d, n, C, D, E, F, G int32
	var H, I, e, J, K, f, L, o, N, p, O, P, b, Q, R, q int32
	var g, r, S, s, T, U, h, V, W, X, i, j, Y, Z, aa, ab int32
	var ac, ad, t, ae, af, ag int32
	var u, ah int64
	k = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	d = l0
	n = k
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	e = k
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	f = n
h:
	L = m.G1
	if f != 0 {
		goto i
	}
	o = 1
j:
	if o != 0 {
		goto k
	}
l:
	X = m.G1
	if X == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = A
	n = B
	goto d
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 8
	m.StepsLeft = c
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto f
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = K & 2
	goto h
i:
	o = L
	goto j
k:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(e == p) != 0 {
		goto n
	}
	b = f
o:
	Q = m.G1
	if Q == 0 {
		goto p
	}
q:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	U = m.G1
	if U != 0 {
		goto t
	}
	h = b + 28
u:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	goto l
n:
	m.StepsLeft = c - 1
	O = Fn1043(m, d, 17208792)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		i = f
		j = 0
		goto a
	}
	b = O
	goto o
p:
	R = *(*int32)(unsafe.Add(a, _consts[33]))
	u = *(*int64)(unsafe.Add(a, uint32(R+152)))
	q = b + 8
	ah = *(*int64)(unsafe.Add(a, uint32(q)))
	if u != ah {
		goto x
	}
y:
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&31 == 27 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 131072
b:
	goto q
x:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(q))) = u
	g = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto y
r:
	m.StepsLeft = c - 1
	Fn4404(m, b, 2147483647)
	a = m.M
	c = m.StepsLeft
	s = 1
	T = m.G1
	if T == s {
		i = b
		j = s
		goto a
	}
	goto s
t:
	h = b
	goto u
v:
	m.StepsLeft = c - 1
	Fn4404(m, h, 2147483647)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		i = h
		j = 2
		goto a
	}
	goto w
m:
	m.StepsLeft = c
	return d
}
func Fn4518(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, D, E, F, G, H, h, I, J, K, d, p, q, L, N, O int32
	var P, Q, R, S, i, T, r, s, j, e, U, t, V, W, b, X int32
	var Y, u, k, f, l, Z, v, w, aa, n, x, ab, y, ac, ad, z int32
	var A, B, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	var C, an int64
	g = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	p = g
	q = g
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	i = g
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	j = p
	e = q
h:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(i == t) != 0 {
		goto i
	}
	b = j
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	n = d
	x = b
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = I
	p = K
	q = J
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = c
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	i = S
	goto f
g:
	r = m.G0
	s = r - 16
	m.G0 = s
	j = r
	e = s
	goto h
i:
	m.StepsLeft = c - 1
	V = Fn1043(m, d, 17208792)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		z = d
		A = j
		B = 0
		goto b
	}
	b = V
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	C = *(*int64)(unsafe.Add(a, uint32(Y+152)))
	u = b + 8
	an = *(*int64)(unsafe.Add(a, uint32(u)))
	if C != an {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&31 != 7 {
		goto a
	}
	if l&8192 != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	v = Z
s:
	m.G0 = e + 16
	if v != 0 {
		goto t
	}
	w = 6
u:
	m.StepsLeft = c
	return w
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(u))) = C
	k = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	n = aa
	x = f
	goto l
r:
	v = int32(uint32(l)>>15) & 127
	goto s
t:
	w = 0
	goto u
m:
	m.StepsLeft = c - 1
	Fn1016(m, n, 16855760, e)
	a = m.M
	c = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		z = n
		A = x
		B = y
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, h, ay, az, aA, aB, aC, p, q, i, x int32
	var y, aD, aE, aF, aG, aH, aI, aJ, r, aK, U, V, aL, aM, aN, aO int32
	var aP, W, aQ, aR, e, X, aS, aT, aU, aV, aW, aX, aY, s, aZ, t int32
	var a0, a1, a2, j, a3, Y, a4, a5, k, a6, z, A, a7, Z, a8, a9 int32
	var aa, ab, ba, bb, bc, B, C, D, bd, be, bf, bg, bh, bi, ac, bj int32
	var bk, bl, ad, bm, f, bn, ae, bo, E, d, bp, af, bq, br, bs, bt int32
	var bu, ag, bv, bw, g, ah, bx, by, bz, bA, bB, bC, bD, u, bE, v int32
	var bF, bG, bH, l, bI, ai, bJ, bK, n, bL, F, G, bM, aj, bN, bO int32
	var ak, al, bP, bQ, bR, H, I, J, bS, bT, bU, bV, bW, bX, am, bY int32
	var bZ, b0, an, ao, b1, c, b2, K, ap, b3, aq, b4, ar, L, N, as int32
	var b5, b6, O, b7, b8, P, Q, R, S, T, b9, ca, cb, cc, cd, ce int32
	var o, cf, cg, ch int32
	w = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	p = l0
	q = l1
	i = l2
	x = w
	y = w
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	r = w
j:
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(r == U) != 0 {
		goto k
	}
	f = x
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	E = p
	d = q
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	c = i
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	L = E
	N = c
	as = f
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	O = L
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = ay
	q = aC
	i = az
	x = aB
	y = aA
	goto h
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = T
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	r = aJ
	goto j
k:
	V = 0
	aL = m.G1
	if aL == 2 {
		goto v
	}
	e = 8
	X = V
w:
	aS = m.G1
	if aS == 2 {
		goto x
	}
	s = V
y:
	aZ = m.G1
	if aZ != 0 {
		goto z
	}
	t = base.B2i32(e < 0)
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	j = t
C:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(s == Y) != 0 {
		goto D
	}
	k = e
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	z = k
	A = j
G:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	aa = z
	ab = A
K:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G1
	if bm == 1 {
		P = p
		Q = q
		R = i
		S = x
		T = 0
		goto b
	}
	f = ad
	goto l
v:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	e = aQ
	X = aR
	goto w
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = D
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = C
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	ad = 0
	goto e
x:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = aY
	goto y
z:
	t = X
	goto A
B:
	if t != 0 {
		z = e
		A = t
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+552)))
	j = a2
	goto C
D:
	m.StepsLeft = b - 1
	a4 = Fn1430(m, j, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = e
		C = j
		D = 0
		goto c
	}
	k = a4
	goto E
F:
	if k == 0 {
		aa = k
		ab = j
		goto K
	}
	ad = k
	goto e
H:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		B = z
		C = A
		D = Z
		goto c
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		B = aa
		C = ab
		D = 2
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	ae = p + 144
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = ae
	d = bo
	goto n
o:
	af = 0
	bq = m.G1
	if bq == 2 {
		goto O
	}
	g = 20
	ah = af
P:
	bx = m.G1
	if bx == 2 {
		goto Q
	}
	u = af
R:
	bE = m.G1
	if bE != 0 {
		goto S
	}
	v = base.B2i32(g < 0)
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	l = v
V:
	bI = m.G1
	ai = 0
	if base.B2i32(bI == ai)|base.B2i32(u == ai) != 0 {
		goto W
	}
	n = g
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	F = n
	G = l
Z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(u == 1) != 0 {
		goto aa
	}
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	ak = F
	al = G
ad:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(u == 2) != 0 {
		goto ae
	}
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = 1
	b1 = m.G1
	if b1 == ao {
		P = E
		Q = d
		R = i
		S = f
		T = ao
		goto b
	}
	c = an
	goto p
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	g = bv
	ah = bw
	goto P
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(am))) = H
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = I
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	an = 0
	goto f
Q:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	u = bD
	goto R
S:
	v = ah
	goto T
U:
	if v != 0 {
		F = g
		G = v
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[33]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+552)))
	l = bH
	goto V
W:
	m.StepsLeft = b - 1
	bJ = Fn1430(m, l, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		H = g
		I = l
		J = 0
		goto d
	}
	n = bJ
	goto X
Y:
	if n == 0 {
		ak = n
		al = l
		goto ad
	}
	an = n
	goto f
aa:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bN = m.G1
	if bN == aj {
		H = F
		I = G
		J = aj
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		H = ak
		I = al
		J = 2
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2645
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 100
	K = d + 104
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aq = b3 + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b4 | 8
	ar = *(*int32)(unsafe.Add(a, uint32(d+84)))
	L = base.B2i32(ar == 0)
	N = ar
	as = K
	goto r
s:
	if L != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+88)))
	O = b6
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		P = O
		Q = d
		R = N
		S = as
		T = 2
		goto b
	}
	goto a
	goto a
}
func Fn4576(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, S, T, U, V, f, W, X, Y, Z, d, c, y, z, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, A, aj, ak, B, u, C, D int32
	var h, i, al, E, am, F, an, ao, e, ap, aq, ar, G, as, at, v int32
	var au, av, H, aw, I, ax, ay, J, j, K, k, L, N, O, w, az int32
	var aA, aB, p, q, r, aC, aD, aE, aF, aG, aH, l, aI, aJ, aK int32
	var aL, n, aM, o, x, P, Q, s int64
	t = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	d = l0
	c = l1
	y = t
	z = t
	n = 0
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = t
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = y
	i = z
j:
	al = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	v = h
	x = n
n:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 2) != 0 {
		goto o
	}
p:
	H = v
	P = x
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	I = H
	Q = P
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	w = d
u:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int64)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = W
	c = Z
	y = X
	z = Y
	n = aL
	goto f
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = r
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = s
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 24
	m.StepsLeft = b
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 < uint32(ak-1) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if B == 0 {
		goto a
	}
	u = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17209152 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if C != 0 {
		u = C
		goto y
	}
a:
	D = 0
A:
	h = base.B2i32(D == 0)
	i = A
	goto j
z:
	D = 1
	goto A
k:
	E = al
	goto l
m:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(g == F) != 0 {
		goto B
	}
	e = h
C:
	ap = m.G1
	if ap == 0 {
		goto D
	}
	o = n
E:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
G:
	at = m.G1
	if at == 0 {
		H = e
		P = o
		goto q
	}
	v = e
	x = o
	goto n
B:
	m.StepsLeft = b - 1
	an = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = d
		q = h
		s = n
		r = 0
		goto b
	}
	e = an
	goto C
D:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+28))))
	if aq&14336 == 6144 {
		I = e
		Q = n
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(e)))
	o = aM
	goto E
F:
	m.StepsLeft = b - 1
	Fn4574(m, d, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		p = d
		q = e
		s = o
		r = G
		goto b
	}
	goto G
o:
	m.StepsLeft = b - 1
	Fn4573(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		p = d
		q = v
		s = x
		r = 2
		goto b
	}
	goto p
r:
	m.G0 = i + 16
	m.StepsLeft = b
	return
t:
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
c:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K != 0 {
		goto H
	}
I:
	O = 0
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	w = ay
	goto u
d:
	switch c {
	case 0:
		j = 17863916
		goto c
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	J = 17865128
N:
	j = J
	goto c
L:
	j = 17863912
	goto c
K:
	j = 17863908
	goto c
M:
	J = 17863836
	goto N
H:
	k = K
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(k&3 == 0)&base.B2i32(L&8223 == 8194) != 0 {
		goto P
	}
	if L&31 != 28 {
		O = k
		goto J
	}
P:
	N = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if N != 0 {
		k = N
		goto O
	}
	goto I
v:
	m.StepsLeft = b - 1
	Fn1016(m, w, 16922462, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		p = w
		q = I
		s = Q
		r = 3
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, c, y, D, z, ab int32
	var ac, ad, ae, af, ag, ah, e, ai, aj, E, f, ak, F, al, am, l int32
	var an, ao, g, ap, aq, G, h, H, i, I, J, A, B, n, ar, K int32
	var as, at, C, o, au, av, aw, ax, p, ay, az, aA, aB, aC, aD, aE int32
	var aF, q, aG, aH, aI, aJ, aK, aL, aM, aN, L, N, aO, aP, O, aQ int32
	var aR, aS, aT, aU, aV, P, aW, aX, aY, aZ, a0, Q, a1, R, a2, r int32
	var s, t, u, a3, a4, a5, a6, a7, a8, j, a9, ba, bb int32
	var bc, v, bd, w, x int64
	k = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
	y = k
	D = k
	z = k
	v = 0
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	e = k
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	f = D
j:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(e == F) != 0 {
		goto k
	}
	l = y
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	g = z
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	B = c
	n = l
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	C = B
	o = n
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	w = v
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	p = C
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	R = p
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = X
	y = aa
	D = Y
	z = Z
	v = bc
	goto f
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = u
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto h
i:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	f = E
	goto j
k:
	m.StepsLeft = b - 1
	al = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = y
		t = z
		x = v
		u = 0
		goto a
	}
	l = al
	goto l
m:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l+28))))
	g = base.B2i32(ao&14336 != 6144)
	goto n
o:
	if g != 0 {
		C = c
		o = l
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	h = c + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 0 {
		goto B
	}
C:
	A = 0
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = A
	n = aq
	goto p
c:
	switch c {
	case 0:
		h = 17863916
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	G = 17865128
H:
	h = G
	goto b
F:
	h = 17863912
	goto b
E:
	h = 17863908
	goto b
G:
	G = 17863836
	goto H
B:
	i = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(i&3 == 0)&base.B2i32(I&8223 == 8194) != 0 {
		goto J
	}
	if I&31 != 28 {
		A = i
		goto D
	}
J:
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if J != 0 {
		i = J
		goto I
	}
	goto C
q:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16922462, f)
	a = m.M
	b = m.StepsLeft
	K = 1
	as = m.G1
	if as == K {
		r = B
		s = n
		t = g
		x = v
		u = K
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bd = *(*int64)(unsafe.Add(a, uint32(o)))
	w = bd
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn4636(m, w)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = C
		s = o
		t = g
		x = w
		u = 2
		goto a
	}
	p = aw
	goto x
y:
	az = m.G1
	if az == 2 {
		goto K
	}
	q = p
L:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto M
	}
	L = 0
N:
	if base.B2i32(aG == 0)|base.B2i32(L == 0) != 0 {
		goto O
	}
	O = q
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		r = p
		s = o
		t = g
		x = w
		u = 3
		goto a
	}
	R = Q
	goto z
K:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto L
R:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + P
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + P
	Q = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = aN
	goto N
O:
	N = 1
	m.StepsLeft = b - 1
	aO = Fn2861(m, q, N)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == N {
		goto R
	}
	O = aO
	goto P
Q:
	Q = O
	goto d
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return R
}
func Fn4780(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, g, aB, aC, aD, aE, aF, l, u, R, v int32
	var w, aG, aH, aI, aJ, aK, aL, aM, n, aN, aO, S, c, aP, T, x int32
	var aQ, aR, aS, aT, aU, y, aV, aW, aX, h, U, V, aY, aZ, a0, a1 int32
	var a2, a3, a4, W, a5, a6, a7, z, A, a8, X, a9, ba, Y, bb, bc int32
	var bd, be, bf, bg, bh, B, bi, bj, bk, Z, bl, d, bm, aa, C, ab int32
	var o, D, ac, ad, E, ae, af, F, ag, ah, G, ai, aj, bn, H, bo int32
	var bp, e, p, q, bq, br, ak, bs, bt, bu, bv, bw, i, bx, al, by int32
	var bz, bA, bB, bC, am, bD, bE, j, an, bF, bG, bH, bI, bJ, bK, bL int32
	var ao, bM, ap, r, I, bN, aq, ar, bO, bP, s, bQ, as, bR, bS, J int32
	var bT, bU, bV, bW, bX, bY, at, bZ, b0, b1, au, av, b2, K, b3, b4 int32
	var b5, b6, t, b7, b8, L, N, O, P, Q, b9, ca, cb, cc, cd, ce int32
	var k, cf, cg, ch int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	l = l0
	u = f
	R = f
	v = f
	w = f
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	n = f
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	c = R
m:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(n == T) != 0 {
		goto n
	}
	d = u
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	e = l
	p = v
	q = w
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	i = e
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	K = d
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	t = i
a:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = aB
	u = aF
	R = aC
	v = aD
	w = aE
	goto i
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
	goto k
l:
	aO = m.G0
	S = aO - 16
	m.G0 = S
	c = S
	goto m
n:
	x = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	h = l
	U = x
	V = x
D:
	aY = m.G1
	if aY == 2 {
		goto E
	}
	W = x
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	z = U
	A = V
H:
	a8 = m.G1
	X = 0
	if base.B2i32(a8 == X)|base.B2i32(W == X) != 0 {
		goto I
	}
	Y = h
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		L = l
		N = u
		O = v
		P = w
		Q = 0
		goto b
	}
	d = Z
	goto o
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	h = aV
	U = aX
	V = aW
	goto D
L:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	Z = 0
	goto c
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto F
G:
	m.StepsLeft = b - 1
	a6 = Fn6046(m, h)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, _consts[63]))
	z = a6
	A = a7
	goto H
I:
	m.StepsLeft = b - 1
	a9 = Fn4341(m, h, z, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto L
	}
	Y = a9
	goto J
K:
	Z = Y
	goto c
p:
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab <= C {
		H = C
		goto d
	}
	if 170 < uint32(d) {
		goto M
	}
	o = d
N:
	D = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ac = 1
	ad = ab - ac
	E = o & ad
	ae = *(*int32)(unsafe.Add(a, uint32(D+E<<3)))
	if o != int32(uint32(ae)>>(uint(ac)%32)) {
		goto O
	}
	aj = E
P:
	bn = *(*int32)(unsafe.Add(a, uint32(D+aj<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn
	H = 1
d:
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = bp
	p = H
	q = bo
	goto q
M:
	o = int32(uint32(d) >> 4)
	goto N
O:
	af = E
	F = 1
	ag = ae
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag&1 == 0 {
		H = C
		goto d
	}
	ah = 1
	G = (af + F) & ad
	ai = *(*int32)(unsafe.Add(a, uint32(D+G<<3)))
	if o != int32(uint32(ai)>>(uint(ah)%32)) {
		af = G
		F = F + ah
		ag = ai
		goto Q
	}
	aj = G
	goto P
r:
	if q != 0 {
		t = e
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, uint32(br+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+20)))
	if bs == bu {
		t = e
		goto a
	}
	if p == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bv != 0 {
		t = e
		goto a
	}
e:
	bw = *(*int32)(unsafe.Add(a, _consts[65]))
	i = bw
	goto s
t:
	al = 0
	by = m.G1
	if by == 2 {
		goto R
	}
	j = d
	an = al
S:
	bF = m.G1
	if bF == 2 {
		goto T
	}
	ao = al
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	r = j
	I = an
W:
	bN = m.G1
	aq = 0
	if base.B2i32(bN == aq)|base.B2i32(ao == aq) != 0 {
		goto X
	}
	s = r
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	b2 = m.G1
	if b2 == av {
		L = i
		N = d
		O = p
		P = q
		Q = av
		goto b
	}
	K = au
	goto u
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	bE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = bD
	an = bE
	goto S
aa:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ar
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(at))) = r
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	au = 0
	goto f
T:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ao = bL
	goto U
V:
	if 170 < uint32(j) {
		goto ab
	}
	ap = j
ac:
	r = ap
	I = 0
	goto W
ab:
	ap = int32(uint32(j) >> 4)
	goto ac
X:
	ar = 0
	m.StepsLeft = b - 1
	bO = Fn4333(m, r, ar)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aa
	}
	s = bO
	goto Y
Z:
	if s == 0 {
		J = I
		goto g
	}
	as = s + 12
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if bR&32 == 0 {
		J = as
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	J = bS
g:
	au = J
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto w
x:
	m.StepsLeft = b - 1
	Fn1016(m, i, 16795004, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		L = i
		N = K
		O = p
		P = q
		Q = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(t+8))) = uint8(b8)
	m.G0 = c + 16
	goto B
}
func Fn4864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, n, o, p, q, c, r, s, t, d, e, i, u, v, w int32
	var x, y, z, A, j, B, C, f, D, k, E, F, G, H, I, J int32
	var K, g, L, N, O int32
	h = 0
	l = m.G1
	if l == 2 {
		goto b
	}
	d = l0
	e = l1
	i = h
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	j = h
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	f = i
g:
	D = m.G1
	k = 0
	if base.B2i32(D == k)|base.B2i32(j == k) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 12
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = r
	e = s
	i = t
	goto c
i:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 12
	m.StepsLeft = b
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	j = A
	goto e
f:
	C = *(*int32)(unsafe.Add(a, _consts[66]))
	f = C
	goto g
h:
	m.StepsLeft = b - 1
	Fn4863(m, f, d, e)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn5001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, y, W, n, o, z, A, p, B, C int32
	var q, D, r, s, X, Y, t, Z, E, e, i, F, u, aa, v, G int32
	var ab, j, ac, w, k, ad, H, ae, I, af, x, ag, J, f, g, ah int32
	var K, ai, aj, l, ak, L, al, am, c, h, an, d, ao, N, O, ap int32
	var aq, ar, as, at, au, av int32
	P = m.G1
	if P == 2 {
		goto g
	}
	y = 0
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(y == N) != 0 {
		goto k
	}
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = O
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	y = V
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+16)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = z & 128
	if A != 0 {
		goto o
	}
	q = o
	D = z
p:
	if D&2 == 0 {
		goto q
	}
	E = q
r:
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if i == 0 {
		d = e
		goto b
	}
	if i&3 != 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&31 != 26 {
		d = e
		goto b
	}
	switch int32(uint32(F)>>12)&15 - 1 {
	case 0:
		goto c
	case 1:
		goto s
	default:
		d = e
	}
b:
	m.StepsLeft = b
	return d
o:
	p = n + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&128 != 0 {
		p = p + 28
		goto t
	}
	q = B
	D = C
	goto p
c:
	if A != 0 {
		goto u
	}
	j = o
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac&2 == 0 {
		goto w
	}
	J = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if g == f {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ah)>>12)&15 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = f
	case 5:
		goto A
	}
a:
	h = c
d:
	if h == 0 {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	d = an & 7
	goto b
q:
	r = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if s == 0 {
		goto f
	}
	if s&3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X&61471 == 4122 {
		goto c
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	t = Y & -4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z&2 == 0 {
		r = t
		goto B
	}
	E = t
	goto r
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u == 0 {
		d = e
		goto b
	}
	if u&3 != 0 {
		d = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&61471 != 4122 {
		d = e
		goto b
	}
	goto c
u:
	v = n + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ab&128 != 0 {
		v = v + 28
		goto C
	}
	j = G
	goto v
w:
	w = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ad)>>12)&15 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(w-4)))
	x = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag&2 == 0 {
		w = x
		goto D
	}
	J = x
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ae&15 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if I != 0 {
		c = I
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ak)>>12)&15 - 1 {
	case 0:
		goto F
	default:
		c = f
		goto a
	case 5:
		goto G
	}
y:
	h = g
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ai&15 != 0 {
		c = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+12)))
	h = aj
	goto d
F:
	c = l
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al&15 != 0 {
		c = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(L+12)))
	h = am
	goto d
k:
	O = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, O)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5002(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, y, W, n, o, z, A, p, B, C int32
	var q, D, r, s, X, Y, t, Z, E, d, i, F, u, aa, v, G int32
	var ab, j, ac, w, k, ad, H, ae, I, af, x, ag, J, f, g, ah int32
	var K, ai, aj, l, ak, L, al, am, c, h, an, e, ao, N, O, ap int32
	var aq, ar, as, at, au, av int32
	P = m.G1
	if P == 2 {
		goto g
	}
	y = 0
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(y == N) != 0 {
		goto k
	}
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = O
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	y = V
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+16)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = z & 128
	if A != 0 {
		goto o
	}
	q = o
	D = z
p:
	if D&2 == 0 {
		goto q
	}
	E = q
r:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if i == d {
		e = d
		goto b
	}
	if i&3 != 0 {
		e = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&31 != 26 {
		e = d
		goto b
	}
	switch int32(uint32(F)>>12)&15 - 1 {
	case 0:
		goto c
	case 1:
		goto s
	default:
		e = d
	}
b:
	m.StepsLeft = b
	return e
o:
	p = n + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&128 != 0 {
		p = p + 28
		goto t
	}
	q = B
	D = C
	goto p
c:
	if A != 0 {
		goto u
	}
	j = o
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac&2 == 0 {
		goto w
	}
	J = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if g == f {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ah)>>12)&15 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = f
	case 5:
		goto A
	}
a:
	h = c
d:
	if h == 0 {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	e = int32(uint32(an)>>3) & 1
	goto b
q:
	r = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if s == 0 {
		goto f
	}
	if s&3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X&61471 == 4122 {
		goto c
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	t = Y & -4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z&2 == 0 {
		r = t
		goto B
	}
	E = t
	goto r
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u == 0 {
		e = d
		goto b
	}
	if u&3 != 0 {
		e = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&61471 != 4122 {
		e = d
		goto b
	}
	goto c
u:
	v = n + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ab&128 != 0 {
		v = v + 28
		goto C
	}
	j = G
	goto v
w:
	w = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ad)>>12)&15 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(w-4)))
	x = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag&2 == 0 {
		w = x
		goto D
	}
	J = x
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ae&15 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if I != 0 {
		c = I
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ak)>>12)&15 - 1 {
	case 0:
		goto F
	default:
		c = f
		goto a
	case 5:
		goto G
	}
y:
	h = g
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ai&15 != 0 {
		c = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+12)))
	h = aj
	goto d
F:
	c = l
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al&15 != 0 {
		c = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(L+12)))
	h = am
	goto d
k:
	O = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, O)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, aU, v, w int32
	var j, x, R, y, ah, aV, aW, aX, aY, aZ, a0, a1, k, a2, a3, z int32
	var a4, ai, S, a5, aj, ak, a6, a7, a8, a9, ba, T, bb, bc, bd, A int32
	var l, al, be, bf, bg, bh, bi, bj, bk, U, bl, bm, am, c, bn, an int32
	var V, bo, ao, bp, bq, B, br, bs, C, bt, ap, bu, aq, bv, ar, bw int32
	var as, at, bx, by, bz, bA, bB, bC, W, bD, bE, bF, au, bG, g, bH int32
	var bI, D, bJ, E, n, bK, av, bL, bM, bN, bO, bP, X, bQ, bR, bS int32
	var F, Y, aw, bT, bU, bV, bW, bX, bY, bZ, ax, b0, b1, Z, b2, ay int32
	var b3, b4, az, b5, b6, b7, b8, b9, ca, cb, aa, cc, cd, ce, aA, aB int32
	var cf, G, cg, ch, ci, ab, cj, ac, aC, ck, ad, cl, cm, cn, co, cp int32
	var o, cq, cr, cs, ct, cu, p, H, I, aD, ae, cv, cw, cx, cy, cz int32
	var cA, cB, h, cC, cD, J, cE, aE, cF, cG, d, cH, cI, i, cJ, cK int32
	var aF, cL, K, cM, cN, cO, af, cP, cQ, cR, ag, cS, cT, cU, aG, cV int32
	var q, r, s, t, cW, cX, cY, cZ, c0, c1, u, c2, c3, c4, aH, c5 int32
	var aI, c6, L, N, O, P, c7, c8, c9, da, db, dc, f, dd, de, df int32
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	v = l0
	w = l1
	j = l2
	x = l3
	R = l4
	y = Q
	ah = Q
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	k = Q
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	z = ah
m:
	a4 = m.G1
	if y != 0 {
		goto n
	}
	ai = 1
o:
	S = 0
	a5 = m.G1
	if base.B2i32(a5 == S)|base.B2i32(k == S) != 0 {
		goto p
	}
	aj = S
q:
	if aj != 0 {
		goto r
	}
	g = y
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	D = v
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	E = D
	n = j
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	G = E
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ab = G
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	ac = ab
	aC = n
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	aI = ac
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = aO
	w = aU
	j = aP
	x = aQ
	R = aR
	y = aT
	ah = aS
	goto i
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto k
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	z = a3
	goto m
n:
	ai = a4
	goto o
p:
	aj = ai
	goto q
r:
	ak = 0
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	A = 16804506
	l = 36
	al = ak
H:
	be = m.G1
	if be == 2 {
		goto I
	}
	U = ak
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	c = al
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	V = A
N:
	bo = m.G1
	ao = 0
	if base.B2i32(bo == ao)|base.B2i32(U == ao) != 0 {
		goto O
	}
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	B = V
c:
	br = m.G1
	if br == 0 {
		goto R
	}
	C = B
S:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(U == 1) != 0 {
		goto T
	}
	ar = C
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		L = v
		N = j
		O = y
		P = 0
		goto b
	}
	g = au
	goto s
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	A = bb
	l = bc
	al = bd
	goto H
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = at
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	au = 0
	goto d
I:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	U = bk
	goto J
K:
	bm = m.G0
	am = bm - 32
	m.G0 = am
	c = am
	goto L
M:
	if A != 0 {
		B = A
		goto c
	}
	an = 16938476
	if l == 0 {
		B = an
		goto c
	}
	V = an
	goto N
O:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		as = V
		at = 0
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	C = c + 12
	goto S
T:
	ap = 0
	m.StepsLeft = b - 1
	bu = Fn3981(m, C, ap, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bv = m.G1
	if bv == aq {
		as = C
		at = aq
		goto e
	}
	ar = bu
	goto U
V:
	m.G0 = c + 32
	au = ar
	goto d
t:
	bI = *(*int32)(unsafe.Add(a, _consts[67]))
	D = base.B2i32(bI != v)
	goto u
v:
	if D != 0 {
		ac = D
		aC = j
		goto C
	}
	E = j - 1
	n = x + 4
	goto w
x:
	av = 0
	bL = m.G1
	if bL == 2 {
		goto W
	}
	F = E
	Y = n
	aw = av
X:
	bT = m.G1
	if bT == 2 {
		goto Y
	}
	ax = av
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	Z = aw
ab:
	b2 = m.G1
	ay = 0
	if base.B2i32(b2 == ay)|base.B2i32(ax == ay) != 0 {
		goto ac
	}
	az = F
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	cf = m.G1
	if cf == aB {
		L = E
		N = n
		O = g
		P = aB
		goto b
	}
	G = aA
	goto y
W:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	bR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	F = bQ
	Y = bR
	aw = bS
	goto X
af:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aA = 0
	goto f
Y:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ax = bZ
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = b1
	goto ab
ac:
	m.StepsLeft = b - 1
	b3 = Fn172(m, Z, F, Y)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto af
	}
	az = b3
	goto ad
ae:
	aA = az
	goto f
z:
	m.StepsLeft = b - 1
	ch = Fn1055(m, g, w, z, G, R)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		L = G
		N = n
		O = g
		P = 2
		goto b
	}
	ab = ch
	goto A
B:
	m.StepsLeft = b
	return ab
D:
	ad = 0
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	p = g
	H = w
	I = z
	aD = ad
	ae = ad
ah:
	cv = m.G1
	if cv == 2 {
		goto ai
	}
	h = ad
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	J = aD
al:
	cE = m.G1
	aE = 0
	if base.B2i32(cE == aE)|base.B2i32(h == aE) != 0 {
		goto am
	}
	d = J
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	i = ae
ap:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto aq
	}
	K = p
ar:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
	af = K
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 3) != 0 {
		goto au
	}
	ag = af
av:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 4) != 0 {
		goto aw
	}
	aG = ag
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		L = ac
		N = aC
		O = g
		P = 3
		goto b
	}
	aI = aH
	goto E
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = cq
	H = cu
	I = cr
	aD = cs
	ae = ct
	goto ah
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	aH = 0
	goto g
ai:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	h = cB
	goto aj
ak:
	cD = *(*int32)(unsafe.Add(a, _consts[68]))
	J = cD
	goto al
am:
	m.StepsLeft = b - 1
	cF = Fn2818(m, J)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = p
		r = J
		s = ae
		t = 0
		goto a
	}
	d = cF
	goto an
ao:
	cI = *(*int32)(unsafe.Add(a, _consts[69]))
	i = cI
	goto ap
aq:
	m.StepsLeft = b - 1
	cK = Fn1053(m, i, p, H, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cL = m.G1
	if cL == aF {
		q = p
		r = d
		s = i
		t = aF
		goto a
	}
	K = cK
	goto ar
as:
	m.StepsLeft = b - 1
	cN = Fn4816(m, d, 3473, K)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		q = K
		r = d
		s = i
		t = 2
		goto a
	}
	af = cN
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn4816(m, d, 3425, 2)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		q = af
		r = d
		s = i
		t = 3
		goto a
	}
	ag = cQ
	goto av
aw:
	m.StepsLeft = b - 1
	cT = Fn1054(m, d, H, I)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		q = ag
		r = d
		s = i
		t = 4
		goto a
	}
	aG = cT
	goto ax
ay:
	aH = aG
	goto g
F:
	m.StepsLeft = b
	return aI
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, j, af, ag, ah, ai, d, e, E, F, aj int32
	var ak, al, am, an, ao, ap, f, aq, ar, G, g, h, as, v, at, au int32
	var av, k, aw, H, I, ax, ay, az, aA, aB, aC, aD, c, aE, aF, aG int32
	var aH, aI, aJ, aK, w, aL, J, aM, aN, aO, K, aP, aQ, aR, aS, L int32
	var aT, N, aU, O, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, Q int32
	var a5, R, l, a6, a7, i, n, a8, a9, S, ba, o, bb, T, p, x int32
	var y, bc, U, bd, be, V, z, A, bf, bg, bh, bi, bj, bk, bl, bm int32
	var B, bn, bo, bp, bq, br, bs, bt, W, bu, X, bv, C, bw, Y, bx int32
	var by, bz, bA, bB, bC, bD, Z, bE, bF, bG, bH, bI, bJ, bK, q, r int32
	var s, t, bL, bM, bN, bO, bP, bQ, u, bR, bS, bT int32
	D = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	e = l1
	E = l2
	F = D
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	f = D
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	g = E
	h = F
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	v = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	k = v
n:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(f == H) != 0 {
		goto o
	}
	R = k
p:
	l = R
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	i = e
	n = h
s:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	o = l
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	p = o
	x = i
	y = n
w:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	V = p
	z = x
	A = y
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = af
	e = ai
	E = ag
	F = ah
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = ap
	goto h
i:
	ar = m.G0
	G = ar - 16
	m.G0 = G
	g = G
	h = base.B2i32(2 <= uint32(d))
	goto j
k:
	if h != 0 {
		p = d
		x = e
		y = h
		goto w
	}
	v = base.B2i32(d == 0)
	goto l
m:
	if v != 0 {
		av = *(*int32)(unsafe.Add(a, _consts[66]))
		k = av
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	l = au
	goto q
o:
	I = 0
	ax = m.G1
	if ax == 2 {
		goto E
	}
	c = k
F:
	aE = m.G1
	if aE == 2 {
		goto G
	}
	w = I
H:
	aL = m.G1
	if aL != 0 {
		goto I
	}
	J = base.B2i32(c == 0)
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
L:
	aO = m.G1
	K = 0
	if base.B2i32(aO == K)|base.B2i32(w == K) != 0 {
		goto M
	}
N:
	aQ = m.G1
	if aQ == 0 {
		goto O
	}
P:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(w == 1) != 0 {
		goto Q
	}
	N = c
R:
	aU = m.G1
	if aU == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		q = k
		r = e
		s = h
		t = 0
		goto a
	}
	R = Q
	goto p
E:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	c = aD
	goto F
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + P
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = c
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + P
	Q = 0
	goto b
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = aK
	goto H
I:
	J = I
	goto J
K:
	if J != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 == 2 {
		goto P
	}
d:
	goto L
M:
	m.StepsLeft = b - 1
	Fn1019(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		O = 0
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	aS = Fn2815(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aT = m.G1
	if aT == L {
		O = L
		goto c
	}
	N = aS
	goto R
S:
	Q = N
	goto b
r:
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	i = a7
	n = g + 12
	goto s
t:
	m.StepsLeft = b - 1
	a9 = Fn5083(m, l, 2879, 0, n, i)
	a = m.M
	b = m.StepsLeft
	S = 1
	ba = m.G1
	if ba == S {
		q = l
		r = i
		s = n
		t = S
		goto a
	}
	o = a9
	goto u
v:
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T != 0 {
		V = o
		z = i
		A = T
		goto A
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return o
x:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, p, 0, U)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == U {
		q = p
		r = x
		s = y
		t = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	B = z
U:
	bn = m.G1
	if bn == 2 {
		goto V
	}
	W = 0
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	C = B
Y:
	bw = m.G1
	Y = 0
	if base.B2i32(bw == Y)|base.B2i32(W == Y) != 0 {
		goto Z
	}
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
ac:
	bJ = m.G1
	if bJ == 1 {
		q = V
		r = z
		s = A
		t = 3
		goto a
	}
	goto C
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	B = bm
	goto U
ad:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + Z
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = C
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + Z
	goto ac
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	W = bt
	goto W
X:
	X = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(X+16))) = A
	bv = *(*int32)(unsafe.Add(a, uint32(X+8)))
	C = bv
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5859(m, C)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, H, I, J, K, L, c, N, O, P, Q, R, S, d, g, q int32
	var r, s, t, T, U, V, W, X, Y, Z, o, aa, u, v, p, w int32
	var i, x, h, ab, ac, ad, j, ae, af, ag, k, ah, ai, l, aj, y int32
	var z, ak, al, A, am, B, C, an, D, ao, ap, aq, E, n, ar, as int32
	var F, G, at, au, av, aw, ax, ay, e, az, aA, aB int32
	_ = ak
	f = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l1
	q = f
	r = f
	s = f
	t = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	p = q
	w = s
	i = t
h:
	x = r
	h = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = m.G1
	if ab == 0 {
		goto j
	}
	j = x
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = j
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	l = k
o:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(o == y) != 0 {
		goto p
	}
q:
	A = l
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	C = A
t:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	E = h
x:
	n = E
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = N
	g = O
	q = S
	r = P
	s = Q
	t = R
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 24
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto f
g:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == g {
		goto a
	}
	p = d + 20
	w = v
	i = u
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = base.B2i32(ad&2147418113 == 1431633921)
	goto k
l:
	if j != 0 {
		C = j
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	k = base.B2i32(af&(ag^-1) == 0)
	goto m
n:
	if k != 0 {
		A = k
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = ai
	goto o
p:
	z = 0
	m.StepsLeft = b - 1
	ak = Fn4380(m, l, z)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		F = l
		G = z
		goto b
	}
	goto q
s:
	B = h + 28
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	n = B
	goto y
u:
	m.StepsLeft = b - 1
	Fn5066(m)
	a = m.M
	b = m.StepsLeft
	D = 1
	ao = m.G1
	if ao == D {
		F = C
		G = D
		goto b
	}
	goto v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aq
	goto x
z:
	as = base.B2i32(g != n)
	if g != n {
		x = as
		h = n
		goto i
	}
	goto a
	goto a
}
func Fn5130(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, av, aw, ax, ay, az, Q, aA, aB, R, S, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, y, aK, aL, T, U, s, z, A, aM, t, V, aN int32
	var B, aO, W, aP, C, u, aQ, X, Y, aR, aS, h, Z, aT, aU, D int32
	var v, aV, aa, aW, ab, aX, E, aY, ac, d, i, aZ, ad, a0, a1, w int32
	var a2, ae, a3, a4, c, j, x, f, a5, a6, af, a7, a8, k, ag, ah int32
	var a9, F, ba, bb, bc, bd, be, G, bf, bg, bh, e, H, I, bi, bj int32
	var bk, bl, bm, bn, bo, J, bp, ai, bq, br, g, bs, l, bt, bu, n int32
	var o, bv, p, aj, ak, bw, bx, al, by, bz, am, an, ao, ap, bA, bB int32
	var bC, bD, bE, bF, K, bG, bH, bI, aq, ar, bJ, as, L, bK, at, bL int32
	var bM, bN, N, O, P, bO, bP, bQ, bR, bS, bT, au, bU, bV, bW int32
	_ = bx
	q = 0
	av = m.G1
	if av == 2 {
		goto i
	}
	R = q
	S = q
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	r = q
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	s = R
	z = S
	A = q
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	C = s
	u = z
p:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(r == X) != 0 {
		goto q
	}
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	h = C
	Z = u
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	x = h
	f = Z
v:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto w
	}
	if x != 0 {
		at = x
		goto x
	}
	af = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(f+af)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	k = a7
	ag = base.B2i32(a8&af == 0)
y:
	if ag != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
	L = k
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	at = L
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aB
	S = aA
	goto j
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = P
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = N
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	m.StepsLeft = b
	return 0
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto l
m:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = *(*int32)(unsafe.Add(a, uint32(y+4)))
	T = aK + aL<<2
	U = *(*int32)(unsafe.Add(a, uint32(y+8)))
	s = base.B2i32(uint32(T) <= uint32(U))
	z = U
	A = T
	goto n
o:
	if s == 0 {
		goto H
	}
	W = s
I:
	aP = *(*int32)(unsafe.Add(a, _consts[37]))
	C = W
	u = aP
	goto p
H:
	t = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aN&128 == 0 {
		h = V
		Z = t
		goto t
	}
	B = t + 28
	aO = base.B2i32(uint32(B) < uint32(A))
	if uint32(B) < uint32(A) {
		t = B
		goto J
	}
	W = aO
	goto I
q:
	Y = 0
	m.StepsLeft = b - 1
	Fn1016(m, u, 16861317, Y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		N = C
		O = u
		P = Y
		goto d
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU&2 == 0 {
		goto K
	}
	ac = h
L:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	if i == d {
		c = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	switch int32(uint32(aZ)>>12)&15 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		c = d
	case 5:
		goto O
	}
a:
	j = c
e:
	x = base.B2i32(j == 0)
	f = j
	goto v
K:
	D = h
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if v == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(aV)>>12)&15 - 1 {
	case 0:
		c = v
		goto a
	default:
	case 5:
		goto Q
	}
f:
	aX = *(*int32)(unsafe.Add(a, uint32(D-4)))
	E = aX & -4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aY&2 == 0 {
		D = E
		goto P
	}
	ac = E
	goto L
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aW&15 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if ab != 0 {
		c = ab
		goto a
	}
	goto f
N:
	w = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if w == 0 {
		c = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	switch int32(uint32(a2)>>12)&15 - 1 {
	case 0:
		goto R
	default:
		c = d
		goto a
	case 5:
		goto S
	}
M:
	j = i
	goto e
O:
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0&15 != 0 {
		c = d
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	j = a1
	goto e
R:
	c = w
	goto a
S:
	ae = *(*int32)(unsafe.Add(a, uint32(w+8)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a3&15 != 0 {
		c = d
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	j = a4
	goto e
w:
	k = x
	ag = f
	goto y
z:
	ah = a5
	goto A
B:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	as = k
U:
	L = as
	goto C
T:
	F = 0
	ba = m.G1
	if ba == 2 {
		goto V
	}
	e = k
	H = F
	I = F
W:
	bi = m.G1
	if bi == 2 {
		goto X
	}
	J = F
Y:
	bp = m.G1
	ai = 0
	if base.B2i32(bp == ai)|base.B2i32(J == ai) != 0 {
		goto Z
	}
	g = H
aa:
	bs = m.G1
	if bs != 0 {
		goto ab
	}
	l = base.B2i32(e == 0)
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	aj = e
	ak = l
ae:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(J == 1) != 0 {
		goto af
	}
b:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bJ = m.G1
	if bJ == ar {
		N = k
		O = f
		P = ar
		goto d
	}
	as = aq
	goto U
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = bf
	H = bh
	I = bg
	goto W
h:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ao
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	aq = 0
	goto g
X:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	J = bo
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn498(m, e)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		am = e
		an = H
		ao = I
		ap = 0
		goto h
	}
	g = bq
	goto aa
ab:
	l = I
	goto ac
ad:
	if l != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu&31 != 2 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if n == 0 {
		p = l
		goto c
	}
	if n&3 != 0 {
		p = l
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o&31 == 27 {
		p = o
		goto c
	}
	if o&8192 == 0 {
		p = o
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	if g == bv {
		goto b
	}
	p = o
c:
	aj = n
	ak = p
	goto ae
af:
	m.StepsLeft = b - 1
	bx = Fn458(m, g)
	a = m.M
	b = m.StepsLeft
	al = 1
	by = m.G1
	if by == al {
		am = aj
		an = g
		ao = ak
		ap = al
		goto h
	}
	goto b
ag:
	aq = g
	goto g
D:
	m.StepsLeft = b
	return L
E:
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		N = at
		O = f
		P = 2
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aq, ar, as, at, au, h, av, aw, ax, ay, c, d, S, T, az int32
	var aA, aB, aC, aD, aE, aF, i, aG, aH, t, U, V, aI, aJ, W, j int32
	var X, k, aK, aL, aM, e, u, l, aN, v, w, x, y, z, aO, Y int32
	var Z, aP, aQ, aR, aS, aT, A, aU, aV, aW, n, B, C, aX, aY, aZ int32
	var a0, a1, a2, a3, D, a4, aa, a5, a6, E, a7, ab, a8, a9, ac, ad int32
	var ba, bb, bc, bd, be, bf, F, bg, bh, bi, bj, bk, ae, o, bl, p int32
	var bm, af, ag, bn, bo, bp, bq, br, q, bs, bt, bu, bv, G, H, I int32
	var J, bw, bx, by, bz, bA, bB, bC, bD, ah, ai, bE, bF, f, bG, bH int32
	var bI, bJ, bK, bL, bM, r, bN, bO, bP, aj, ak, bQ, K, bR, bS, al int32
	var bT, bU, bV, bW, bX, bY, bZ, L, b0, b1, b2, b3, b4, b5, b6, am int32
	var b7, an, b8, N, b9, ao, ca, cb, cc, cd, ce, cf, cg, ap, ch, ci int32
	var cj, ck, cl, cm, cn, O, P, Q, R, co, cp, cq, cr, cs, ct, s int32
	var cu, cv, cw int32
	g = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	d = l1
	S = g
	T = g
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	i = g
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	j = S
	X = g
	k = T
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	y = j
	z = k
l:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(i == Y) != 0 {
		goto m
	}
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	ae = y
	o = z
p:
	bl = m.G1
	if bl != 0 {
		goto q
	}
	p = c + 60
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	K = d
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = av
	d = aw
	S = ay
	T = ax
	goto f
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	i = aF
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = aH + 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	V = t + 28
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aI&2 != 0 {
		t = V
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(U-4)))
	W = aJ & -4
	j = base.B2i32(W == 0)
	X = W
	k = V
	goto j
k:
	if j != 0 {
		w = j
		x = k
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = aL + aM<<2
	u = k - 44
	if uint32(e) <= uint32(u) {
		w = e
		x = u
		goto b
	}
	l = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if X == aN {
		ae = e
		o = l
		goto p
	}
	v = l + 28
	if uint32(v) < uint32(e) {
		l = v
		goto A
	}
	w = e
	x = v
b:
	y = w
	z = x
	goto l
m:
	Z = 2
	aP = m.G1
	if aP == Z {
		goto B
	}
	n = 16828083
	B = d
	C = Z
C:
	aX = m.G1
	if aX == 2 {
		goto D
	}
	D = 0
E:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(D == aa) != 0 {
		goto F
	}
	E = n
G:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 1 {
		O = d
		P = y
		Q = z
		R = 0
		goto a
	}
	goto n
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	C = aW
	goto C
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ad
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	goto K
D:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto E
F:
	m.StepsLeft = b - 1
	a5 = Fn5131(m, n, B, C)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ac = n
		ad = 0
		goto c
	}
	E = a5
	goto G
H:
	m.StepsLeft = b - 1
	Fn1138(m, E)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a8 = m.G1
	if a8 == ab {
		ac = E
		ad = ab
		goto c
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	p = ae
	goto r
s:
	af = 2
	ag = 0
	bn = m.G1
	if bn == af {
		goto L
	}
	G = d
	H = o
	I = af
	J = ag
M:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto N
	}
	ah = ag
O:
	if base.B2i32(bw == 0)|base.B2i32(ah == 0) != 0 {
		goto P
	}
	f = J
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bQ = m.G1
	if bQ == ak {
		O = d
		P = p
		Q = o
		R = ak
		goto a
	}
	K = aj
	goto t
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = bs
	H = bt
	I = bu
	J = bv
	goto M
S:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	aj = 0
	goto d
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ah = bD
	goto O
P:
	ai = 0
	m.StepsLeft = b - 1
	bE = Fn1861(m, 3, ai)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto S
	}
	f = bE
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = I
	*(*int32)(unsafe.Add(a, uint32(f+12))) = H
	*(*int32)(unsafe.Add(a, uint32(f+8))) = G
	aj = f
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	goto v
w:
	al = 2
	bT = m.G1
	if bT == al {
		goto T
	}
	L = c
U:
	b0 = m.G1
	if b0 == 2 {
		goto V
	}
	am = 0
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	N = L
Y:
	b9 = m.G1
	ao = 0
	if base.B2i32(b9 == ao)|base.B2i32(am == ao) != 0 {
		goto Z
	}
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
ac:
	cm = m.G1
	if cm == 1 {
		O = K
		P = p
		Q = o
		R = 2
		goto a
	}
	goto x
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	L = bZ
	goto U
ad:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + ap
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = N
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + ap
	goto ac
V:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	am = b6
	goto W
X:
	an = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(an+16))) = al
	b8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	N = b8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5859(m, N)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5157(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, ab, ac, j, ad, ae, af, ag, ah, ai, aj, k int32
	var ak, y, z, al, am, an, ao, ap, aq, ar, A, as, at, au, av, aw int32
	var ax, ay, B, az, aA, g, aB, C, D, aC, aD, E, aE, aF, aG, aH int32
	var aI, aJ, F, aK, aL, aM, aN, aO, G, aP, l, aQ, aR, aS, aT, aU int32
	var aV, n, aW, aX, aY, o, p, q, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var H, I, a7, a8, a9, ba, bb, J, bc, bd, c, K, be, bf, bg, bh int32
	var bi, bj, bk, h, bl, i, bm, bn, bo, d, bp, L, bq, br, e, bs int32
	var r, s, bt, N, bu, bv, O, P, bw, bx, by, t, u, v, bz, bA int32
	var bB, bC, bD, bE, Q, bF, bG, bH, R, bI, f, bJ, bK, bL, bM, w int32
	var bN, bO, bP, bQ, bR, bS, bT, x, bU, bV, bW, S, bX, bY, T, U int32
	var bZ, b0, b1, b2, b3, V, b4, b5, b6, b7, b8 int32
	W = m.G1
	if W == 2 {
		goto f
	}
	j = l0
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	k = 0
i:
	ak = m.G1
	y = 0
	if base.B2i32(ak == y)|base.B2i32(k == y) != 0 {
		goto j
	}
	l = j
k:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	j = ac
	goto g
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = U
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + V
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + V
	m.StepsLeft = b
	return 0
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto i
j:
	z = 0
	al = m.G1
	if al == 2 {
		goto o
	}
	A = z
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	B = z
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	g = A
t:
	aB = m.G1
	C = 0
	if base.B2i32(aB == C)|base.B2i32(B == C) != 0 {
		goto u
	}
	E = g
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G1
	if aP == 1 {
		T = j
		U = 0
		goto b
	}
	l = G
	goto k
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = ar
	goto p
x:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + F
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = g
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + F
	G = 0
	goto c
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = ay
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	g = aA
	goto t
u:
	D = 0
	m.StepsLeft = b - 1
	aC = Fn2943(m, g, D)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto x
	}
	E = aC
	goto v
w:
	G = E
	goto c
l:
	aR = m.G1
	if aR == 2 {
		goto y
	}
	o = 0
	p = l
	q = 710
z:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto A
	}
	H = 0
B:
	if base.B2i32(aZ == 0)|base.B2i32(H == 0) != 0 {
		goto C
	}
	f = o
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
d:
	S = 1
	bX = m.G1
	if bX == S {
		T = l
		U = S
		goto b
	}
	goto m
y:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = aY
	p = aX
	q = aW
	goto z
F:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	goto d
A:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	H = a6
	goto B
C:
	I = 0
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	c = 12
	K = I
H:
	be = m.G1
	if be == 2 {
		goto I
	}
	h = I
J:
	bl = m.G1
	if bl != 0 {
		goto K
	}
	i = base.B2i32(c < 0)
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	d = i
N:
	bp = m.G1
	L = 0
	if base.B2i32(bp == L)|base.B2i32(h == L) != 0 {
		goto O
	}
	e = c
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
	r = e
	s = d
R:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	O = r
	P = s
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G1
	if bI == 1 {
		goto F
	}
	f = R
	goto D
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = bc
	K = bd
	goto H
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = v
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = u
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	R = 0
	goto e
I:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto J
K:
	i = K
	goto L
M:
	if i != 0 {
		r = c
		s = i
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, _consts[33]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+552)))
	d = bo
	goto N
O:
	m.StepsLeft = b - 1
	bq = Fn1430(m, d, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		t = c
		u = d
		v = 0
		goto a
	}
	e = bq
	goto P
Q:
	if e == 0 {
		O = e
		P = d
		goto V
	}
	R = e
	goto e
S:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	N = 1
	bu = m.G1
	if bu == N {
		t = r
		u = s
		v = N
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		t = O
		u = P
		v = 2
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+48)))
	if bM != 0 {
		goto Z
	}
	w = 17859744
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	goto d
Z:
	w = 17859740
	goto aa
n:
	m.StepsLeft = b
	return 2
}
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, E, F, G, H, I, b, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, g, h, d, i, t, u, v, w, x, y, z, A, W int32
	var X, Y, Z, aa, ab, ac, B, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, j, k, l, n, o, p, q, r, s, an, C, ao, ap, D, aq int32
	var ar, as, at, au, av, aw, c, ax, ay, az int32
	e = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
b:
	W = m.G1
	if W == 2 {
		goto c
	}
	B = e
d:
	ad = m.G1
	if ad == 0 {
		goto e
	}
	j = d
	k = t
	l = u
	n = v
	o = w
	p = x
	q = y
	r = z
	s = A
f:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(B == C) != 0 {
		goto g
	}
	D = g
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 48
	I = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = J
	h = K
	d = L
	i = N
	t = V
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto b
j:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 48
	m.StepsLeft = f
	return 0
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = ac
	goto d
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+24)))
	al = *(*int32)(unsafe.Add(a, uint32(d+28)))
	am = *(*int32)(unsafe.Add(a, uint32(d+32)))
	j = am
	k = al
	l = ae
	n = af
	o = ag
	p = ah
	q = ai
	r = aj
	s = ak
	goto f
g:
	m.StepsLeft = f - 1
	ao = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, k, j)
	a = m.M
	f = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto j
	}
	D = ao
	goto h
i:
	m.StepsLeft = f
	return D
}
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, h int32
	var z, b, k, l, n, o, p, ae, af, ag, ah, ai, aj, ak, q, al int32
	var am, i, an, ao, A, B, ap, C, D, aq, j, r, ar, E, F, as int32
	var at, g, s, au, av, aw, ax, ay, az, aA, t, u, v, w, x, y int32
	var aB, aC, G, aD, H, aE, I, J, K, L, N, O, P, Q, aF, aG int32
	var aH, aI, aJ, aK, e, aL, aM, aN int32
	f = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	h = l0
	z = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = f
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	i = z
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	j = h
	r = i
j:
	ar = m.G1
	E = 0
	if base.B2i32(ar == E)|base.B2i32(q == E) != 0 {
		goto k
	}
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	g = j
	s = r
a:
	au = m.G1
	if au == 0 {
		goto n
	}
	t = s
	u = b
	v = l
	w = n
	x = o
	y = p
o:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	H = g
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = W
	z = X
	b = Y
	k = Z
	l = ad
	n = aa
	o = ab
	p = ac
	goto d
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 32
	m.StepsLeft = c
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto f
g:
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	i = am
	goto h
i:
	if i != 0 {
		g = h
		s = i
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	A = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(A+16)))
	C = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	D = base.B2i32(B == C)
	if B == C {
		g = h
		s = D
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	j = aq
	r = D
	goto j
k:
	F = 0
	m.StepsLeft = c - 1
	Fn1016(m, j, 16805131, F)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		I = j
		J = r
		K = b
		L = l
		N = n
		O = o
		P = p
		Q = F
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	az = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	t = av
	u = aA
	v = az
	w = aw
	x = ax
	y = ay
	goto o
p:
	m.StepsLeft = c - 1
	aC = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, t, w, x, y, v, u)
	a = m.M
	c = m.StepsLeft
	G = 1
	aD = m.G1
	if aD == G {
		I = g
		J = t
		K = u
		L = v
		N = w
		O = x
		P = y
		Q = G
		goto b
	}
	H = aC
	goto q
r:
	m.StepsLeft = c
	return H
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, F, G, H, I, J, b, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, g, t, c, h, u, v, w, x, y, z, A, B, X int32
	var Y, Z, aa, ab, ac, ad, C, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, i, j, k, l, n, o, p, q, r, s, ap, D, aq, ar int32
	var E, as, at, au, av, aw, ax, ay, d, az, aA, aB int32
	e = 0
	F = m.G1
	if F == 2 {
		goto a
	}
	g = l0
	t = l1
	c = l2
	h = l3
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
b:
	X = m.G1
	if X == 2 {
		goto c
	}
	C = e
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	i = t
	j = c
	k = u
	l = v
	n = w
	o = x
	p = y
	q = z
	r = A
	s = B
f:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(C == D) != 0 {
		goto g
	}
	E = g
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 48
	J = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = K
	t = L
	c = N
	h = O
	u = W
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	B = V
	goto b
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 48
	m.StepsLeft = f
	return 0
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = ad
	goto d
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+20)))
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+36)))
	i = af
	j = ao
	k = an
	l = ag
	n = ah
	o = ai
	p = aj
	q = ak
	r = al
	s = am
	goto f
g:
	m.StepsLeft = f - 1
	aq = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, k, j)
	a = m.M
	f = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto j
	}
	E = aq
	goto h
i:
	m.StepsLeft = f
	return E
}
func Fn5401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, g, h, q int32
	var E, r, s, ag, ah, ai, aj, ak, al, am, k, an, ao, F, c, ap int32
	var G, aq, ar, t, as, at, l, n, o, au, av, H, aw, u, ax, v int32
	var ay, az, aA, aB, I, aC, aD, J, aE, aF, aG, w, K, i, L, aH int32
	var N, p, O, P, j, Q, x, R, S, y, T, aI, aJ, aK, aL, aM int32
	var aN, U, z, aO, A, B, C, D, aP, aQ, aR, aS, aT, aU, e, aV int32
	var aW, aX int32
	f = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	g = l0
	h = l1
	q = f
	E = f
	r = f
	s = f
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	k = f
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	c = E
j:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(k == G) != 0 {
		goto k
	}
	t = q
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	l = t
	n = r
	o = s
n:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	u = l
p:
	ax = m.G1
	if ax != 0 {
		goto q
	}
	v = base.B2i32(u == 0)
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
	U = h
v:
	z = U
d:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aa
	h = af
	q = ac
	E = ab
	r = ad
	s = ae
	goto f
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return 0
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto h
i:
	ao = m.G0
	F = ao - 16
	m.G0 = F
	c = F
	goto j
k:
	m.StepsLeft = b - 1
	aq = Fn1043(m, g, 17214496)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		A = q
		B = r
		C = s
		D = 0
		goto b
	}
	t = aq
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	l = at
	n = c + 8
	o = c + 4
	goto n
o:
	m.StepsLeft = b - 1
	av = Fn3954(m, l, n, o)
	a = m.M
	b = m.StepsLeft
	H = 1
	aw = m.G1
	if aw == H {
		A = l
		B = n
		C = o
		D = H
		goto b
	}
	u = av
	goto p
q:
	v = u
	goto r
s:
	if v == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aK = Fn4896(m, aJ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aK != 0) == 0 {
		goto y
	}
	goto t
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	I = *(*int32)(unsafe.Add(a, uint32(aB+552)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I+13))))
	if aC&8 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	J = g & 65535
	aE = base.I32_div_u_s(J, int32(640))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2+456)))
	aG = base.I32_div_u_s(J, int32(20))
	if int32(uint32(aF)>>(uint(aG)%32))&1 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(I+1160)))
	if w == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K == 0 {
		goto a
	}
	i = w + 8
	L = K
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA != aH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	if O != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn6053(m, p)
	a = m.M
	b = m.StepsLeft
c:
	z = az
	goto d
A:
	N = L - 1
	if N == 0 {
		goto a
	}
	i = i + 4
	L = N
	goto z
B:
	P = *(*int32)(unsafe.Add(a, uint32(O+552)))
	m.StepsLeft = b - 1
	j = Fn6057(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, p)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	Q = P + 4
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(x) < uint32(j) {
		goto C
	}
	R = j
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = x - R
	S = P + 632
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(y) < uint32(j) {
		goto E
	}
	T = j
F:
	*(*int32)(unsafe.Add(a, uint32(S))) = y - T
	goto c
C:
	R = x
	goto D
E:
	T = y
	goto F
y:
	z = 2
	goto d
u:
	m.StepsLeft = b - 1
	aM = Fn5057(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = v
		B = n
		C = o
		D = 2
		goto b
	}
	U = aM
	goto v
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return z
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, c, J, j int32
	var K, L, w, aC, aD, aE, aF, aG, aH, aI, x, aJ, N, k, O, P int32
	var l, Q, y, R, S, z, T, U, d, aK, aL, r, e, aM, aN, n int32
	var aO, s, t, A, aP, aQ, aR, V, W, aS, B, aT, X, Y, aU, aV int32
	var aW, aX, aY, Z, aZ, a0, h, aa, a1, a2, a3, a4, a5, a6, a7, u int32
	var a8, v, a9, ba, bb, o, bc, ab, bd, be, p, bf, C, D, bg, ac int32
	var bh, bi, ad, ae, bj, bk, bl, E, F, G, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, ag, bv, f, bw, ah, bx, by, H, I, bz, bA, ai int32
	var bB, aj, bC, bD, bE, ak, bF, bG, al, am, bH, an, ao, ap, aq, bI int32
	var bJ, bK, bL, bM, bN, i, bO, bP, bQ int32
	q = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	c = l0
	J = l1
	j = l2
	K = q
	L = q
	w = q
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	x = q
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	s = J
	t = K
	A = L
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	B = A
n:
	aT = m.G1
	X = 0
	if base.B2i32(aT == X)|base.B2i32(x == X) != 0 {
		goto o
	}
	f = s
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	H = t
	I = w
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
	aj = f
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	al = aj
v:
	am = al
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aw
	J = aB
	j = ax
	K = ay
	L = az
	w = aA
	goto h
e:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ap
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	x = aI
	goto j
k:
	N = j + 4
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	if k != 0 {
		goto y
	}
z:
	U = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if d == 0 {
		r = d
		goto a
	}
	if d&3 != 0 {
		r = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&31 != 30 {
		r = d
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = aL
a:
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		n = e
		goto b
	}
	if e&3 != 0 {
		n = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM&31 != 30 {
		n = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	n = aN
b:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 0
	t = n
	A = base.B2i32(n == aO)
	goto l
y:
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	if O != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6053(m, k)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	goto z
A:
	P = *(*int32)(unsafe.Add(a, uint32(O+552)))
	m.StepsLeft = b - 1
	l = Fn6057(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, k)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	Q = P + 4
	y = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(y) < uint32(l) {
		goto B
	}
	R = l
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = y - R
	S = P + 632
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(z) < uint32(l) {
		goto D
	}
	T = l
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = z - T
	goto c
B:
	R = y
	goto C
D:
	T = z
	goto E
m:
	if A != 0 {
		am = s
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+552)))
	V = aR + 12
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aS = W | 8
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aS)
	B = W << 28 >> 31 & 6
	goto n
o:
	Y = 0
	aU = m.G1
	if aU == 2 {
		goto F
	}
	h = 8
	aa = Y
G:
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	u = Y
I:
	a8 = m.G1
	if a8 != 0 {
		goto J
	}
	v = base.B2i32(h < 0)
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	o = v
M:
	bc = m.G1
	ab = 0
	if base.B2i32(bc == ab)|base.B2i32(u == ab) != 0 {
		goto N
	}
	p = h
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	C = p
	D = o
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(u == 1) != 0 {
		goto R
	}
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	ad = C
	ae = D
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(u == 2) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		an = s
		ao = t
		ap = w
		aq = 0
		goto e
	}
	f = ag
	goto p
F:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	h = aZ
	aa = a0
	goto G
d:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = G
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	ag = 0
	goto f
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto I
J:
	v = aa
	goto K
L:
	if v != 0 {
		C = h
		D = v
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, _consts[33]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+552)))
	o = bb
	goto M
N:
	m.StepsLeft = b - 1
	bd = Fn1430(m, o, h)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = h
		F = o
		G = 0
		goto d
	}
	p = bd
	goto O
P:
	if p == 0 {
		ad = p
		ae = o
		goto U
	}
	ag = p
	goto f
R:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bh = m.G1
	if bh == ac {
		E = C
		F = D
		G = ac
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		E = ad
		F = ae
		G = 2
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	ah = 4
	bx = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	H = by
	I = f + ah
	goto r
s:
	m.StepsLeft = b - 1
	bA = Fn3947(m, H, f, I)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bB = m.G1
	if bB == ai {
		an = f
		ao = H
		ap = I
		aq = ai
		goto e
	}
	aj = bA
	goto t
u:
	if B == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = c
	al = 2
	goto v
Y:
	bD = *(*int32)(unsafe.Add(a, _consts[33]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+552)))
	ak = bE + 12
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bG = bF & 65527
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bG)
	goto Z
x:
	m.StepsLeft = b
	return am
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, a0, a1, O int32
	var x, o, ai, aj, ak, al, am, a2, a3, a4, a5, a6, a7, a8, y, a9 int32
	var ba, P, bb, an, bc, z, A, d, h, f, B, bd, ao, be, bf, bg int32
	var bh, bi, bj, bk, ap, bl, aq, p, bm, ar, C, Q, D, E, bn, q int32
	var R, bo, bp, as, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, r int32
	var s, i, bB, bC, bD, bE, bF, bG, bH, bI, at, bJ, au, t, bK, av int32
	var F, S, G, H, bL, u, T, bM, bN, aw, bO, bP, bQ, bR, bS, bT int32
	var bU, ax, bV, bW, bX, v, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6 int32
	var b7, b8, b9, c, I, n, ay, U, az, V, ca, cb, cc, cd, ce, cf int32
	var cg, W, ch, aA, X, Y, J, ci, aB, Z, cj, ck, K, cl, aa, cm int32
	var aC, aD, w, ab, aE, L, aF, N, aG, aH, cn, aI, co, ac, aJ, ad int32
	var cp, cq, aK, cr, cs, ct, cu, aL, aM, aN, aO, cv, cw, cx, cy, cz int32
	var cA, k, cB, cC, cD, cE, cF, ae, af, ag, ah, cG, cH, cI, cJ, cK int32
	var cL, g, cM, cN, cO int32
	var cP, cQ int64
	_, _, _ = bn, bL, cq
	l = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	O = l0
	x = l1
	o = l2
	ai = l
	aj = l
	ak = l
	al = l
	am = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	y = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	z = x
	A = ai
	d = aj
	h = ak
	f = al
	B = am
l:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(y == ao) != 0 {
		goto m
	}
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	r = z
	s = o
	i = h
p:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(y == 2) != 0 {
		goto u
	}
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	O = aU
	x = aV
	o = aW
	ai = a1
	aj = aX
	ak = aY
	al = aZ
	am = a0
	goto h
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ah
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 32
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	y = a8
	goto j
k:
	ba = m.G0
	P = ba - 32
	m.G0 = P
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	an = x + 364
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	z = an
	A = bc
	d = P
	h = P + 24
	f = x + 332
	B = bb
	goto l
m:
	be = m.G1
	if be == 2 {
		goto y
	}
	ap = 0
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
B:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(ap == as) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
b:
	bx = m.G1
	if bx == 1 {
		ae = z
		af = o
		ag = h
		ah = 0
		goto a
	}
	goto n
F:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	goto b
y:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto z
A:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(aq) <= uint32(B)) {
		goto B
	}
	p = B - aq
	bm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(f+12)))
	C = 0
	Q = bm - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(Q-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(ar+D<<2)))
	if E == p {
		goto H
	}
	bn = base.B2i32(uint32(E) < uint32(p))
	if uint32(E) < uint32(p) {
		goto I
	}
	q = C
J:
	if uint32(E) < uint32(p) {
		goto K
	}
	R = D - 1
L:
	if uint32(q) <= uint32(R) {
		C = q
		Q = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + A - 1
	bo = *(*int32)(unsafe.Add(a, uint32(ar+q<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p - bo
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A + D
	goto b
I:
	q = D + 1
	goto J
K:
	R = Q
	goto L
C:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto F
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	r = bA
	s = bz
	i = d + 16
	goto p
q:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	at = 0
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
P:
	bN = m.G1
	aw = 0
	if base.B2i32(bN == aw)|base.B2i32(at == aw) != 0 {
		goto Q
	}
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
c:
	ax = 1
	bV = m.G1
	if bV == ax {
		ae = r
		af = s
		ag = i
		ah = ax
		goto a
	}
	goto r
T:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	goto c
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = bI
	goto N
O:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(au) <= uint32(s)) {
		goto P
	}
	t = s - au
	bK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	F = 0
	S = bK - 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(uint32(S-F)>>1) + F
	H = *(*int32)(unsafe.Add(a, uint32(av+G<<2)))
	if H == t {
		goto V
	}
	bL = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto W
	}
	u = F
X:
	if uint32(H) < uint32(t) {
		goto Y
	}
	T = G - 1
Z:
	if uint32(u) <= uint32(T) {
		F = u
		S = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + r - 1
	bM = *(*int32)(unsafe.Add(a, uint32(av+u<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t - bM
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = r + G
	goto c
W:
	u = G + 1
	goto X
Y:
	T = S
	goto Z
Q:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cQ
	goto t
u:
	v = 0
	bY = m.G1
	if bY == 2 {
		goto aa
	}
	c = O
	I = 16898320
	n = d
	ay = v
	U = v
	az = v
	V = v
ab:
	ca = m.G1
	if ca == 2 {
		goto ac
	}
	W = v
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
	Y = ay
	J = az
af:
	ci = m.G1
	aB = 0
	if base.B2i32(ci == aB)|base.B2i32(W == aB) != 0 {
		goto ag
	}
	K = Y
ah:
	cl = m.G1
	if cl != 0 {
		goto ai
	}
	aa = base.B2i32(K < 0)
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	ac = K
	aJ = aa
	ad = V
al:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(W == 1) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
d:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
e:
	cE = m.G1
	if cE == 1 {
		ae = r
		af = s
		ag = i
		ah = 2
		goto a
	}
	goto v
aa:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = b3
	I = b9
	n = b4
	ay = b5
	U = b6
	az = b7
	V = b8
	goto ab
f:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aO
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aN
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	goto e
ac:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	W = cg
	goto ad
ae:
	aA = m.G0
	X = aA - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n
	Y = aA
	J = X
	goto af
ag:
	Z = 0
	m.StepsLeft = b - 1
	cj = Fn6024(m, Z, Z, I, n)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aL = Y
		aM = U
		aN = V
		aO = Z
		goto f
	}
	K = cj
	goto ah
ai:
	aa = U
	goto aj
ak:
	if aa != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = K + 1
	w = aC + aD
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(ab) < uint32(w) {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	co = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = aC + co
	aJ = w
	ad = aD
	goto al
aq:
	if ab == 0 {
		goto as
	}
	L = ab
at:
	if uint32(L) < uint32(w) {
		goto au
	}
	aG = L
av:
	aH = c + 8
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	aI = Fn6055(m, cn, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI == 0 {
		goto d
	}
	goto ar
as:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aE
	L = aE
	goto at
au:
	aF = L
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aF << 1
	if uint32(N) < uint32(w) {
		aF = N
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = N
	aG = N
	goto av
am:
	m.StepsLeft = b - 1
	cq = Fn6024(m, ac, ad, I, n)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cr = m.G1
	if cr == aK {
		aL = ac
		aM = aJ
		aN = ad
		aO = aK
		goto f
	}
	goto an
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ct - 1
	goto d
ap:
	m.G0 = J + 16
	goto e
w:
	m.G0 = d + 32
	goto x
}
func Fn5578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, ac, ad, h, ae, k, q, af, i, r, s, t int32
	var u, v, w, g, c, ag, x, ah, y, ai, z, A, B, C, j, aj int32
	var D, ak, E, F, al, am, an, ao, ap, aq, ar, G, as, at, au, av int32
	var aw, ax, ay, H, az, aA, d, l, aB, I, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, J, aK, aL, aM, aN, aO, aP, aQ, aR, K, aS, aT, aU, aV int32
	var aW, aX, aY, L, aZ, a0, a1, a2, a3, a4, a5, N, a6, a7, e, n int32
	var a8, O, a9, ba, bb, bc, bd, be, bf, bg, P, bh, bi, bj, bk, bl int32
	var Q, bm, bn, bo, R, bp, bq, br, bs, bt, bu, bv, S, bw, bx, by int32
	var bz, bA, bB, bC, T, bD, bE, f, o, bF, U, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, V, bO, bP, bQ, bR, bS, bT, bU, p, bV, bW, bX, bY int32
	var bZ int32
	var W int64
	_, _, _ = aC, a9, bG
	X = m.G1
	if X == 2 {
		goto d
	}
	h = 0
e:
	ae = m.G1
	if ae != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = l0 + 8
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if k == af {
		goto g
	}
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = base.B2i32(ah != 10)
i:
	ai = m.G1
	if y|ai == 0 {
		goto j
	}
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(h == E) != 0 {
		goto k
	}
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
n:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = p
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	m.StepsLeft = b
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = ad
	goto e
f:
	y = 0
	goto i
g:
	i = int32(uint32(k*3) >> 1)
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	r = l0 + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = 4
	u = 0
	if i == u {
		g = u
		goto c
	}
	W = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(t)
	v = base.I32_wrap_i64(W)
	if uint32(i|t) < 65536 {
		g = v
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(W)>>32)) != 0 {
		goto v
	}
	w = v
w:
	g = w
c:
	m.StepsLeft = b - 1
	c = Fn6052(m, g)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if ag&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), g)
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	if c == 0 {
		goto x
	}
	x = k << 2
	if x != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn6053(m, s)
	a = m.M
	b = m.StepsLeft
	goto h
v:
	w = -1
	goto w
x:
	m.StepsLeft = b
	return 0
y:
	base.MemoryCopy(m, c, s, x)
	goto z
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) < uint32(z) {
		goto n
	}
	A = l1 - z + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j != 0 {
		goto A
	}
B:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = j + D
	*(*int32)(unsafe.Add(a, uint32(B+j<<2))) = A
	m.StepsLeft = b
	return D
A:
	aj = *(*int32)(unsafe.Add(a, uint32(B+j<<2-4)))
	if uint32(A) <= uint32(aj) {
		goto r
	}
	goto B
k:
	F = 0
	al = m.G1
	if al == 2 {
		goto C
	}
	G = F
D:
	as = m.G1
	if as == 2 {
		goto E
	}
	H = F
F:
	az = m.G1
	if az == 0 {
		goto G
	}
	l = G
H:
	aB = m.G1
	I = 0
	if base.B2i32(aB == I)|base.B2i32(H == I) != 0 {
		goto I
	}
J:
	aE = m.G1
	if aE == 0 {
		goto K
	}
L:
	aP = m.G1
	if aP == 1 {
		p = 0
		goto a
	}
	goto l
C:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	G = ar
	goto D
M:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + J
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + J
	goto L
E:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = ay
	goto F
G:
	aA = m.G0
	d = aA - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 47
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16853826
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864100
	*(*int32)(unsafe.Add(a, uint32(d))) = 16910289
	l = d
	goto H
I:
	m.StepsLeft = b - 1
	aC = Fn6012(m, 17843864, 16936608, l)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	K = 0
	aS = m.G1
	if aS == 2 {
		goto N
	}
	L = K
O:
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	N = K
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	n = L
S:
	a8 = m.G1
	O = 0
	if base.B2i32(a8 == O)|base.B2i32(N == O) != 0 {
		goto T
	}
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
W:
	Q = 1
	bm = m.G1
	if bm == Q {
		p = Q
		goto a
	}
	goto p
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = aY
	goto O
X:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + P
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + P
	goto W
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	N = a5
	goto Q
R:
	a7 = m.G0
	e = a7 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 48
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16853826
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16864100
	*(*int32)(unsafe.Add(a, uint32(e))) = 16783780
	n = e
	goto S
T:
	m.StepsLeft = b - 1
	a9 = Fn6012(m, 17843864, 16936608, n)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	R = 0
	bp = m.G1
	if bp == 2 {
		goto Y
	}
	S = R
Z:
	bw = m.G1
	if bw == 2 {
		goto aa
	}
	T = R
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	o = S
ad:
	bF = m.G1
	U = 0
	if base.B2i32(bF == U)|base.B2i32(T == U) != 0 {
		goto ae
	}
af:
	bI = m.G1
	if bI == 0 {
		goto ag
	}
ah:
	bT = m.G1
	if bT == 1 {
		p = 2
		goto a
	}
	goto t
Y:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	S = bv
	goto Z
ai:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + V
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = o
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + V
	goto ah
aa:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	T = bC
	goto ab
ac:
	bE = m.G0
	f = bE - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 51
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16853826
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16864100
	*(*int32)(unsafe.Add(a, uint32(f))) = 16868057
	o = f
	goto ad
ae:
	m.StepsLeft = b - 1
	bG = Fn6012(m, 17843864, 16936608, o)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var d, e, c, G, x, P, p, Q, R, aH, aI, aJ, aK, aL, aM, aN int32
	var S, aO, H, aP, aQ, T, U, q, k, V, W, X, aR, I, aS, aT int32
	var y, z, A, aU, Y, aV, aW, B, aX, aY, C, aZ, Z, a0, aa, r int32
	var ab, ac, s, a1, ad, t, ae, af, u, a2, J, v, ag, ah, w, a3 int32
	var ai, aj, f, g, j, a4, D, K, a5, ak, al, am, an, L, N, E int32
	var l, n, F, ao, a6, ap, aq, ar, as, O, a7, a8, a9, ba, bb, bc int32
	var bd, i, be, bf, bg int32
	o = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	d = l0
	e = l1
	c = l2
	G = l3
	x = l4
	P = o
	p = o
	Q = o
	R = o
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	S = o
k:
	aO = m.G1
	if aO != 0 {
		goto l
	}
	H = base.B2i32(G == 0)
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	U = H
	q = p
o:
	k = U
	V = P
	W = Q
	X = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	if aR == 0 {
		goto q
	}
	y = V
	z = W
	A = X
r:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(S == Y) != 0 {
		goto s
	}
	B = y
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
v:
	aY = m.G1
	if aY == 0 {
		O = q
		goto d
	}
	C = q
c:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	as = C
x:
	O = as
d:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 36
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ay
	e = aG
	c = az
	G = aA
	x = aB
	P = aC
	p = aD
	Q = aF
	R = aE
	goto i
z:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 36
	m.StepsLeft = b
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto k
l:
	H = G
	goto m
n:
	if H != 0 {
		C = p
		goto c
	}
	if e < 64 {
		C = p
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+20))))
	if aQ&1 == 0 {
		C = p
		goto c
	}
	T = 0
	U = T
	q = T
	goto o
q:
	if uint32(c) <= uint32(k) {
		O = q
		goto d
	}
	I = d + k
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e != aS {
		aT = *(*int32)(unsafe.Add(a, uint32(x)))
		y = I
		z = aT
		A = c - k
		goto r
	}
	m.StepsLeft = b
	return I
s:
	m.StepsLeft = b - 1
	aV = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto z
	}
	B = aV
	goto t
u:
	if B != 0 {
		k = k + B
		V = B
		W = z
		X = A
		goto p
	}
	goto v
w:
	Z = 0
	if d&3 == Z {
		goto e
	}
	if c == 0 {
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 == e&255 {
		goto A
	}
	aa = 1
	r = c - aa
	ab = 0
	ac = base.B2i32(r != ab)
	s = d + aa
	if s&3 == ab {
		f = s
		g = r
		j = ac
		goto a
	}
	if r == 0 {
		f = s
		g = r
		j = ac
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a1 == e&255 {
		l = s
		n = r
		goto b
	}
	ad = 2
	t = c - ad
	ae = 0
	af = base.B2i32(t != ae)
	u = d + ad
	if u&3 == ae {
		f = u
		g = t
		j = af
		goto a
	}
	if t == 0 {
		f = u
		g = t
		j = af
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == e&255 {
		l = u
		n = t
		goto b
	}
	J = 3
	v = c - J
	ag = 0
	ah = base.B2i32(v != ag)
	w = d + J
	if w&J == ag {
		f = w
		g = v
		j = ah
		goto a
	}
	if v == 0 {
		f = w
		g = v
		j = ah
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a3 == e&255 {
		l = w
		n = v
		goto b
	}
	ai = 4
	aj = c - ai
	f = d + ai
	g = aj
	j = base.B2i32(aj != 0)
a:
	if j == 0 {
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a4 == e&255 {
		N = f
		E = g
		goto g
	}
	if uint32(g) < 4 {
		N = f
		E = g
		goto g
	}
	D = f
	K = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = a5 ^ e&255*16843009
	al = -2139062144
	if (16843008-ak|ak)&al != al {
		l = D
		n = K
		goto b
	}
	am = 4
	an = D + am
	L = K - am
	if 3 < uint32(L) {
		D = an
		K = L
		goto B
	}
	N = an
	E = L
g:
	if E == 0 {
		goto f
	}
	l = N
	n = E
b:
	F = l
	ao = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if e&255 == a6 {
		goto D
	}
	ap = 1
	aq = ao - ap
	if aq != 0 {
		F = F + ap
		ao = aq
		goto C
	}
f:
	ar = 0
E:
	as = ar
	goto x
e:
	f = d
	g = c
	j = base.B2i32(c != Z)
	goto a
A:
	l = d
	n = c
	goto b
D:
	ar = F
	goto E
y:
	m.StepsLeft = b
	return O
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, B, C, D, E, c, F, G, H, I, J, K, L, N, d int32
	var i, h, q, r, s, t, u, O, P, Q, R, S, T, U, v, V int32
	var W, w, j, g, X, x, Y, k, l, Z, y, aa, ab, ac, n, o int32
	var p, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	_ = ae
	f = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	d = l0
	i = l1
	h = l2
	q = f
	r = f
	s = f
	t = f
	u = f
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	v = f
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	j = s
	g = t
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	k = r
	l = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	n = q
	o = k
	p = u
l:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(v == z) != 0 {
		goto m
	}
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
b:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 32
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = F
	i = G
	h = H
	q = N
	r = I
	s = J
	t = K
	u = L
	goto d
q:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 32
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	v = U
	goto f
g:
	W = m.G0
	w = W - 16
	m.G0 = w
	j = base.B2i32(0 <= base.I32_extend8_s(h))
	g = w
	goto h
i:
	if j != 0 {
		goto b
	}
	x = d + 368
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	k = base.B2i32(Y != 17232336)
	l = x
	goto j
k:
	if k != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+288)))
	if y == 17232336 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+208)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ac = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	n = ab
	o = d + 264
	p = aa
	goto l
m:
	m.StepsLeft = b - 1
	ae = Fn5592(m, o, n, p, 185, g)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto q
	}
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(d+288)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	goto b
o:
	m.StepsLeft = b - 1
	Fn5547(m, i, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 16
	goto p
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, p, h int32
	var q, i, r, y, z, ac, ad, ae, af, ag, ah, ai, A, aj, ak, B int32
	var s, j, al, b, f, am, an, k, ao, C, D, ap, aq, ar, as, at int32
	var l, au, av, aw, ax, t, u, g, E, ay, az, aA, aB, aC, aD, aE int32
	var F, aF, aG, v, w, aH, G, aI, aJ, H, aK, aL, aM, aN, aO, aP int32
	var aQ, n, aR, aS, aT, I, aU, J, aV, x, aW, aX, aY, K, L, N int32
	var O, aZ, a0, P, a1, a2, a3, a4, a5, a6, e, a7, a8, a9 int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	p = l0
	h = l1
	q = l2
	i = l3
	r = l4
	y = o
	z = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	A = o
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = y
	f = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	k = p
j:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(A == C) != 0 {
		goto k
	}
	J = k
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	x = J
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p = V
	h = W
	q = X
	i = Y
	r = Z
	y = aa
	z = ab
	goto d
p:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = c
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = ai
	goto f
g:
	ak = m.G0
	B = ak - 16
	m.G0 = B
	s = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = c - 1
	j = Fn6052(m, s)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if al&3 == 0 {
		goto a
	}
	if s == 0 {
		goto a
	}
	base.MemoryFill(m, j, int32(0), s)
a:
	b = j
	f = B
	goto h
i:
	if b != 0 {
		x = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 36
	an = *(*int32)(unsafe.Add(a, _consts[34]))
	k = an
	goto j
k:
	D = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	t = k
	u = 16925499
	g = f
	E = D
r:
	ay = m.G1
	if ay == 2 {
		goto s
	}
	F = D
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	w = E
v:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(F == G) != 0 {
		goto w
	}
	H = g
x:
	aK = m.G1
	if aK == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = m.G1
	if aU == 1 {
		goto p
	}
	J = I
	goto l
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = au
	u = av
	g = aw
	E = ax
	goto r
z:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	I = 0
	goto b
s:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	F = aE
	goto t
u:
	aG = m.G0
	v = aG - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	w = v
	goto v
w:
	m.StepsLeft = c - 1
	aI = Fn5876(m, t, u, g)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto z
	}
	H = aI
	goto x
y:
	m.G0 = w + 16
	I = H
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(r)
	aX = 116
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	K = aY + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	L = 8
	N = *(*int32)(unsafe.Add(a, uint32(i+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(i+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	P = *(*int32)(unsafe.Add(a, uint32(h+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	m.G0 = f + 16
	m.StepsLeft = c
	return b
}
func Fn5704(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, af, ag, ah, ai, i, aj, ak, al, am, j, q, A, B, an int32
	var ao, ap, aq, ar, as, at, r, au, C, k, s, av, D, E, e, aw int32
	var ax, d, ay, c, F, l, n, az, t, f, G, aA, u, H, I, J int32
	var K, aB, L, N, aC, aD, aE, aF, aG, aH, aI, O, aJ, aK, aL, aM int32
	var aN, aO, aP, P, aQ, aR, g, v, aS, Q, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, R, a1, a2, a3, a4, a5, a6, a7, a8, w, S, x, y, a9 int32
	var T, U, ba, V, bb, bc, bd, be, bf, bg, bh, W, bi, bj, bk, bl int32
	var bm, bn, bo, X, bp, bq, h, z, br, Y, bs, bt, bu, bv, bw, bx int32
	var by, bz, Z, bA, bB, bC, bD, bE, aa, bF, bG, ab, ac, ad, bH, bI int32
	var bJ, bK, bL, bM, o, bN, bO, bP int32
	_, _ = aT, bs
	p = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	j = l0
	q = l1
	A = p
	B = p
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	r = p
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	k = A
	s = B
i:
	av = m.G1
	if k != 0 {
		goto j
	}
	D = 1
k:
	if D == 0 {
		x = k
		y = s
		goto b
	}
	E = k
	e = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto m
	}
	d = E
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
p:
	aB = m.G1
	L = 0
	if base.B2i32(aB == L)|base.B2i32(r == L) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	S = e
v:
	x = d
	y = S
b:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	T = x
	U = y
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aj
	q = ak
	A = am
	B = al
	goto e
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ad
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ab
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(j+280)))
	k = base.B2i32(C == 0)
	s = C
	goto i
j:
	D = av
	goto k
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	d = ax
	goto n
o:
	switch d {
	case 0:
	default:
		goto t
	case 5, 6, 7, 8, 9, 21, 26, 29, 30, 31, 32, 33, 34, 42, 52, 53:
		x = d
		y = e
		goto b
	case 16, 17, 18, 19, 20, 35, 44, 46, 47, 48, 49:
		goto B
	}
	goto p
B:
	c = *(*int32)(unsafe.Add(a, uint32(j+372)))
	if c == 0 {
		T = d
		U = c
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	l = F + 1
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(l) < uint32(n) {
		goto C
	}
	if n != 0 {
		goto D
	}
	t = 4
E:
	if uint32(t) < uint32(n) {
		goto a
	}
	f = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l) {
		goto G
	}
	G = c + 8
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	u = Fn6055(m, aA, f<<2)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H
	J = u
	K = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(J+I<<2))) = q
a:
	m.StepsLeft = b
	return
C:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = F
	J = az
	K = l
	goto H
D:
	t = n << 1
	goto E
G:
	if 0 <= f {
		f = f << 1
		goto F
	}
	goto a
q:
	N = 0
	aC = m.G1
	if aC == 2 {
		goto I
	}
	O = N
J:
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	P = N
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	v = O
N:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(P == Q) != 0 {
		goto O
	}
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
R:
	a6 = m.G1
	if a6 == 1 {
		ab = d
		ac = e
		ad = 0
		goto c
	}
	goto r
I:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = aI
	goto J
S:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + R
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + R
	goto R
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	P = aP
	goto L
M:
	aR = m.G0
	g = aR - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 15853
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16787997
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(g))) = 16912678
	v = g
	goto N
O:
	m.StepsLeft = b - 1
	aT = Fn6012(m, 17843864, 16936608, v)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if w != 0 {
		E = d
		e = w
		goto l
	}
	S = w
	goto v
w:
	m.StepsLeft = b
	return
y:
	V = 0
	bb = m.G1
	if bb == 2 {
		goto T
	}
	W = V
U:
	bi = m.G1
	if bi == 2 {
		goto V
	}
	X = V
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	z = W
Y:
	br = m.G1
	Y = 0
	if base.B2i32(br == Y)|base.B2i32(X == Y) != 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
ac:
	aa = 1
	bF = m.G1
	if bF == aa {
		ab = T
		ac = U
		ad = aa
		goto c
	}
	goto z
T:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	W = bh
	goto U
ad:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + Z
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = z
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + Z
	goto ac
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	X = bo
	goto W
X:
	bq = m.G0
	h = bq - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 15819
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16787997
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(h))) = 16874170
	z = h
	goto Y
Z:
	m.StepsLeft = b - 1
	bs = Fn6012(m, 17843864, 16936608, z)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, K, L, N, O, f, P, Q, R, S, T, i, j, x, y int32
	var z, U, V, W, X, Y, Z, aa, k, ab, ac, d, c, q, r, ad int32
	var A, ae, af, g, l, ag, ah, B, ai, n, aj, ak, al, C, D, am int32
	var an, ao, ap, aq, ar, E, as, s, at, o, au, F, t, G, av, H int32
	var aw, ax, I, ay, az, u, v, w, aA, aB, aC, aD, aE, aF, h, aG int32
	var aH, aI int32
	var e int64
	_ = an
	p = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	x = l2
	y = p
	z = p
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	k = p
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	c = x
	q = y
	r = z
h:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(k == A) != 0 {
		goto i
	}
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	g = i
	l = j
l:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	n = l
n:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	C = base.B2i32(al != 1)
p:
	if C != 0 {
		goto q
	}
	D = 1
r:
	if D != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = P
	j = T
	x = Q
	y = R
	z = S
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = w
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	k = aa
	goto f
g:
	ac = m.G0
	d = ac - 80
	m.G0 = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	c = d
	q = d + 68
	r = d + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5821(m, i, j, q, r)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = i
		v = j
		w = 0
		goto a
	}
	goto j
k:
	g = c + 68
	l = c + 8
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn5830(m, g, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	ai = m.G1
	if ai == B {
		u = g
		v = l
		w = B
		goto a
	}
	n = ah
	goto n
o:
	C = g
	goto p
q:
	D = aj
	goto r
s:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	goto t
v:
	m.StepsLeft = b - 1
	an = Fn2812(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = g
		v = n
		w = 2
		goto a
	}
	goto w
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if aq == 2 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn5587(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, c+32)
	a = m.M
	b = m.StepsLeft
	E = c + 44
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if as != 0 {
		goto z
	}
A:
	az = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn6053(m, az)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 80
	m.StepsLeft = b
	return n
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c+68)))
	m.StepsLeft = b - 1
	Fn6053(m, ar)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	s = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+48)))
	o = at + s*12
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au != 0 {
		goto C
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.StepsLeft = b - 1
	Fn6053(m, ax)
	a = m.M
	b = m.StepsLeft
	I = s + 1
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(I) < uint32(ay) {
		s = I
		goto B
	}
	goto A
C:
	F = 0
	t = F
	G = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.StepsLeft = b - 1
	Fn5587(m, av+t)
	a = m.M
	b = m.StepsLeft
	H = G + 1
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(H) < uint32(aw) {
		t = t + 12
		G = H
		goto D
	}
	goto b
	goto b
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, c, K, L, N, O, P, Q, e, l, n int32
	var t, u, v, R, S, T, U, V, W, X, o, Y, Z, w, aa, j int32
	var p, f, ab, x, q, ac, y, ad, ae, g, af, k, ag, z, ah, r int32
	var ai, aj, h, ak, A, al, am, B, s, an, C, D, E, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	i = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	e = l0
	l = l1
	n = l2
	t = i
	u = i
	v = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	o = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	j = t
	p = u
	f = v
g:
	ab = m.G1
	if j != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	k = j
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	h = k
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = K
	l = Q
	n = L
	t = N
	u = O
	v = P
	goto c
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	o = X
	goto e
f:
	Z = m.G0
	w = Z - 16
	m.G0 = w
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	j = aa
	p = 0
	f = w
	goto g
h:
	x = ab
	goto i
j:
	q = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(o == y) != 0 {
		goto r
	}
	g = q
s:
	af = m.G1
	if af == 0 {
		goto t
	}
u:
	k = g
	goto k
r:
	m.StepsLeft = b - 1
	ad = Fn4342(m, 16793118, 4)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		D = q
		E = 0
		goto a
	}
	g = ad
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	if g == 0 {
		q = g
		goto q
	}
	goto u
l:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l<<(uint(z)%32) - z
	goto m
n:
	r = 1
	m.StepsLeft = b - 1
	ai = Fn5050(m, n, k, r, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == r {
		D = k
		E = r
		goto a
	}
	h = ai
	goto o
p:
	if h != 2 {
		goto v
	}
	C = p
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
v:
	A = h + 12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if al&32 != 0 {
		goto x
	}
	B = A
y:
	s = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if s != 0 {
		goto z
	}
A:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(an)
	C = e
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	B = am
	goto y
z:
	base.MemoryCopy(m, e, B, s)
	goto A
}
func Fn5914(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, c, n, o, G, H, I int32
	var J, K, L, N, p, O, P, i, j, d, Q, q, R, S, T, U int32
	var V, r, W, X, e, k, Y, Z, aa, ab, ac, ad, ae, af, s, ag int32
	var ah, t, ai, aj, ak, al, am, an, ao, u, ap, aq, ar, v, as, f int32
	var at, w, au, av, aw, ax, ay, az, l, aA, aB, aC int32
	var aD, x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	n = g
	o = g
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = g
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	j = n
	d = o
g:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto h
	}
	f = c
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = D
	n = F
	o = E
	goto c
k:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = b
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto e
f:
	P = m.G0
	i = P - 16
	m.G0 = i
	j = i + 8
	d = i
	goto g
h:
	R = m.G1
	if R == 2 {
		goto l
	}
	e = c
	k = j
m:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto n
	}
	s = 0
o:
	if base.B2i32(Y == 0)|base.B2i32(s == 0) != 0 {
		goto p
	}
	t = e
q:
	ai = m.G1
	if ai == 0 {
		v = t & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto k
	}
	f = v
	goto i
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = W
	k = X
	goto m
r:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	v = 0
	goto a
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto o
p:
	m.StepsLeft = b - 1
	ag = m.Wasi_snapshot_preview1.Fd_tell(m, e, k)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto r
	}
	t = ag
	goto q
j:
	if f != 0 {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = aD
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return x
s:
	if f == 76 {
		goto u
	}
	w = f
v:
	*(*int32)(unsafe.Add(a, _consts[26])) = w
	x = -1
	goto t
u:
	w = 70
	goto v
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var j, au, av, aw, ax, ay, az, aA, k, aB, aC, P, e, l, aD, f int32
	var aE, Q, R, aF, aG, A, aH, n, S, aI, aJ, o, p, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, q, r, s, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, t, u, a4, v, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, w, af, ag int32
	var bn, ah, G, H, bo, bp, x, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	y = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = l2
	O = y
	j = y
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	k = y
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	e = N
	l = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = l
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(k == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		w = A
		af = f
		ag = j
		goto n
	}
	n = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	o = S
	p = j
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ae = n
s:
	w = ae
	af = o
	ag = p
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	x = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	ai = x
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	j = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	e = P
	l = 0
	goto i
j:
	if l != 0 {
		n = d
		S = l
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn5921(m, d, f, 17882164, 17882168, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = j
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	o = e + 12
	p = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	q = n
	r = o
	s = 17882164
	B = p
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	t = B
	u = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	v = t
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = v
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = n
		J = o
		K = p
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = aQ
	r = aU
	s = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	t = 0
	u = D
	goto G
H:
	if t != 0 {
		F = t
		goto M
	}
	v = u + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn5921(m, q, r, s, v, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = v
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn5937(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = u + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(w != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[74]))
		x = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn5915(m, w, x, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = w
		J = x
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn5927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var k, au, av, aw, ax, ay, az, aA, l, aB, aC, P, n, e, aD, f int32
	var aE, Q, R, aF, aG, A, aH, o, S, aI, aJ, p, q, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, r, s, t, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, u, v, a4, w, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, x, af, ag int32
	var bn, ah, G, H, bo, bp, y, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = j
	O = j
	k = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	n = N
	e = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = n
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(l == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		x = A
		af = f
		ag = k
		goto n
	}
	o = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = S
	q = k
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ae = o
s:
	x = ae
	af = p
	ag = q
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	y = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	ai = y
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	k = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	n = 0
	e = P
	goto i
j:
	if n != 0 {
		o = d
		S = n
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn5921(m, d, f, 17882164, 17882168, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = k
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	p = e + 12
	q = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	r = o
	s = p
	t = 17882164
	B = q
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	u = B
	v = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	w = u
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = w
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = o
		J = p
		K = q
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aQ
	s = aU
	t = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	u = 0
	v = D
	goto G
H:
	if u != 0 {
		F = u
		goto M
	}
	w = v + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn5921(m, r, s, t, w, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = w
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn5937(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = v + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(x != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[74]))
		y = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn5915(m, x, y, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = x
		J = y
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn5930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var k, au, av, aw, ax, ay, az, aA, l, aB, aC, P, n, e, aD, f int32
	var aE, Q, R, aF, aG, A, aH, o, S, aI, aJ, p, q, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, r, s, t, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, u, v, a4, w, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, x, af, ag int32
	var bn, ah, G, H, bo, bp, y, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = j
	O = j
	k = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	n = N
	e = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = n
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(l == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		x = A
		af = f
		ag = k
		goto n
	}
	o = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = S
	q = k
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ae = o
s:
	x = ae
	af = p
	ag = q
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	y = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	ai = y
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	k = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	n = 0
	e = P
	goto i
j:
	if n != 0 {
		o = d
		S = n
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn5921(m, d, f, 17882164, 17882168, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = k
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	p = e + 12
	q = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	r = o
	s = p
	t = 17882164
	B = q
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	u = B
	v = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	w = u
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = w
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = o
		J = p
		K = q
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aQ
	s = aU
	t = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	u = 0
	v = D
	goto G
H:
	if u != 0 {
		F = u
		goto M
	}
	w = v + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn5921(m, r, s, t, w, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = w
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn5937(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = v + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(x != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[74]))
		y = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn5916(m, x, y, z, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = x
		J = y
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	a := m.M
	var i, K, b, c, d, k, l, n, o, L, p, e, N, q, r, s int32
	var t, u, O, v, f, P, w, x, y, z, A, Q, B, g, R, C int32
	var D, E, F, S, G, T, j, H, I, J, U int32
	i = 0
	K = m.G0
	b = K - 16
	c = l0
	d = i
	k = i
	l = i
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
		L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		p = n << 8
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
		if L != 0 {
			e = c + 1
		} else {
			e = l0
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		q = p | N
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
		r = 8
		s = o << (uint(r) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		t = int32(*(*int8)(unsafe.Add(a, uint32(e))))
		u = s | t
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		v = q << (uint(r) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
		if O != 0 {
			f = e + 1
		} else {
			f = l0
		}
		P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		w = v | P
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
		x = 8
		y = u << (uint(x) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
		z = int32(*(*int8)(unsafe.Add(a, uint32(f))))
		A = y | z
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		B = w << (uint(x) % 32)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
		if Q != 0 {
			g = f + 1
		} else {
			g = l0
		}
		R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		C = B | R
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
		D = A << 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
		E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
		F = D | E
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
		S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		G = *(*int32)(unsafe.Add(a, uint32(b+8+l3&1<<2)))
		*(*int32)(unsafe.Add(a, uint32(l1+d))) = G
		T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
		*(*int32)(unsafe.Add(a, uint32(l2+d))) = G ^ T
		j = C ^ F | k
		if S != 0 {
			H = g + 1
		} else {
			H = l0
		}
		I = (E|(t|z))&128 | l
		J = d + 4
		if J != 72 {
			c = H
			d = J
			k = j
			l = I
			continue
		}
		break
		break
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U ^ (65536-(j&65535|int32(uint32(j)>>16)))&(l3<<15&(I<<9))
	m.StepsLeft = h
	return
}
func Fn6022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, P, Q, R, S, T, f, U, V, W, X, l, n, d, A, Y int32
	var Z, aa, ab, ac, ad, ae, B, af, ag, o, p, ah, C, ai, aj, ak int32
	var al, am, q, an, ao, ap, g, r, s, aq, ar, as, at, au, av, aw int32
	var ax, D, E, ay, az, aA, aB, aC, h, aD, aE, aF, aG, e, t, u int32
	var F, aH, aI, aJ, aK, aL, aM, aN, G, aO, aP, b, v, w, H, x int32
	var i, aQ, I, aR, aS, J, aT, aU, aV, aW, aX, aY, aZ, j, a0, a1 int32
	var a2, K, a3, L, a4, a5, a6, a7, a8, a9, ba, y, bb, bc, bd, N int32
	var be, O, bf, bg, bh, bi, bj, bk, bl, k, bm, bn, bo int32
	z = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	l = l0
	n = l1
	d = l2
	A = z
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	B = z
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	p = A
h:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(B == C) != 0 {
		goto i
	}
	O = d
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = U
	n = V
	d = W
	A = X
	goto d
l:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = c
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = ae
	goto f
g:
	ag = m.G0
	o = ag - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	p = o
	goto h
i:
	ai = m.G1
	if ai == 2 {
		goto m
	}
	g = l
	r = d
	s = n
n:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto o
	}
	D = 0
p:
	if base.B2i32(aq == 0)|base.B2i32(D == 0) != 0 {
		goto q
	}
	L = g
r:
	a4 = m.G1
	if a4 == 0 {
		N = L
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	be = m.G1
	if be == 1 {
		goto l
	}
	O = N
	goto j
m:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = an
	r = ap
	s = ao
	goto n
s:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	N = 0
	goto a
o:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ax
	goto p
q:
	E = 0
	ay = m.G1
	if ay == 2 {
		goto t
	}
	e = 2147483647
	t = s
	u = r
	F = E
u:
	aH = m.G1
	if aH == 2 {
		goto v
	}
	G = E
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	x = e
	i = F
y:
	aQ = m.G1
	I = 0
	if base.B2i32(aQ == I)|base.B2i32(G == I) != 0 {
		goto z
	}
	J = x
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		goto s
	}
	L = K
	goto r
t:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = aD
	t = aE
	u = aF
	F = aG
	goto u
C:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	K = 0
	goto b
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = aN
	goto w
x:
	aP = m.G0
	b = aP - 128
	m.G0 = b
	if e != 0 {
		goto D
	}
	v = b + 126
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	w = 0
	H = e - base.B2i32(e != w)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	base.MemoryFill(m, b, w, int32(112))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3391
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	x = H
	i = b
	goto y
D:
	v = g
	goto E
z:
	m.StepsLeft = c - 1
	aR = Fn5876(m, i, t, u)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto C
	}
	J = aR
	goto A
B:
	m.G0 = i + 128
	K = J
	goto b
k:
	m.G0 = p + 16
	m.StepsLeft = c
	return O
}
