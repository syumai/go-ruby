package p81

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p71"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, s, t, f, u, ac, v, w, x, g, y, ad, z, A, h, B int32
	var ae, C, D, i, E, af, F, G, H, j, I, ag, J, K, k, L int32
	var ah, ai, aj, N, O, ak, d, al, c, am, l, P, Q, R, S, T int32
	var n, U, V, W, o, X, an, p, q, Y, ao int32
	var ap, r, e, Z, aa int64
	_ = al
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if s < 0 {
		t = ab
	} else {
		t = s
	}
	if t != 0 {
		ap = 10
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		if f != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if ac+10 <= u {
				h = f
			} else {
				v = f
				w = u
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					x = w << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
					m.StepsLeft = b - 1
					g = Fn6055(m, v, x)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = g
					y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if y < ad+10 {
						v = g
						w = y
						continue
					}
					break
					break
				}
				h = g
			}
		} else {
			z = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
			m.StepsLeft = b - 1
			A = Fn6052(m, z)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = A
			h = A
		}
		B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + 1
		*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(ap)
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		if C < 0 {
			D = ae
		} else {
			D = C
		}
		r = base.I64_extend_i32_u(D)
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		if i != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if af+10 <= E {
				k = i
			} else {
				F = i
				G = E
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					H = G << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
					m.StepsLeft = b - 1
					j = Fn6055(m, F, H)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = j
					I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if I < ag+10 {
						F = j
						G = I
						continue
					}
					break
					break
				}
				k = j
			}
		} else {
			J = 128
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
			m.StepsLeft = b - 1
			K = Fn6052(m, J)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = K
			k = K
		}
		if 128 <= uint64(r) {
			e = r
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L + 1
				ah = *(*int32)(unsafe.Add(a, uint32(l0)))
				ai = base.I32_wrap_i64(e) | 128
				*(*uint8)(unsafe.Add(a, uint32(L+ah))) = uint8(ai)
				Z = int64(uint64(e) >> 7)
				if 16383 < uint64(e) {
					e = Z
					continue
				}
				break
				break
			}
			aj = *(*int32)(unsafe.Add(a, uint32(l0)))
			aa = Z
			N = aj
		} else {
			aa = r
			N = k
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + 1
		*(*uint8)(unsafe.Add(a, uint32(N+O))) = uint8(aa)
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		al = base.B2i32(d < 0)
		if d < 0 {
			c = ak
		} else {
			c = d
		}
		am = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l != 0 {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if Q+c <= P {
				p = l
				q = Q
			} else {
				R = l
				S = P
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					T = S << 1
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
					m.StepsLeft = b - 1
					n = Fn6055(m, R, T)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l0))) = n
					U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if U < V+c {
						R = n
						S = U
						continue
					}
					break
					break
				}
				p = n
				q = V
			}
		} else {
			W = 128
			if c <= W {
				o = W
			} else {
				o = c
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
			m.StepsLeft = b - 1
			X = Fn6052(m, o)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = X
			an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			p = X
			q = an
		}
		if c != 0 {
			if d < 0 {
				Y = am
			} else {
				Y = l1
			}
			base.MemoryCopy(m, p+q, Y, c)
		} else {
		}
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, g, t, u, d, c, v, w, x, y, z, A int32
	var B, e, C, h, D, E, f, F, i, G, j, H, I, k, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto b
	}
	d = l0
	c = l1
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	e = 0
e:
	C = m.G1
	h = 0
	if base.B2i32(C == h)|base.B2i32(e == h) != 0 {
		goto f
	}
	f = d
g:
	F = m.G1
	if base.B2i32(F == 0)&(c&1) != 0 {
		goto h
	}
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = t
	c = u
	goto c
a:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto e
f:
	m.StepsLeft = b - 1
	D = Fn1043(m, d, 17107704)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		k = d
		l = 0
		goto a
	}
	f = D
	goto g
h:
	i = c >> 1
	if 0 < i {
		goto l
	}
m:
	m.StepsLeft = b
	return 2
l:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	goto m
i:
	m.StepsLeft = b - 1
	Fn1019(m, c, 21)
	a = m.M
	b = m.StepsLeft
	j = 1
	H = m.G1
	if H == j {
		k = f
		l = j
		goto a
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, c, f, d, w, x, y, z int32
	var A, B, C, g, D, j, E, F, h, G, H, k, I, J, l, n int32
	var K, L, N, O, P, Q, i, R, S, T int32
	_ = H
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
	f = l1
	d = l2
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = 0
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = d
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = t
	f = u
	d = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn141(m, c, f, 83, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = d
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn1043(m, c, 17107704)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	goto i
j:
	m.StepsLeft = b
	return h
}
func Fn142(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, z, A, b, k, l, n int32
	var o, B, C, D, E, F, G, H, p, I, J, K, L, N, g, h int32
	var i, j, O, q, P, Q, R, S, T, U, V, W, f, X, Y, Z int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	b = l0
	k = d
	l = d
	n = d
	o = d
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	p = d
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	g = k
	h = l
	i = n
	j = o
f:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(p == q) != 0 {
		goto g
	}
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = w
	k = A
	l = x
	n = y
	o = z
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = N
	h = L
	i = J
	j = K
	goto f
g:
	m.StepsLeft = c - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32))(m, h, b, i, j)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = c
	return 2
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, q, ac, ad, ae, r, g, h, af, ag, ah, ai int32
	var aj, ak, al, s, am, an, F, ao, G, t, ap, aq, ar, as, at, i int32
	var au, av, aw, ax, u, v, w, x, ay, az, aA, aB, aC, aD, aE, y int32
	var aF, H, aG, aH, c, aI, I, aJ, aK, J, z, aL, K, aM, aN, L int32
	var N, O, aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, P, aX, A, aY int32
	var Q, aZ, a0, a1, a2, a3, B, a4, a5, a6, C, k, R, a7, a8, a9 int32
	var ba, bb, bc, bd, e, be, bf, f, bg, S, bh, bi, d, bj, bk, T int32
	var bl, l, bm, bn, bo, bp, bq, br, n, o, p, bs, bt, bu, bv, bw int32
	var bx, D, by, bz, bA, U, bB, bC, V, W, bD, bE, bF, bG, bH, bI int32
	var E, bJ, bK, bL int32
	_ = bn
	X = m.G1
	if X == 2 {
		goto e
	}
	r = l0
	g = l1
	h = l2
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	s = 0
h:
	am = m.G1
	if am == 0 {
		goto i
	}
j:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	A = g
l:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = ac
	g = ad
	h = ae
	goto f
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = W
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = al
	goto h
i:
	an = m.G0
	F = an - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	goto j
k:
	t = 0
	ap = m.G1
	if ap == 2 {
		goto p
	}
	u = g
	v = h
	w = t
	x = t
q:
	ay = m.G1
	if ay == 2 {
		goto r
	}
	y = t
s:
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(y == H) != 0 {
		goto t
	}
	c = x
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	z = w
w:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(y == 1) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		V = g
		W = 0
		goto b
	}
	A = P
	goto l
p:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = au
	v = ax
	w = av
	x = aw
	goto q
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = O
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	P = 0
	goto c
r:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	y = aE
	goto s
t:
	m.StepsLeft = b - 1
	aG = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = w
		N = x
		O = 0
		goto d
	}
	c = aG
	goto u
v:
	I = c + 12
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aJ&32 != 0 {
		goto A
	}
	J = I
B:
	z = J
	goto w
A:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aK
	goto B
x:
	m.StepsLeft = b - 1
	Fn3923(m, c, z, u, v)
	a = m.M
	b = m.StepsLeft
	K = 1
	aM = m.G1
	if aM == K {
		L = z
		N = c
		O = K
		goto d
	}
	goto y
z:
	P = c
	goto c
m:
	Q = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	C = r
	k = A
	R = Q
D:
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	e = Q
F:
	be = m.G1
	if be == 0 {
		goto G
	}
	f = R
H:
	bg = m.G1
	S = 0
	if base.B2i32(bg == S)|base.B2i32(e == S) != 0 {
		goto I
	}
	d = k
J:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
	l = f
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
N:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
R:
	U = 1
	bB = m.G1
	if bB == U {
		V = A
		W = U
		goto b
	}
	goto n
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = a4
	k = a6
	R = a5
	goto D
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = p
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto R
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto F
G:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	f = bf
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn1020(m, f, k)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		n = k
		o = f
		p = 0
		goto a
	}
	d = bh
	goto J
K:
	m.StepsLeft = b - 1
	bk = Fn159(m, 17844724, 16790311)
	a = m.M
	b = m.StepsLeft
	T = 1
	bl = m.G1
	if bl == T {
		n = d
		o = f
		p = T
		goto a
	}
	l = bk
	goto L
M:
	m.StepsLeft = b - 1
	bn = Fn4816(m, d, l, C)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = d
		o = l
		p = 2
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1138(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		n = d
		o = l
		p = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn156(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, G, g, H, I, h, d, J, n, o, K int32
	var L, p, N, O, P, Q, R, S, T, i, U, V, W int32
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = e
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	d = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = c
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
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = v
	j = x
	k = w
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
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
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
	l = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	h = I
	d = g
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	K = Fn5050(m, c, h, o, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == o {
		goto j
	}
	p = K
	goto h
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
}
func Fn159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, n, Q, R, S, g, c, t, T, U, V int32
	var W, X, Y, Z, u, aa, ab, h, ac, v, w, ad, ae, i, af, j int32
	var ag, x, k, ah, o, d, y, z, A, B, p, C, D, E, q, F int32
	var G, ai, e, H, l, aj, I, ak, al, f, am, J, an, ao, ap, aq int32
	var ar, as, at, r, au, av, aw int32
	s = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	g = l0
	c = l1
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	u = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	h = t
h:
	ac = m.G1
	if h != 0 {
		goto i
	}
	v = 1
j:
	if v != 0 {
		goto k
	}
	J = h
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = Q
	c = S
	t = R
	goto d
n:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = Z
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ab
	goto h
i:
	v = ac
	goto j
k:
	w = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = m.G1
	if ad == 0 {
		goto p
	}
	l = w
q:
	aj = m.G1
	I = 0
	if base.B2i32(aj == I)|base.B2i32(u == I) != 0 {
		goto r
	}
	f = l
s:
	am = m.G1
	if am == 0 {
		goto t
	}
u:
	J = f
	goto l
p:
	if c&3 == 0 {
		d = c
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae == 0 {
		goto v
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		e = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		e = j
		goto b
	}
	x = 3
	k = c + x
	if k&x == 0 {
		d = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		e = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		e = o
		goto b
	}
	d = o
a:
	y = d - 5
	z = d - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	p = z + A
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = p
		goto w
	}
	E = B
	q = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != 0 {
		E = G
		q = q + F
		goto x
	}
	e = G
b:
	H = e - c
y:
	l = H
	goto q
v:
	H = 0
	goto y
r:
	m.StepsLeft = b - 1
	ak = Fn4342(m, c, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	f = ak
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if f == 0 {
		w = f
		goto o
	}
	goto u
m:
	m.StepsLeft = b
	return J
}
func Fn192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, f, g, k, y, z, A int32
	var B, C, D, E, l, F, G, c, d, h, H, n, o, I, J, p int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = g
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = d
h:
	K = m.G1
	if K == 0 {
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
	f = v
	g = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	l = E
	goto d
e:
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	d = c + 12
	h = c
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	I = Fn190(m, o, d, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == o {
		goto j
	}
	p = I
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn206(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, c, i, j, z, A, B int32
	var C, D, E, F, k, G, H, l, I, n, f, g, J, o, p, K int32
	var L, q, N, O, P, Q, R, S, T, h, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	i = d
	j = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	f = i
	g = j
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = c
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
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = w
	i = y
	j = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&8192 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = I
l:
	f = H
	g = n
	goto f
k:
	n = int32(uint32(l)>>15) & 127
	goto l
g:
	p = 0
	m.StepsLeft = b - 1
	K = Fn195(m, c, f, p, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, h, J, K, L, i, j, k, N, O, P, Q int32
	var R, S, T, l, U, s, V, W, e, X, t, Y, Z, aa, ab, ac int32
	var n, ad, ae, af, c, o, u, ag, ah, ai, aj, ak, al, am, v, an int32
	var d, ao, w, x, ap, aq, f, ar, y, as, at, g, au, av, aw, ax int32
	var ay, az, p, aA, aB, aC, q, z, aD, A, aE, B, C, D, aF, aG int32
	var aH, aI, aJ, aK, r, aL, aM, aN int32
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
	j = l1
	k = l2
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = 0
g:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(l == s) != 0 {
		goto h
	}
	e = i
i:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	A = e
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = J
	j = K
	k = L
	goto e
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	m.StepsLeft = b
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	m.StepsLeft = b - 1
	V = Fn4335(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		C = i
		D = 0
		goto c
	}
	e = V
	goto i
j:
	t = 0
	Y = m.G1
	if Y == 2 {
		goto m
	}
	c = j
	o = e
	u = t
n:
	ag = m.G1
	if ag == 2 {
		goto o
	}
	v = t
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	d = u
r:
	ao = m.G1
	w = 0
	if base.B2i32(ao == w)|base.B2i32(v == w) != 0 {
		goto s
	}
	f = c
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = 1
	aD = m.G1
	if aD == z {
		C = e
		D = z
		goto c
	}
	A = q
	goto k
m:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = ad
	o = ae
	u = af
	goto n
v:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	q = 0
	goto a
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	v = am
	goto p
q:
	if c != 0 {
		d = 0
		goto r
	}
	q = 1
	goto a
s:
	x = 0
	m.StepsLeft = b - 1
	ap = Fn4915(m, c, o, x)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto v
	}
	f = ap
	goto t
u:
	if f == 0 {
		g = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if y == 0 {
		g = d
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if as&15 == 7 {
		g = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	g = int32(uint32(at)>>18) & 1
b:
	q = g
	goto a
l:
	if A != 0 {
		goto w
	}
	B = 0
x:
	m.StepsLeft = b
	return B
w:
	B = 6
	goto x
}
func Fn341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, r, i, N, O, P, Q, R, S int32
	var T, j, U, V, W, s, X, Y, t, e, Z, u, aa, ab, f, ac int32
	var g, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, h, k, l int32
	var n, o, v, ao, ap, aq, ar, as, at, au, w, av, aw, p, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, z, A int32
	var aK, B, aL, C, D, aM, aN, aO, aP, aQ, aR, E, aS, aT, aU int32
	F = m.G1
	if F == 2 {
		goto c
	}
	r = l0
	i = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = 0
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = r
h:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	f = e
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(j == 1) != 0 {
		goto k
	}
	B = f
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	i = L
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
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
	j = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	s = Fn4907(m, W)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
	t = 0
o:
	e = t
	goto h
n:
	X = *(*int32)(unsafe.Add(a, uint32(s+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+20)))
	t = Y
	goto o
i:
	m.StepsLeft = b - 1
	aa = Fn4347(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = e
		D = 0
		goto a
	}
	f = aa
	goto j
k:
	g = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	h = i
	k = f
	l = g
	n = g
	o = 98
	v = g
q:
	ao = m.G1
	if ao == 2 {
		goto r
	}
	w = g
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	p = v
u:
	ax = m.G1
	x = 0
	if base.B2i32(ax == x)|base.B2i32(w == x) != 0 {
		goto v
	}
	y = h
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aK = m.G1
	if aK == A {
		C = f
		D = A
		goto a
	}
	B = z
	goto l
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = ai
	k = aj
	l = ak
	n = al
	o = am
	v = an
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	z = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto s
t:
	m.StepsLeft = b - 1
	aw = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	p = aw
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn869(m, h, k, l, n, o, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	y = ay
	goto w
x:
	z = y
	goto b
m:
	m.StepsLeft = b
	return B
}
func Fn343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, f, t, u, g, c, v, w, x, y, z, A int32
	var B, h, C, i, D, j, E, d, e, F, k, G, H, l, I, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	c = l1
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	h = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	d = g
	e = c
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(h == k) != 0 {
		goto g
	}
	l = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = t
	c = u
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	h = B
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&8192 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = D
l:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	d = E
	e = j
	goto f
k:
	j = int32(uint32(i)>>15) & 127
	goto l
g:
	m.StepsLeft = b - 1
	G = Fn169(m, d, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	l = G
	goto h
i:
	m.StepsLeft = b
	return l
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, G, H, I, J, K, u, L, N, v, l, O, P, Q, R, S int32
	var T, U, w, V, x, W, n, y, X, Y, Z, o, aa, z, A, ab int32
	var ac, ad, ae, af, p, ag, ah, ai, c, f, B, aj, ak, al, am, an int32
	var ao, ap, d, aq, i, ar, q, j, as, C, at, D, au, av, e, aw int32
	var E, ax, ay, az, aA, aB, r, aC, aD, aE, k, aF, aG, g, h, aH int32
	var aI, aJ, aK, aL, aM, s, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, F, aY, aZ, a0 int32
	t = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	v = l0
	l = l2
f:
	O = m.G1
	if O == 2 {
		goto g
	}
	w = t
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	n = v
	y = t
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	o = n
l:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(w == z) != 0 {
		goto m
	}
b:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = L
	l = N
	goto f
o:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	m.StepsLeft = b
	return 0
g:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = U
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = x
	y = base.B2i32(W&15 != 11)
	goto j
k:
	if y != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	o = Z
	goto l
m:
	A = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	c = l
	f = o
	B = A
q:
	aj = m.G1
	if aj == 2 {
		goto r
	}
	d = A
s:
	aq = m.G1
	if aq != 0 {
		goto t
	}
	i = base.B2i32(c == 0)
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	j = i
w:
	as = m.G1
	if j != 0 {
		goto x
	}
	C = 1
y:
	if C != 0 {
		goto z
	}
	r = j
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto c
	}
	k = r
d:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
c:
	aQ = m.G1
	if aQ == 1 {
		goto o
	}
	goto b
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = ag
	f = ai
	B = ah
	goto q
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = h
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
	goto c
r:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto s
t:
	i = B
	goto u
v:
	if i != 0 {
		k = i
		goto d
	}
	if c&3 != 0 {
		k = i
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 3 {
		k = q
		goto d
	}
	j = base.B2i32(q&32768 == 0)
	goto w
x:
	C = as
	goto y
z:
	at = m.G1
	D = 0
	if base.B2i32(at == D)|base.B2i32(d == D) != 0 {
		goto E
	}
	e = j
F:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
J:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
L:
	r = e
	goto A
E:
	m.StepsLeft = b - 1
	au = Fn1165(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		g = j
		h = 0
		goto a
	}
	e = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn4960(m, e, f)
	a = m.M
	b = m.StepsLeft
	E = 1
	ax = m.G1
	if ax == E {
		g = e
		h = E
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn442(m, e, 2834, f)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		g = e
		h = 2
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1510(m, 2835, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = e
		h = 3
		goto a
	}
	goto L
B:
	m.StepsLeft = b - 1
	Fn442(m, c, 2836, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = r
		h = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn4964(m, c, f)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		g = k
		h = 5
		goto a
	}
	goto c
n:
	m.StepsLeft = b
	return 0
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, i, H, I, J, j, e, c, K, L, N, O int32
	var P, Q, R, f, S, u, k, T, U, V, W, X, l, Y, Z, aa int32
	var d, v, w, ab, ac, ad, ae, af, ag, ah, x, ai, aj, ak, n, o int32
	var al, y, am, an, z, ao, ap, aq, ar, as, at, au, p, av, aw, ax int32
	var A, ay, g, az, aA, B, aB, h, aC, aD, aE, q, r, s, aF, aG int32
	var aH, aI, aJ, aK, t, aL, aM, aN int32
	C = m.G1
	if C == 2 {
		goto c
	}
	j = l0
	e = l1
	c = l2
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	f = 0
f:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(f == u) != 0 {
		goto g
	}
	g = e
h:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto i
	}
	h = c
j:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 2) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE == 0 {
		goto m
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
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = H
	e = I
	c = J
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = s
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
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
	f = R
	goto f
g:
	k = 0
	T = m.G1
	if T == 2 {
		goto n
	}
	d = e
	v = k
	w = k
o:
	ab = m.G1
	if ab == 2 {
		goto p
	}
	x = k
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	n = v
	o = w
s:
	al = m.G1
	y = 0
	if base.B2i32(al == y)|base.B2i32(x == y) != 0 {
		goto t
	}
	z = d
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		q = e
		r = c
		s = 0
		goto a
	}
	g = A
	goto h
n:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = Y
	v = aa
	w = Z
	goto o
w:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	A = 0
	goto b
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = ah
	goto q
r:
	m.StepsLeft = b - 1
	aj = Fn6046(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aj
	o = ak
	goto s
t:
	m.StepsLeft = b - 1
	am = Fn4341(m, d, n, o)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto w
	}
	z = am
	goto u
v:
	A = z
	goto b
i:
	m.StepsLeft = b - 1
	aA = Fn464(m, j, g, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aB = m.G1
	if aB == B {
		q = g
		r = c
		s = B
		goto a
	}
	h = aA
	goto j
k:
	m.StepsLeft = b - 1
	Fn5141(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		q = g
		r = h
		s = 2
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return h
}
func Fn494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, u, v, f, w, x, y, c, j, k, z, A, B int32
	var C, D, E, F, l, G, H, d, g, h, I, n, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = e
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = j
	h = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	q = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d + 12
	h = d
	goto f
g:
	o = 1
	p = 0
	m.StepsLeft = b - 1
	J = Fn486(m, o, g, c, p, 254)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == o {
		goto j
	}
	q = J
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, d, G, H, I, J, g, e, h, i, K, L int32
	var N, O, P, Q, R, j, S, s, k, T, U, V, W, X, l, Y int32
	var Z, aa, c, t, u, ab, ac, ad, ae, af, ag, ah, v, ai, aj, ak int32
	var n, o, al, w, am, an, x, ao, ap, aq, ar, as, at, au, p, av int32
	var aw, ax, y, ay, q, az, r, aA, z, A, aB, aC, aD, aE, aF, aG int32
	var f, aH, aI, aJ int32
	B = m.G1
	if B == 2 {
		goto d
	}
	g = l0
	e = l1
	h = l2
	i = l3
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	j = 0
g:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(j == s) != 0 {
		goto h
	}
	q = e
i:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = G
	e = H
	h = I
	i = J
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = R
	goto g
h:
	k = 0
	T = m.G1
	if T == 2 {
		goto k
	}
	c = e
	t = k
	u = k
l:
	ab = m.G1
	if ab == 2 {
		goto m
	}
	v = k
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	n = t
	o = u
p:
	al = m.G1
	w = 0
	if base.B2i32(al == w)|base.B2i32(v == w) != 0 {
		goto q
	}
	x = c
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = m.G1
	if ay == 1 {
		z = e
		A = 0
		goto b
	}
	q = y
	goto i
k:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = Y
	t = aa
	u = Z
	goto l
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	y = 0
	goto c
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = ah
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn6046(m, c)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aj
	o = ak
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn4341(m, c, n, o)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto t
	}
	x = am
	goto r
s:
	y = x
	goto c
j:
	r = 1
	m.StepsLeft = b - 1
	Fn4972(m, g, q, h, i, r)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == r {
		z = q
		A = r
		goto b
	}
	goto a
	goto a
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, d, G, H, I, J, g, e, h, i, K, L int32
	var N, O, P, Q, R, j, S, r, k, T, U, V, W, X, l, Y int32
	var Z, aa, c, s, t, ab, ac, ad, ae, af, ag, ah, u, ai, aj, ak int32
	var n, o, al, v, am, an, w, ao, ap, aq, ar, as, at, au, p, av int32
	var aw, ax, x, ay, q, az, y, aA, z, A, aB, aC, aD, aE, aF, aG int32
	var f, aH, aI, aJ int32
	B = m.G1
	if B == 2 {
		goto d
	}
	g = l0
	e = l1
	h = l2
	i = l3
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	j = 0
g:
	S = m.G1
	r = 0
	if base.B2i32(S == r)|base.B2i32(j == r) != 0 {
		goto h
	}
	q = e
i:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = G
	e = H
	h = I
	i = J
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = R
	goto g
h:
	k = 0
	T = m.G1
	if T == 2 {
		goto k
	}
	c = e
	s = k
	t = k
l:
	ab = m.G1
	if ab == 2 {
		goto m
	}
	u = k
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	n = s
	o = t
p:
	al = m.G1
	v = 0
	if base.B2i32(al == v)|base.B2i32(u == v) != 0 {
		goto q
	}
	w = c
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = m.G1
	if ay == 1 {
		z = e
		A = 0
		goto b
	}
	q = x
	goto i
k:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = Y
	s = aa
	t = Z
	goto l
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	x = 0
	goto c
m:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn6046(m, c)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aj
	o = ak
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn4341(m, c, n, o)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto t
	}
	w = am
	goto r
s:
	x = w
	goto c
j:
	m.StepsLeft = b - 1
	Fn4972(m, g, q, h, i, 2)
	a = m.M
	b = m.StepsLeft
	y = 1
	aA = m.G1
	if aA == y {
		z = q
		A = y
		goto b
	}
	goto a
	goto a
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, i, U, V, W, j, f, c, X, Y, Z, aa int32
	var ab, ac, ad, g, ae, A, k, af, ag, ah, ai, aj, l, ak, al, am int32
	var d, B, C, an, ao, ap, aq, ar, as, at, D, au, av, aw, n, o int32
	var ax, E, ay, az, F, aA, aB, aC, aD, aE, aF, aG, p, aH, aI, aJ int32
	var G, aK, h, aL, q, aM, aN, aO, aP, aQ, r, aR, aS, aT, e, H int32
	var I, aU, aV, aW, aX, aY, aZ, a0, J, a1, a2, a3, s, t, a4, K int32
	var a5, a6, L, a7, a8, a9, ba, bb, bc, bd, u, be, bf, bg, N, O int32
	var bh, v, bi, bj, w, x, y, bk, bl, bm, bn, bo, bp, z, bq, br int32
	var bs int32
	P = m.G1
	if P == 2 {
		goto e
	}
	j = l0
	f = l1
	c = l2
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	g = 0
h:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(g == A) != 0 {
		goto i
	}
	h = f
j:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
	v = c
l:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = U
	f = V
	c = W
	goto f
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = y
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto h
i:
	k = 0
	af = m.G1
	if af == 2 {
		goto n
	}
	d = f
	B = k
	C = k
o:
	an = m.G1
	if an == 2 {
		goto p
	}
	D = k
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	n = B
	o = C
s:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(D == E) != 0 {
		goto t
	}
	F = d
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G1
	if aK == 1 {
		w = f
		x = c
		y = 0
		goto a
	}
	h = G
	goto j
n:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = ak
	B = am
	C = al
	goto o
w:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	G = 0
	goto c
p:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto q
r:
	m.StepsLeft = b - 1
	av = Fn6046(m, d)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	n = av
	o = aw
	goto s
t:
	m.StepsLeft = b - 1
	ay = Fn4341(m, d, n, o)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto w
	}
	F = ay
	goto u
v:
	G = F
	goto c
k:
	q = 0
	aM = m.G1
	if aM == 2 {
		goto x
	}
	e = c
	H = q
	I = q
y:
	aU = m.G1
	if aU == 2 {
		goto z
	}
	J = q
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	s = H
	t = I
C:
	a4 = m.G1
	K = 0
	if base.B2i32(a4 == K)|base.B2i32(J == K) != 0 {
		goto D
	}
	L = e
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	bh = m.G1
	if bh == O {
		w = h
		x = c
		y = O
		goto a
	}
	v = N
	goto l
x:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = aR
	H = aT
	I = aS
	goto y
G:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	N = 0
	goto d
z:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	J = a0
	goto A
B:
	m.StepsLeft = b - 1
	a2 = Fn6046(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	s = a2
	t = a3
	goto C
D:
	m.StepsLeft = b - 1
	a5 = Fn4341(m, e, s, t)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto G
	}
	L = a5
	goto E
F:
	N = L
	goto d
m:
	m.StepsLeft = b - 1
	Fn5005(m, j, h, v)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		w = h
		x = v
		y = 2
		goto a
	}
	goto b
	goto b
}
func Fn558(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, L, N, O, s, P, Q, f, t, R, S, T, U, V int32
	var W, X, h, Y, Z, i, aa, u, v, ab, ac, ad, ae, af, c, ag int32
	var ah, ai, aj, ak, j, k, l, n, w, al, am, an, ao, ap, aq, ar int32
	var x, as, o, y, at, z, A, p, q, au, B, g, C, av, aw, D int32
	var ax, ay, az, aA, aB, aC, aD, d, aE, aF, aG, E, aH, e, aI, aJ int32
	var F, aK, aL, G, H, aM, aN, aO, aP, aQ, aR, I, aS, aT, aU int32
	r = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	f = l0
	t = r
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	h = r
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	i = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(h == u) != 0 {
		goto i
	}
	e = f
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
l:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = P
	t = Q
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	m.StepsLeft = b
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Z
	goto h
i:
	v = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	j = i
	k = f
	l = 14
	n = 16
	w = v
q:
	al = m.G1
	if al == 2 {
		goto r
	}
	x = v
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	p = j
	q = w
u:
	au = m.G1
	B = 0
	if base.B2i32(au == B)|base.B2i32(x == B) != 0 {
		goto v
	}
	D = p
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		G = f
		H = 0
		goto a
	}
	e = E
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ag
	k = ah
	l = ai
	n = aj
	w = ak
	goto q
y:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = g
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	E = 0
	goto b
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto s
t:
	o = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if o != 0 {
		goto z
	}
	z = o
	A = 0
A:
	p = z
	q = A
	goto u
z:
	y = o + 12
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	A = at
	goto A
v:
	g = 0
	C = 1
	m.StepsLeft = b - 1
	av = Fn1438(m, q, k, l, g, g, g, C, n)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == C {
		goto y
	}
	D = av
	goto w
x:
	E = D
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 4294967297
	goto l
m:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	F = 1
	aK = m.G1
	if aK == F {
		G = e
		H = F
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, c, h, J, K, L, N, O int32
	var P, Q, d, R, s, t, S, T, U, V, W, i, X, Y, Z, e int32
	var j, u, aa, ab, ac, ad, ae, af, ag, v, ah, ai, k, aj, w, ak int32
	var al, x, am, an, ao, ap, aq, ar, as, l, at, au, av, y, aw, f int32
	var ax, ay, z, az, g, aA, A, aB, aC, aD, n, o, p, aE, aF, aG int32
	var aH, aI, aJ, B, aK, aL, aM int32
	_ = aB
	q = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	h = q
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	d = q
f:
	R = m.G1
	s = 0
	if base.B2i32(R == s)|base.B2i32(d == s) != 0 {
		goto g
	}
	f = h
h:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	g = c
j:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 2) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = H
	h = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	d = Q
	goto f
g:
	t = 0
	S = m.G1
	if S == 2 {
		goto n
	}
	e = 16909121
	j = 1
	u = t
o:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	v = t
q:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	k = u
s:
	aj = m.G1
	w = 0
	if base.B2i32(aj == w)|base.B2i32(v == w) != 0 {
		goto t
	}
	x = e
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = m.G1
	if aw == 1 {
		n = c
		o = h
		p = 0
		goto a
	}
	f = y
	goto h
n:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = X
	j = Y
	u = Z
	goto o
w:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	y = 0
	goto b
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = ag
	goto q
r:
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	k = ai
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn4007(m, k, e, j, 2)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto w
	}
	x = ak
	goto u
v:
	y = x
	goto b
i:
	m.StepsLeft = b - 1
	ay = Fn591(m, c, f, 317)
	a = m.M
	b = m.StepsLeft
	z = 1
	az = m.G1
	if az == z {
		n = c
		o = f
		p = z
		goto a
	}
	g = ay
	goto j
k:
	A = 1
	m.StepsLeft = b - 1
	aB = Fn4020(m, g, 16909086, A)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == A {
		n = g
		o = f
		p = 2
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return g
}
func Fn578(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, E, F, G, j, H, I, J, c, o, p, K, L, N int32
	var O, P, Q, R, k, S, T, U, d, l, V, q, r, W, X, Y int32
	var Z, aa, s, ab, ac, e, t, ad, ae, af, ag, ah, ai, aj, u, ak int32
	var al, f, g, am, v, an, ao, w, ap, aq, ar, as, at, au, av, x int32
	var aw, ax, ay, y, az, h, aA, z, aB, aC, A, B, aD, aE, aF, aG int32
	var aH, aI, n, aJ, aK, aL int32
	i = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	o = i
	p = i
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = i
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	d = o
	l = p
h:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(k == q) != 0 {
		goto i
	}
	h = d
j:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
l:
	aC = m.G1
	if aC == 0 {
		goto m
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
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = H
	o = J
	p = I
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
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
	k = R
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = U
	l = T
	goto h
i:
	r = 0
	W = m.G1
	if W == 2 {
		goto n
	}
	e = l
	t = r
o:
	ad = m.G1
	if ad == 2 {
		goto p
	}
	u = r
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	g = t
s:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(u == v) != 0 {
		goto t
	}
	w = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		A = d
		B = 0
		goto a
	}
	h = y
	goto j
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = ab
	t = ac
	goto o
w:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	y = 0
	goto b
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto q
r:
	al = m.G0
	f = al - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	g = f
	goto s
t:
	m.StepsLeft = b - 1
	an = Fn171(m, 2, g)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto w
	}
	w = an
	goto u
v:
	m.G0 = g + 16
	y = w
	goto b
k:
	m.StepsLeft = b - 1
	Fn4821(m, h, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aB = m.G1
	if aB == z {
		A = h
		B = z
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return h
}
func Fn606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, h, s, t, c, i, u, d, v, w, x int32
	var y, z, A, B, C, j, D, E, e, F, k, G, H, f, I, J int32
	var K, L, N, O, l, P, Q, R int32
	g = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	i = g
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	d = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = g
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	e = c
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = s
	i = t
	goto c
d:
	d = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	e = D
	goto i
j:
	if e < 0 {
		f = d
		goto a
	}
	k = e & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G <= k {
		f = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[8])))
	f = H
a:
	m.StepsLeft = b
	return f
}
func Fn621(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, c, h, w, d, x, y, z int32
	var A, B, C, D, E, i, F, G, e, H, j, k, l, I, J, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	h = f
b:
	w = m.G1
	if w != 0 {
		goto c
	}
	d = 0
d:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto e
	}
	i = f
f:
	if base.B2i32(x == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	e = c
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	h = v
	goto b
c:
	d = h
	goto d
e:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	i = E
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn605(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	e = F
	goto h
i:
	j = 0
	if j < e {
		goto k
	}
	k = j
l:
	l = k & 16777215
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if l < I {
		goto m
	}
	n = d
n:
	m.StepsLeft = b
	return n
k:
	k = e
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l*12)+uint32(_consts[8])))
	n = J
	goto n
}
func Fn627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, i, y, z, c, d, A, B, C, D, E, F int32
	var G, f, H, j, I, k, l, J, K, g, L, e, N, O, h, P int32
	var Q, n, R, o, S, p, q, r, T, U, V, W, X, Y, s, Z int32
	var aa, ab int32
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	f = 0
e:
	H = m.G1
	if d != 0 {
		goto f
	}
	j = 1
g:
	if j != 0 {
		goto h
	}
	e = c
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	h = d
k:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	o = e
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = y
	d = z
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	f = G
	goto e
f:
	j = H
	goto g
h:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(f == k) != 0 {
		goto o
	}
	g = c
p:
	L = m.G1
	if L == 0 {
		goto q
	}
	e = g
	goto i
o:
	l = 0
	m.StepsLeft = b - 1
	J = Fn626(m, c, l)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		p = c
		q = d
		r = l
		goto a
	}
	g = J
	goto p
q:
	m.StepsLeft = b
	return g
j:
	O = *(*int32)(unsafe.Add(a, uint32(d+68)))
	h = O & 16777215
	goto k
l:
	m.StepsLeft = b - 1
	Q = Fn626(m, e, h)
	a = m.M
	b = m.StepsLeft
	n = 1
	R = m.G1
	if R == n {
		p = e
		q = h
		r = n
		goto a
	}
	o = Q
	goto m
n:
	m.StepsLeft = b
	return o
}
func Fn643(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, o, p, q, r, h, s, t, e, i, u, c, v, w, x int32
	var y, z, A, B, C, j, D, E, f, F, k, G, H, g, I, J int32
	var K, L, N, O, l, P, Q, R int32
	d = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	e = d
	i = d
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	c = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = d
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	f = e
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = s
	i = t
	goto c
d:
	c = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn642(m)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	f = D
	goto i
j:
	if f < 0 {
		g = c
		goto a
	}
	k = f & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G <= k {
		g = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[8])))
	g = H
a:
	m.StepsLeft = b
	return g
}
func Fn659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, Q, R, S, T, u, U, V, v, i, W, X, Y, Z, aa int32
	var ab, ac, j, ad, ae, af, d, ag, w, x, ah, ai, aj, ak, al, y int32
	var am, an, e, z, ao, ap, aq, ar, as, at, au, A, av, aw, k, ax int32
	var B, ay, az, C, aA, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ, E int32
	var aK, f, aL, aM, l, aN, F, aO, aP, aQ, aR, aS, g, aT, aU, aV int32
	var aW, n, o, p, G, aX, aY, aZ, a0, a1, a2, a3, H, a4, a5, c int32
	var q, r, a6, I, s, a7, a8, a9, ba, bb, bc, bd, be, bf, h, bg int32
	var bh, bi, J, bj, bk, K, L, N, bl, bm, bn, bo, bp, bq, O, br int32
	var bs, bt int32
	_ = a7
	t = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	v = l0
	i = t
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	j = t
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	d = v
i:
	ag = m.G1
	w = 0
	if base.B2i32(ag == w)|base.B2i32(j == w) != 0 {
		goto j
	}
	f = d
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	l = i
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = U
	i = V
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = N
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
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
	j = ac
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	d = af
	goto i
j:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto q
	}
	e = d
	z = x
r:
	ao = m.G1
	if ao == 2 {
		goto s
	}
	A = x
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	k = z
v:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(A == B) != 0 {
		goto w
	}
	C = e
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		K = d
		L = i
		N = 0
		goto a
	}
	f = E
	goto k
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = am
	z = an
	goto r
z:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	E = 0
	goto b
s:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	k = aw
	goto v
w:
	m.StepsLeft = b - 1
	ay = Fn169(m, k, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto z
	}
	C = ay
	goto x
y:
	E = C
	goto b
l:
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	l = aM
	goto m
n:
	F = 0
	aO = m.G1
	if aO == 2 {
		goto A
	}
	n = l
	o = 340
	p = f
	G = F
B:
	aX = m.G1
	if aX == 2 {
		goto C
	}
	H = F
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	q = o
	r = G
F:
	a6 = m.G1
	I = 0
	if base.B2i32(a6 == I)|base.B2i32(H == I) != 0 {
		goto G
	}
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = 1
	bj = m.G1
	if bj == J {
		K = f
		L = l
		N = J
		goto a
	}
	goto o
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = aT
	o = aU
	p = aV
	G = aW
	goto B
J:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = s
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	goto c
C:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	H = a3
	goto D
E:
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	q = c + 8
	r = c
	goto F
G:
	s = 0
	m.StepsLeft = b - 1
	a7 = Fn3958(m, n, 2338, s, q, s)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto J
	}
	goto H
I:
	m.G0 = r + 16
	goto c
p:
	m.StepsLeft = b
	return f
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, l, L, N, d, h, O, P, Q, R, S, T int32
	var U, i, V, W, n, o, X, p, q, r, Y, Z, aa, ab, ac, e int32
	var ad, s, ae, af, ag, ah, ai, t, aj, ak, f, u, al, am, an, ao int32
	var ap, aq, ar, v, as, at, c, w, au, g, j, av, x, k, aw, ax int32
	var y, ay, az, aA, aB, aC, aD, aE, z, aF, aG, aH, A, B, aI, C int32
	var aJ, D, E, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	h = l2
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	i = 0
f:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto g
	}
	n = base.B2i32(uint32(d) < 2)
h:
	if n != 0 {
		goto i
	}
	o = 1
j:
	if o != 0 {
		goto k
	}
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	e = d
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	C = e
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = L
	h = N
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto f
g:
	n = l1
	goto h
i:
	o = V
	goto j
k:
	X = m.G1
	p = 0
	if base.B2i32(X == p)|base.B2i32(i == p) != 0 {
		goto r
	}
s:
	Z = m.G1
	if Z == 0 {
		goto t
	}
	goto l
r:
	q = 0
	r = 1
	m.StepsLeft = b - 1
	Fn4903(m, d, q, r)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == r {
		D = d
		E = q
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	e = ac
	goto n
o:
	s = 0
	ae = m.G1
	if ae == 2 {
		goto u
	}
	f = e
	u = s
v:
	al = m.G1
	if al == 2 {
		goto w
	}
	v = s
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	g = f
	j = u
z:
	av = m.G1
	x = 0
	if base.B2i32(av == x)|base.B2i32(v == x) != 0 {
		goto A
	}
	y = g
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	aI = m.G1
	if aI == B {
		D = e
		E = B
		goto a
	}
	C = A
	goto p
u:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = aj
	u = ak
	goto v
D:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = k
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	A = 0
	goto b
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto x
y:
	at = m.G0
	c = at - 32
	m.G0 = c
	m.StepsLeft = b - 1
	w = Fn6046(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	g = c + 12
	j = c
	goto z
A:
	k = 0
	m.StepsLeft = b - 1
	aw = Fn3981(m, g, k, k)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto D
	}
	y = aw
	goto B
C:
	m.G0 = j + 32
	A = y
	goto b
q:
	m.StepsLeft = b
	return C
}
func Fn674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, A, B, C, D, g, E, F, G, c, d, o, H, I, J int32
	var K, L, N, O, p, P, e, Q, R, S, q, r, T, U, V, W int32
	var X, h, Y, Z, aa, f, i, s, ab, ac, ad, ae, af, ag, ah, t int32
	var ai, aj, j, ak, u, al, am, v, an, ao, ap, aq, ar, as, at, k int32
	var au, av, aw, w, ax, x, y, ay, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	n = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	d = l1
	o = n
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	p = n
e:
	P = m.G1
	if P != 0 {
		goto f
	}
	e = 2
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
i:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(p == q) != 0 {
		goto j
	}
	x = e
k:
	y = x
l:
	ay = m.G1
	if ay == 0 {
		goto m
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
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = E
	d = F
	o = G
	goto c
n:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = O
	goto e
f:
	e = o
	goto g
h:
	switch c {
	case 0:
		y = e
		goto l
	case 1:
		goto o
	default:
	}
	goto i
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return R
j:
	r = 0
	T = m.G1
	if T == 2 {
		goto p
	}
	f = c
	i = d
	s = r
q:
	ab = m.G1
	if ab == 2 {
		goto r
	}
	t = r
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	j = s
u:
	ak = m.G1
	u = 0
	if base.B2i32(ak == u)|base.B2i32(t == u) != 0 {
		goto v
	}
	v = f
w:
	an = m.G1
	if an == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = m.G1
	if ax == 1 {
		goto n
	}
	x = w
	goto k
p:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = Y
	i = Z
	s = aa
	goto q
y:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	w = 0
	goto a
r:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	t = ah
	goto s
t:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	j = aj
	goto u
v:
	m.StepsLeft = b - 1
	al = Fn172(m, j, f, i)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto y
	}
	v = al
	goto w
x:
	w = v
	goto a
m:
	m.StepsLeft = b
	return y
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, c, T, U, V, W, k, l, n, o, X, Y int32
	var Z, aa, ab, ac, ad, p, ae, w, q, af, ag, ah, ai, aj, d, ak int32
	var al, am, an, e, r, x, y, ao, ap, aq, ar, as, at, au, s, av int32
	var z, aw, t, ax, A, ay, u, az, B, aA, v, f, aB, C, aC, D int32
	var E, aD, aE, aF, g, aG, F, aH, G, aI, H, aJ, aK, aL, aM, aN int32
	var aO, h, aP, aQ, aR, I, aS, i, aT, aU, J, aV, K, aW, L, N int32
	var aX, aY, aZ, a0, a1, a2, j, a3, a4, a5 int32
	O = m.G1
	if O == 2 {
		goto d
	}
	k = l0
	l = l1
	n = l2
	o = l3
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	p = 0
g:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(p == w) != 0 {
		goto h
	}
	i = k
i:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	K = i
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = T
	l = U
	n = V
	o = W
	goto e
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	p = ad
	goto g
h:
	q = 0
	af = m.G1
	if af == 2 {
		goto m
	}
	e = n
	r = o
	x = q
	y = q
n:
	ao = m.G1
	if ao == 2 {
		goto o
	}
	s = q
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	v = x
	f = y
r:
	aB = m.G1
	if f != 0 {
		goto s
	}
	C = 1
t:
	if C != 0 {
		goto u
	}
v:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	G = e
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		L = k
		N = 0
		goto a
	}
	i = I
	goto i
m:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = ak
	r = al
	x = an
	y = am
	goto n
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = H
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	I = 0
	goto b
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto p
q:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = *(*int32)(unsafe.Add(a, uint32(z+8)))
	t = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax&2 == 0 {
		goto z
	}
	B = t
A:
	aA = *(*int32)(unsafe.Add(a, uint32(B-4)))
	v = z
	f = aA
	goto r
z:
	A = t
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A-4)))
	u = ay & -4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if az&2 == 0 {
		A = u
		goto B
	}
	B = u
	goto A
s:
	C = aB
	goto t
u:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(s == D) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	goto v
C:
	E = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		H = E
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = 0
	m.StepsLeft = b - 1
	aG = Fn5056(m, v, f, e, r, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	F = 1
	aH = m.G1
	if aH == F {
		H = F
		goto c
	}
	G = aG
	goto x
y:
	I = G
	goto b
j:
	m.StepsLeft = b - 1
	aU = Fn1671(m, l, i)
	a = m.M
	b = m.StepsLeft
	J = 1
	aV = m.G1
	if aV == J {
		L = i
		N = J
		goto a
	}
	K = aU
	goto k
l:
	m.StepsLeft = b
	return K
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, c, U, V, W, X, k, l, n, o, Y, Z int32
	var aa, ab, ac, ad, ae, p, af, w, q, ag, ah, ai, aj, ak, d, al int32
	var am, an, ao, e, r, x, y, ap, aq, ar, as, at, au, av, s, aw int32
	var z, ax, t, ay, A, az, u, aA, B, aB, v, f, aC, C, aD, D int32
	var E, aE, aF, aG, g, aH, F, aI, G, aJ, H, aK, aL, aM, aN, aO int32
	var aP, h, aQ, aR, aS, I, aT, i, aU, aV, J, K, aW, L, aX, aY int32
	var N, O, aZ, a0, a1, a2, a3, a4, j, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto d
	}
	k = l0
	l = l1
	n = l2
	o = l3
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	p = 0
g:
	af = m.G1
	w = 0
	if base.B2i32(af == w)|base.B2i32(p == w) != 0 {
		goto h
	}
	i = k
i:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto j
	}
	J = base.B2i32(i&-3 == 0)
k:
	if J != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = U
	l = V
	n = W
	o = X
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto g
h:
	q = 0
	ag = m.G1
	if ag == 2 {
		goto q
	}
	e = n
	r = o
	x = q
	y = q
r:
	ap = m.G1
	if ap == 2 {
		goto s
	}
	s = q
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	v = x
	f = y
v:
	aC = m.G1
	if f != 0 {
		goto w
	}
	C = 1
x:
	if C != 0 {
		goto y
	}
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	G = e
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		N = k
		O = 0
		goto a
	}
	i = I
	goto i
q:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = al
	r = am
	x = ao
	y = an
	goto r
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	I = 0
	goto b
s:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto t
u:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = *(*int32)(unsafe.Add(a, uint32(z+8)))
	t = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay&2 == 0 {
		goto D
	}
	B = t
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B-4)))
	v = z
	f = aB
	goto v
D:
	A = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(A-4)))
	u = az & -4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA&2 == 0 {
		A = u
		goto F
	}
	B = u
	goto E
w:
	C = aC
	goto x
y:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(s == D) != 0 {
		goto G
	}
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	goto z
G:
	E = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, E)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = E
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g = 0
	m.StepsLeft = b - 1
	aH = Fn5056(m, v, f, e, r, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		H = F
		goto c
	}
	G = aH
	goto B
C:
	I = G
	goto b
j:
	J = i
	goto k
l:
	K = aU
	goto m
n:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
K:
	goto o
J:
	m.StepsLeft = b - 1
	Fn808(m, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aX = m.G1
	if aX == L {
		N = i
		O = L
		goto a
	}
	goto K
p:
	m.StepsLeft = b
	return 2
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, c, U, V, W, X, l, n, o, d, Y, Z int32
	var aa, ab, ac, ad, ae, p, af, w, q, ag, ah, ai, aj, ak, e, al int32
	var am, an, ao, f, r, x, y, ap, aq, ar, as, at, au, av, s, aw int32
	var z, ax, t, ay, A, az, u, aA, B, aB, v, g, aC, C, aD, D int32
	var E, aE, aF, aG, h, aH, F, aI, G, aJ, H, aK, aL, aM, aN, aO int32
	var aP, i, aQ, aR, aS, I, aT, j, aU, aV, J, K, aW, aX, L, aY int32
	var aZ, N, O, a0, a1, a2, a3, a4, a5, k, a6, a7, a8 int32
	_ = aX
	P = m.G1
	if P == 2 {
		goto d
	}
	l = l0
	n = l1
	o = l2
	d = l3
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	p = 0
g:
	af = m.G1
	w = 0
	if base.B2i32(af == w)|base.B2i32(p == w) != 0 {
		goto h
	}
	j = d
i:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto j
	}
	J = base.B2i32(j&-3 == 0)
k:
	if J != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = U
	n = V
	o = W
	d = X
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto g
h:
	q = 0
	ag = m.G1
	if ag == 2 {
		goto q
	}
	f = o
	r = d
	x = q
	y = q
r:
	ap = m.G1
	if ap == 2 {
		goto s
	}
	s = q
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	v = x
	g = y
v:
	aC = m.G1
	if g != 0 {
		goto w
	}
	C = 1
x:
	if C != 0 {
		goto y
	}
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	G = f
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		N = d
		O = 0
		goto a
	}
	j = I
	goto i
q:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = al
	r = am
	x = ao
	y = an
	goto r
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	I = 0
	goto b
s:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto t
u:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = *(*int32)(unsafe.Add(a, uint32(z+8)))
	t = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay&2 == 0 {
		goto D
	}
	B = t
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B-4)))
	v = z
	g = aB
	goto v
D:
	A = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(A-4)))
	u = az & -4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA&2 == 0 {
		A = u
		goto F
	}
	B = u
	goto E
w:
	C = aC
	goto x
y:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(s == D) != 0 {
		goto G
	}
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	goto z
G:
	E = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, E)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = E
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	h = 0
	m.StepsLeft = b - 1
	aH = Fn5056(m, v, g, f, r, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		H = F
		goto c
	}
	G = aH
	goto B
C:
	I = G
	goto b
j:
	J = l
	goto k
l:
	K = aU
	goto m
n:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
K:
	goto o
J:
	m.StepsLeft = b - 1
	aX = Fn183(m, n, j)
	a = m.M
	b = m.StepsLeft
	L = 1
	aY = m.G1
	if aY == L {
		N = j
		O = L
		goto a
	}
	goto K
p:
	m.StepsLeft = b
	return 2
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, R, c, S, T, U, V, j, k, l, n, W, X int32
	var Y, Z, aa, ab, ac, o, ad, w, p, ae, af, ag, ah, ai, d, aj int32
	var ak, al, am, e, q, x, y, an, ao, ap, aq, ar, as, at, r, au int32
	var z, av, s, aw, A, ax, t, ay, B, az, u, f, aA, C, aB, D int32
	var E, aC, aD, aE, g, aF, F, aG, G, aH, H, aI, aJ, aK, aL, aM int32
	var aN, h, aO, aP, aQ, I, aR, v, aS, aT, J, aU, aV, K, L, aW int32
	var aX, aY, aZ, a0, a1, i, a2, a3, a4 int32
	_ = aT
	N = m.G1
	if N == 2 {
		goto d
	}
	j = l0
	k = l1
	l = l2
	n = l3
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	o = 0
g:
	ad = m.G1
	w = 0
	if base.B2i32(ad == w)|base.B2i32(o == w) != 0 {
		goto h
	}
	v = j
i:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto j
	}
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = S
	k = T
	l = U
	n = V
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = L
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	o = ac
	goto g
h:
	p = 0
	ae = m.G1
	if ae == 2 {
		goto m
	}
	e = l
	q = n
	x = p
	y = p
n:
	an = m.G1
	if an == 2 {
		goto o
	}
	r = p
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	u = x
	f = y
r:
	aA = m.G1
	if f != 0 {
		goto s
	}
	C = 1
t:
	if C != 0 {
		goto u
	}
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	G = e
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G1
	if aR == 1 {
		K = j
		L = 0
		goto a
	}
	v = I
	goto i
m:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aj
	q = ak
	x = am
	y = al
	goto n
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	I = 0
	goto b
o:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto p
q:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	av = *(*int32)(unsafe.Add(a, uint32(z+8)))
	s = *(*int32)(unsafe.Add(a, uint32(av+16)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw&2 == 0 {
		goto z
	}
	B = s
A:
	az = *(*int32)(unsafe.Add(a, uint32(B-4)))
	u = z
	f = az
	goto r
z:
	A = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A-4)))
	t = ax & -4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay&2 == 0 {
		A = t
		goto B
	}
	B = t
	goto A
s:
	C = aA
	goto t
u:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(r == D) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	goto v
C:
	E = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, E)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		H = E
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = 0
	m.StepsLeft = b - 1
	aF = Fn5056(m, u, f, e, q, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	F = 1
	aG = m.G1
	if aG == F {
		H = F
		goto c
	}
	G = aF
	goto x
y:
	I = G
	goto b
j:
	m.StepsLeft = b - 1
	aT = Fn183(m, k, v)
	a = m.M
	b = m.StepsLeft
	J = 1
	aU = m.G1
	if aU == J {
		K = v
		L = J
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return 2
}
func Fn813(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, i, E, F, G, c, r, s, H, I, J int32
	var K, L, N, O, t, P, Q, R, d, j, S, u, k, T, U, V int32
	var W, X, e, Y, Z, aa, ab, f, l, n, o, ac, ad, ae, af, ag int32
	var ah, ai, aj, v, w, ak, al, x, am, an, ao, ap, aq, ar, as, g int32
	var at, au, av, y, aw, p, ax, ay, az, aA, aB, aC, aD, q, aE, aF int32
	var aG int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	r = h
	s = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = r
	j = s
g:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(t == u) != 0 {
		goto h
	}
	p = d
i:
	ax = m.G1
	if ax == 0 {
		goto j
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
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = E
	r = F
	s = G
	goto c
k:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = R
	j = Q
	goto g
h:
	k = 0
	T = m.G1
	if T == 2 {
		goto l
	}
	f = d
	l = j
	n = k
	o = k
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	v = k
o:
	if base.B2i32(ac == 0)|base.B2i32(v == 0) != 0 {
		goto p
	}
	x = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	p = y
	goto i
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	l = Z
	n = aa
	o = ab
	goto m
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	y = 0
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto o
p:
	w = 1
	m.StepsLeft = b - 1
	ak = Fn4948(m, f, l, n, o, w)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == w {
		goto s
	}
	x = ak
	goto q
r:
	y = x
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b
	return p
}
func Fn821(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, u, v, w, i, x, y, c, d, z, A, B, C, D int32
	var E, F, e, G, H, j, f, k, l, I, n, J, K, L, g, N int32
	var o, O, p, q, P, Q, R, S, T, U, r, V, W, X int32
	h = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	d = h
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	e = h
f:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = j
	k = base.B2i32(j == 0)
h:
	if k != 0 {
		goto i
	}
	l = 1
j:
	if l != 0 {
		goto k
	}
l:
	L = m.G1
	if L != 0 {
		goto m
	}
	g = c + 44
n:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = x
	d = y
	goto d
b:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	e = F
	goto f
g:
	f = d
	k = d
	goto h
i:
	l = G
	goto j
k:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(e == n) != 0 {
		goto p
	}
q:
	K = m.G1
	if K == 0 {
		goto r
	}
	goto l
p:
	m.StepsLeft = b - 1
	Fn1466(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		p = c
		q = 0
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return
m:
	g = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn5144(m, g)
	a = m.M
	b = m.StepsLeft
	o = 1
	O = m.G1
	if O == o {
		p = g
		q = o
		goto b
	}
	goto a
	goto a
}
func Fn837(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, f int32
	var B, g, C, D, d, E, F, e, G, h, H, I, i, J, K, j int32
	var k, L, N, O, P, Q, l, R, S, T, U, V int32
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	f = 0
e:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto f
	}
	d = c
g:
	E = m.G1
	if E == 0 {
		goto h
	}
	e = d
i:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(f == 1) != 0 {
		goto j
	}
k:
	I = m.G1
	if I == 0 {
		goto l
	}
	i = e
m:
	J = m.G1
	if J == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + l
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + l
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = A
	goto e
f:
	m.StepsLeft = b - 1
	C = Fn1043(m, c, 17109224)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		j = c
		k = 0
		goto a
	}
	d = C
	goto g
h:
	if d != 0 {
		i = d
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	e = F
	goto i
j:
	m.StepsLeft = b - 1
	Fn1016(m, e, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	h = 1
	H = m.G1
	if H == h {
		j = e
		k = h
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
	m.StepsLeft = b
	return K << 28 >> 31 & 6
}
func Fn843(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, c, w, x, y, z, A, B, C, f int32
	var D, g, E, F, d, G, H, e, I, h, J, K, i, L, N, j int32
	var k, l, n, O, P, Q, R, S, o, T, U, V, W, X int32
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	f = 0
e:
	D = m.G1
	g = 0
	if base.B2i32(D == g)|base.B2i32(f == g) != 0 {
		goto f
	}
	d = c
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	e = d
i:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(f == 1) != 0 {
		goto j
	}
k:
	K = m.G1
	if K == 0 {
		goto l
	}
	i = e
m:
	L = m.G1
	if L == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto c
a:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + o
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + o
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn1043(m, c, 17109224)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = c
		n = 0
		goto a
	}
	d = E
	goto g
h:
	if d != 0 {
		i = d
		goto m
	}
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	e = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn1016(m, e, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	h = 1
	J = m.G1
	if J == h {
		l = e
		n = h
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
	j = 3
	if N&j != j {
		goto o
	}
	k = 0
p:
	m.StepsLeft = b
	return k
o:
	k = 6
	goto p
}
func Fn859(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, R, S, T, U, V, q, W, X, r, s, Y, Z, aa, ab, ac int32
	var ad, ae, t, af, u, ag, ah, v, d, h, w, ai, x, y, z, i int32
	var aj, A, j, ak, al, am, an, ao, k, ap, aq, ar, e, B, C, as int32
	var at, au, av, aw, ax, ay, l, az, aA, aB, f, n, aC, D, aD, aE int32
	var b, aF, aG, aH, E, aI, aJ, F, G, o, H, aK, I, J, K, L int32
	var aL, aM, aN, aO, aP, aQ, p, aR, aS, aT, N, aU, O, P, aV, aW int32
	var aX, aY, aZ, a0, a1, Q, a2, a3, a4 int32
	g = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	r = l0
	s = g
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	t = g
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	d = r
	h = s
	w = g
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	i = h
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(t == A) != 0 {
		goto k
	}
	O = i
l:
	P = O
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = W
	s = X
	goto d
o:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = i
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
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
	t = ae
	goto f
g:
	u = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	v = *(*int32)(unsafe.Add(a, uint32(ah+140)))
	d = v
	h = u
	w = base.B2i32(v == u)
	goto h
i:
	if w != 0 {
		P = h
		goto m
	}
	x = 0
	y = base.B2i32(d+1073741824 < x)
	if y != x {
		i = y
		goto j
	}
	z = 1
	m.StepsLeft = c
	return d<<(uint(z)%32) | z
k:
	j = 0
	ak = m.G1
	if ak == 2 {
		goto p
	}
	e = d
	B = j
	C = j
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	l = j
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	f = B
	n = C
u:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(l == D) != 0 {
		goto v
	}
	b = f
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aU = m.G1
	if aU == 1 {
		goto o
	}
	O = N
	goto l
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = ap
	B = ar
	C = aq
	goto q
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	N = 0
	goto a
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aB
	n = aA
	goto u
v:
	m.StepsLeft = c - 1
	aD = Fn1440(m, f, n, 10, 20)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		K = f
		L = 0
		goto b
	}
	b = aD
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG&-253953 | 57344
	goto y
z:
	m.StepsLeft = c - 1
	Fn4765(m, b)
	a = m.M
	c = m.StepsLeft
	E = 1
	aI = m.G1
	if aI == E {
		K = b
		L = E
		goto b
	}
	goto A
B:
	F = e >> 31
	G = F ^ e - F
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&16384 != 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	I = o
	J = 1
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = J
	if e < 0 {
		goto E
	}
F:
	N = b
	goto a
C:
	H = o&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = H
	J = G
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = I & -8193
	goto F
n:
	m.StepsLeft = c
	return P
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, z, A, e, f, g int32
	var h, i, l, B, C, D, E, F, G, H, n, I, J, K, L, j int32
	var N, o, O, P, p, Q, R, S, T, U, V, W, d, X, Y, Z int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	j = l
f:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 24
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = v
	f = w
	g = x
	h = y
	i = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 24
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	L = Fn4895(m, K)
	a = m.M
	b = m.StepsLeft
	j = L
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn869(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	p = O
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn898(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827468, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109440)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827378, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109452)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn900(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827294, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109464)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn901(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827422, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109476)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827336, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109488)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn907(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var f, G, H, I, J, h, K, L, c, N, i, j, O, P, d, Q int32
	var k, l, R, n, S, o, T, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	e = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	f = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	c = e
i:
	N = m.G1
	i = 0
	if base.B2i32(N == i)|base.B2i32(f == i) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	d = c
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	o = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = p
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + r
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	J = Fn4896(m, I)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(J != 0)
	goto g
h:
	if h != 0 {
		d = e
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	c = L
	goto i
j:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827553, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = c
		q = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	l = 2
	m.StepsLeft = b - 1
	R = Fn961(m, d, k, k, l, l, 17109588)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		p = d
		q = n
		goto a
	}
	o = R
	goto o
p:
	m.StepsLeft = b
	return o
}
func Fn909(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, w, x, e, y, z, A, B, C, D, E int32
	var f, F, G, H, I, i, J, K, c, L, j, k, N, O, d, P int32
	var g, Q, l, R, n, S, o, p, T, U, V, W, X, q, Y, Z int32
	var aa, ab, ac int32
	h = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	e = l0
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	f = h
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	i = h
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	c = e
i:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(f == j) != 0 {
		goto j
	}
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	d = c
m:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	n = d
o:
	S = m.G1
	if S == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(V))) = X + q
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = o
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + q
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = E
	goto e
f:
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	I = Fn4896(m, H)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(I != 0)
	goto g
h:
	if i != 0 {
		d = e
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	c = K
	goto i
j:
	k = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16827507, k)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		o = c
		p = k
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = 0
	m.StepsLeft = b - 1
	Q = Fn961(m, d, g, g, g, 2, 17109612)
	a = m.M
	b = m.StepsLeft
	l = 1
	R = m.G1
	if R == l {
		o = d
		p = l
		goto a
	}
	n = Q
	goto o
p:
	m.StepsLeft = b
	return n
}
func Fn923(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, D, j, E, F, c, k, G, H, I, J, K int32
	var L, N, f, O, P, g, Q, l, R, S, T, U, V, n, W, X int32
	var d, h, Y, Z, aa, ab, ac, ad, ae, af, o, p, ag, ah, q, ai int32
	var aj, ak, al, am, an, ao, r, ap, aq, ar, s, as, e, at, t, au int32
	var u, av, v, aw, w, x, ax, ay, az, aA, aB, aC, y, aD, aE, aF int32
	i = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	k = i
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	f = i
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	g = k
h:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto i
	}
	e = c
j:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	v = e
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = E
	k = F
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto f
g:
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	g = P
	goto h
i:
	R = m.G1
	if R == 2 {
		goto n
	}
	d = c
	h = g
o:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto p
	}
	o = 0
q:
	if base.B2i32(Y == 0)|base.B2i32(o == 0) != 0 {
		goto r
	}
	q = d
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	e = s
	goto j
n:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = W
	h = X
	goto o
u:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	s = 0
	goto b
p:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
	goto q
r:
	p = 0
	m.StepsLeft = b - 1
	ag = Fn2963(m, d, h, p)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	q = ag
	goto s
t:
	s = q
	goto b
k:
	t = 0
	m.StepsLeft = b - 1
	au = Fn5050(m, e, 3313, t, t)
	a = m.M
	b = m.StepsLeft
	u = 1
	av = m.G1
	if av == u {
		w = e
		x = u
		goto a
	}
	v = au
	goto l
m:
	m.StepsLeft = b
	return v
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, j, d, g, h, x, y int32
	var z, A, B, C, D, k, E, F, G, e, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	d = l1
	g = l2
	h = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = j
	i = d
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = e
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = t
	d = u
	g = v
	h = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = F
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn986(m, e, i, g, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, w, f, b, j, x, y, z, A int32
	var B, C, D, k, E, F, g, l, G, h, d, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, S, i, T, U, V int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	b = l1
	j = l2
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = f
	d = j
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	o = b
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = u
	b = v
	j = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = c
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	h = G
	d = g
	goto f
g:
	m.StepsLeft = c - 1
	I = Fn1013(m, h, b)
	a = m.M
	c = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L - 1
	m.StepsLeft = c
	return o
}
func Fn1048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, B, C, D, E, k, F, G, d, f, H, I, J, K, L int32
	var N, O, g, P, l, Q, R, S, T, U, n, V, W, e, h, X int32
	var Y, Z, aa, ab, ac, ad, ae, o, af, ag, p, ah, ai, aj, ak, al int32
	var am, an, q, ao, ap, aq, r, ar, c, as, at, i, au, s, av, aw int32
	var t, ax, u, v, ay, w, x, y, az, aA, aB, aC, aD, aE, z, aF int32
	var aG, aH int32
	j = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	d = l0
	f = j
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	g = j
f:
	P = m.G1
	l = 0
	if base.B2i32(P == l)|base.B2i32(g == l) != 0 {
		goto g
	}
	c = d
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	i = f
j:
	au = m.G1
	s = 0
	if i&base.B2i32(au == s) == s {
		goto k
	}
	v = c
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = F
	f = G
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = w
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto f
g:
	Q = m.G1
	if Q == 2 {
		goto n
	}
	e = d
	h = 3425
o:
	X = m.G1
	Y = m.G1
	if Y == 2 {
		goto p
	}
	o = 0
q:
	if base.B2i32(X == 0)|base.B2i32(o == 0) != 0 {
		goto r
	}
	p = e
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = m.G1
	if ar == 1 {
		w = d
		x = f
		y = 0
		goto a
	}
	c = r
	goto h
n:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = V
	h = W
	goto o
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 8
	r = 0
	goto b
p:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = ae
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn4807(m, e, h, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto u
	}
	p = af
	goto s
t:
	r = p
	goto b
i:
	m.StepsLeft = b - 1
	at = Fn1042(m, c, 17213976)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(at == 0)
	goto j
k:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	u = c
w:
	v = u
	goto l
v:
	m.StepsLeft = b - 1
	aw = Fn5314(m, c)
	a = m.M
	b = m.StepsLeft
	t = 1
	ax = m.G1
	if ax == t {
		w = c
		x = i
		y = t
		goto a
	}
	u = aw
	goto w
m:
	m.StepsLeft = b
	return v
}
func Fn1074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn4807(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16845186, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn4807(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16845166, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1081(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aa, ab, ac, ad, ae, G, af, ag, w, x, ah, ai, aj, ak, al int32
	var am, an, ao, H, y, ap, aq, ar, as, at, l, au, av, aw, ax, e int32
	var c, d, I, ay, az, aA, aB, aC, aD, aE, f, aF, J, K, g, aG int32
	var z, h, aH, L, N, aI, aJ, i, aK, aL, j, k, aM, O, aN, P int32
	var aO, n, aP, o, aQ, Q, aR, aS, A, aT, R, S, B, T, aU, U int32
	var V, W, X, aV, aW, C, aX, aY, aZ, p, q, r, s, t, a0, a1 int32
	var a2, a3, a4, a5, u, a6, a7, a8, D, a9, v, ba, Y, bb, bc, E int32
	var bd, be, bf, bg, bh, bi, Z, bj, bk, bl int32
	F = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	w = l0
	x = F
e:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto f
	}
	H = F
g:
	if base.B2i32(ah == 0)|base.B2i32(H == 0) != 0 {
		goto h
	}
	v = x
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = af
	x = ag
	goto e
k:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto g
h:
	y = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = w
	c = 12
	d = 17110272
	I = y
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	f = y
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	K = y
	g = I
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	h = g
s:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	i = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = i
	k = h
c:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aP = m.G1
	if aP != 0 {
		goto y
	}
	o = n + 16
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	A = c
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
D:
	R = o
	S = A
	B = n
	T = k
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	U = R
	V = S
	W = B
	X = T
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	C = U
I:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		goto k
	}
	v = D
	goto i
l:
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
	e = au
	c = av
	d = aw
	I = ax
	goto m
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	D = 0
	goto b
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(d+32)))
	K = base.B2i32(J&2 == 0)
	g = J
	goto q
r:
	if K != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		U = e
		V = c
		W = d
		X = g
		goto G
	}
	z = c + 16
	if 320 < uint32(z) {
		j = d
		k = z
		goto c
	}
	h = z
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, 2, N, d, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		p = e
		q = c
		r = d
		s = h
		t = N
		goto a
	}
	i = aI
	goto u
v:
	aL = base.B2i32(c == 0)
	if c == 0 {
		R = aL
		S = c
		B = i
		T = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	D = i
	goto b
w:
	O = 0
	m.StepsLeft = b - 1
	aN = Fn1446(m, e, O, O, j, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aO = m.G1
	if aO == P {
		p = e
		q = c
		r = j
		s = k
		t = P
		goto a
	}
	n = aN
	goto x
y:
	o = e
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	aR = Fn1441(m, Q, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Q {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	A = aR
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto D
F:
	D = B
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aW
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = C
		q = V
		r = W
		s = X
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = v + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bb&2 == 0 {
		goto M
	}
	E = Y
N:
	*(*int64)(unsafe.Add(a, uint32(E))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 2
	m.StepsLeft = b
	return v
M:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = bc
	goto N
}
func Fn1091(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, e, E, F, f, G, k, H, I, d, J, K, g, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, p, V, W, X int32
	h = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = h
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	e = h
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	g = d
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	f = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn4807(m, c, f, 10)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	if d == 10 {
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		g = K
		goto k
	}
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16845211, 0)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = g
		o = l
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, o, p, q, r, f, s, t, u, c, d, j, v, w, x int32
	var y, z, A, B, k, C, D, e, g, E, l, F, G, H, I, J int32
	var K, L, N, h, O, P, Q int32
	i = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	c = l0
	d = l1
	j = i
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	k = i
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	g = j
f:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	G = m.G1
	if G == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = s
	d = t
	j = u
	goto b
k:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 12
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto d
e:
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	g = e
	goto f
g:
	m.StepsLeft = b - 1
	Fn1135(m, c, d, 2)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto k
	}
	goto h
i:
	m.G0 = g + 16
	goto j
}
func Fn1168(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, v, T, U, w, x, V, W, X, Y, Z int32
	var aa, ab, y, ac, ad, z, ae, af, ag, d, h, ah, ai, aj, A, i int32
	var ak, al, am, an, ao, e, ap, aq, ar, as, at, j, f, B, C, D int32
	var au, av, aw, ax, ay, az, aA, n, aB, aC, E, aD, aE, c, o, aF int32
	var aG, aH, k, p, aI, F, G, aJ, aK, q, aL, aM, aN, r, s, t int32
	var aO, u, aP, aQ, aR, H, I, J, K, aS, aT, aU, aV, aW, aX, g int32
	var aY, aZ, a0, a1, L, a2, a3, a4, a5, a6, a7, a8, N, a9, ba, bb int32
	_ = aP
	l = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	w = l
	x = l
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	y = l
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	d = w
	h = x
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
k:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(y == A) != 0 {
		goto l
	}
m:
	L = h
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = U
	x = T
	goto e
p:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto g
h:
	ad = m.G0
	z = ad - 16
	m.G0 = z
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+48)))
	d = z
	h = ag
	goto i
j:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = l0
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	L = ai
	goto n
l:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto q
	}
	j = 16843709
	f = d
	B = i
	C = i
	D = i
r:
	au = m.G1
	if au == 2 {
		goto s
	}
	n = i
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	c = B
	o = C
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	k = o
	p = D
x:
	aI = m.G1
	F = 0
	if base.B2i32(aI == F)|base.B2i32(n == F) != 0 {
		goto y
	}
	q = f
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	r = j
	s = q
	t = k
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
a:
	aR = m.G1
	if aR == 0 {
		goto D
	}
b:
	a1 = m.G1
	if a1 == 1 {
		goto p
	}
	goto m
q:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = ap
	f = at
	B = aq
	C = ar
	D = as
	goto r
c:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	goto b
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	n = aA
	goto t
u:
	aC = m.G0
	E = aC - 16
	m.G0 = E
	m.StepsLeft = b - 1
	aD = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	c = E
	o = base.B2i32(aE&-3 == 0)
	goto v
w:
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	aG = Fn5106(m, c+8)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = aG
	p = aH
	goto x
y:
	G = 0
	m.StepsLeft = b - 1
	aJ = Fn1023(m, G, k, p, j, f)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		H = j
		I = f
		J = k
		K = G
		goto c
	}
	q = aJ
	goto z
A:
	aM = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aN = *(*int32)(unsafe.Add(a, _consts[22]))
	r = aM
	s = aN
	t = c + 12
	goto B
C:
	u = 1
	m.StepsLeft = b - 1
	aP = Fn5004(m, r, s, u, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == u {
		H = r
		I = s
		J = t
		K = u
		goto c
	}
	goto a
D:
	m.G0 = c + 16
	goto b
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return L
}
func Fn1181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, d, c, u, v, w, x, y int32
	var z, A, e, B, h, C, D, E, i, F, G, H, j, I, J, k int32
	var K, L, N, O, P, Q, l, R, S, T int32
	f = 0
	n = m.G1
	if n == 2 {
		goto c
	}
	d = l0
	c = l1
d:
	u = m.G1
	if u == 2 {
		goto e
	}
	e = f
f:
	B = m.G1
	if B != 0 {
		goto g
	}
	h = base.B2i32(c == 0)
h:
	C = m.G1
	if C == 0 {
		goto i
	}
j:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(e == i) != 0 {
		goto k
	}
l:
	G = m.G1
	if G == 0 {
		goto m
	}
n:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	J = m.G1
	if J == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = s
	c = t
	goto d
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
e:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto f
g:
	h = f
	goto h
i:
	if h != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&30 == 2 {
		goto n
	}
b:
	goto j
k:
	m.StepsLeft = b - 1
	Fn1019(m, c, 2)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn472(m, c, d)
	a = m.M
	b = m.StepsLeft
	j = 1
	I = m.G1
	if I == j {
		k = j
		goto a
	}
	goto p
q:
	m.StepsLeft = b
	return d
}
func Fn1183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, d, c, u, v, w, x, y int32
	var z, A, e, B, h, C, D, E, i, F, G, H, j, I, J, k int32
	var K, L, N, O, P, Q, l, R, S, T int32
	f = 0
	n = m.G1
	if n == 2 {
		goto c
	}
	d = l0
	c = l1
d:
	u = m.G1
	if u == 2 {
		goto e
	}
	e = f
f:
	B = m.G1
	if B != 0 {
		goto g
	}
	h = base.B2i32(c == 0)
h:
	C = m.G1
	if C == 0 {
		goto i
	}
j:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(e == i) != 0 {
		goto k
	}
l:
	G = m.G1
	if G == 0 {
		goto m
	}
n:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	J = m.G1
	if J == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = s
	c = t
	goto d
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
e:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto f
g:
	h = f
	goto h
i:
	if h != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&30 == 2 {
		goto n
	}
b:
	goto j
k:
	m.StepsLeft = b - 1
	Fn1019(m, c, 2)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn474(m, c, d)
	a = m.M
	b = m.StepsLeft
	j = 1
	I = m.G1
	if I == j {
		k = j
		goto a
	}
	goto p
q:
	m.StepsLeft = b
	return d
}
func Fn1209(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aa, ab, ac, ad, ae, G, af, ag, w, x, ah, ai, aj, ak, al int32
	var am, an, ao, H, y, ap, aq, ar, as, at, l, au, av, aw, ax, e int32
	var c, d, I, ay, az, aA, aB, aC, aD, aE, f, aF, J, K, g, aG int32
	var z, h, aH, L, N, aI, aJ, i, aK, aL, j, k, aM, O, aN, P int32
	var aO, n, aP, o, aQ, Q, aR, aS, A, aT, R, S, B, T, aU, U int32
	var V, W, X, aV, aW, C, aX, aY, aZ, p, q, r, s, t, a0, a1 int32
	var a2, a3, a4, a5, u, a6, a7, a8, D, a9, v, ba, Y, bb, bc, E int32
	var bd, be, bf, bg, bh, bi, Z, bj, bk, bl int32
	F = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	w = l0
	x = F
e:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto f
	}
	H = F
g:
	if base.B2i32(ah == 0)|base.B2i32(H == 0) != 0 {
		goto h
	}
	v = x
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = af
	x = ag
	goto e
k:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto g
h:
	y = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = w
	c = 12
	d = 17110624
	I = y
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	f = y
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	K = y
	g = I
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	h = g
s:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	i = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = i
	k = h
c:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aP = m.G1
	if aP != 0 {
		goto y
	}
	o = n + 16
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	A = c
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
D:
	R = o
	S = A
	B = n
	T = k
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	U = R
	V = S
	W = B
	X = T
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	C = U
I:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		goto k
	}
	v = D
	goto i
l:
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
	e = au
	c = av
	d = aw
	I = ax
	goto m
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	D = 0
	goto b
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(d+32)))
	K = base.B2i32(J&2 == 0)
	g = J
	goto q
r:
	if K != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		U = e
		V = c
		W = d
		X = g
		goto G
	}
	z = c + 16
	if 320 < uint32(z) {
		j = d
		k = z
		goto c
	}
	h = z
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, 2, N, d, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		p = e
		q = c
		r = d
		s = h
		t = N
		goto a
	}
	i = aI
	goto u
v:
	aL = base.B2i32(c == 0)
	if c == 0 {
		R = aL
		S = c
		B = i
		T = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	D = i
	goto b
w:
	O = 0
	m.StepsLeft = b - 1
	aN = Fn1446(m, e, O, O, j, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aO = m.G1
	if aO == P {
		p = e
		q = c
		r = j
		s = k
		t = P
		goto a
	}
	n = aN
	goto x
y:
	o = e
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	aR = Fn1441(m, Q, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Q {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	A = aR
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto D
F:
	D = B
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aW
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = C
		q = V
		r = W
		s = X
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = v + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bb&2 == 0 {
		goto M
	}
	E = Y
N:
	*(*int64)(unsafe.Add(a, uint32(E))) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 0
	m.StepsLeft = b
	return v
M:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = bc
	goto N
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, ah, ai, l, aj, ak, al, am, z, A, B, n, an, ao int32
	var ap, aq, ar, as, at, C, au, J, D, av, aw, ax, ay, az, o, aA int32
	var aB, aC, aD, e, c, d, K, aE, aF, aG, aH, aI, aJ, aK, f, aL int32
	var L, N, g, aM, E, h, aN, O, P, aO, aP, i, aQ, aR, j, k int32
	var aS, Q, aT, R, aU, p, aV, q, aW, S, aX, aY, F, aZ, T, U int32
	var G, V, a0, W, X, Y, Z, a1, a2, H, a3, a4, a5, r, s, t int32
	var u, v, a6, a7, a8, a9, ba, bb, w, bc, bd, be, I, bf, x, bg int32
	var bh, aa, bi, ab, bj, ac, ad, bk, bl, bm, bn, bo, bp, y, bq, br int32
	var bs int32
	ae = m.G1
	if ae == 2 {
		goto e
	}
	z = l0
	A = l1
	B = l2
	n = l3
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	C = 0
h:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(C == J) != 0 {
		goto i
	}
	x = z
j:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(C == 1) != 0 {
		goto k
	}
	ab = x
l:
	bj = m.G1
	if bj == 0 {
		goto m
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
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	z = aj
	A = ak
	B = al
	n = am
	goto f
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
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
	C = at
	goto h
i:
	D = 0
	av = m.G1
	if av == 2 {
		goto n
	}
	e = A
	c = 12
	d = 17110624
	K = D
o:
	aE = m.G1
	if aE == 2 {
		goto p
	}
	f = D
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	N = D
	g = K
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	h = g
u:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(f == O) != 0 {
		goto v
	}
	i = d
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	j = i
	k = h
d:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	p = j
z:
	aV = m.G1
	if aV != 0 {
		goto A
	}
	q = p + 16
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	F = c
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
F:
	T = q
	U = F
	G = p
	V = k
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	W = T
	X = U
	Y = G
	Z = V
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	H = W
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bf = m.G1
	if bf == 1 {
		ac = z
		ad = 0
		goto c
	}
	x = I
	goto j
n:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = aA
	c = aB
	d = aC
	K = aD
	goto o
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = v
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	I = 0
	goto b
p:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto q
r:
	L = *(*int32)(unsafe.Add(a, uint32(d+32)))
	N = base.B2i32(L&2 == 0)
	g = L
	goto s
t:
	if N != 0 {
		j = d
		k = g
		goto d
	}
	if g&1 == 0 {
		W = e
		X = c
		Y = d
		Z = g
		goto I
	}
	E = c + 16
	if 320 < uint32(E) {
		j = d
		k = E
		goto d
	}
	h = E
	goto u
v:
	P = 0
	m.StepsLeft = b - 1
	aO = Fn1446(m, e, 2, P, d, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		r = e
		s = c
		t = d
		u = h
		v = P
		goto a
	}
	i = aO
	goto w
x:
	aR = base.B2i32(c == 0)
	if c == 0 {
		T = aR
		U = c
		G = i
		V = h
		goto G
	}
	base.MemoryFill(m, i+16, int32(0), c)
	I = i
	goto b
y:
	Q = 0
	m.StepsLeft = b - 1
	aT = Fn1446(m, e, Q, Q, j, 20)
	a = m.M
	b = m.StepsLeft
	R = 1
	aU = m.G1
	if aU == R {
		r = e
		s = c
		t = j
		u = k
		v = R
		goto a
	}
	p = aT
	goto z
A:
	q = e
	goto B
C:
	S = 1
	m.StepsLeft = b - 1
	aX = Fn1441(m, S, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == S {
		r = q
		s = c
		t = p
		u = k
		v = 2
		goto a
	}
	F = aX
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	goto F
H:
	I = G
	goto b
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
	H = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		r = H
		s = X
		t = Y
		u = Z
		v = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	bh = Fn1250(m, n, x, B, n)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bi = m.G1
	if bi == aa {
		ac = x
		ad = aa
		goto c
	}
	ab = bh
	goto l
m:
	m.StepsLeft = b
	return ab
}
func Fn1257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, z, c, k, l, n, A int32
	var B, C, D, E, F, G, o, H, I, J, K, L, f, h, i, j int32
	var N, p, O, P, q, Q, R, S, T, U, V, W, g, X, Y, Z int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	o = d
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	f = c
	h = k
	i = l
	j = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = f
h:
	Q = m.G1
	if Q == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = w
	k = z
	l = x
	n = y
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = L
	h = K
	i = I
	j = J
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn5919(m, i, j, h, f)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	q = O
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, d, e, g, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, f, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	e = l1
	g = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = e
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	e = v
	g = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn1248(m, d, g, i, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o ^ 1
}
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, e, s, t, u, f, c, j, v, w, x, y int32
	var z, A, B, k, C, D, g, h, d, E, l, F, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	_ = F
	n = m.G1
	if n == 2 {
		goto a
	}
	f = l0
	c = l1
	j = l2
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	k = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	h = f
	d = j
f:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = s
	c = t
	j = u
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto d
e:
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	h = g + 12
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn1160(m, 792, c, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn1267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, y, c, k, l, n, z int32
	var A, B, C, D, E, F, o, G, H, I, J, K, g, h, i, j int32
	var L, p, N, O, P, Q, R, S, T, U, f, V, W, X int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = c
	h = k
	i = l
	j = n
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(o == p) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = v
	k = y
	l = w
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	g = K
	h = J
	i = H
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, i, j, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 2
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, L, N, O, P, f, Q, R, S, T, c, k, l, u, U int32
	var V, W, X, Y, Z, aa, n, ab, ac, g, ad, h, ae, v, i, af int32
	var o, d, w, x, y, z, p, A, B, C, q, D, E, ag, e, F int32
	var r, ah, G, ai, aj, s, ak, al, H, am, I, J, an, ao, ap, aq int32
	var ar, as, j, at, au, av int32
	_ = al
	t = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	u = t
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	n = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	r = u
j:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	s = c
l:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Q
	k = T
	l = R
	u = S
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = aa
	goto h
i:
	if c&3 == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 0 {
		goto n
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ad == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		e = i
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		e = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto o
	}
	C = z
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag != 0 {
		C = E
		q = q + D
		goto p
	}
	e = E
b:
	F = e - c
q:
	r = F
	goto j
n:
	F = 0
	goto q
k:
	m.StepsLeft = b - 1
	ai = Fn4022(m, c, r, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = c
		J = 0
		goto d
	}
	s = ai
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn183(m, k, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	am = m.G1
	if am == H {
		I = s
		J = H
		goto d
	}
	goto c
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 16384 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, f, x, y, z, j, d, k, A, B, C int32
	var D, E, F, G, l, H, I, n, c, e, J, o, K, L, p, N int32
	var q, r, g, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	j = l0
	d = l1
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	e = k
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	p = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
	d = y
	k = z
	goto c
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto e
f:
	I = m.G0
	n = I - 144
	m.G0 = n
	c = n
	e = 2
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	p = K
	goto i
j:
	if p < 0 {
		g = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&4 == 0 {
		g = e
		goto a
	}
	r = 1
	g = q<<(uint(r)%32)&1022 | r
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return g
}
func Fn1311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, f, x, y, z, j, d, k, A, B, C int32
	var D, E, F, G, l, H, I, n, c, e, J, o, K, L, p, N int32
	var q, r, g, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	j = l0
	d = l1
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	l = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	e = k
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	p = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
	d = y
	k = z
	goto c
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto e
f:
	I = m.G0
	n = I - 144
	m.G0 = n
	c = n
	e = 2
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	p = K
	goto i
j:
	if p < 0 {
		g = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q&2 == 0 {
		g = e
		goto a
	}
	r = 1
	g = q<<(uint(r)%32)&1022 | r
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return g
}
func Fn1314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 32768 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, e, w, x, y, i, d, j, z, A, B int32
	var C, D, E, F, k, G, H, l, c, f, I, n, J, K, o, L int32
	var N, p, q, O, P, Q, R, S, T, g, U, V, W int32
	h = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	i = l0
	d = l1
	j = h
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	k = h
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	c = i
	f = j
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = w
	d = x
	j = y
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	H = m.G0
	l = H - 144
	m.G0 = l
	c = l
	f = 0
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	if 0 <= o {
		goto k
	}
	q = f
l:
	m.G0 = c + 144
	m.StepsLeft = b
	return q
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N != 0 {
		goto m
	}
	p = 6
n:
	q = p
	goto l
m:
	p = 0
	goto n
}
func Fn1320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 4096 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1322(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 49152 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 24576 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, f, d, w, x, y, z, A, B int32
	var C, g, D, E, h, c, F, i, G, H, j, I, J, k, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	d = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	g = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = f
f:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto g
	}
	j = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = u
	d = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto d
e:
	E = m.G0
	h = E - 144
	m.G0 = h
	c = h
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn1282(m, d, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	j = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	if J&61440 == 8192 {
		goto k
	}
	k = 0
l:
	l = 0
	if l <= j {
		goto m
	}
	n = l
n:
	m.StepsLeft = b
	return n
k:
	k = 6
	goto l
m:
	n = k
	goto n
}
func Fn1362(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, Q, R, S, T, s, U, g, V, W, X, Y, Z, aa, ab, i int32
	var ac, t, ad, ae, u, v, j, af, k, ag, ah, ai, aj, ak, l, al int32
	var am, w, x, an, ao, ap, aq, ar, as, at, n, au, y, av, aw, h int32
	var o, ax, z, ay, az, b, aA, aB, aC, A, aD, aE, B, C, D, aF int32
	var E, aG, F, G, aH, aI, aJ, aK, aL, aM, p, aN, aO, aP, q, H int32
	var aQ, I, aR, J, K, aS, aT, aU, aV, aW, aX, L, aY, aZ, a0 int32
	var a1, r, a2, f, a3, d, N, e, O int64
	P = m.G1
	if P == 2 {
		goto d
	}
	g = l0
	r = 0
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	i = 0
g:
	ac = m.G1
	t = 0
	if base.B2i32(ac == t)|base.B2i32(i == t) != 0 {
		goto h
	}
	f = r
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	j = g
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	I = j
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = *(*int64)(unsafe.Add(a, uint32(s)+4))
	g = U
	r = a1
	goto e
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = O
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	m.StepsLeft = c
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = ab
	goto g
h:
	m.StepsLeft = c - 1
	a2 = Fn1285(m, g)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		J = g
		O = r
		K = 0
		goto b
	}
	f = a2
	goto i
j:
	u = base.B2i32(2147483647 < uint64(f+1073741824))
	if u != 0 {
		j = u
		goto k
	}
	v = 1
	m.StepsLeft = c
	return base.I32_wrap_i64(f)<<(uint(v)%32) | v
l:
	k = 0
	ag = m.G1
	if ag == 2 {
		goto o
	}
	d = f
	w = k
	x = k
p:
	an = m.G1
	if an == 2 {
		goto q
	}
	n = k
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	h = w
	o = x
t:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(n == z) != 0 {
		goto u
	}
	b = h
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
x:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = 1
	aQ = m.G1
	if aQ == H {
		J = j
		O = f
		K = H
		goto b
	}
	I = q
	goto m
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = a3
	w = am
	x = al
	goto p
c:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = G
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	q = 0
	goto a
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	n = at
	goto r
s:
	if !(uint64(d+1073741824) <= 2147483647) {
		av = *(*int32)(unsafe.Add(a, _consts[13]))
		aw = *(*int32)(unsafe.Add(a, _consts[4]))
		h = aw
		o = av
		goto t
	}
	y = 1
	q = base.I32_wrap_i64(d)<<(uint(y)%32) | y
	goto a
u:
	m.StepsLeft = c - 1
	ay = Fn1440(m, h, o, 10, 20)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = h
		G = 0
		goto c
	}
	b = ay
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB&-253953 | 90112
	goto x
y:
	m.StepsLeft = c - 1
	Fn4765(m, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	aD = m.G1
	if aD == A {
		F = b
		G = A
		goto c
	}
	goto z
A:
	N = d >> 63
	e = N ^ d - N
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&16384 != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = e
	if 4294967296 <= uint64(e) {
		goto C
	}
	E = base.B2i32(base.I32_wrap_i64(e) != 0)
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = E
E:
	if d < 0 {
		goto F
	}
G:
	q = b
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto H
	}
	C = 0
I:
	if 4294967296 <= uint64(e) {
		goto J
	}
	D = C
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = B&-229377 | D
	goto E
H:
	C = 32768
	goto I
J:
	D = 65536
	goto K
C:
	E = 2
	goto D
F:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG & -8193
	goto G
n:
	m.StepsLeft = c
	return I
}
func Fn1398(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, d int32
	var B, h, C, D, e, E, F, f, G, H, g, I, i, J, K, L int32
	var j, k, N, O, P, Q, R, l, S, T, U, V, W int32
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	d = 0
e:
	B = m.G1
	h = 0
	if base.B2i32(B == h)|base.B2i32(d == h) != 0 {
		goto f
	}
	e = c
g:
	E = m.G1
	if E == 0 {
		goto h
	}
	f = e
i:
	G = m.G1
	if G == 0 {
		goto j
	}
	g = f
k:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	K = m.G1
	if K == 0 {
		goto n
	}
o:
	L = m.G1
	if L == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + l
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + l
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = A
	goto e
f:
	m.StepsLeft = b - 1
	C = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		j = c
		k = 0
		goto a
	}
	e = C
	goto g
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+144))))
	f = F
	goto i
j:
	if f != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	g = H
	goto k
l:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	i = 1
	J = m.G1
	if J == i {
		j = g
		k = i
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return 0
}
func Fn1514(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 955
	i = 956
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn3958(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16818357, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1517(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 957
	i = 958
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn3958(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16818357, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1527(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, k, d, l, n, e, o, p, h, f, g, q, r, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if c == 0 {
	} else {
		if c&3 != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if j&31 != 30 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(c+8)))
				*(*int32)(unsafe.Add(a, uint32(l0+40))) = k
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d == 0 {
	} else {
		if d&3 != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if l&31 != 30 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(d+8)))
				*(*int32)(unsafe.Add(a, uint32(l0+52))) = n
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if e == 0 {
	} else {
		if e&3 != 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if o&31 != 30 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(e+8)))
				*(*int32)(unsafe.Add(a, uint32(l0+44))) = p
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if h != 0 {
		f = h
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if g == 0 {
			} else {
				if g&3 != 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(g)))
					if q&31 != 30 {
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(g+8)))
						*(*int32)(unsafe.Add(a, uint32(f))) = r
					}
				}
			}
			i = *(*int32)(unsafe.Add(a, uint32(f+4)))
			if i != 0 {
				f = i
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, d, v, w, x, i, j, k, y, z, A int32
	var B, C, D, E, l, F, G, n, o, H, c, e, f, I, p, J int32
	var K, L, N, O, P, Q, R, S, T, g, U, V, W int32
	h = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	i = l0
	j = l1
	k = h
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = h
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	c = i
	e = j
	f = k
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(l == p) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = v
	j = w
	k = x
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[24]))
	n = *(*int32)(unsafe.Add(a, uint32(G+552)))
	o = n + 12
	H = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	c = o
	e = n
	f = H
	goto f
g:
	m.StepsLeft = b - 1
	Fn1511(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	N = L | 8
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(N)
	m.StepsLeft = b
	return f << 28 >> 31 & 6
}
func Fn1568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, f, v, g, w, x, y, z, A, B, C, h int32
	var D, E, i, j, k, c, F, l, G, H, n, I, J, K, L, N int32
	var O, P, o, Q, R, S int32
	var T, p, U, V, d, e int64
	q = m.G1
	if q == 2 {
		goto a
	}
	g = l0
	p = 0
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	h = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = g
	e = p
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(h == l) != 0 {
		goto g
	}
	n = c
h:
	I = m.G1
	if I == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int64)(unsafe.Add(a, uint32(f)+4))
	g = v
	p = T
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	h = C
	goto d
e:
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	i = *(*int32)(unsafe.Add(a, uint32(E+552)))
	U = *(*int64)(unsafe.Add(a, uint32(i+568)))
	V = *(*int64)(unsafe.Add(a, uint32(i+544)))
	d = U + V
	j = base.B2i32(1073741823 < uint64(d))
	if j != 0 {
		c = j
		e = d
		goto f
	}
	k = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(d)<<(uint(k)%32) | k
g:
	m.StepsLeft = b - 1
	G = Fn378(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn1587(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, H, I, J, K, L, o, N, O, b, c, P, Q, R, S, T int32
	var U, V, p, W, q, X, Y, Z, r, s, aa, ab, ac, ad, ae, af int32
	var ag, t, ah, ai, aj, ak, al, am, an, u, ao, e, g, i, v, ap int32
	var w, x, aq, y, ar, z, j, as, A, B, at, C, f, k, au, D int32
	var av, aw, ax, ay, az, aA, aB, E, aC, aD, aE, aF, aG, F, aH, l int32
	var aI, h, aJ, aK, aL, aM, aN, aO, aP, G, aQ, aR, aS int32
	n = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	b = l0
	c = l1
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	p = n
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	q = base.B2i32(b == 0)
i:
	X = m.G1
	if X == 0 {
		goto j
	}
k:
	Z = m.G1
	r = 0
	if base.B2i32(Z == r)|base.B2i32(p == r) != 0 {
		goto l
	}
	l = b
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	h = l
b:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = N
	c = O
	goto e
p:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	m.StepsLeft = d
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
	q = n
	goto i
j:
	if q != 0 {
		h = b
		goto b
	}
	if b&3 != 0 {
		h = b
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y&31 != 10 {
		h = b
		goto b
	}
	goto k
l:
	s = 0
	aa = m.G1
	if aa == 2 {
		goto q
	}
	t = s
r:
	ah = m.G1
	if ah == 2 {
		goto s
	}
	u = s
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	k = t
v:
	au = m.G1
	D = 0
	if base.B2i32(au == D)|base.B2i32(u == D) != 0 {
		goto w
	}
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = m.G1
	if aH == 1 {
		goto p
	}
	l = F
	goto m
q:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto r
z:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + E
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = k
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + E
	F = 0
	goto c
s:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	u = an
	goto t
u:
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
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if (g^i)&8192 != 0 {
		f = e
		goto a
	}
	v = i & 16384
	if v == 0 {
		goto A
	}
	w = int32(uint32(i)>>15) & 7
B:
	x = g & 16384
	if x == 0 {
		goto C
	}
	y = int32(uint32(g)>>15) & 7
D:
	if w != y {
		f = e
		goto a
	}
	if v != 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	z = ar
F:
	if x != 0 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741824 <= uint32(j) {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = j
	B = as
I:
	m.StepsLeft = d - 1
	at = Fn5854(m, z, B, A<<2)
	a = m.M
	d = m.StepsLeft
	if at != 0 {
		goto J
	}
	C = 6
K:
	f = C
a:
	F = f
	goto c
H:
	k = j
	goto v
A:
	ap = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = ap
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = aq
	goto D
E:
	z = b + 8
	goto F
G:
	A = int32(uint32(g)>>15) & 7
	B = c + 8
	goto I
J:
	C = 0
	goto K
w:
	m.StepsLeft = d - 1
	Fn1543(m, 4, k)
	a = m.M
	d = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto z
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = d
	return base.B2i32(l == 0)
o:
	m.StepsLeft = d
	return base.B2i32(h != c)
}
func Fn1660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, H, I, c, J, K, L, N, O, P, Q int32
	var f, R, S, k, T, U, V, W, l, X, Y, g, Z, e, aa, n int32
	var ab, ac, ad, ae, af, o, ag, ah, d, p, ai, aj, ak, al, am, an int32
	var ao, q, ap, aq, h, ar, as, i, at, r, s, au, av, t, u, aw int32
	var ax, ay, az, aA, aB, aC, v, aD, aE, aF, w, x, aG, y, aH, z int32
	var A, aI, aJ, aK, aL, aM, B, aN, aO, aP, aQ, aR int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	c = l0
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	f = j
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	k = j
i:
	T = m.G1
	if T == 0 {
		goto j
	}
k:
	W = m.G1
	l = 0
	if base.B2i32(W == l)|base.B2i32(f == l) != 0 {
		goto l
	}
	g = c
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	e = g
a:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	y = e
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	c = I
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = A
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + B
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + B
	m.StepsLeft = b
	return 0
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Q
	goto g
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k = S & 4
	goto i
j:
	if k != 0 {
		e = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if U != V {
		e = c
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	X = Fn3979(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = c
		A = 0
		goto b
	}
	g = X
	goto m
n:
	m.StepsLeft = b
	return g
o:
	n = 0
	ab = m.G1
	if ab == 2 {
		goto r
	}
	d = e
	p = n
s:
	ai = m.G1
	if ai == 2 {
		goto t
	}
	q = n
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	h = p
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	i = h
y:
	at = m.G1
	r = 0
	if base.B2i32(at == r)|base.B2i32(q == r) != 0 {
		goto z
	}
	t = d
A:
	u = t
B:
	aw = m.G1
	if aw == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 1
	aG = m.G1
	if aG == x {
		z = e
		A = x
		goto b
	}
	y = w
	goto p
r:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ag
	p = ah
	goto s
D:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	w = 0
	goto c
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ao
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	h = base.B2i32(aq&51200 == 2048)
	goto w
x:
	if h != 0 {
		u = d
		goto B
	}
	m.StepsLeft = b - 1
	as = Fn2806(m, d)
	a = m.M
	b = m.StepsLeft
	i = as
	goto y
z:
	s = 1
	m.StepsLeft = b - 1
	au = Fn3985(m, i, d, s)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == s {
		goto D
	}
	t = au
	goto A
C:
	w = u
	goto c
q:
	m.StepsLeft = b
	return y
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, d, v, w, x, y, f, g, c, k, z int32
	var A, B, C, D, E, F, l, G, n, H, o, h, i, I, p, J int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = g
	i = k
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(l == p) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = v
	g = w
	c = x
	k = y
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 33554431 < uint32(H) {
		goto k
	}
	o = 1025
l:
	h = n
	i = o
	goto f
k:
	o = 1024
	goto l
g:
	m.StepsLeft = b - 1
	Fn1664(m, h, f, i, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn1696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, C, D, E, F, j, G, H, c, k, I, J, K, L, N int32
	var O, P, g, Q, l, R, n, d, S, o, p, T, U, V, W, X int32
	var q, Y, Z, e, r, aa, ab, ac, ad, ae, af, ag, s, ah, ai, h int32
	var aj, t, ak, al, u, am, an, ao, ap, aq, ar, as, v, at, au, av int32
	var w, aw, f, ax, x, ay, az, y, z, aA, aB, aC, aD, aE, aF, A int32
	var aG, aH, aI int32
	i = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	k = i
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	g = i
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	d = k
h:
	S = m.G1
	o = 0
	if base.B2i32(S == o)|base.B2i32(g == o) != 0 {
		goto i
	}
	f = d
j:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = G
	k = H
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = z
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	g = P
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&32768 == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = R
o:
	d = n
	goto h
n:
	n = int32(uint32(l)>>16) & 15
	goto o
i:
	p = 0
	T = m.G1
	if T == 2 {
		goto p
	}
	e = d
	r = p
q:
	aa = m.G1
	if aa == 2 {
		goto r
	}
	s = p
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	h = r
u:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(s == t) != 0 {
		goto v
	}
	u = e
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = m.G1
	if aw == 1 {
		y = d
		z = 0
		goto a
	}
	f = w
	goto j
p:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = Y
	r = Z
	goto q
y:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	w = 0
	goto b
r:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	h = ai
	goto u
v:
	m.StepsLeft = b - 1
	ak = Fn169(m, h, e)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto y
	}
	u = ak
	goto w
x:
	w = u
	goto b
k:
	m.StepsLeft = b - 1
	Fn1626(m, c, 1133, f)
	a = m.M
	b = m.StepsLeft
	x = 1
	ay = m.G1
	if ay == x {
		y = f
		z = x
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return f
}
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1138, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn1728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1154, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn1732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1156, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, h, u, v, i, c, w, x, y, z, A, B int32
	var C, j, D, d, E, k, e, f, g, F, l, G, H, n, I, J int32
	var K, L, N, O, P, o, Q, R, S int32
	p = m.G1
	if p == 2 {
		goto b
	}
	i = l0
	c = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	j = 0
e:
	D = m.G1
	if D != 0 {
		goto f
	}
	d = base.B2i32(c == 0)
g:
	E = m.G1
	if E == 0 {
		goto h
	}
	g = d
i:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(j == l) != 0 {
		goto j
	}
k:
	H = m.G1
	if H == 0 {
		goto l
	}
	n = g
m:
	I = m.G1
	if I == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = u
	c = v
	goto c
o:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto e
f:
	d = i
	goto g
h:
	if d != 0 {
		f = d
		goto a
	}
	k = c & 3
	if k != 0 {
		f = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&31 == 8 {
		n = e
		goto m
	}
	f = e
a:
	g = f
	goto i
j:
	m.StepsLeft = b - 1
	Fn1019(m, c, 8)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto o
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return n << 18 >> 31 & 6
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, R, S, T, U, i, V, W, X, Y, q, j, k, x, Z int32
	var aa, ab, ac, ad, ae, af, y, ag, ah, r, ai, z, l, aj, ak, al int32
	var am, an, c, ao, ap, aq, ar, as, d, e, A, B, C, at, au, av int32
	var aw, ax, ay, az, s, aA, aB, D, n, o, f, aC, E, aD, F, aE int32
	var aF, g, aG, t, aH, aI, u, aJ, aK, G, v, aL, H, I, J, aM int32
	var K, L, N, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV, O, aW, P int32
	var aX, aY, aZ, a0, a1, a2, a3, p, a4, a5, a6 int32
	w = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	q = l0
	j = l1
	k = l2
	x = w
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	y = w
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	r = x
h:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(y == z) != 0 {
		goto i
	}
	P = j
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = V
	j = W
	k = X
	x = Y
	goto d
l:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = af
	goto f
g:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	r = ah
	goto h
i:
	l = 0
	aj = m.G1
	if aj == 2 {
		goto m
	}
	d = j
	e = r
	A = l
	B = l
	C = l
n:
	at = m.G1
	if at == 2 {
		goto o
	}
	s = l
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	n = A
	o = B
	f = C
r:
	aC = m.G1
	if o != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
	J = n
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aW = m.G1
	if aW == 1 {
		goto l
	}
	P = O
	goto j
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ao
	e = as
	A = ap
	B = aq
	C = ar
	goto n
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = N
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	O = 0
	goto a
o:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = az
	goto p
q:
	aB = m.G0
	D = aB - 16
	m.G0 = D
	n = 6
	o = base.B2i32(d == e)
	f = D
	goto r
s:
	E = aC
	goto t
u:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(s == F) != 0 {
		goto x
	}
	g = n
y:
	aG = m.G1
	if aG != 0 {
		goto z
	}
	t = base.B2i32(g != 10)
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
	G = g
E:
	v = G
F:
	aL = m.G1
	if aL != 0 {
		goto G
	}
	if v&-3 != 0 {
		goto H
	}
	H = 0
I:
	I = H
J:
	J = I
	goto v
x:
	m.StepsLeft = b - 1
	aE = Fn4917(m, d, e)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		K = n
		L = o
		N = 0
		goto b
	}
	g = aE
	goto y
z:
	t = o
	goto A
B:
	if t != 0 {
		v = g
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto C
D:
	u = 1
	m.StepsLeft = b - 1
	aJ = Fn5050(m, d, 140, u, f)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == u {
		K = g
		L = t
		N = u
		goto b
	}
	G = aJ
	goto E
G:
	I = v
	goto J
H:
	H = 6
	goto I
w:
	m.G0 = f + 16
	O = J
	goto a
k:
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(k+4))) = q
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, d, t, u, v, e, f, k, w, x, y int32
	var z, A, B, C, l, D, E, c, g, h, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	_ = G
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l2
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = e
	h = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = t
	f = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = c + 8
	h = c
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn185(m, f, g, 2)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return 0
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, f, u, v, w, c, g, j, x, y, z int32
	var A, B, C, D, k, E, F, d, e, G, l, H, I, n, J, o int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	g = l2
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = c
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	g = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = d
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn5058(m, 2, e)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto h
i:
	if n&-3 != 0 {
		goto k
	}
	o = 0
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 6
	o = 1
	goto l
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, h, F, G, H, c, i, j, I, J, K, L int32
	var N, O, P, k, Q, n, o, R, S, T, U, V, p, W, X, d int32
	var q, Y, Z, aa, ab, ac, ad, ae, r, af, ag, e, f, ah, s, ai int32
	var aj, t, ak, al, am, an, ao, ap, aq, u, ar, as, at, v, au, g int32
	var av, aw, w, ax, x, ay, y, z, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	i = l1
	j = l2
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	k = 0
f:
	Q = m.G1
	n = 0
	if base.B2i32(Q == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	g = c
h:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto i
	}
	x = g
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = F
	i = G
	j = H
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	k = P
	goto f
g:
	o = 0
	R = m.G1
	if R == 2 {
		goto l
	}
	d = i
	q = o
m:
	Y = m.G1
	if Y == 2 {
		goto n
	}
	r = o
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	f = q
q:
	ah = m.G1
	s = 0
	if base.B2i32(ah == s)|base.B2i32(r == s) != 0 {
		goto r
	}
	t = d
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = m.G1
	if au == 1 {
		y = c
		z = 0
		goto a
	}
	g = v
	goto h
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = W
	q = X
	goto m
u:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	v = 0
	goto b
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto o
p:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = e
	goto q
r:
	m.StepsLeft = b - 1
	ai = Fn171(m, 2, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	t = ai
	goto s
t:
	m.G0 = f + 16
	v = t
	goto b
i:
	m.StepsLeft = b - 1
	aw = Fn5057(m, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	ax = m.G1
	if ax == w {
		y = g
		z = w
		goto a
	}
	x = aw
	goto j
k:
	if x&-3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 6
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, f, c, i, w, x, y int32
	var z, A, B, C, j, D, d, E, F, k, G, H, I, l, n, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	c = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D != 0 {
		goto e
	}
	d = 6
f:
	E = m.G1
	if E == 0 {
		goto g
	}
h:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(j == k) != 0 {
		goto i
	}
j:
	H = m.G1
	if H == 0 {
		goto k
	}
	l = d
l:
	n = l
m:
	J = m.G1
	if J == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	c = u
	i = v
	goto b
o:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	d = i
	goto f
g:
	if l2 != 0 {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	goto h
i:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1169, c)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto o
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I
	goto l
n:
	m.StepsLeft = b
	return n
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, d, v, w, x, y, f, g, c, k, z int32
	var A, B, C, D, E, F, l, G, n, H, o, h, i, I, p, J int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = g
	i = k
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(l == p) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = v
	g = w
	c = x
	k = y
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 33554431 < uint32(H) {
		goto k
	}
	o = 1173
l:
	h = n
	i = o
	goto f
k:
	o = 1172
	goto l
g:
	m.StepsLeft = b - 1
	Fn1664(m, h, f, i, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, c, A, B, C, D, f, g, h, d, E, F int32
	var G, H, I, J, K, i, L, k, N, l, n, O, P, Q, R, S int32
	var T, U, o, V, W, X, Y, Z, aa, ab, p, ac, ad, j, ae, q int32
	var r, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap, aq, ar, as int32
	var at, t, au, av, u, aw, ax, ay, az, aA, aB, e, aC, aD, aE int32
	v = m.G1
	if v == 2 {
		goto b
	}
	f = l0
	g = l1
	h = l2
	d = l3
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	i = 0
e:
	L = m.G1
	if d != 0 {
		goto f
	}
	k = 1
g:
	if k != 0 {
		goto h
	}
i:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = A
	g = B
	h = C
	d = D
	goto c
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = u
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	goto e
f:
	k = L
	goto g
h:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(i == l) != 0 {
		goto m
	}
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	goto i
m:
	n = 0
	O = m.G1
	if O == 2 {
		goto p
	}
	o = n
q:
	V = m.G1
	if V == 2 {
		goto r
	}
	p = n
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
	j = o
u:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(p == q) != 0 {
		goto v
	}
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 1 {
		u = 0
		goto a
	}
	goto n
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto q
z:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + s
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + s
	goto y
r:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	j = ad
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	Fn1016(m, j, 16818232, r)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn1828(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	au = m.G1
	if au == t {
		u = t
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return 0
}
func Fn1842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, i, w, x, f, c, y, z, A, B, C, D int32
	var E, g, F, j, G, H, d, I, J, K, e, h, L, N, k, O int32
	var l, P, n, o, p, Q, R, S, T, U, V, q, W, X, Y int32
	r = m.G1
	if r == 2 {
		goto b
	}
	f = l0
	c = l1
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	g = 0
e:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	d = c
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	e = f
	h = d
i:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	l = e
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = w
	c = x
	goto c
a:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = E
	goto e
f:
	m.StepsLeft = b - 1
	G = Fn1043(m, c, 17111664)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		n = f
		o = c
		p = 0
		goto a
	}
	d = G
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = J
	h = K
	goto i
j:
	m.StepsLeft = b - 1
	N = Fn1843(m, e, h)
	a = m.M
	b = m.StepsLeft
	k = 1
	O = m.G1
	if O == k {
		n = e
		o = h
		p = k
		goto a
	}
	l = N
	goto k
l:
	m.StepsLeft = b
	return l
}
func Fn1848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, t, W, X, g, e, Y, Z, aa, ab, ac, ad int32
	var ae, h, af, u, ag, ah, i, ai, j, v, w, x, k, l, aj, n int32
	var ak, al, am, an, ao, o, ap, aq, ar, d, y, z, as, at, au, av int32
	var aw, ax, ay, p, az, aA, aB, f, q, aC, A, aD, aE, c, aF, aG int32
	var aH, B, aI, aJ, C, D, r, E, aK, F, G, H, I, aL, aM, aN int32
	var aO, aP, aQ, s, aR, aS, aT, J, K, aU, L, aV, N, O, P, aW int32
	var aX, aY, aZ, a0, a1, Q, a2, a3, a4 int32
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	e = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = 0
g:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(h == u) != 0 {
		goto h
	}
	i = g
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	k = i
	l = e
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	L = k
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = W
	e = X
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto g
h:
	m.StepsLeft = b - 1
	ag = Fn1043(m, e, 17111700)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		N = g
		O = e
		P = 0
		goto a
	}
	i = ag
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	v = 0
	w = base.B2i32(j+1073741824 < v)
	if w != v {
		k = w
		l = j
		goto k
	}
	x = 1
	m.StepsLeft = b
	return j<<(uint(x)%32) | x
l:
	n = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	d = l
	y = n
	z = n
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	p = n
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	f = y
	q = z
t:
	aC = m.G1
	A = 0
	if base.B2i32(aC == A)|base.B2i32(p == A) != 0 {
		goto u
	}
	c = f
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aU = m.G1
	if aU == K {
		N = k
		O = l
		P = K
		goto a
	}
	L = J
	goto m
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	y = ar
	z = aq
	goto p
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto b
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aB
	q = aA
	goto t
u:
	m.StepsLeft = b - 1
	aD = Fn1440(m, f, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = f
		I = 0
		goto c
	}
	c = aD
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aI = m.G1
	if aI == B {
		H = c
		I = B
		goto c
	}
	goto z
A:
	C = d >> 31
	D = C ^ d - C
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	F = r
	G = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	if d < 0 {
		goto D
	}
E:
	J = c
	goto b
B:
	E = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = E
	G = D
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = F & -8193
	goto E
n:
	m.StepsLeft = b
	return L
}
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, t, W, X, g, e, Y, Z, aa, ab, ac, ad int32
	var ae, h, af, u, ag, ah, i, ai, j, v, w, x, k, l, aj, n int32
	var ak, al, am, an, ao, o, ap, aq, ar, d, y, z, as, at, au, av int32
	var aw, ax, ay, p, az, aA, aB, f, q, aC, A, aD, aE, c, aF, aG int32
	var aH, B, aI, aJ, C, D, r, E, aK, F, G, H, I, aL, aM, aN int32
	var aO, aP, aQ, s, aR, aS, aT, J, K, aU, L, aV, N, O, P, aW int32
	var aX, aY, aZ, a0, a1, Q, a2, a3, a4 int32
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	e = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = 0
g:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(h == u) != 0 {
		goto h
	}
	i = g
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	k = i
	l = e
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	L = k
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = W
	e = X
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto g
h:
	m.StepsLeft = b - 1
	ag = Fn1043(m, e, 17111700)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		N = g
		O = e
		P = 0
		goto a
	}
	i = ag
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	v = 0
	w = base.B2i32(j+1073741824 < v)
	if w != v {
		k = w
		l = j
		goto k
	}
	x = 1
	m.StepsLeft = b
	return j<<(uint(x)%32) | x
l:
	n = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	d = l
	y = n
	z = n
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	p = n
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	f = y
	q = z
t:
	aC = m.G1
	A = 0
	if base.B2i32(aC == A)|base.B2i32(p == A) != 0 {
		goto u
	}
	c = f
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aU = m.G1
	if aU == K {
		N = k
		O = l
		P = K
		goto a
	}
	L = J
	goto m
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	y = ar
	z = aq
	goto p
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto b
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aB
	q = aA
	goto t
u:
	m.StepsLeft = b - 1
	aD = Fn1440(m, f, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = f
		I = 0
		goto c
	}
	c = aD
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aI = m.G1
	if aI == B {
		H = c
		I = B
		goto c
	}
	goto z
A:
	C = d >> 31
	D = C ^ d - C
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	F = r
	G = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	if d < 0 {
		goto D
	}
E:
	J = c
	goto b
B:
	E = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = E
	G = D
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = F & -8193
	goto E
n:
	m.StepsLeft = b
	return L
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, t, W, X, g, e, Y, Z, aa, ab, ac, ad int32
	var ae, h, af, u, ag, ah, i, ai, j, v, w, x, k, l, aj, n int32
	var ak, al, am, an, ao, o, ap, aq, ar, d, y, z, as, at, au, av int32
	var aw, ax, ay, p, az, aA, aB, f, q, aC, A, aD, aE, c, aF, aG int32
	var aH, B, aI, aJ, C, D, r, E, aK, F, G, H, I, aL, aM, aN int32
	var aO, aP, aQ, s, aR, aS, aT, J, K, aU, L, aV, N, O, P, aW int32
	var aX, aY, aZ, a0, a1, Q, a2, a3, a4 int32
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	e = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = 0
g:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(h == u) != 0 {
		goto h
	}
	i = g
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	k = i
	l = e
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	L = k
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = W
	e = X
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto g
h:
	m.StepsLeft = b - 1
	ag = Fn1043(m, e, 17111700)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		N = g
		O = e
		P = 0
		goto a
	}
	i = ag
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	v = 0
	w = base.B2i32(j+1073741824 < v)
	if w != v {
		k = w
		l = j
		goto k
	}
	x = 1
	m.StepsLeft = b
	return j<<(uint(x)%32) | x
l:
	n = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	d = l
	y = n
	z = n
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	p = n
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	f = y
	q = z
t:
	aC = m.G1
	A = 0
	if base.B2i32(aC == A)|base.B2i32(p == A) != 0 {
		goto u
	}
	c = f
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aU = m.G1
	if aU == K {
		N = k
		O = l
		P = K
		goto a
	}
	L = J
	goto m
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	y = ar
	z = aq
	goto p
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto b
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aB
	q = aA
	goto t
u:
	m.StepsLeft = b - 1
	aD = Fn1440(m, f, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = f
		I = 0
		goto c
	}
	c = aD
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aI = m.G1
	if aI == B {
		H = c
		I = B
		goto c
	}
	goto z
A:
	C = d >> 31
	D = C ^ d - C
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	F = r
	G = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	if d < 0 {
		goto D
	}
E:
	J = c
	goto b
B:
	E = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = E
	G = D
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = F & -8193
	goto E
n:
	m.StepsLeft = b
	return L
}
func Fn1851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, t, W, X, g, e, Y, Z, aa, ab, ac, ad int32
	var ae, h, af, u, ag, ah, i, ai, j, v, w, x, k, l, aj, n int32
	var ak, al, am, an, ao, o, ap, aq, ar, d, y, z, as, at, au, av int32
	var aw, ax, ay, p, az, aA, aB, f, q, aC, A, aD, aE, c, aF, aG int32
	var aH, B, aI, aJ, C, D, r, E, aK, F, G, H, I, aL, aM, aN int32
	var aO, aP, aQ, s, aR, aS, aT, J, K, aU, L, aV, N, O, P, aW int32
	var aX, aY, aZ, a0, a1, Q, a2, a3, a4 int32
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	e = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = 0
g:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(h == u) != 0 {
		goto h
	}
	i = g
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	k = i
	l = e
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	L = k
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = W
	e = X
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto g
h:
	m.StepsLeft = b - 1
	ag = Fn1043(m, e, 17111700)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		N = g
		O = e
		P = 0
		goto a
	}
	i = ag
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	v = 0
	w = base.B2i32(j+1073741824 < v)
	if w != v {
		k = w
		l = j
		goto k
	}
	x = 1
	m.StepsLeft = b
	return j<<(uint(x)%32) | x
l:
	n = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	d = l
	y = n
	z = n
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	p = n
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	f = y
	q = z
t:
	aC = m.G1
	A = 0
	if base.B2i32(aC == A)|base.B2i32(p == A) != 0 {
		goto u
	}
	c = f
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aU = m.G1
	if aU == K {
		N = k
		O = l
		P = K
		goto a
	}
	L = J
	goto m
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	y = ar
	z = aq
	goto p
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto b
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	f = aB
	q = aA
	goto t
u:
	m.StepsLeft = b - 1
	aD = Fn1440(m, f, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = f
		I = 0
		goto c
	}
	c = aD
	goto v
w:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aI = m.G1
	if aI == B {
		H = c
		I = B
		goto c
	}
	goto z
A:
	C = d >> 31
	D = C ^ d - C
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	F = r
	G = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	if d < 0 {
		goto D
	}
E:
	J = c
	goto b
B:
	E = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = E
	G = D
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = F & -8193
	goto E
n:
	m.StepsLeft = b
	return L
}
func Fn1857(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, s, t, u, v, w, x, i, y, z, A, B, C, D, E int32
	var f, F, G, d, H, j, g, I, k, J, K, c, L, e, N, O int32
	var l, P, n, Q, o, p, R, S, T, U, V, q, W, X, Y, Z int32
	var aa int32
	h = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	i = h
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	f = h
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	d = i
g:
	H = m.G1
	if d != 0 {
		goto h
	}
	j = 1
i:
	if j != 0 {
		goto j
	}
	e = d
k:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	n = e
m:
	Q = m.G1
	if Q == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	i = x
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(T))) = V + q
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + q
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = E
	goto e
f:
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	d = G
	goto g
h:
	j = H
	goto i
j:
	g = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(f == k) != 0 {
		goto p
	}
	c = g
q:
	L = m.G1
	if L == 0 {
		goto r
	}
s:
	e = c
	goto k
p:
	m.StepsLeft = b - 1
	J = Fn4342(m, 16869411, 25)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		o = g
		p = 0
		goto a
	}
	c = J
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	if c == 0 {
		g = c
		goto o
	}
	goto s
l:
	m.StepsLeft = b - 1
	O = Fn4347(m, e)
	a = m.M
	b = m.StepsLeft
	l = 1
	P = m.G1
	if P == l {
		o = e
		p = l
		goto a
	}
	n = O
	goto m
n:
	m.StepsLeft = b
	return n
}
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, H, I, J, K, L, h, N, O, P, c, d, v, Q, R, S int32
	var T, U, V, W, i, X, j, k, Y, w, x, Z, aa, ab, ac, ad int32
	var l, ae, af, ag, e, f, y, ah, ai, aj, ak, al, am, an, n, ao int32
	var g, z, o, ap, A, aq, ar, p, as, at, B, au, av, C, D, aw int32
	var ax, ay, az, aA, aB, q, aC, aD, aE, r, aF, s, aG, aH, E, aI int32
	var aJ, F, G, aK, aL, aM, aN, aO, aP, t, aQ, aR, aS int32
	_, _ = at, aH
	u = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	d = l1
	v = u
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	i = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	k = v
i:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(i == w) != 0 {
		goto j
	}
	s = c
k:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = N
	d = P
	v = O
	goto e
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	i = W
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[26])) = 58
	j = -1
	if 0&base.B2i32(j < d) != 0 {
		k = j
		goto i
	}
	m.StepsLeft = b
	return j
j:
	x = 0
	Z = m.G1
	if Z == 2 {
		goto o
	}
	e = c
	f = d
	y = x
p:
	ah = m.G1
	if ah == 2 {
		goto q
	}
	n = x
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	o = y
t:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(n == A) != 0 {
		goto u
	}
	p = e
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = m.G1
	if aF == 1 {
		F = c
		G = 0
		goto b
	}
	s = r
	goto k
o:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = ae
	f = ag
	y = af
	goto p
c:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	r = 0
	goto a
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	n = an
	goto r
s:
	m.StepsLeft = b - 1
	g = Fn5855(m)
	a = m.M
	b = m.StepsLeft
	z = 0
	if base.B2i32(z <= g)&base.B2i32(g < f) != z {
		o = g
		goto t
	}
	r = g
	goto a
u:
	m.StepsLeft = b - 1
	aq = Fn1877(m, e, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		C = e
		D = 0
		goto c
	}
	p = aq
	goto v
w:
	m.StepsLeft = b - 1
	at = Fn5905(m, o)
	a = m.M
	b = m.StepsLeft
	B = 1
	au = m.G1
	if au == B {
		C = p
		D = B
		goto c
	}
	goto x
y:
	r = p
	goto a
l:
	m.StepsLeft = b - 1
	aH = Fn5905(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	aI = m.G1
	if aI == E {
		F = s
		G = E
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return s
}
func Fn1900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, k, l, s, t, K int32
	var L, N, O, P, Q, R, u, S, T, d, U, e, n, o, V, v int32
	var W, X, Y, Z, aa, f, ab, ac, ad, ae, g, p, q, r, af, ag int32
	var ah, ai, aj, ak, al, am, w, x, an, ao, y, ap, aq, ar, as, at int32
	var au, av, h, aw, ax, ay, z, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var i, aH, aI, aJ int32
	j = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	k = l0
	l = l1
	s = j
	t = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	u = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	e = l
	n = s
	o = t
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(u == v) != 0 {
		goto h
	}
	A = e
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G
	l = H
	s = J
	t = I
	goto c
k:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto e
f:
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	e = U
	n = d + 12
	o = d
	goto g
h:
	W = m.G1
	if W == 2 {
		goto l
	}
	g = k
	p = e
	q = 1
	r = n
m:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto n
	}
	w = 0
o:
	if base.B2i32(af == 0)|base.B2i32(w == 0) != 0 {
		goto p
	}
	y = g
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto k
	}
	A = z
	goto i
l:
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
	g = ab
	p = ac
	q = ad
	r = ae
	goto m
s:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	z = 0
	goto a
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = am
	goto o
p:
	x = 1
	m.StepsLeft = b - 1
	an = Fn4948(m, g, p, q, r, x)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == x {
		goto s
	}
	y = an
	goto q
r:
	z = y
	goto a
j:
	m.G0 = o + 16
	m.StepsLeft = b
	return A
}
func Fn1901(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, c, D, E, F, G, d, j, s, t, H int32
	var I, J, K, L, N, O, u, P, Q, e, R, k, l, n, S, v int32
	var T, U, V, W, X, f, Y, Z, aa, ab, o, p, q, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, w, x, ak, al, am, an, ao, ap, aq, ar int32
	var as, g, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF int32
	var aG int32
	_ = ak
	i = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	d = l0
	j = l1
	s = i
	t = i
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	u = i
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	k = j
	l = s
	n = t
g:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(u == v) != 0 {
		goto h
	}
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = D
	j = E
	s = G
	t = F
	goto c
k:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = O
	goto e
f:
	Q = m.G0
	e = Q - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	k = R
	l = e + 12
	n = e
	goto g
h:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = d
	p = k
	q = 1
	r = l
m:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto n
	}
	w = 0
o:
	if base.B2i32(ac == 0)|base.B2i32(w == 0) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto k
	}
	goto i
l:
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
	o = Y
	p = Z
	q = aa
	r = ab
	goto m
r:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	goto a
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = aj
	goto o
p:
	x = 1
	m.StepsLeft = b - 1
	ak = Fn4948(m, o, p, q, r, x)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == x {
		goto r
	}
	goto q
j:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
}
func Fn1926(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, g int32
	var C, d, e, h, i, D, E, j, F, f, G, k, l, H, I, J int32
	var K, L, N, O, n, P, Q, R, S, T int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	g = 0
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	f = c
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(g == k) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u
	goto c
k:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + n
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + n
	m.StepsLeft = b
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[28]))
		f = F
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if e == 0 {
		goto a
	}
	if c == e {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if h == 0 {
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i <= D {
		j = i
		goto l
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = E >> 31 & 6
l:
	m.StepsLeft = b
	return j
h:
	l = 0
	m.StepsLeft = b - 1
	Fn1016(m, f, 16822976, l)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1953(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, P, Q, R, S, T, p, U, V, W, X, Y, Z, aa int32
	var q, ab, ac, ad, r, s, ae, af, t, u, ag, v, g, w, x, ah int32
	var y, ai, aj, ak, z, A, e, al, B, h, am, an, ao, ap, aq, i int32
	var ar, as, at, f, C, D, au, av, aw, ax, ay, az, aA, E, aB, aC int32
	var j, k, c, aD, F, aE, aF, l, aG, G, aH, aI, n, H, aJ, aK int32
	var aL, aM, aN, aO, o, aP, aQ, aR, I, aS, J, K, aT, aU, aV, aW int32
	var aX, aY, L, aZ, a0, a1, a2, a3 int32
	d = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	p = d
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	q = d
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	g = p
	w = d
	x = d
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	e = g
j:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(q == B) != 0 {
		goto k
	}
	J = e
l:
	K = J
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	p = T
	goto d
o:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + L
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = e
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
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
	q = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(r+16)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	if s == af {
		goto q
	}
	t = s + 192
r:
	u = t
s:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	g = 0
	w = v
	x = base.B2i32(ag == v)
	goto h
p:
	u = 17860520
	goto s
q:
	t = 17860520
	goto r
i:
	if x == 0 {
		goto t
	}
u:
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	z = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if z < 0 {
		goto v
	}
	A = z
w:
	e = A
	goto j
t:
	y = 8
	ai = *(*int32)(unsafe.Add(a, uint32(w+y)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+y)))
	if 0 <= aj {
		K = g
		goto m
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	A = -1
	goto w
k:
	h = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	f = e
	C = h
	D = h
y:
	au = m.G1
	if au == 2 {
		goto z
	}
	E = h
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	k = C
	c = D
C:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(E == F) != 0 {
		goto D
	}
	l = f
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		goto o
	}
	J = I
	goto l
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = ar
	C = at
	D = as
	goto y
G:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	I = 0
	goto b
z:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto A
B:
	aC = m.G0
	j = aC - 32
	m.G0 = j
	k = j + 8
	c = j
	goto C
D:
	m.StepsLeft = b - 1
	aE = Fn5907(m, f, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto G
	}
	l = aE
	goto E
F:
	if l != 0 {
		n = l
		goto a
	}
	G = 59
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aH != 2 {
		n = G
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aI&36 != 0 {
		n = G
		goto a
	}
	H = 1
H:
	m.G0 = c + 32
	I = H
	goto b
a:
	*(*int32)(unsafe.Add(a, _consts[26])) = n
	H = 0
	goto H
n:
	m.StepsLeft = b
	return K
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, f, D, E, F, c, g, d, G, H, I, J int32
	var K, L, N, h, O, k, l, P, Q, e, R, S, n, o, T, p int32
	var U, V, W, X, Y, Z, aa, q, ab, ac, ad, ae, af, ag, ah, r int32
	var ai, aj, i, ak, s, t, al, am, an, ao, ap, aq, ar, u, as, at int32
	var au, av, aw, v, ax, ay, az, w, x, aA, aB, aC, aD, aE, aF, j int32
	var aG, aH, aI int32
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	g = l1
	d = l2
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	h = 0
e:
	O = m.G1
	k = 0
	if base.B2i32(O == k)|base.B2i32(h == k) != 0 {
		goto f
	}
	e = d
g:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto h
	}
	n = base.B2i32(e != 2)
i:
	if n != 0 {
		goto j
	}
	o = 1
k:
	if o != 0 {
		goto l
	}
m:
	az = m.G1
	if az == 0 {
		goto n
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
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = D
	g = E
	d = F
	goto c
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = x
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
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
	h = N
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	P = Fn2131(m, c, g, d, 2, l)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		w = d
		x = l
		goto a
	}
	e = P
	goto g
h:
	n = c
	goto i
j:
	o = R
	goto k
l:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	goto m
o:
	p = 0
	U = m.G1
	if U == 2 {
		goto r
	}
	q = p
s:
	ab = m.G1
	if ab == 2 {
		goto t
	}
	r = p
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	i = q
w:
	ak = m.G1
	s = 0
	if base.B2i32(ak == s)|base.B2i32(r == s) != 0 {
		goto x
	}
y:
	am = m.G1
	if am == 0 {
		goto z
	}
A:
	v = 1
	ax = m.G1
	if ax == v {
		w = e
		x = v
		goto a
	}
	goto p
r:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto s
B:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = t
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + u
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = i
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	goto A
t:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	r = ah
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	i = aj
	goto w
x:
	t = 0
	m.StepsLeft = b - 1
	Fn1016(m, i, 16860395, t)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return e
}
func Fn2055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aa, ab, ac, ad, ae, G, af, ag, w, x, ah, ai, aj, ak, al int32
	var am, an, ao, H, y, ap, aq, ar, as, at, l, au, av, aw, ax, e int32
	var c, d, I, ay, az, aA, aB, aC, aD, aE, f, aF, J, K, g, aG int32
	var z, h, aH, L, N, aI, aJ, i, aK, aL, j, k, aM, O, aN, P int32
	var aO, n, aP, o, aQ, Q, aR, aS, A, aT, R, S, B, T, aU, U int32
	var V, W, X, aV, aW, C, aX, aY, aZ, p, q, r, s, t, a0, a1 int32
	var a2, a3, a4, a5, u, a6, a7, a8, D, a9, v, ba, Y, bb, bc, E int32
	var bd, be, bf, bg, bh, bi, Z, bj, bk, bl int32
	F = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	w = l0
	x = F
e:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto f
	}
	H = F
g:
	if base.B2i32(ah == 0)|base.B2i32(H == 0) != 0 {
		goto h
	}
	v = x
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = af
	x = ag
	goto e
k:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto g
h:
	y = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = w
	c = 44
	d = 17111940
	I = y
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	f = y
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	K = y
	g = I
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	h = g
s:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	i = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = i
	k = h
c:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aP = m.G1
	if aP != 0 {
		goto y
	}
	o = n + 16
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	A = c
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
D:
	R = o
	S = A
	B = n
	T = k
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	U = R
	V = S
	W = B
	X = T
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	C = U
I:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		goto k
	}
	v = D
	goto i
l:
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
	e = au
	c = av
	d = aw
	I = ax
	goto m
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	D = 0
	goto b
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(d+32)))
	K = base.B2i32(J&2 == 0)
	g = J
	goto q
r:
	if K != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		U = e
		V = c
		W = d
		X = g
		goto G
	}
	z = c + 16
	if 320 < uint32(z) {
		j = d
		k = z
		goto c
	}
	h = z
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, 2, N, d, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		p = e
		q = c
		r = d
		s = h
		t = N
		goto a
	}
	i = aI
	goto u
v:
	aL = base.B2i32(c == 0)
	if c == 0 {
		R = aL
		S = c
		B = i
		T = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	D = i
	goto b
w:
	O = 0
	m.StepsLeft = b - 1
	aN = Fn1446(m, e, O, O, j, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aO = m.G1
	if aO == P {
		p = e
		q = c
		r = j
		s = k
		t = P
		goto a
	}
	n = aN
	goto x
y:
	o = e
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	aR = Fn1441(m, Q, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Q {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	A = aR
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto D
F:
	D = B
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aW
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = C
		q = V
		r = W
		s = X
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = v + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bb&2 == 0 {
		goto M
	}
	E = Y
N:
	*(*int64)(unsafe.Add(a, uint32(E))) = 8589934594
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 8589934592
	m.StepsLeft = b
	return v
M:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = bc
	goto N
}
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, f, c, j, x, y, z int32
	var A, B, C, D, k, E, d, F, G, l, H, I, n, g, J, o int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	c = l1
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	d = base.B2i32(c&1 == 0)
f:
	F = m.G1
	if d|F != 0 {
		goto g
	}
	g = c >> 1
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = u
	c = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	d = j
	goto f
g:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto k
	}
	n = d
l:
	g = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto l
i:
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = g
	*(*int32)(unsafe.Add(a, uint32(o+8))) = g
	m.StepsLeft = b
	return c
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, g, t, u, c, d, v, w, x, y, z, A int32
	var B, h, C, D, e, i, E, F, j, G, H, k, f, I, l, J int32
	var K, L, N, O, P, n, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	c = l0
	d = l2
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	h = 0
d:
	C = m.G1
	if C != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	i = base.B2i32(c&1 == 0)
f:
	E = m.G1
	if i|E != 0 {
		goto g
	}
	f = c >> 1
h:
	I = m.G1
	if I == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
	d = u
	goto b
k:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	h = B
	goto d
e:
	e = d
	i = l1
	goto f
g:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(h == j) != 0 {
		goto l
	}
	k = c
m:
	f = k
	goto h
l:
	m.StepsLeft = b - 1
	G = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto k
	}
	k = G
	goto m
i:
	l = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	goto j
}
func Fn2117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, y, c, k, l, n, z int32
	var A, B, C, D, E, F, o, G, H, I, J, K, g, h, i, j int32
	var L, p, N, O, P, Q, R, S, T, U, f, V, W, X int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = c
	h = k
	i = l
	j = n
f:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(o == p) != 0 {
		goto g
	}
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = v
	k = y
	l = w
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = K
	h = J
	i = H
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	Fn1964(m, i, j, h, g)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 2
}
func Fn2154(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, u, v, w, f, x, y, z, c, j, k, A, B, C int32
	var D, E, F, G, l, H, n, o, I, J, p, K, L, d, g, h int32
	var N, q, O, P, r, Q, R, S, T, U, V, W, i, X, Y, Z int32
	e = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = e
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	d = c
	g = j
	h = k
f:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(l == q) != 0 {
		goto g
	}
	r = d
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = x
	j = z
	k = y
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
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
	l = G
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n + 12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if I&32 != 0 {
		goto k
	}
	p = o
l:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = L
	g = K
	h = p
	goto f
k:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	p = J
	goto l
g:
	m.StepsLeft = b - 1
	O = Fn1876(m, h, g, d)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	r = O
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn2171(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aa, ab, ac, ad, ae, G, af, ag, w, x, ah, ai, aj, ak, al int32
	var am, an, ao, H, y, ap, aq, ar, as, at, l, au, av, aw, ax, e int32
	var c, d, I, ay, az, aA, aB, aC, aD, aE, f, aF, J, K, g, aG int32
	var z, h, aH, L, N, aI, aJ, i, aK, aL, j, k, aM, O, aN, P int32
	var aO, n, aP, o, aQ, Q, aR, aS, A, aT, R, S, B, T, aU, U int32
	var V, W, X, aV, aW, C, aX, aY, aZ, p, q, r, s, t, a0, a1 int32
	var a2, a3, a4, a5, u, a6, a7, a8, D, a9, v, ba, Y, bb, bc, E int32
	var bd, be, bf, bg, bh, bi, Z, bj, bk, bl int32
	F = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	w = l0
	x = F
e:
	ah = m.G1
	ai = m.G1
	if ai == 2 {
		goto f
	}
	H = F
g:
	if base.B2i32(ah == 0)|base.B2i32(H == 0) != 0 {
		goto h
	}
	v = x
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	w = af
	x = ag
	goto e
k:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto g
h:
	y = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = w
	c = 16
	d = 17112008
	I = y
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	f = y
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	K = y
	g = I
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	h = g
s:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	i = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = i
	k = h
c:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aP = m.G1
	if aP != 0 {
		goto y
	}
	o = n + 16
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	A = c
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
D:
	R = o
	S = A
	B = n
	T = k
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	U = R
	V = S
	W = B
	X = T
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	C = U
I:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		goto k
	}
	v = D
	goto i
l:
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
	e = au
	c = av
	d = aw
	I = ax
	goto m
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	D = 0
	goto b
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(d+32)))
	K = base.B2i32(J&2 == 0)
	g = J
	goto q
r:
	if K != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		U = e
		V = c
		W = d
		X = g
		goto G
	}
	z = c + 16
	if 320 < uint32(z) {
		j = d
		k = z
		goto c
	}
	h = z
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, 2, N, d, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		p = e
		q = c
		r = d
		s = h
		t = N
		goto a
	}
	i = aI
	goto u
v:
	aL = base.B2i32(c == 0)
	if c == 0 {
		R = aL
		S = c
		B = i
		T = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	D = i
	goto b
w:
	O = 0
	m.StepsLeft = b - 1
	aN = Fn1446(m, e, O, O, j, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aO = m.G1
	if aO == P {
		p = e
		q = c
		r = j
		s = k
		t = P
		goto a
	}
	n = aN
	goto x
y:
	o = e
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	aR = Fn1441(m, Q, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Q {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	A = aR
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto D
F:
	D = B
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aW
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = C
		q = V
		r = W
		s = X
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = v + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bb&2 == 0 {
		goto M
	}
	E = Y
N:
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = 2
	m.StepsLeft = b
	return v
M:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	E = bc
	goto N
}
func Fn2174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, ab, ac, ad, ae, w, af, ag, e, k, ah, ai, aj, ak, al int32
	var am, an, l, ao, ap, x, n, y, z, o, aq, A, B, ar, as, at int32
	var au, av, C, aw, ax, g, p, ay, az, aA, aB, aC, aD, aE, q, aF int32
	var D, aG, aH, c, aI, r, E, aJ, F, aK, aL, aM, aN, s, aO, G int32
	var aP, aQ, H, I, J, aR, aS, aT, aU, aV, aW, K, aX, aY, aZ, a0 int32
	var a1, a2, t, a3, L, a4, a5, a6, a7, a8, N, a9, ba, d, O, bb int32
	var bc, bd, be, bf, bg, bh, P, bi, h, bj, Q, f, i, bk, j, u int32
	var bl, R, S, bm, bn, T, U, bo, bp, bq, br, bs, bt, bu, V, bv int32
	var bw, bx, W, by, bz, X, Y, bA, bB, bC, bD, bE, bF, Z, bG, bH int32
	var bI int32
	_ = aM
	v = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	e = l0
	k = v
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	l = v
i:
	ao = m.G1
	ap = m.G1
	if ap != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	n = x
	y = base.B2i32(x == 2)
k:
	if y != 0 {
		goto l
	}
	z = 1
m:
	o = 0
	aq = m.G1
	if base.B2i32(aq == o)|base.B2i32(l == o) != 0 {
		goto n
	}
	A = o
o:
	if A != 0 {
		goto p
	}
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	t = e
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = af
	k = ag
	goto g
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = Y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = n
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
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
	l = an
	goto i
j:
	n = k
	y = k
	goto k
l:
	z = ao
	goto m
n:
	A = z
	goto o
p:
	B = 0
	ar = m.G1
	if ar == 2 {
		goto w
	}
	g = n
	p = B
x:
	ay = m.G1
	if ay == 2 {
		goto y
	}
	q = B
z:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(q == D) != 0 {
		goto A
	}
	c = p
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	s = g
D:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		X = e
		Y = 0
		goto b
	}
	goto q
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = aw
	p = ax
	goto x
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = J
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	goto c
y:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	q = aE
	goto z
A:
	m.StepsLeft = b - 1
	aG = Fn1043(m, g, 17112008)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = g
		I = p
		J = 0
		goto d
	}
	c = aG
	goto B
C:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r&32 != 0 {
		aN = *(*int32)(unsafe.Add(a, _consts[33]))
		s = aN
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto H
	}
I:
	goto c
H:
	if r&2 != 0 {
		goto J
	}
	F = r
K:
	if F&4 != 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 8589934592
	goto I
J:
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = aJ
	goto K
L:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	aM = Fn5865(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	goto M
E:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16915199, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	aP = m.G1
	if aP == G {
		H = s
		I = c
		J = G
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = a2
	goto s
t:
	L = 0
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	d = t
	O = L
O:
	bb = m.G1
	if bb == 2 {
		goto P
	}
	P = L
Q:
	bi = m.G1
	if bi != 0 {
		goto R
	}
	h = base.B2i32(d == 0)
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	j = d
	u = h
U:
	bl = m.G1
	R = 0
	if base.B2i32(bl == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	bn = m.G1
	if bn == 0 {
		goto X
	}
	T = j
	U = u
Y:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 1
	by = m.G1
	if by == W {
		X = t
		Y = W
		goto b
	}
	goto u
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d = a9
	O = ba
	goto O
aa:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = S
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	goto e
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	P = bh
	goto Q
R:
	h = O
	goto S
T:
	if h != 0 {
		i = h
		goto a
	}
	Q = d & 3
	if Q != 0 {
		i = Q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&31 == 27 {
		i = f
		goto a
	}
	if f&524288 != 0 {
		T = d
		U = f
		goto Y
	}
	i = f
a:
	bk = *(*int32)(unsafe.Add(a, _consts[23]))
	j = bk
	u = i
	goto U
V:
	S = 0
	m.StepsLeft = b - 1
	Fn1016(m, j, 16831303, S)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(T))) = U & -524289
	goto e
v:
	m.StepsLeft = b
	return 2
}
func Fn2186(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, L, N, d, O, P, Q, R, S, T, U, h int32
	var V, q, W, X, i, Y, j, r, e, Z, k, aa, ab, ac, ad, ae int32
	var l, af, ag, ah, f, s, t, ai, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar, g, o, as, u, at, au, c, av, aw, ax, v, ay, az, w int32
	var aA, x, y, z, aB, aC, aD, aE, aF, aG, p, aH, aI, aJ, A, B int32
	var aK, C, aL, D, E, aM, aN, aO, aP, aQ, F, aR, aS, aT, aU, aV int32
	G = m.G1
	if G == 2 {
		goto d
	}
	d = l0
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	h = 0
g:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(h == q) != 0 {
		goto h
	}
	i = d
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	e = i
k:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	C = e
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto e
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = E
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + F
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = D
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + F
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn1043(m, d, 17112008)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		D = d
		E = 0
		goto a
	}
	i = W
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if !(uint32(j) <= 1073741823) {
		e = j
		goto k
	}
	r = 1
	m.StepsLeft = b
	return j<<(uint(r)%32) | r
l:
	k = 0
	aa = m.G1
	if aa == 2 {
		goto o
	}
	f = e
	s = k
	t = k
p:
	ai = m.G1
	if ai == 2 {
		goto q
	}
	n = k
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	g = s
	o = t
t:
	as = m.G1
	u = 0
	if base.B2i32(as == u)|base.B2i32(n == u) != 0 {
		goto u
	}
	c = g
v:
	av = m.G1
	if av == 0 {
		goto w
	}
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	aK = m.G1
	if aK == B {
		D = e
		E = B
		goto a
	}
	C = A
	goto m
o:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = af
	s = ah
	t = ag
	goto p
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	A = 0
	goto b
q:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	g = ar
	o = aq
	goto t
u:
	m.StepsLeft = b - 1
	at = Fn1440(m, g, o, 10, 20)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		y = g
		z = 0
		goto c
	}
	c = at
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ay = m.G1
	if ay == v {
		y = c
		z = v
		goto c
	}
	goto z
A:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&16384 != 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	x = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = x
	A = c
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = w&-229377 | 32768
	x = f
	goto C
n:
	m.StepsLeft = b
	return C
}
func Fn2193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, h, x, y, e, i, z, A, B, C, D int32
	var E, F, j, G, H, k, l, f, g, n, I, J, c, K, o, p int32
	var L, N, q, O, P, Q, R, S, T, U, r, V, W, X int32
	d = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	e = l0
	i = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	j = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	f = e
	g = i
	n = d
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	c = f
h:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(j == o) != 0 {
		goto i
	}
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	q = c
l:
	O = m.G1
	if O == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = x
	i = y
	goto b
n:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	j = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(e+4)))
	k = H + 8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = k
	g = l
	n = l & 32
	goto f
g:
	if n != 0 {
		q = f
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	c = J
	goto h
i:
	p = 0
	m.StepsLeft = b - 1
	Fn1016(m, c, 16915180, p)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(q))) = g & -33
	m.StepsLeft = b
	return 2
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, c, t, u, v, d, e, j, w, x, y int32
	var z, A, B, C, k, D, E, F, G, H, l, f, g, I, n, J int32
	var K, L, N, O, P, Q, R, S, h, T, U, V int32
	_ = J
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	e = l1
	j = i
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = i
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	f = e
	g = j
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(k == n) != 0 {
		goto g
	}
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t
	e = u
	j = v
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(e&-2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = 1
	f = (F-(G+H))<<(uint(l)%32) | l
	g = E
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn1661(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 0
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, h, C, D, E, c, i, d, F, G, H, I int32
	var J, K, L, k, N, l, n, f, O, o, P, Q, R, S, T, U int32
	var V, e, W, X, Y, Z, aa, ab, ac, p, ad, q, g, ae, r, s int32
	var af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar, v int32
	var as, w, at, au, av, aw, ax, ay, az, j, aA, aB, aC int32
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	i = l1
	d = l2
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	k = 0
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	f = d
g:
	O = m.G1
	o = 0
	if base.B2i32(O == o)|base.B2i32(k == o) != 0 {
		goto h
	}
	w = c
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = C
	i = D
	d = E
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
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = L
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	n = l*12 + d
	*(*int32)(unsafe.Add(a, uint32(n+4))) = c
	f = n
	goto g
h:
	P = m.G1
	if P == 2 {
		goto l
	}
	e = c
m:
	W = m.G1
	if W == 2 {
		goto n
	}
	p = 0
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	g = e
q:
	ae = m.G1
	r = 0
	if base.B2i32(ae == r)|base.B2i32(p == r) != 0 {
		goto r
	}
	t = g
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto k
	}
	w = v
	goto i
l:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto m
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = s
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + u
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + u
	v = 0
	goto a
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto o
p:
	if 170 < uint32(e) {
		goto v
	}
	q = e
w:
	g = q
	goto q
v:
	q = int32(uint32(e) >> 4)
	goto w
r:
	s = 0
	m.StepsLeft = b - 1
	af = Fn4333(m, g, s)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto u
	}
	t = af
	goto s
t:
	v = t
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = w
	m.StepsLeft = b
	return 0
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, y, e, f, g, h int32
	var i, j, z, A, B, C, D, E, F, G, l, k, H, I, n, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	l = 0
d:
	if base.B2i32(z == 0)|base.B2i32(l == 0) != 0 {
		goto e
	}
	n = e
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 24
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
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
	l = G
	goto d
e:
	k = 0
	m.StepsLeft = b - 1
	H = Fn2438(m, e, f, g, h, k, i, k, j, 17841784, 2)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto h
	}
	n = H
	goto f
g:
	m.StepsLeft = b
	return n
}
func Fn2453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, k, l, d, n, o, s, p, q, e int32
	var t, r int32
	var u, v, w int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(b+88)))
	g = *(*int32)(unsafe.Add(a, uint32(b+96)))
	switch g {
	case 0:
		r = g
		goto a
	case 1:
		e = f
		goto b
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if l1 <= 53 {
		goto c
	}
	c = l1 - 54
	k = h + int32(uint32(c)>>9)*80
	l = k + 48
	d = int32(uint32(c)>>6) & 7
	if d != 0 {
		goto d
	}
	o = 0
e:
	w = *(*int64)(unsafe.Add(a, uint32(l+d<<3+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	p = base.I32_wrap_i64(base.I64_popcnt(w<<(uint(base.I64_extend_i32_u(c^-1))%64))) + (s + o)
f:
	q = 12
	e = f + p*q - q
b:
	if e == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	r = t
a:
	return r
c:
	i = 9
	j = base.I32_div_s(l1, i)
	u = *(*int64)(unsafe.Add(a, uint32(h+j<<3)))
	p = base.I32_wrap_i64(int64(uint64(u)>>(uint(base.I64_extend_i32_u((l1-j*i)*7))%64))) & 127
	goto f
d:
	v = *(*int64)(unsafe.Add(a, uint32(k+56)))
	n = 9
	o = base.I32_wrap_i64(int64(uint64(v)>>(uint(base.I64_extend_i32_u(d*n-n))%64))) & 511
	goto e
g:
	return 0
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, d, L, N, O, P, e, i, f, j, Q int32
	var R, S, T, U, V, W, k, X, w, Y, Z, l, aa, x, ab, n int32
	var ac, ad, ae, af, ag, o, ah, ai, aj, c, p, q, ak, al, am, an int32
	var ao, ap, aq, g, ar, r, as, s, y, z, A, at, au, B, av, aw int32
	var C, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, aH, u, aI, aJ int32
	var aK, D, aL, aM, E, F, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	v = 0
	G = m.G1
	if G == 2 {
		goto f
	}
	e = l0
	i = l1
	f = l2
	j = v
g:
	Q = m.G1
	if Q == 2 {
		goto h
	}
	k = v
i:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(k == w) != 0 {
		goto j
	}
	l = j
k:
	aa = m.G1
	if l != 0 {
		goto l
	}
	x = 1
m:
	if x != 0 {
		goto n
	}
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = L
	i = N
	f = O
	j = P
	goto g
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
h:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn4820(m, f, e)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		E = j
		F = 0
		goto d
	}
	l = Y
	goto k
l:
	x = aa
	goto m
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	goto o
q:
	n = 0
	ac = m.G1
	if ac == 2 {
		goto s
	}
	c = f
	p = e
	q = i
t:
	ak = m.G1
	if ak == 2 {
		goto u
	}
	g = n
v:
	ar = m.G1
	if ar != 0 {
		goto w
	}
	r = base.B2i32(c == 0)
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	z = r
	A = n
z:
	at = m.G1
	if at == 0 {
		goto A
	}
B:
	au = m.G1
	B = 0
	if base.B2i32(au == B)|base.B2i32(g == B) != 0 {
		goto C
	}
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	ay = m.G1
	if ay == 0 {
		goto e
	}
a:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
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
e:
	D = 1
	aL = m.G1
	if aL == D {
		E = l
		F = D
		goto d
	}
	goto r
s:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = ah
	p = ai
	q = aj
	goto t
c:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	goto e
u:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = aq
	goto v
w:
	r = n
	goto x
y:
	if r != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	y = s & 31
	if y == 27 {
		goto a
	}
	if s&2048 != 0 {
		goto a
	}
	z = s
	A = base.B2i32(y != 5)
	goto z
A:
	if A != 0 {
		goto b
	}
	if z&49152 == 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		t = 0
		goto c
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn4817(m, c, p, q)
	a = m.M
	b = m.StepsLeft
	C = 1
	ax = m.G1
	if ax == C {
		t = C
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = 2
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return 0
}
func Fn2593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, j, Q, R, k, l, S, T, U, V, W, X int32
	var Y, n, Z, y, aa, ab, ac, e, o, ad, ae, p, af, ag, ah, ai int32
	var aj, q, ak, al, z, A, am, an, ao, ap, aq, ar, as, r, at, au int32
	var av, g, s, aw, B, ax, ay, f, az, aA, C, aB, aC, D, E, aD int32
	var aE, aF, aG, aH, aI, t, aJ, aK, aL, F, G, aM, H, aN, I, aO int32
	var aP, aQ, aR, aS, aT, u, aU, aV, aW int32
	var aX, v, aY, c, aZ, h, i, a0, a1, a2, a3, d, w, a4, x, J float64
	K = m.G1
	if K == 2 {
		goto e
	}
	k = l0
	l = l1
	v = float64(0)
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	n = 0
h:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	c = v
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	w = c
l:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	H = k
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = Q
	l = R
	v = aX
	goto f
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto h
i:
	m.StepsLeft = b - 1
	aY = Fn2868(m, l)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		J = v
		I = 0
		goto b
	}
	c = aY
	goto j
k:
	ac = m.G0
	e = ac - 16
	m.G0 = e
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(o) <= 1072243195 {
		goto p
	}
	if 2146435072 <= uint32(o) {
		d = base.F64_sub(c, c)
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn5969(m, c, e)
	a = m.M
	b = m.StepsLeft
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = *(*float64)(unsafe.Add(a, uint32(e)))
	switch ad&3 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	a0 = Fn5968(m, i, h)
	a = m.M
	b = m.StepsLeft
	d = a0
a:
	m.G0 = e + 16
	w = d
	goto l
p:
	if uint32(o) < 1044816030 {
		d = float64(1)
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn5968(m, c, float64(0))
	a = m.M
	b = m.StepsLeft
	d = aZ
	goto a
s:
	m.StepsLeft = b - 1
	a3 = Fn5970(m, i, h, 1)
	a = m.M
	b = m.StepsLeft
	d = a3
	goto a
r:
	m.StepsLeft = b - 1
	a2 = Fn5968(m, i, h)
	a = m.M
	b = m.StepsLeft
	d = base.F64_neg(a2)
	goto a
q:
	m.StepsLeft = b - 1
	a1 = Fn5970(m, i, h, 1)
	a = m.M
	b = m.StepsLeft
	d = base.F64_neg(a1)
	goto a
m:
	p = 0
	af = m.G1
	if af == 2 {
		goto t
	}
	x = w
	z = p
	A = p
u:
	am = m.G1
	if am == 2 {
		goto v
	}
	r = p
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	g = z
	s = A
y:
	aw = m.G1
	B = 0
	if base.B2i32(aw == B)|base.B2i32(r == B) != 0 {
		goto z
	}
	f = g
A:
	az = m.G1
	if az == 0 {
		goto B
	}
C:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 1
	aM = m.G1
	if aM == G {
		J = w
		I = G
		goto b
	}
	H = F
	goto n
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	a4 = *(*float64)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = a4
	z = al
	A = ak
	goto u
d:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = E
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*float64)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	F = 0
	goto c
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = as
	goto w
x:
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	g = av
	s = au
	goto y
z:
	m.StepsLeft = b - 1
	ax = Fn1440(m, g, s, 4, 16)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		D = g
		E = 0
		goto d
	}
	f = ax
	goto A
B:
	*(*float64)(unsafe.Add(a, uint32(f+8))) = x
	goto C
D:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	aB = m.G1
	if aB == C {
		D = f
		E = C
		goto d
	}
	goto E
F:
	F = f
	goto c
o:
	m.StepsLeft = b
	return H
}
func Fn2595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, f, T, U, g, h, V, W, X, Y, Z, aa int32
	var ab, i, ac, x, ad, ae, af, j, ag, ah, ai, aj, ak, k, al, am int32
	var y, z, an, ao, ap, aq, ar, as, at, l, au, av, aw, d, n, ax int32
	var A, ay, az, c, aA, aB, B, aC, aD, C, D, aE, aF, aG, aH, aI int32
	var aJ, o, aK, aL, aM, E, F, aN, G, aO, H, aP, aQ, aR, aS, aT int32
	var aU, p, aV, aW, aX int32
	var aY, q, aZ, r, e, s, I, J, K, a0, L, t, u, a1, v, N float64
	var w int64
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
	h = l1
	q = float64(0)
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	i = 0
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(i == x) != 0 {
		goto i
	}
	r = q
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	u = r
l:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	G = g
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*float64)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = T
	h = U
	q = aY
	goto f
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = N
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return 0
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = ab
	goto h
i:
	m.StepsLeft = b - 1
	aZ = Fn2868(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		N = q
		H = 0
		goto a
	}
	r = aZ
	goto j
k:
	e = base.F64_abs(r)
	w = base.I64_reinterpret_f64(e)
	if uint64(w) <= 4604418530035630079 {
		goto p
	}
	if uint64(w) <= 4649454526309335039 {
		goto q
	}
	m.StepsLeft = b - 1
	a0 = Fn5972(m, e)
	a = m.M
	b = m.StepsLeft
	L = a0
r:
	t = L
b:
	u = t
	goto l
p:
	if uint64(w) < 4490088828488384512 {
		L = float64(1)
		goto r
	}
	m.StepsLeft = b - 1
	s = Fn5979(m, e)
	a = m.M
	b = m.StepsLeft
	I = float64(1)
	J = base.F64_add(s, I)
	t = base.F64_add(base.F64_div(base.F64_mul(s, s), base.F64_add(J, J)), I)
	goto b
q:
	m.StepsLeft = b - 1
	K = Fn5978(m, e)
	a = m.M
	b = m.StepsLeft
	t = base.F64_mul(base.F64_add(K, base.F64_div(float64(1), K)), float64(0.5))
	goto b
m:
	j = 0
	ag = m.G1
	if ag == 2 {
		goto s
	}
	v = u
	y = j
	z = j
t:
	an = m.G1
	if an == 2 {
		goto u
	}
	l = j
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	d = y
	n = z
x:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(l == A) != 0 {
		goto y
	}
	c = d
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 1
	aN = m.G1
	if aN == F {
		N = u
		H = F
		goto a
	}
	G = E
	goto n
s:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ak)))
	a1 = *(*float64)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	v = a1
	y = am
	z = al
	goto t
d:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*float64)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	E = 0
	goto c
u:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	l = at
	goto v
w:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	d = aw
	n = av
	goto x
y:
	m.StepsLeft = b - 1
	ay = Fn1440(m, d, n, 4, 16)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		C = d
		D = 0
		goto d
	}
	c = ay
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c+8))) = v
	goto B
C:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	aC = m.G1
	if aC == B {
		C = c
		D = B
		goto d
	}
	goto D
E:
	E = c
	goto c
o:
	m.StepsLeft = b
	return G
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, j, ah, ai, k, l, aj, ak, al, am, an, ao int32
	var ap, n, aq, D, ar, as, e, E, F, at, o, au, av, aw, ax, ay int32
	var p, az, aA, G, H, aB, aC, aD, aE, aF, aG, aH, q, aI, aJ, aK int32
	var i, r, aL, I, aM, aN, f, aO, aP, J, aQ, aR, K, L, aS, aT int32
	var aU, aV, aW, aX, s, aY, aZ, a0, N, O, a1, P, a2, Q, a3, a4 int32
	var a5, a6, a7, a8, t, a9, ba, bb int32
	var bc, u, bd, d, be, bf, bg, R, S, T, bh, bi, g, v, bj, bk float64
	var bl, bm, bn, w, U, x, V, h, W, X, Y, Z, aa, c, y, bo float64
	var z, ab float64
	var A, B, bp, C int64
	ac = m.G1
	if ac == 2 {
		goto f
	}
	k = l0
	l = l1
	u = float64(0)
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	n = 0
i:
	aq = m.G1
	D = 0
	if base.B2i32(aq == D)|base.B2i32(n == D) != 0 {
		goto j
	}
	d = u
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	y = d
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	P = k
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*float64)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = ah
	l = ai
	u = bc
	goto g
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	m.StepsLeft = b
	return 0
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto i
j:
	m.StepsLeft = b - 1
	bd = Fn2868(m, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		ab = u
		Q = 0
		goto b
	}
	d = bd
	goto k
l:
	A = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if uint32(e-969) < 63 {
		goto q
	}
	if uint32(e) < 969 {
		goto r
	}
	if uint32(e) < 1033 {
		E = 0
		goto c
	}
	if A == -4503599627370496 {
		goto s
	}
	if e == 2047 {
		goto t
	}
	if A < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bf = Fn5977(m, 0)
	a = m.M
	b = m.StepsLeft
	c = bf
a:
	y = c
	goto m
c:
	bg = *(*float64)(unsafe.Add(a, _consts[35]))
	R = *(*float64)(unsafe.Add(a, _consts[36]))
	S = base.F64_add(base.F64_mul(d, bg), R)
	T = base.F64_sub(S, R)
	bh = *(*float64)(unsafe.Add(a, _consts[37]))
	bi = *(*float64)(unsafe.Add(a, _consts[38]))
	g = base.F64_add(base.F64_mul(T, bh), base.F64_add(base.F64_mul(T, bi), d))
	v = base.F64_mul(g, g)
	bj = *(*float64)(unsafe.Add(a, _consts[39]))
	bk = *(*float64)(unsafe.Add(a, _consts[40]))
	bl = *(*float64)(unsafe.Add(a, _consts[41]))
	bm = *(*float64)(unsafe.Add(a, _consts[42]))
	B = base.I64_reinterpret_f64(S)
	F = base.I32_wrap_i64(B) << 4 & 2032
	bn = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	w = base.F64_add(base.F64_mul(base.F64_mul(v, v), base.F64_add(base.F64_mul(g, bj), bk)), base.F64_add(base.F64_mul(v, base.F64_add(base.F64_mul(g, bl), bm)), base.F64_add(bn, g)))
	bp = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	C = bp + B<<45
	if E == 0 {
		goto v
	}
	aa = base.F64_reinterpret_i64(C)
	c = base.F64_add(base.F64_mul(aa, w), aa)
	goto a
q:
	E = e
	goto c
r:
	c = float64(1)
	goto a
s:
	c = float64(0)
	goto a
t:
	c = base.F64_add(d, float64(1))
	goto a
u:
	m.StepsLeft = b - 1
	be = Fn5976(m, 0)
	a = m.M
	b = m.StepsLeft
	c = be
	goto a
v:
	if B&2147483648 == 0 {
		goto w
	}
	x = base.F64_reinterpret_i64(C + 4602678819172646912)
	V = base.F64_mul(x, w)
	h = base.F64_add(V, x)
	if base.F64_lt(h, float64(1)) != 0 {
		goto x
	}
	Y = h
y:
	Z = base.F64_mul(Y, float64(2.2250738585072014e-308))
z:
	c = Z
	goto a
w:
	U = base.F64_reinterpret_i64(C - 4544132024016830464)
	Z = base.F64_mul(base.F64_add(base.F64_mul(U, w), U), float64(5.486124068793689e+303))
	goto z
x:
	W = float64(1)
	X = base.F64_add(h, W)
	Y = base.F64_add(base.F64_add(X, base.F64_add(base.F64_add(V, base.F64_sub(x, h)), base.F64_add(h, base.F64_sub(W, X)))), float64(-1))
	goto y
n:
	o = 0
	au = m.G1
	if au == 2 {
		goto A
	}
	z = y
	G = o
	H = o
B:
	aB = m.G1
	if aB == 2 {
		goto C
	}
	q = o
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	i = G
	r = H
F:
	aL = m.G1
	I = 0
	if base.B2i32(aL == I)|base.B2i32(q == I) != 0 {
		goto G
	}
	f = i
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
J:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(q == 1) != 0 {
		goto K
	}
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	a1 = m.G1
	if a1 == O {
		ab = y
		Q = O
		goto b
	}
	P = N
	goto o
A:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ay)))
	bo = *(*float64)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	z = bo
	G = aA
	H = az
	goto B
e:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	N = 0
	goto d
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	q = aH
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, _consts[34]))
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	i = aK
	r = aJ
	goto F
G:
	m.StepsLeft = b - 1
	aM = Fn1440(m, i, r, 4, 16)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		K = i
		L = 0
		goto e
	}
	f = aM
	goto H
I:
	*(*float64)(unsafe.Add(a, uint32(f+8))) = z
	goto J
K:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	J = 1
	aQ = m.G1
	if aQ == J {
		K = f
		L = J
		goto e
	}
	goto L
M:
	N = f
	goto d
p:
	m.StepsLeft = b
	return P
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, j, Q, R, k, l, S, T, U, V, W, X int32
	var Y, n, Z, y, aa, ab, ac, e, o, ad, ae, p, af, ag, ah, ai int32
	var aj, q, ak, al, z, A, am, an, ao, ap, aq, ar, as, r, at, au int32
	var av, g, s, aw, B, ax, ay, f, az, aA, C, aB, aC, D, E, aD int32
	var aE, aF, aG, aH, aI, t, aJ, aK, aL, F, G, aM, H, aN, I, aO int32
	var aP, aQ, aR, aS, aT, u, aU, aV, aW int32
	var aX, v, aY, c, aZ, h, i, a0, a1, a2, a3, d, w, a4, x, J float64
	K = m.G1
	if K == 2 {
		goto e
	}
	k = l0
	l = l1
	v = float64(0)
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	n = 0
h:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	c = v
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	w = c
l:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	H = k
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = Q
	l = R
	v = aX
	goto f
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto h
i:
	m.StepsLeft = b - 1
	aY = Fn2868(m, l)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		J = v
		I = 0
		goto b
	}
	c = aY
	goto j
k:
	ac = m.G0
	e = ac - 16
	m.G0 = e
	o = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(o) <= 1072243195 {
		goto p
	}
	if 2146435072 <= uint32(o) {
		goto q
	}
	m.StepsLeft = b - 1
	ad = Fn5969(m, c, e)
	a = m.M
	b = m.StepsLeft
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = *(*float64)(unsafe.Add(a, uint32(e)))
	switch ad&3 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	a0 = Fn5970(m, i, h, 1)
	a = m.M
	b = m.StepsLeft
	d = a0
a:
	m.G0 = e + 16
	w = d
	goto l
p:
	if uint32(o) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn5970(m, c, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	d = aZ
	goto a
q:
	d = base.F64_sub(c, c)
	goto a
t:
	m.StepsLeft = b - 1
	a3 = Fn5968(m, i, h)
	a = m.M
	b = m.StepsLeft
	d = base.F64_neg(a3)
	goto a
s:
	m.StepsLeft = b - 1
	a2 = Fn5970(m, i, h, 1)
	a = m.M
	b = m.StepsLeft
	d = base.F64_neg(a2)
	goto a
r:
	m.StepsLeft = b - 1
	a1 = Fn5968(m, i, h)
	a = m.M
	b = m.StepsLeft
	d = a1
	goto a
m:
	p = 0
	af = m.G1
	if af == 2 {
		goto u
	}
	x = w
	z = p
	A = p
v:
	am = m.G1
	if am == 2 {
		goto w
	}
	r = p
x:
	at = m.G1
	if at == 0 {
		goto y
	}
	g = z
	s = A
z:
	aw = m.G1
	B = 0
	if base.B2i32(aw == B)|base.B2i32(r == B) != 0 {
		goto A
	}
	f = g
B:
	az = m.G1
	if az == 0 {
		goto C
	}
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 1
	aM = m.G1
	if aM == G {
		J = w
		I = G
		goto b
	}
	H = F
	goto n
u:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	a4 = *(*float64)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = a4
	z = al
	A = ak
	goto v
d:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = E
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*float64)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	F = 0
	goto c
w:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = as
	goto x
y:
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	g = av
	s = au
	goto z
A:
	m.StepsLeft = b - 1
	ax = Fn1440(m, g, s, 4, 16)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		D = g
		E = 0
		goto d
	}
	f = ax
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(f+8))) = x
	goto D
E:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	aB = m.G1
	if aB == C {
		D = f
		E = C
		goto d
	}
	goto F
G:
	F = f
	goto c
o:
	m.StepsLeft = b
	return H
}
func Fn2601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, h, R, S, i, j, T, U, V, W, X, Y int32
	var Z, k, aa, y, ab, ac, ad, l, ae, af, ag, ah, ai, n, aj, ak int32
	var z, A, al, am, an, ao, ap, aq, ar, o, as, at, au, f, p, av int32
	var B, aw, ax, d, ay, az, C, aA, aB, D, E, aC, aD, aE, aF, aG int32
	var aH, q, aI, aJ, aK, F, G, aL, H, aM, I, aN, aO, aP, aQ, aR int32
	var aS, r, aT, aU, aV int32
	var aW, s, aX, e, g, t, c, aY, J, u, v, aZ, w, K float64
	var x int64
	L = m.G1
	if L == 2 {
		goto e
	}
	i = l0
	j = l1
	s = float64(0)
f:
	T = m.G1
	if T == 2 {
		goto g
	}
	k = 0
h:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(k == y) != 0 {
		goto i
	}
	e = s
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	v = e
l:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	H = i
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*float64)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = R
	j = S
	s = aW
	goto f
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
	goto h
i:
	m.StepsLeft = b - 1
	aX = Fn2868(m, j)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		K = s
		I = 0
		goto a
	}
	e = aX
	goto j
k:
	g = base.F64_copysign(float64(0.5), e)
	t = base.F64_abs(e)
	x = base.I64_reinterpret_f64(t)
	if uint64(x) <= 4649454526309335039 {
		goto p
	}
	m.StepsLeft = b - 1
	aY = Fn5972(m, t)
	a = m.M
	b = m.StepsLeft
	J = base.F64_mul(base.F64_add(g, g), aY)
q:
	u = J
b:
	v = u
	goto l
p:
	m.StepsLeft = b - 1
	c = Fn5979(m, t)
	a = m.M
	b = m.StepsLeft
	if !(uint64(x) <= 4607182418800017407) {
		u = base.F64_mul(g, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
		goto b
	}
	if uint64(x) < 4490088828488384512 {
		J = e
		goto q
	}
	u = base.F64_mul(g, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
	goto b
m:
	l = 0
	ae = m.G1
	if ae == 2 {
		goto r
	}
	w = v
	z = l
	A = l
s:
	al = m.G1
	if al == 2 {
		goto t
	}
	o = l
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	f = z
	p = A
w:
	av = m.G1
	B = 0
	if base.B2i32(av == B)|base.B2i32(o == B) != 0 {
		goto x
	}
	d = f
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 1
	aL = m.G1
	if aL == G {
		K = v
		I = G
		goto a
	}
	H = F
	goto n
r:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	aZ = *(*float64)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = aZ
	z = ak
	A = aj
	goto s
d:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*float64)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	F = 0
	goto c
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	o = ar
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	f = au
	p = at
	goto w
x:
	m.StepsLeft = b - 1
	aw = Fn1440(m, f, p, 4, 16)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		D = f
		E = 0
		goto d
	}
	d = aw
	goto y
z:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = w
	goto A
B:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	C = 1
	aA = m.G1
	if aA == C {
		D = d
		E = C
		goto d
	}
	goto C
D:
	F = d
	goto c
o:
	m.StepsLeft = b
	return H
}
func Fn2605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, k, Z, aa, l, n, ab, ac, ad, ae, af, ag int32
	var ah, o, ai, B, aj, ak, g, h, C, al, p, am, an, ao, ap, aq int32
	var q, ar, as, D, E, at, au, av, aw, ax, ay, az, r, aA, aB, aC int32
	var j, s, aD, F, aE, aF, i, aG, aH, G, aI, aJ, H, I, aK, aL int32
	var aM, aN, aO, aP, t, aQ, aR, aS, J, K, aT, L, aU, N, aV, aW int32
	var aX, aY, aZ, a0, u, a1, a2, a3 int32
	var a4, v, a5, c, f, d, w, e, O, P, a6, a7, Q, R, x, y float64
	var z, a8, A, S float64
	var T int64
	U = m.G1
	if U == 2 {
		goto g
	}
	l = l0
	n = l1
	v = float64(0)
h:
	ab = m.G1
	if ab == 2 {
		goto i
	}
	o = 0
j:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(o == B) != 0 {
		goto k
	}
	c = v
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	z = c
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	L = l
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = Z
	n = aa
	v = a4
	goto h
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = S
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
i:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	o = ah
	goto j
k:
	m.StepsLeft = b - 1
	a5 = Fn2868(m, n)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		S = v
		N = 0
		goto b
	}
	c = a5
	goto l
m:
	T = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(T)>>32)) & 2147483647
	if 1141899264 <= uint32(g) {
		goto r
	}
	if uint32(g) <= 1071382527 {
		goto s
	}
	f = base.F64_abs(c)
	if uint32(g) <= 1072889855 {
		goto t
	}
	if uint32(g) <= 1073971199 {
		goto u
	}
	d = base.F64_div(float64(-1), f)
	h = 3
a:
	w = base.F64_mul(d, d)
	e = base.F64_mul(w, w)
	O = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	P = base.F64_mul(w, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto v
	}
	C = h << 3
	a6 = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	a7 = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	Q = base.F64_sub(a6, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(O, P)), a7), d))
	if T < 0 {
		goto w
	}
	R = Q
x:
	x = R
c:
	y = x
d:
	z = y
	goto n
r:
	if base.F64_ne(c, c) != 0 {
		x = c
		goto c
	}
	y = base.F64_copysign(float64(1.5707963267948966), c)
	goto d
s:
	if 1044381696 <= uint32(g) {
		d = c
		h = -1
		goto a
	}
	x = c
	goto c
t:
	if !(uint32(g) <= 1072037887) {
		d = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		h = 1
		goto a
	}
	d = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	h = 0
	goto a
u:
	d = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	h = 2
	goto a
v:
	y = base.F64_sub(d, base.F64_mul(d, base.F64_add(O, P)))
	goto d
w:
	R = base.F64_neg(Q)
	goto x
o:
	p = 0
	am = m.G1
	if am == 2 {
		goto y
	}
	A = z
	D = p
	E = p
z:
	at = m.G1
	if at == 2 {
		goto A
	}
	r = p
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	j = D
	s = E
D:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(r == F) != 0 {
		goto E
	}
	i = j
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
H:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = 1
	aT = m.G1
	if aT == K {
		S = z
		N = K
		goto b
	}
	L = J
	goto p
y:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	a8 = *(*float64)(unsafe.Add(a, uint32(q)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	A = a8
	D = as
	E = ar
	goto z
f:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(t))) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	J = 0
	goto e
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = az
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, _consts[34]))
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	j = aC
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	aE = Fn1440(m, j, s, 4, 16)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		H = j
		I = 0
		goto f
	}
	i = aE
	goto F
G:
	*(*float64)(unsafe.Add(a, uint32(i+8))) = A
	goto H
I:
	m.StepsLeft = b - 1
	Fn4765(m, i)
	a = m.M
	b = m.StepsLeft
	G = 1
	aI = m.G1
	if aI == G {
		H = i
		I = G
		goto f
	}
	goto J
K:
	J = i
	goto e
q:
	m.StepsLeft = b
	return L
}
func Fn2625(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, s, f, t, u, g, h, v, w, x, y, z int32
	var A, B, i, C, D, j, E, k, d, c, F, G, l, H, I, J int32
	var K, L, N, O, P, Q, n, R, S, T int32
	e = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	g = e
	h = e
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	i = e
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	d = g
	c = h
f:
	F = m.G1
	if F == 0 {
		goto g
	}
h:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto i
	}
j:
	I = m.G1
	if I == 0 {
		goto k
	}
l:
	J = m.G1
	if J == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = u
	h = t
	goto b
n:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto d
e:
	D = m.G0
	j = D - 16
	m.G0 = j
	if uint32(l0) <= 111 {
		goto o
	}
	k = 0
p:
	d = k
	c = j
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[47])))
	k = E
	goto p
g:
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto h
i:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, H, I, J, K, L, k, N, O, P, l, f, u, Q, g, R int32
	var S, T, U, V, W, X, Y, v, w, Z, aa, ab, ac, ad, x, ae int32
	var af, c, y, ag, ah, ai, aj, ak, al, am, h, an, i, ao, ap, aq int32
	var d, ar, z, as, at, e, au, n, o, av, A, aw, ax, B, C, ay int32
	var az, aA, p, q, r, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ, E int32
	var aK, j, aL, aM, F, aN, G, aO, aP, aQ, aR, aS, aT, s, aU, aV int32
	var aW int32
	t = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	l = l0
	f = l1
	u = t
d:
	Q = m.G1
	if Q != 0 {
		goto e
	}
	g = f<<2 + 8
f:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto g
	}
	v = t
h:
	if base.B2i32(R == 0)|base.B2i32(v == 0) != 0 {
		goto i
	}
	j = g
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	m.StepsLeft = b
	return 0
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = N
	f = O
	u = P
	goto d
e:
	g = u
	goto f
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Y
	goto h
i:
	w = 0
	Z = m.G1
	if Z == 2 {
		goto m
	}
	c = g
	y = w
n:
	ag = m.G1
	if ag == 2 {
		goto o
	}
	h = w
p:
	an = m.G1
	if an != 0 {
		goto q
	}
	i = base.B2i32(c < 0)
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	d = i
t:
	ar = m.G1
	z = 0
	if base.B2i32(ar == z)|base.B2i32(h == z) != 0 {
		goto u
	}
	e = c
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	n = e
	o = d
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	B = n
	C = o
B:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		goto l
	}
	j = E
	goto j
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ae
	y = af
	goto n
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	E = 0
	goto b
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto p
q:
	i = y
	goto r
s:
	if i != 0 {
		n = c
		o = i
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+552)))
	d = aq
	goto t
u:
	m.StepsLeft = b - 1
	as = Fn1430(m, d, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		p = c
		q = d
		r = 0
		goto a
	}
	e = as
	goto v
w:
	if e == 0 {
		B = e
		C = d
		goto B
	}
	E = e
	goto b
y:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	A = 1
	aw = m.G1
	if aw == A {
		p = n
		q = o
		r = A
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = B
		q = C
		r = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aM + 8
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	G = j + 4
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	m.StepsLeft = b
	return G
}
func Fn2635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, c, r, s, t, u, v, w, x, e int32
	var y, f, z, d, A, g, h, B, C, D, E, F, G, H, i, I int32
	var J, K, L, N int32
	j = m.G1
	if j == 2 {
		goto b
	}
	c = l0
c:
	r = m.G1
	if r == 2 {
		goto d
	}
	e = 0
e:
	y = m.G1
	if y == 0 {
		goto f
	}
	d = c
g:
	A = m.G1
	g = 0
	if base.B2i32(A == g)|base.B2i32(e == g) != 0 {
		goto h
	}
i:
	C = m.G1
	if C == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q
	goto c
k:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(F))) = H + i
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + i
	m.StepsLeft = b
	return 0
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto e
f:
	if c&1 != 0 {
		goto l
	}
	if c == 0 {
		goto a
	}
	if c&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 10 {
		goto a
	}
	m.StepsLeft = b
	return int32(uint32(f&8192) >> 13)
l:
	m.StepsLeft = b
	return base.B2i32(1 < c)
a:
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	d = z
	goto g
h:
	h = 0
	m.StepsLeft = b - 1
	Fn1016(m, d, 16811042, h)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, I, J, K, L, N, t, O, P, g, u, Q, R, S, T, U int32
	var V, W, v, X, Y, l, h, Z, w, n, aa, ab, ac, ad, ae, e int32
	var af, ag, ah, ai, aj, ak, d, i, o, j, x, y, al, am, an, ao int32
	var ap, aq, ar, z, as, at, A, k, b, au, B, av, C, p, q, D int32
	var aw, E, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, f, aJ int32
	var aK, aL, aM, aN, F, G, aO, r, aP, aQ, aR, aS, aT, aU, aV, H int32
	var aW, aX, aY int32
	var aZ float64
	_ = ax
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	g = l0
	u = s
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	v = s
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	h = u
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(v == w) != 0 {
		goto i
	}
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = O
	u = P
	goto d
l:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = W
	goto f
g:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	aZ = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	*(*float64)(unsafe.Add(a, uint32(l))) = aZ
	h = l
	goto h
i:
	n = 0
	aa = m.G1
	if aa == 2 {
		goto m
	}
	d = g
	i = 24
	o = 16833216
	j = h
	x = n
	y = n
n:
	al = m.G1
	if al == 2 {
		goto o
	}
	z = n
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	k = x
	b = y
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	q = i
	D = k
t:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(z == E) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		goto w
	}
a:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto l
	}
	goto j
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = af
	i = ag
	o = ah
	j = ai
	x = ak
	y = aj
	goto n
y:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	goto b
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto p
q:
	at = m.G0
	A = at - 32
	m.G0 = A
	k = base.B2i32(d == 0)
	b = A
	goto r
s:
	if k == 0 {
		goto z
	}
	B = k
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	av = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2337
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if d != 0 {
		goto B
	}
	p = C
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = b + 4
	D = B
	goto t
z:
	if i <= 0 {
		goto a
	}
	B = -1
	goto A
B:
	p = i - 1
	goto C
u:
	m.StepsLeft = c - 1
	ax = Fn3926(m, q, o, j)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	goto v
w:
	if d == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	goto a
x:
	m.G0 = b + 32
	goto b
k:
	F = 32
	m.StepsLeft = c - 1
	G = Fn6040(m, g, F)
	a = m.M
	c = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO == F {
		goto D
	}
	r = 0
E:
	if r != 0 {
		goto F
	}
G:
	m.G0 = h + 16
	m.StepsLeft = c
	return g
D:
	r = G
	goto E
F:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aP)
	goto G
}
func Fn2734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, u, L, N, e, g, O, P, Q, R, S, T int32
	var U, h, V, v, k, W, X, Y, Z, aa, l, ab, ac, ad, c, w int32
	var x, ae, af, ag, ah, ai, aj, ak, n, al, am, an, y, ao, o, p int32
	var ap, z, aq, ar, d, as, at, au, av, A, aw, ax, B, C, ay, az int32
	var aA, aB, aC, aD, q, aE, aF, aG, i, aH, f, aI, aJ, D, aK, j int32
	var aL, aM, aN, E, aO, r, s, t, aP, aQ, aR, aS, aT, aU, F, aV int32
	var aW, aX int32
	G = m.G1
	if G == 2 {
		goto f
	}
	e = l0
	g = l1
g:
	O = m.G1
	if O == 2 {
		goto h
	}
	h = 0
i:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(h == v) != 0 {
		goto j
	}
	f = g
k:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	j = e
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto n
	}
	E = j
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = L
	g = N
	goto g
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
	return 0
h:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
	goto i
j:
	k = 0
	W = m.G1
	if W == 2 {
		goto q
	}
	c = g
	w = k
	x = k
r:
	ae = m.G1
	if ae == 2 {
		goto s
	}
	n = k
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	o = w
	p = x
v:
	ap = m.G1
	z = 0
	if base.B2i32(ap == z)|base.B2i32(n == z) != 0 {
		goto w
	}
	d = o
x:
	as = m.G1
	if as == 0 {
		goto y
	}
z:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
B:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aH = m.G1
	if aH == 1 {
		r = e
		s = g
		t = 0
		goto b
	}
	f = i
	goto k
q:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ab
	w = ad
	x = ac
	goto r
e:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = C
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	i = 0
	goto a
s:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto t
u:
	if c&1 != 0 {
		goto D
	}
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 10 {
		goto c
	}
	i = c
	goto a
D:
	i = c
	goto a
c:
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	y = an + 8
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	o = y
	p = ao
	goto v
w:
	m.StepsLeft = b - 1
	aq = Fn2843(m, c, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		B = o
		C = 0
		goto e
	}
	d = aq
	goto x
y:
	if d&1 == 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = p
	i = d
	goto a
d:
	goto z
E:
	if d == 0 {
		goto d
	}
	if d&2 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&31 != 10 {
		goto d
	}
	goto F
A:
	m.StepsLeft = b - 1
	Fn2844(m, c, 16811085, 16784433, d)
	a = m.M
	b = m.StepsLeft
	A = 1
	aw = m.G1
	if aw == A {
		B = d
		C = A
		goto e
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	aJ = Fn2708(m, e, f)
	a = m.M
	b = m.StepsLeft
	D = 1
	aK = m.G1
	if aK == D {
		r = e
		s = f
		t = D
		goto b
	}
	j = aJ
	goto m
n:
	m.StepsLeft = b - 1
	aM = Fn2701(m, j, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		r = j
		s = f
		t = 2
		goto b
	}
	E = aM
	goto o
p:
	m.StepsLeft = b
	return E
}
func Fn2735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, y, ab, ac, g, h, ad, ae, af, ag, ah, ai int32
	var aj, k, ak, z, l, al, am, an, ao, ap, n, aq, ar, as, c, A int32
	var B, at, au, av, aw, ax, ay, az, o, aA, aB, aC, C, aD, p, q int32
	var aE, D, aF, aG, d, aH, aI, aJ, aK, E, aL, aM, F, G, aN, aO int32
	var aP, aQ, aR, aS, r, aT, aU, aV, i, aW, s, aX, aY, H, aZ, e int32
	var a0, t, u, I, a1, v, J, K, a2, L, N, O, w, x, P, a3 int32
	var Q, f, j, R, S, T, U, a4, a5, a6, a7, a8, a9, V, ba, bb int32
	var bc int32
	W = m.G1
	if W == 2 {
		goto j
	}
	g = l0
	h = l1
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	k = 0
m:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(k == z) != 0 {
		goto n
	}
	s = h
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	e = g
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = ab
	h = ac
	goto k
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	m.StepsLeft = b
	return 0
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto m
n:
	l = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	c = h
	A = l
	B = l
t:
	at = m.G1
	if at == 2 {
		goto u
	}
	o = l
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	p = A
	q = B
x:
	aE = m.G1
	D = 0
	if base.B2i32(aE == D)|base.B2i32(o == D) != 0 {
		goto y
	}
	d = p
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		T = h
		U = 0
		goto f
	}
	s = i
	goto o
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aq
	A = as
	B = ar
	goto t
g:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	i = 0
	goto b
u:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = az
	goto v
w:
	if c&1 != 0 {
		goto F
	}
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 10 {
		goto c
	}
	i = c
	goto b
F:
	i = c
	goto b
c:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	C = aC + 8
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	p = C
	q = aD
	goto x
y:
	m.StepsLeft = b - 1
	aF = Fn2843(m, c, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		F = p
		G = 0
		goto g
	}
	d = aF
	goto z
A:
	if d&1 == 0 {
		goto G
	}
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = q
	i = d
	goto b
d:
	goto B
G:
	if d == 0 {
		goto d
	}
	if d&2 != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI&31 != 10 {
		goto d
	}
	goto H
C:
	m.StepsLeft = b - 1
	Fn2844(m, c, 16811085, 16784433, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aL = m.G1
	if aL == E {
		F = d
		G = E
		goto g
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	aY = Fn2708(m, g, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	aZ = m.G1
	if aZ == H {
		T = s
		U = H
		goto f
	}
	e = aY
	goto q
r:
	if e&1 != 0 {
		goto I
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t&16384 == 0 {
		goto J
	}
	v = 1
	J = t & 229376
	if J == 0 {
		f = v
		goto a
	}
	K = e + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 == 0 {
		goto K
	}
	j = 0
e:
	R = j
L:
	if R != 0 {
		goto M
	}
	S = 6
N:
	m.StepsLeft = b
	return S
I:
	R = base.B2i32(e == 1)
	goto L
a:
	j = f
	goto e
h:
	f = 1
	goto a
i:
	x = w<<2 + O - 4
	P = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a3 != 0 {
		goto P
	}
	Q = P - 1
	if Q != 0 {
		x = x - 4
		P = Q
		goto O
	}
	goto h
K:
	if J == 32768 {
		f = v
		goto a
	}
	N = int32(uint32(t)>>15) & 7
	if N == 0 {
		f = v
		goto a
	}
	O = K
	w = N
	goto i
Q:
	L = 1
	if u != L {
		O = I
		w = u
		goto i
	}
	f = L
	goto a
J:
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if u == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		goto Q
	}
	j = 0
	goto e
P:
	j = 0
	goto e
M:
	S = 0
	goto N
}
func Fn2736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, y, ab, ac, g, h, ad, ae, af, ag, ah, ai int32
	var aj, k, ak, z, l, al, am, an, ao, ap, n, aq, ar, as, c, A int32
	var B, at, au, av, aw, ax, ay, az, o, aA, aB, aC, C, aD, p, q int32
	var aE, D, aF, aG, d, aH, aI, aJ, aK, E, aL, aM, F, G, aN, aO int32
	var aP, aQ, aR, aS, r, aT, aU, aV, i, aW, s, aX, aY, H, aZ, e int32
	var a0, t, u, I, a1, v, J, K, a2, L, N, O, w, x, P, a3 int32
	var Q, f, j, R, S, T, U, a4, a5, a6, a7, a8, a9, V, ba, bb int32
	var bc int32
	W = m.G1
	if W == 2 {
		goto j
	}
	g = l0
	h = l1
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	k = 0
m:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(k == z) != 0 {
		goto n
	}
	s = h
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	e = g
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = ab
	h = ac
	goto k
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	m.StepsLeft = b
	return 0
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto m
n:
	l = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	c = h
	A = l
	B = l
t:
	at = m.G1
	if at == 2 {
		goto u
	}
	o = l
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	p = A
	q = B
x:
	aE = m.G1
	D = 0
	if base.B2i32(aE == D)|base.B2i32(o == D) != 0 {
		goto y
	}
	d = p
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		T = h
		U = 0
		goto f
	}
	s = i
	goto o
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aq
	A = as
	B = ar
	goto t
g:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	i = 0
	goto b
u:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = az
	goto v
w:
	if c&1 != 0 {
		goto F
	}
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 10 {
		goto c
	}
	i = c
	goto b
F:
	i = c
	goto b
c:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	C = aC + 8
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	p = C
	q = aD
	goto x
y:
	m.StepsLeft = b - 1
	aF = Fn2843(m, c, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		F = p
		G = 0
		goto g
	}
	d = aF
	goto z
A:
	if d&1 == 0 {
		goto G
	}
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = q
	i = d
	goto b
d:
	goto B
G:
	if d == 0 {
		goto d
	}
	if d&2 != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI&31 != 10 {
		goto d
	}
	goto H
C:
	m.StepsLeft = b - 1
	Fn2844(m, c, 16811085, 16784433, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aL = m.G1
	if aL == E {
		F = d
		G = E
		goto g
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	aY = Fn2708(m, g, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	aZ = m.G1
	if aZ == H {
		T = s
		U = H
		goto f
	}
	e = aY
	goto q
r:
	if e&1 != 0 {
		goto I
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t&16384 == 0 {
		goto J
	}
	v = 1
	J = t & 229376
	if J == 0 {
		f = v
		goto a
	}
	K = e + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 == 0 {
		goto K
	}
	j = 0
e:
	R = j
L:
	if R != 0 {
		goto M
	}
	S = 0
N:
	m.StepsLeft = b
	return S
I:
	R = base.B2i32(e == 1)
	goto L
a:
	j = f
	goto e
h:
	f = 1
	goto a
i:
	x = w<<2 + O - 4
	P = w
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a3 != 0 {
		goto P
	}
	Q = P - 1
	if Q != 0 {
		x = x - 4
		P = Q
		goto O
	}
	goto h
K:
	if J == 32768 {
		f = v
		goto a
	}
	N = int32(uint32(t)>>15) & 7
	if N == 0 {
		f = v
		goto a
	}
	O = K
	w = N
	goto i
Q:
	L = 1
	if u != L {
		O = I
		w = u
		goto i
	}
	f = L
	goto a
J:
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if u == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		goto Q
	}
	j = 0
	goto e
P:
	j = 0
	goto e
M:
	S = 6
	goto N
}
func Fn2755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, J, K, L, N, g, O, P, Q, R, c, l, v, w, S int32
	var T, U, V, W, X, Y, x, Z, aa, d, n, o, ab, y, z, ac int32
	var ad, ae, af, ag, e, ah, ai, aj, ak, al, h, p, i, q, r, am int32
	var an, ao, ap, aq, ar, as, s, at, A, au, av, t, aw, ax, u, ay int32
	var az, B, aA, C, aB, D, E, F, aC, aD, aE, aF, aG, aH, f, aI int32
	var aJ, aK, G, aL, H, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU, aV int32
	k = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	l = l1
	v = k
	w = k
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	x = k
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	n = v
	o = w
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(x == y) != 0 {
		goto i
	}
	H = c
j:
	aM = m.G1
	if aM == 0 {
		goto k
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
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = O
	l = P
	v = R
	w = Q
	goto d
l:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	x = Y
	goto f
g:
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 47
	n = d + 8
	o = d
	goto h
i:
	z = 0
	ac = m.G1
	if ac == 2 {
		goto m
	}
	h = 1633
	p = l
	i = c
	q = n
	r = z
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	s = z
p:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(s == A) != 0 {
		goto q
	}
	t = i
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	u = r
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	C = h
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aL = m.G1
	if aL == 1 {
		goto l
	}
	H = G
	goto j
m:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah
	p = al
	i = ai
	q = aj
	r = ak
	goto n
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = F
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	G = 0
	goto a
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn1459(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		D = i
		E = r
		F = 0
		goto b
	}
	t = au
	goto r
s:
	m.StepsLeft = b - 1
	ax = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	u = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn4446(m, h, p, t, q, 0, u)
	a = m.M
	b = m.StepsLeft
	B = 1
	aA = m.G1
	if aA == B {
		D = t
		E = u
		F = B
		goto b
	}
	C = az
	goto v
w:
	G = C
	goto a
k:
	m.G0 = o + 16
	m.StepsLeft = b
	return H
}
func Fn2783(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, h, b, w, x, y, z, A int32
	var B, C, i, D, j, d, k, E, F, G, l, H, I, n, e, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	f = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	h = l0
	b = l1
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = f
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	d = h
	k = f
g:
	E = m.G1
	if E == 0 {
		goto h
	}
i:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto j
	}
	n = d
k:
	e = n
a:
	J = m.G1
	if J == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	b = v
	goto c
m:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = c
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	if b&1 == 0 {
		d = 2
		k = base.B2i32(b == 0)
		goto g
	}
	j = 1
	m.StepsLeft = c
	return 65 - base.I32_clz(b>>(uint(j)%32)^b>>31)<<(uint(j)%32)
h:
	if k != 0 {
		e = d
		goto a
	}
	if b&2 != 0 {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&31 != 10 {
		e = d
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	H = Fn428(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto m
	}
	n = H
	goto k
l:
	m.StepsLeft = c
	return e
}
func Fn2787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, r, i, N, O, P, Q, R, S int32
	var T, j, U, V, W, s, X, Y, t, e, Z, u, aa, ab, f, ac int32
	var g, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, h, k, l int32
	var n, o, v, ao, ap, aq, ar, as, at, au, w, av, aw, p, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, z, A int32
	var aK, B, aL, C, D, aM, aN, aO, aP, aQ, aR, E, aS, aT, aU int32
	F = m.G1
	if F == 2 {
		goto c
	}
	r = l0
	i = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = 0
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = r
h:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	f = e
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(j == 1) != 0 {
		goto k
	}
	B = f
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	i = L
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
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
	j = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	s = Fn4907(m, W)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
	t = 0
o:
	e = t
	goto h
n:
	X = *(*int32)(unsafe.Add(a, uint32(s+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+20)))
	t = Y
	goto o
i:
	m.StepsLeft = b - 1
	aa = Fn4347(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = e
		D = 0
		goto a
	}
	f = aa
	goto j
k:
	g = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	h = i
	k = f
	l = g
	n = g
	o = 1730
	v = g
q:
	ao = m.G1
	if ao == 2 {
		goto r
	}
	w = g
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	p = v
u:
	ax = m.G1
	x = 0
	if base.B2i32(ax == x)|base.B2i32(w == x) != 0 {
		goto v
	}
	y = h
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aK = m.G1
	if aK == A {
		C = f
		D = A
		goto a
	}
	B = z
	goto l
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = ai
	k = aj
	l = ak
	n = al
	o = am
	v = an
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	z = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto s
t:
	m.StepsLeft = b - 1
	aw = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	p = aw
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn869(m, h, k, l, n, o, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	y = ay
	goto w
x:
	z = y
	goto b
m:
	m.StepsLeft = b
	return B
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, q, r, s, t, b, u, v, w, x, y, z, A, e int32
	var B, f, g, h, i, C, d, D, j, k, E, F, G, H, I, J int32
	var K, l, L, N, O, P, Q int32
	n = m.G1
	if n == 2 {
		goto b
	}
	b = l0
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	e = 0
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	d = b
g:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(e == j) != 0 {
		goto h
	}
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	b = t
	goto c
k:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(I))) = K + l
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + l
	m.StepsLeft = c
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto e
f:
	f = 1
	if b&f != 0 {
		goto l
	}
	if b == 0 {
		goto a
	}
	if b&2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&31 != 10 {
		goto a
	}
	h = base.B2i32(g&8192 == 0)
m:
	if h != 0 {
		goto n
	}
	i = b
o:
	m.StepsLeft = c
	return i
a:
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	d = C
	goto g
l:
	h = int32(uint32(b) >> 31)
	goto m
n:
	i = f
	goto o
h:
	k = 0
	m.StepsLeft = c - 1
	Fn1016(m, d, 16811042, k)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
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
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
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
	f = v
	c = w
	j = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn5050(m, f, 140, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn2816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, e, c, k, x, y, z int32
	var A, B, C, D, g, E, F, l, d, G, n, H, I, J, h, K int32
	var L, N, o, O, P, Q, R, S, T, i, U, V, W int32
	_ = K
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = l0
	c = l1
	k = j
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = j
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	d = k
g:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(g == n) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
k:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	N = m.G1
	if N == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = u
	c = v
	k = w
	goto c
a:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto e
f:
	F = m.G0
	l = F - 16
	m.G0 = l
	d = l
	goto g
h:
	m.StepsLeft = b - 1
	Fn2811(m, c, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		o = 0
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto k
l:
	h = 1
	m.StepsLeft = b - 1
	K = Fn5050(m, c, 3217, h, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == h {
		o = h
		goto a
	}
	goto m
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn2818(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, P, Q, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac int32
	var n, ad, v, ae, af, ag, w, ah, ai, aj, x, ak, al, am, an, ao int32
	var y, ap, aq, c, z, ar, as, at, au, av, aw, ax, e, ay, az, j int32
	var aA, aB, aC, A, B, C, o, p, aD, D, aE, aF, f, aG, aH, aI int32
	var E, aJ, q, aK, F, r, aL, aM, k, aN, aO, aP, G, s, aQ, aR int32
	var l, aS, aT, aU, t, H, aV, aW, aX, g, h, i, aY, aZ, a0, a1 int32
	var a2, a3, I, a4, a5, a6, J, K, a7, L, a8, N, a9, ba, bb, bc int32
	var bd, O, be, bf, bg, bh, bi int32
	u = 0
	P = m.G1
	if P == 2 {
		goto f
	}
	d = l0
g:
	W = m.G1
	if W == 2 {
		goto h
	}
	n = u
i:
	ad = m.G1
	if ad != 0 {
		goto j
	}
	v = base.B2i32(d == 0)
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
m:
	ag = m.G1
	w = 0
	if base.B2i32(ag == w)|base.B2i32(n == w) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
q:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	L = d
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto g
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + O
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = d
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + O
	m.StepsLeft = b
	return 0
h:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto i
j:
	v = u
	goto k
l:
	if v != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&31 == 2 {
		goto q
	}
c:
	goto m
n:
	m.StepsLeft = b - 1
	Fn1019(m, d, 2)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = 0
	ak = m.G1
	if ak == 2 {
		goto u
	}
	c = d
	z = x
v:
	ar = m.G1
	if ar == 2 {
		goto w
	}
	e = x
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	j = z
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	p = j
B:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(e == D) != 0 {
		goto C
	}
	f = p
D:
	aG = m.G1
	if aG|f == 0 {
		t = c
		H = f
		goto E
	}
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	q = c
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	F = q
	r = f
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	k = F
K:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
	G = k
	s = r
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
	l = G
Q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	t = l
	H = s
E:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
V:
	aX = m.G1
	if aX == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	a7 = m.G1
	if a7 == K {
		N = K
		goto b
	}
	L = J
	goto s
u:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ap
	z = aq
	goto v
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	J = 0
	goto d
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = ax
	goto x
y:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = az
	goto z
A:
	if j == 0 {
		goto X
	}
Y:
	aC = base.B2i32(c == 0)
	if c == 0 {
		o = aC
		goto e
	}
	A = c & 3
	if A != 0 {
		o = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = base.B2i32(B&8223 == 8194)
	if B&8223 == 8194 {
		G = c
		s = C
		goto O
	}
	o = C
e:
	p = o
	goto B
X:
	aB = *(*int32)(unsafe.Add(a, _consts[48]))
	if aB != c {
		F = c
		r = j
		goto I
	}
	goto Y
C:
	m.StepsLeft = b - 1
	aE = Fn4989(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		g = c
		h = p
		i = 0
		goto a
	}
	f = aE
	goto D
F:
	m.StepsLeft = b - 1
	aI = Fn2833(m, f, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aJ = m.G1
	if aJ == E {
		g = c
		h = f
		i = E
		goto a
	}
	q = aI
	goto G
H:
	J = q
	goto d
J:
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aM
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16794364, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = k
		h = r
		i = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	l = aR
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16794140, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = l
		h = s
		i = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn2832(m, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = t
		h = H
		i = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return L
}
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ag, ah, ai, aj, ak, i, al, am, an, ao, s, t, j, u, ap int32
	var aq, ar, as, at, au, av, v, aw, I, J, ax, ay, az, aA, aB, K int32
	var aC, aD, c, L, aE, aF, aG, aH, aI, aJ, aK, d, aL, aM, k, aN int32
	var aO, aP, N, O, P, w, x, aQ, Q, aR, aS, e, aT, aU, aV, R int32
	var aW, y, aX, S, z, aY, aZ, l, a0, a1, a2, T, A, a3, a4, n int32
	var a5, a6, a7, B, U, a8, a9, ba, f, g, h, bb, bc, bd, be, bf int32
	var bg, V, bh, bi, bj, W, bk, o, bl, bm, bn, bo, C, bp, bq, br int32
	var bs, bt, bu, p, bv, bw, bx, by, D, E, F, G, bz, bA, bB, bC int32
	var bD, bE, bF, X, bG, Y, Z, bH, bI, bJ, aa, bK, bL, ab, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, q, bU, bV, bW, ac, bX, bY, ad, ae, af int32
	var bZ, b0, b1, b2, b3, b4, r, b5, b6, b7 int32
	_ = bM
	H = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	s = l0
	t = l1
	j = l2
	u = H
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	v = H
i:
	aw = m.G1
	I = 0
	if base.B2i32(aw == I)|base.B2i32(v == I) != 0 {
		goto j
	}
	o = j
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	C = u
m:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(v == 1) != 0 {
		goto n
	}
o:
	bY = m.G1
	if bY == 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = al
	t = ao
	j = am
	u = an
	goto g
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = af
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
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
	v = av
	goto i
j:
	J = 0
	ax = m.G1
	if ax == 2 {
		goto q
	}
	c = j
	L = J
r:
	aE = m.G1
	if aE == 2 {
		goto s
	}
	d = J
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	k = L
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	x = k
x:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(d == Q) != 0 {
		goto y
	}
	e = x
z:
	aT = m.G1
	if aT|e == 0 {
		B = c
		U = e
		goto A
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	y = c
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	S = y
	z = e
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	l = S
G:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	T = l
	A = z
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	n = T
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
O:
	a7 = m.G1
	if a7 == 0 {
		goto P
	}
	B = n
	U = A
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		ad = j
		ae = u
		af = 0
		goto b
	}
	o = W
	goto k
q:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	aD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aC
	L = aD
	goto r
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = h
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	W = 0
	goto c
s:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto t
u:
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = aM
	goto v
w:
	if k == 0 {
		goto T
	}
U:
	aP = base.B2i32(c == 0)
	if c == 0 {
		w = aP
		goto d
	}
	N = c & 3
	if N != 0 {
		w = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = base.B2i32(O&8223 == 8194)
	if O&8223 == 8194 {
		T = c
		A = P
		goto K
	}
	w = P
d:
	x = w
	goto x
T:
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	if aO != c {
		S = c
		z = k
		goto E
	}
	goto U
y:
	m.StepsLeft = b - 1
	aR = Fn4989(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = c
		g = x
		h = 0
		goto a
	}
	e = aR
	goto z
B:
	m.StepsLeft = b - 1
	aV = Fn2833(m, e, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aW = m.G1
	if aW == R {
		f = c
		g = e
		h = R
		goto a
	}
	y = aV
	goto C
D:
	W = y
	goto c
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[18]))
	l = aZ
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16794364, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = l
		g = z
		h = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	n = a4
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16794140, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = n
		g = A
		h = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2832(m, B)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = B
		g = U
		h = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	bo = Fn4895(m, bn)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(bo != 0)
	goto m
n:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	D = o
	E = s
	F = t
	G = C
W:
	bz = m.G1
	if bz == 2 {
		goto X
	}
	X = 0
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
aa:
	bL = m.G1
	ab = 0
	if base.B2i32(bL == ab)|base.B2i32(X == ab) != 0 {
		goto ab
	}
e:
	ac = 1
	bX = m.G1
	if bX == ac {
		ad = o
		ae = C
		af = ac
		goto b
	}
	goto o
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = bv
	E = bw
	F = bx
	G = by
	goto W
ac:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	goto e
X:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	X = bF
	goto Y
Z:
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = Y + 8
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	bI = Fn4896(m, bH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y - -64))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK | 2048
	goto aa
ab:
	m.StepsLeft = b - 1
	bM = Fn5049(m, D, 3169, E, F, G)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ac
	}
	goto e
p:
	m.StepsLeft = b
	return o
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, l, G, H, n, o, I, J, K, L, N int32
	var O, P, p, Q, R, c, q, d, r, e, s, t, i, S, u, f int32
	var v, g, w, x, y, j, k, T, z, U, V, W, X, Y, Z, aa int32
	var ab, A, ac, ad, ae int32
	h = 0
	B = m.G1
	if B == 2 {
		goto e
	}
	n = h
	o = h
f:
	I = m.G1
	if I == 2 {
		goto g
	}
	p = h
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	j = n
	k = o
j:
	T = m.G1
	z = 0
	if base.B2i32(T == z)|base.B2i32(p == z) != 0 {
		goto k
	}
l:
	V = m.G1
	if V == 0 {
		goto m
	}
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = G
	o = H
	goto f
n:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	m.StepsLeft = b
	return
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	p = P
	goto h
i:
	R = m.G0
	c = R - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	if l0&3 != 0 {
		goto c
	}
	d = l0 + 4
a:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto o
	}
p:
	i = 0
q:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if l3 == 0 {
		goto d
	}
	if l3&3 != 0 {
		goto d
	}
	f = l3 + 4
b:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto r
	}
s:
	y = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = c
	k = S
	goto j
c:
	switch l0 {
	case 0:
		d = 17863916
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if l0&1 != 0 {
		goto w
	}
	q = 17865128
x:
	d = q
	goto a
v:
	d = 17863912
	goto a
u:
	d = 17863908
	goto a
w:
	q = 17863836
	goto x
o:
	e = r
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(e&3 == 0)&base.B2i32(s&8223 == 8194) != 0 {
		goto z
	}
	if s&31 != 28 {
		i = e
		goto q
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t != 0 {
		e = t
		goto y
	}
	goto p
d:
	switch l3 {
	case 0:
		f = 17863916
		goto b
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if l3&1 != 0 {
		goto C
	}
	u = 17865128
D:
	f = u
	goto b
B:
	f = 17863912
	goto b
A:
	f = 17863908
	goto b
C:
	u = 17863836
	goto D
r:
	g = v
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(g&3 == 0)&base.B2i32(w&8223 == 8194) != 0 {
		goto F
	}
	if w&31 != 28 {
		y = g
		goto t
	}
F:
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if x != 0 {
		g = x
		goto E
	}
	goto s
k:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16908764, j)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2870(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, d, h, i, G, H, I int32
	var J, K, L, N, j, O, l, P, Q, R, S, T, U, V, e, W int32
	var X, Y, Z, aa, ab, ac, ad, n, ae, af, o, ag, ah, ai, aj, ak int32
	var al, p, am, an, ao, ap, aq, q, ar, c, as, at, r, s, au, av int32
	var t, aw, u, v, ax, w, x, ay, az, aA, aB, aC, aD, k, aE, aF int32
	var aG int32
	f = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
	h = f
	i = f
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	j = f
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(j == l) != 0 {
		goto g
	}
	c = h
h:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto i
	}
	r = base.B2i32(c != 2)
j:
	if r != 0 {
		goto k
	}
	s = 1
l:
	if s != 0 {
		goto m
	}
	v = c
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = D
	h = F
	i = E
	goto d
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto f
g:
	P = m.G1
	if P == 2 {
		goto p
	}
	e = d
q:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto r
	}
	n = 0
s:
	if base.B2i32(W == 0)|base.B2i32(n == 0) != 0 {
		goto t
	}
	o = e
u:
	ag = m.G1
	if ag == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = m.G1
	if ar == 1 {
		w = h
		x = 0
		goto a
	}
	c = q
	goto h
p:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto q
w:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + p
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	q = 0
	goto b
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn2847(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto w
	}
	o = ae
	goto u
v:
	q = o
	goto b
i:
	r = i
	goto j
k:
	s = as
	goto l
m:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	u = c
y:
	v = u
	goto n
x:
	m.StepsLeft = b - 1
	av = Fn2845(m, d, 5, 16831442, 3361)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		w = c
		x = t
		goto a
	}
	u = av
	goto y
o:
	m.StepsLeft = b
	return v
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, g, u, v, e, h, w, x, y, z, A, B int32
	var C, i, D, E, j, c, F, G, H, I, J, k, l, K, d, f int32
	var L, n, N, O, P, Q, R, S, T, U, V, o, W, X, Y int32
	p = m.G1
	if p == 2 {
		goto c
	}
	e = l0
	h = l1
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	i = 0
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	c = h
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	f = e
j:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(i == n) != 0 {
		goto k
	}
l:
	O = m.G1
	if O == 0 {
		goto m
	}
n:
	P = m.G1
	if P == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = u
	h = v
	goto d
q:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
	m.StepsLeft = b
	return
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto f
g:
	E = m.G0
	j = E - 16
	m.G0 = j
	c = j
	goto h
i:
	if e != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	if l5 == 0 {
		goto b
	}
	if l5&3 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	f = G
	goto j
b:
	switch l5 {
	case 0:
		l = 17863916
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	if l5&1 != 0 {
		goto u
	}
	k = 17865128
v:
	l = k
r:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	d = K
	goto a
t:
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	d = J
	goto a
s:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	d = I
	goto a
u:
	k = 17863836
	goto v
k:
	m.StepsLeft = b - 1
	Fn1016(m, f, 16853300, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto q
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = c + 16
	goto p
}
func Fn2873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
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
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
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
	f = v
	c = w
	j = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn5050(m, f, 143, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn2882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, z, A, B, C, f, D, E, F, g, d, h, G, H, I int32
	var J, K, L, N, i, O, l, P, Q, R, S, T, U, V, e, W int32
	var X, Y, Z, aa, ab, ac, ad, n, ae, af, o, ag, ah, ai, aj, ak int32
	var al, p, am, an, ao, ap, aq, q, ar, c, as, at, r, s, au, av int32
	var t, aw, u, v, ax, w, x, ay, az, aA, aB, aC, aD, j, aE, aF int32
	var aG int32
	k = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	g = l0
	d = l1
	h = k
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	i = k
f:
	O = m.G1
	l = 0
	if base.B2i32(O == l)|base.B2i32(i == l) != 0 {
		goto g
	}
	c = g
h:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto i
	}
	r = base.B2i32(c != 2)
j:
	if r != 0 {
		goto k
	}
	s = 1
l:
	if s != 0 {
		goto m
	}
	v = c
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = D
	d = F
	h = E
	goto d
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	i = N
	goto f
g:
	P = m.G1
	if P == 2 {
		goto p
	}
	e = d
q:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto r
	}
	n = 0
s:
	if base.B2i32(W == 0)|base.B2i32(n == 0) != 0 {
		goto t
	}
	o = e
u:
	ag = m.G1
	if ag == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = m.G1
	if ar == 1 {
		w = g
		x = 0
		goto a
	}
	c = q
	goto h
p:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto q
w:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + p
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	q = 0
	goto b
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn2847(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto w
	}
	o = ae
	goto u
v:
	q = o
	goto b
i:
	r = h
	goto j
k:
	s = as
	goto l
m:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	u = c
y:
	v = u
	goto n
x:
	m.StepsLeft = b - 1
	av = Fn2845(m, d, 5, 16831442, 3361)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		w = c
		x = t
		goto a
	}
	u = av
	goto y
o:
	m.StepsLeft = b
	return v
}
func Fn2890(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, Q, R, S, T, u, U, V, c, k, W, X, Y, Z, aa int32
	var ab, ac, l, ad, v, d, ae, af, ag, ah, ai, e, aj, ak, al, am int32
	var n, w, x, y, an, ao, ap, aq, ar, as, at, o, au, av, p, aw int32
	var f, g, q, h, ax, z, ay, az, i, aA, aB, A, B, aC, aD, C int32
	var aE, D, E, aF, F, G, aG, aH, aI, aJ, aK, aL, j, aM, aN, aO int32
	var H, aP, I, aQ, r, aR, s, J, aS, K, aT, aU, L, N, aV, aW int32
	var aX, aY, aZ, a0, O, a1, a2, a3 int32
	t = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	c = l0
	k = t
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	l = t
h:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(l == v) != 0 {
		goto i
	}
	I = k
j:
	aQ = m.G1
	if aQ != 0 {
		goto k
	}
	r = base.B2i32(c == 0)
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	J = r
n:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
a:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = U
	k = V
	goto f
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto h
i:
	d = 0
	ae = m.G1
	if ae == 2 {
		goto q
	}
	n = c
	w = d
	x = d
	y = d
r:
	an = m.G1
	if an == 2 {
		goto s
	}
	o = d
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	f = n
	g = w
	q = x
	h = y
v:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(o == z) != 0 {
		goto w
	}
	i = f
x:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto y
	}
	A = base.B2i32(i == 2)
z:
	if A != 0 {
		goto A
	}
	B = 1
B:
	if B != 0 {
		goto C
	}
	E = g
D:
	aF = m.G1
	if aF == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G1
	if aP == 1 {
		L = k
		N = 0
		goto b
	}
	I = H
	goto j
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = aj
	w = am
	x = ak
	y = al
	goto r
d:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = G
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	H = 0
	goto c
s:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = at
	goto t
u:
	av = m.G0
	p = av - 16
	m.G0 = p
	m.StepsLeft = b - 1
	aw = Fn2805(m, n)
	a = m.M
	b = m.StepsLeft
	f = aw
	g = 2
	q = p
	h = p + 15
	goto v
w:
	m.StepsLeft = b - 1
	ay = Fn4764(m, f, h, 2766)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = f
		G = 0
		goto d
	}
	i = ay
	goto x
y:
	A = h
	goto z
A:
	B = aA
	goto B
C:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	D = g
G:
	E = D
	goto D
F:
	m.StepsLeft = b - 1
	aD = Fn4014(m, i)
	a = m.M
	b = m.StepsLeft
	C = 1
	aE = m.G1
	if aE == C {
		F = i
		G = C
		goto d
	}
	D = aD
	goto G
E:
	m.G0 = q + 16
	H = E
	goto c
k:
	r = I
	goto l
m:
	if r != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&31 == 27 {
		goto a
	}
	if s&2048 != 0 {
		goto a
	}
	J = s
	goto n
o:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aT = m.G1
	if aT == K {
		L = J
		N = K
		goto b
	}
	goto a
p:
	m.StepsLeft = b
	return c
}
func Fn2898(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, x, y, z, A, f, B, C, D, c, r, s, E, F, G int32
	var H, I, J, K, t, L, N, g, O, P, Q, d, h, R, i, S int32
	var u, T, U, V, W, X, j, Y, Z, aa, k, l, n, ab, ac, ad int32
	var ae, af, ag, ah, ai, v, o, aj, ak, al, am, an, ao, ap, aq, ar int32
	var p, as, at, au, av, aw, ax, ay, az, aA, aB, aC, q, aD, aE, aF int32
	_ = aj
	e = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	c = l0
	r = e
	s = e
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	t = e
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	d = r
	h = s
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	i = h
j:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(t == u) != 0 {
		goto k
	}
a:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = B
	r = D
	s = C
	goto d
m:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	t = K
	goto f
g:
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	Q = Fn4896(m, P)
	a = m.M
	b = m.StepsLeft
	d = g
	h = base.B2i32(base.B2i32(Q != 0) == 0)
	goto h
i:
	if h != 0 {
		goto a
	}
	i = d + 12
	goto j
k:
	T = m.G1
	if T == 2 {
		goto n
	}
	k = i
	l = c
	n = 1
o:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto p
	}
	v = 0
q:
	if base.B2i32(ab == 0)|base.B2i32(v == 0) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		goto m
	}
	goto a
n:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = Z
	l = aa
	n = Y
	goto o
t:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = o
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	goto b
p:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = ai
	goto q
r:
	o = 0
	m.StepsLeft = b - 1
	aj = Fn5077(m, l, o, n, k, o)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto t
	}
	goto s
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn2918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, r, i, N, O, P, Q, R, S int32
	var T, j, U, V, W, s, X, Y, t, e, Z, u, aa, ab, f, ac int32
	var g, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, h, k, l int32
	var n, o, v, ao, ap, aq, ar, as, at, au, w, av, aw, p, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, z, A int32
	var aK, B, aL, C, D, aM, aN, aO, aP, aQ, aR, E, aS, aT, aU int32
	F = m.G1
	if F == 2 {
		goto c
	}
	r = l0
	i = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = 0
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = r
h:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	f = e
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(j == 1) != 0 {
		goto k
	}
	B = f
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	i = L
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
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
	j = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	s = Fn4907(m, W)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
	t = 0
o:
	e = t
	goto h
n:
	X = *(*int32)(unsafe.Add(a, uint32(s+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+20)))
	t = Y
	goto o
i:
	m.StepsLeft = b - 1
	aa = Fn4347(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = e
		D = 0
		goto a
	}
	f = aa
	goto j
k:
	g = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	h = i
	k = f
	l = g
	n = g
	o = 1848
	v = g
q:
	ao = m.G1
	if ao == 2 {
		goto r
	}
	w = g
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	p = v
u:
	ax = m.G1
	x = 0
	if base.B2i32(ax == x)|base.B2i32(w == x) != 0 {
		goto v
	}
	y = h
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aK = m.G1
	if aK == A {
		C = f
		D = A
		goto a
	}
	B = z
	goto l
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = ai
	k = aj
	l = ak
	n = al
	o = am
	v = an
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	z = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto s
t:
	m.StepsLeft = b - 1
	aw = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	p = aw
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn869(m, h, k, l, n, o, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	y = ay
	goto w
x:
	z = y
	goto b
m:
	m.StepsLeft = b
	return B
}
func Fn2919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, q, K, L, r, i, N, O, P, Q, R, S int32
	var T, j, U, V, W, s, X, Y, t, e, Z, u, aa, ab, f, ac int32
	var g, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, h, k, l int32
	var n, o, v, ao, ap, aq, ar, as, at, au, w, av, aw, p, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, z, A int32
	var aK, B, aL, C, D, aM, aN, aO, aP, aQ, aR, E, aS, aT, aU int32
	F = m.G1
	if F == 2 {
		goto c
	}
	r = l0
	i = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	j = 0
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = r
h:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	f = e
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(j == 1) != 0 {
		goto k
	}
	B = f
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	i = L
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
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
	j = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	s = Fn4907(m, W)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
	t = 0
o:
	e = t
	goto h
n:
	X = *(*int32)(unsafe.Add(a, uint32(s+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+20)))
	t = Y
	goto o
i:
	m.StepsLeft = b - 1
	aa = Fn4347(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = e
		D = 0
		goto a
	}
	f = aa
	goto j
k:
	g = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	h = i
	k = f
	l = g
	n = g
	o = 1849
	v = g
q:
	ao = m.G1
	if ao == 2 {
		goto r
	}
	w = g
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	p = v
u:
	ax = m.G1
	x = 0
	if base.B2i32(ax == x)|base.B2i32(w == x) != 0 {
		goto v
	}
	y = h
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aK = m.G1
	if aK == A {
		C = f
		D = A
		goto a
	}
	B = z
	goto l
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = ai
	k = aj
	l = ak
	n = al
	o = am
	v = an
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	z = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto s
t:
	m.StepsLeft = b - 1
	aw = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	p = aw
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn869(m, h, k, l, n, o, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	y = ay
	goto w
x:
	z = y
	goto b
m:
	m.StepsLeft = b
	return B
}
func Fn2969(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, u, v, f, w, x, y, g, l, n, z, A, B int32
	var C, D, E, F, o, G, H, h, I, c, i, d, J, p, K, L int32
	var j, N, O, q, P, Q, R, S, T, U, k, V, W, X int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	g = l0
	l = e
	n = e
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = e
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	c = g
	i = l
	d = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	j = c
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
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = w
	l = y
	n = x
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = I
	i = h + 12
	d = h
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn2951(m, c, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	j = K
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	if j != O {
		goto k
	}
	q = 0
l:
	m.StepsLeft = b
	return q ^ j
k:
	q = -1
	goto l
}
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, F, G, H, I, c, J, K, L, N, i, j, d, k, O int32
	var P, Q, R, S, T, U, l, V, t, u, W, X, e, Y, Z, aa int32
	var ab, n, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al, o, p, q int32
	var r, am, an, ao, ap, aq, ar, as, v, at, w, x, au, av, aw, y int32
	var ax, ay, z, az, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, aJ, A int32
	var aK, aL, B, C, D, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU int32
	_ = az
	s = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	i = l0
	j = l1
	d = l2
	k = s
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	l = s
f:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(l == t) != 0 {
		goto g
	}
	e = d
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	n = k
j:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto k
	}
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = J
	j = N
	d = K
	k = L
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	l = U
	goto f
g:
	u = 0
	m.StepsLeft = b - 1
	W = Fn2943(m, d, u)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		B = d
		C = k
		D = u
		goto a
	}
	e = W
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	ab = Fn4895(m, aa)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(ab != 0)
	goto j
k:
	ad = m.G1
	if ad == 2 {
		goto n
	}
	o = e
	p = i
	q = j
	r = n
o:
	am = m.G1
	if am == 2 {
		goto p
	}
	v = 0
q:
	at = m.G1
	if at == 0 {
		goto r
	}
s:
	ay = m.G1
	z = 0
	if base.B2i32(ay == z)|base.B2i32(v == z) != 0 {
		goto t
	}
b:
	A = 1
	aK = m.G1
	if aK == A {
		B = e
		C = n
		D = A
		goto a
	}
	goto l
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = ai
	p = aj
	q = ak
	r = al
	goto o
u:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	goto b
p:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = as
	goto q
r:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = w + 8
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	av = Fn4896(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w - -64))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ax | 2048
	goto s
t:
	m.StepsLeft = b - 1
	az = Fn5049(m, o, 3169, p, q, r)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto u
	}
	goto b
m:
	m.StepsLeft = b
	return e
}
func Fn2982(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, r, s, t, u, e, v, w, x, c, i, j, y, z, A int32
	var B, C, D, E, k, F, l, n, G, f, g, H, o, I, J, p int32
	var K, L, N, O, P, Q, R, h, S, T, U int32
	d = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	i = d
	j = d
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = d
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	f = i
	g = j
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	p = c
h:
	K = m.G1
	if K == 0 {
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
	i = x
	j = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	l = 16
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	f = n
	g = G << 30 >> 31 & 16906720
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn2959(m, c, f, g)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	p = I
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var b, l, g, n, h, o, p, q, r, i, s, j, t, u, v, k int32
	var d, D, e, E, w, x, F, y, G, H, z, I, J, A, K, L int32
	var B, C, N, O, P, Q, c int32
	var R, S, T, U int64
	b = 0
	if l0 == b {
		goto e
	}
	if l0&3 != 0 {
		goto e
	}
	g = l0 + 4
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto g
	}
h:
	q = 0
i:
	if l1 == 0 {
		goto f
	}
	if l1&3 != 0 {
		goto f
	}
	i = l1 + 4
c:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		goto j
	}
k:
	v = 0
l:
	if q != v {
		c = b
		goto a
	}
	k = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
	e = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if (D^E)&3 != 0 {
		c = b
		goto a
	}
	w = 12
	x = *(*int32)(unsafe.Add(a, uint32(e+w)))
	F = *(*int32)(unsafe.Add(a, uint32(d+w)))
	if x != F {
		c = b
		goto a
	}
	switch x {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
d:
	c = 6
a:
	m.StepsLeft = f
	return c
e:
	switch l0 {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto q
	case 6:
		goto r
	}
	if l0&1 != 0 {
		goto s
	}
	l = 17865128
t:
	g = l
	goto b
r:
	g = 17863912
	goto b
q:
	g = 17863908
	goto b
s:
	l = 17863836
	goto t
g:
	h = n
u:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(o&8223 == 8194) != 0 {
		goto v
	}
	if o&31 != 28 {
		q = h
		goto i
	}
v:
	p = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if p != 0 {
		h = p
		goto u
	}
	goto h
f:
	switch l1 {
	case 0:
		i = 17863916
		goto c
	default:
	case 2:
		goto w
	case 6:
		goto x
	}
	if l1&1 != 0 {
		goto y
	}
	r = 17865128
z:
	i = r
	goto c
x:
	i = 17863912
	goto c
w:
	i = 17863908
	goto c
y:
	r = 17863836
	goto z
j:
	j = s
A:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(t&8223 == 8194) != 0 {
		goto B
	}
	if t&31 != 28 {
		v = j
		goto l
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if u != 0 {
		j = u
		goto A
	}
	goto k
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != Q {
		c = b
		goto a
	}
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == O {
		goto d
	}
	c = b
	goto a
n:
	A = 8
	K = *(*int32)(unsafe.Add(a, uint32(e+A)))
	L = *(*int32)(unsafe.Add(a, uint32(d+A)))
	if K != L {
		c = b
		goto a
	}
	B = 20
	R = *(*int64)(unsafe.Add(a, uint32(e+B)))
	S = *(*int64)(unsafe.Add(a, uint32(d+B)))
	C = 28
	T = *(*int64)(unsafe.Add(a, uint32(e+C)))
	U = *(*int64)(unsafe.Add(a, uint32(d+C)))
	if R^S|(T^U) == 0 {
		goto d
	}
	c = b
	goto a
m:
	y = 4
	G = *(*int32)(unsafe.Add(a, uint32(e+y)))
	H = *(*int32)(unsafe.Add(a, uint32(d+y)))
	if G != H {
		c = b
		goto a
	}
	z = 8
	I = *(*int32)(unsafe.Add(a, uint32(e+z)))
	J = *(*int32)(unsafe.Add(a, uint32(d+z)))
	if I == J {
		goto d
	}
	c = b
	goto a
}
func Fn3003(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, T, U, V, W, z, X, Y, g, A, Z, aa, ab, ac, ad int32
	var ae, af, B, ag, ah, l, ai, C, h, aj, ak, al, am, an, d, ao int32
	var ap, aq, ar, as, at, n, i, o, f, p, D, au, av, aw, ax, ay int32
	var az, aA, q, aB, aC, c, r, j, s, k, aD, E, t, aE, F, G int32
	var aF, aG, u, aH, aI, v, w, aJ, aK, H, aL, I, aM, J, K, L int32
	var N, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV, O, aW, x, aX, P int32
	var aY, Q, aZ, a0, a1, a2, a3, a4, a5, a6, R, a7, a8, a9 int32
	y = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	g = l0
	A = y
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	B = y
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	l = A
h:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(B == C) != 0 {
		goto i
	}
	x = g
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = X
	A = Y
	goto d
l:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = af
	goto f
g:
	ah = *(*int32)(unsafe.Add(a, _consts[51]))
	l = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto m
	}
	n = l
	i = 3105
	o = h
	f = 1862
	p = g
	D = h
n:
	au = m.G1
	if au == 2 {
		goto o
	}
	q = h
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	j = n
	s = o
	k = D
r:
	aD = m.G1
	if j != 0 {
		goto s
	}
	E = 1
t:
	t = 0
	aE = m.G1
	if base.B2i32(aE == t)|base.B2i32(q == t) != 0 {
		goto u
	}
	F = t
v:
	if F != 0 {
		goto w
	}
	u = s
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	v = j
	w = i
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	I = f
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aW = m.G1
	if aW == 1 {
		goto l
	}
	x = O
	goto j
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = ao
	i = ap
	o = aq
	f = ar
	p = as
	D = at
	goto n
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = N
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	O = 0
	goto a
o:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	q = aA
	goto p
q:
	aC = m.G0
	c = aC - 32
	m.G0 = c
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	j = base.B2i32(f == r)
	s = r
	k = c
	goto r
s:
	E = aD
	goto t
u:
	F = E
	goto v
w:
	G = 0
	m.StepsLeft = b - 1
	aF = Fn2940(m, f, p, G, -1)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		J = j
		K = i
		L = s
		N = G
		goto b
	}
	u = aF
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	v = k + 12
	w = aI
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn5061(m, 2859, v, u, w)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		J = v
		K = w
		L = u
		N = H
		goto b
	}
	I = aK
	goto B
C:
	m.G0 = k + 32
	O = I
	goto a
k:
	P = 16
	aY = *(*int32)(unsafe.Add(a, uint32(x+P)))
	Q = aY + P
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a0 = aZ | 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a0)
	m.StepsLeft = b
	return x
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, e, g, h, j, x int32
	var i, y, z, A, B, C, D, E, F, k, l, G, H, n, I, J int32
	var K, L, N, O, P, f, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	e = l1
	g = l2
	h = 4096
b:
	if e != 0 {
		goto c
	}
	j = 16897137
d:
	x = m.G1
	if x != 0 {
		goto e
	}
	i = j
f:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto g
	}
	k = 0
h:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto i
	}
	n = d
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	e = u
	g = v
	h = w
	goto b
l:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 16
	m.StepsLeft = b
	return 0
c:
	j = e
	goto d
e:
	i = e
	goto f
g:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto h
i:
	l = 0
	m.StepsLeft = b - 1
	G = Fn3037(m, d, i, g, h, l)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto l
	}
	n = G
	goto j
k:
	m.StepsLeft = b
	return n
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, w, j, f, c, x, y, z, A int32
	var B, C, D, g, E, F, h, G, k, H, I, d, J, K, L, l int32
	var N, O, n, o, P, Q, R, S, T, U, i, V, W, X int32
	_ = L
	p = m.G1
	if p == 2 {
		goto b
	}
	j = l0
	f = l1
	c = l3
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = 0
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	h = j
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(g == k) != 0 {
		goto h
	}
	d = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
k:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = u
	f = w
	c = v
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	h = F
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn205(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		n = c
		o = 0
		goto a
	}
	d = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn183(m, f, d)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		n = d
		o = l
		goto a
	}
	goto m
n:
	m.StepsLeft = b
	return 2
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, d, f, k, x, y, z int32
	var A, B, C, D, l, E, F, c, g, h, G, n, H, I, o, J int32
	var K, L, N, O, P, Q, i, R, S, T int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	f = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = f
	h = k
f:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = u
	f = v
	k = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	g = c + 4
	h = c
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn1161(m, 1943, g, 1944, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	o = H
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
}
func Fn3095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, e, S, T, U, V, W, X, Y, h int32
	var Z, r, aa, ab, i, ac, j, s, f, ad, k, ae, af, ag, ah, ai int32
	var l, aj, ak, al, d, t, u, am, an, ao, ap, aq, ar, as, n, at int32
	var au, av, g, o, aw, v, ax, ay, c, az, aA, aB, w, aC, aD, x int32
	var y, p, z, aE, A, B, C, D, aF, aG, aH, aI, aJ, aK, q, aL int32
	var aM, aN, E, F, aO, G, aP, H, I, aQ, aR, aS, aT, aU, J, aV int32
	var aW, aX, aY, aZ int32
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	h = 0
g:
	Z = m.G1
	r = 0
	if base.B2i32(Z == r)|base.B2i32(h == r) != 0 {
		goto h
	}
	i = e
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	f = i
k:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	G = f
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto e
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = I
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + J
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = H
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + J
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = Y
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn1043(m, e, 17120428)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		H = e
		I = 0
		goto a
	}
	i = aa
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if !(0 <= j+1073741824) {
		f = j
		goto k
	}
	s = 1
	m.StepsLeft = b
	return j<<(uint(s)%32) | s
l:
	k = 0
	ae = m.G1
	if ae == 2 {
		goto o
	}
	d = f
	t = k
	u = k
p:
	am = m.G1
	if am == 2 {
		goto q
	}
	n = k
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	g = t
	o = u
t:
	aw = m.G1
	v = 0
	if base.B2i32(aw == v)|base.B2i32(n == v) != 0 {
		goto u
	}
	c = g
v:
	az = m.G1
	if az == 0 {
		goto w
	}
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aO = m.G1
	if aO == F {
		H = f
		I = F
		goto a
	}
	G = E
	goto m
o:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aj
	t = al
	u = ak
	goto p
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	E = 0
	goto b
q:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto r
s:
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	g = av
	o = au
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn1440(m, g, o, 10, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		C = g
		D = 0
		goto c
	}
	c = ax
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	aC = m.G1
	if aC == w {
		C = c
		D = w
		goto c
	}
	goto z
A:
	x = d >> 31
	y = x ^ d - x
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y
	A = p
	B = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	if d < 0 {
		goto D
	}
E:
	E = c
	goto b
B:
	z = p&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = z
	B = y
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = A & -8193
	goto E
n:
	m.StepsLeft = b
	return G
}
func Fn3098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, e, S, T, U, V, W, X, Y, h int32
	var Z, r, aa, ab, i, ac, j, s, f, ad, k, ae, af, ag, ah, ai int32
	var l, aj, ak, al, d, t, u, am, an, ao, ap, aq, ar, as, n, at int32
	var au, av, g, o, aw, v, ax, ay, c, az, aA, aB, w, aC, aD, x int32
	var y, p, z, aE, A, B, C, D, aF, aG, aH, aI, aJ, aK, q, aL int32
	var aM, aN, E, F, aO, G, aP, H, I, aQ, aR, aS, aT, aU, J, aV int32
	var aW, aX, aY, aZ int32
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	h = 0
g:
	Z = m.G1
	r = 0
	if base.B2i32(Z == r)|base.B2i32(h == r) != 0 {
		goto h
	}
	i = e
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	f = i
k:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	G = f
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto e
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = I
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + J
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = H
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + J
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = Y
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn1043(m, e, 17120428)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		H = e
		I = 0
		goto a
	}
	i = aa
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(0 <= j+1073741824) {
		f = j
		goto k
	}
	s = 1
	m.StepsLeft = b
	return j<<(uint(s)%32) | s
l:
	k = 0
	ae = m.G1
	if ae == 2 {
		goto o
	}
	d = f
	t = k
	u = k
p:
	am = m.G1
	if am == 2 {
		goto q
	}
	n = k
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	g = t
	o = u
t:
	aw = m.G1
	v = 0
	if base.B2i32(aw == v)|base.B2i32(n == v) != 0 {
		goto u
	}
	c = g
v:
	az = m.G1
	if az == 0 {
		goto w
	}
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aO = m.G1
	if aO == F {
		H = f
		I = F
		goto a
	}
	G = E
	goto m
o:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aj
	t = al
	u = ak
	goto p
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	E = 0
	goto b
q:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto r
s:
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	g = av
	o = au
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn1440(m, g, o, 10, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		C = g
		D = 0
		goto c
	}
	c = ax
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	aC = m.G1
	if aC == w {
		C = c
		D = w
		goto c
	}
	goto z
A:
	x = d >> 31
	y = x ^ d - x
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y
	A = p
	B = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	if d < 0 {
		goto D
	}
E:
	E = c
	goto b
B:
	z = p&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = z
	B = y
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = A & -8193
	goto E
n:
	m.StepsLeft = b
	return G
}
func Fn3169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, f, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, G, d, g, h, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	e = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = e
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = c
	g = j
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = u
	j = w
	k = v
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = G
	g = F
	h = c + 4
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn4831(m, g, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	m.StepsLeft = b
	return 2
}
func Fn3261(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, x, y, z, j, A, B, k, l, C, D, E, F, G int32
	var H, I, e, J, K, f, L, c, g, N, n, o, O, P, h, Q int32
	var R, S, T, U, V, W, X, i, Y, Z, aa, ab, ac, ad, ae, af int32
	var p, ag, ah, ai, aj, ak, al, am, q, an, ao, ap, aq, ar, r, as int32
	var at, s, t, au, av, aw, ax, ay, az, u, aA, aB, aC int32
	d = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	k = d
	l = d
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	e = d
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	c = k
	g = l
g:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(e == n) != 0 {
		goto h
	}
	h = c
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = A
	l = B
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = b
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto e
f:
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 37
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	c = f + 12
	g = L
	goto g
h:
	o = 1
	m.StepsLeft = b - 1
	O = Fn2836(m, o, c, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == o {
		s = c
		t = 0
		goto a
	}
	h = O
	goto i
j:
	R = m.G1
	if R == 2 {
		goto m
	}
	i = h
n:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto o
	}
	p = 0
p:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
t:
	r = 1
	as = m.G1
	if as == r {
		s = h
		t = r
		goto a
	}
	goto k
m:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i = X
	goto n
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + q
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + q
	goto t
o:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto p
q:
	m.StepsLeft = b - 1
	Fn1149(m, i, 6, 10)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto u
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, f, g, k, y, z, A int32
	var B, C, D, E, l, F, G, c, d, h, H, n, o, I, J, p int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = g
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = d
h:
	K = m.G1
	if K == 0 {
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
	f = v
	g = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	l = E
	goto d
e:
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	d = c + 12
	h = c
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	I = Fn3278(m, o, d, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == o {
		goto j
	}
	p = I
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn3352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, c, g, x, y, z, A, B int32
	var C, D, h, E, d, i, F, j, G, k, H, I, l, J, K, n int32
	var o, L, N, O, P, Q, R, S, p, T, U, V int32
	var W int64
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	g = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	h = e
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(c+8)))
	d = 3
	i = base.B2i32(9218868437227405311 < uint64(W&9223372036854775807))
f:
	F = m.G1
	j = 0
	if i&base.B2i32(F == j) == j {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = v
	g = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D
	goto d
e:
	d = g
	i = e
	goto f
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(h == k) != 0 {
		goto k
	}
	l = c
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = K
n:
	o = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn3332(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	l = H
	goto l
m:
	n = d
	goto n
i:
	m.StepsLeft = b
	return o
}
func Fn3356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, L, N, O, s, P, Q, f, t, R, S, T, U, V int32
	var W, X, h, Y, Z, i, aa, u, v, ab, ac, ad, ae, af, c, ag int32
	var ah, ai, aj, ak, j, k, l, n, w, al, am, an, ao, ap, aq, ar int32
	var x, as, o, y, at, z, A, p, q, au, B, g, C, av, aw, D int32
	var ax, ay, az, aA, aB, aC, aD, d, aE, aF, aG, E, aH, e, aI, aJ int32
	var F, aK, aL, G, H, aM, aN, aO, aP, aQ, aR, I, aS, aT, aU int32
	r = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	f = l0
	t = r
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	h = r
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	i = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(h == u) != 0 {
		goto i
	}
	e = f
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
l:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = P
	t = Q
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	m.StepsLeft = b
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Z
	goto h
i:
	v = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	j = i
	k = f
	l = 15
	n = 16
	w = v
q:
	al = m.G1
	if al == 2 {
		goto r
	}
	x = v
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	p = j
	q = w
u:
	au = m.G1
	B = 0
	if base.B2i32(au == B)|base.B2i32(x == B) != 0 {
		goto v
	}
	D = p
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		G = f
		H = 0
		goto a
	}
	e = E
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ag
	k = ah
	l = ai
	n = aj
	w = ak
	goto q
y:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = g
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
	E = 0
	goto b
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto s
t:
	o = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if o != 0 {
		goto z
	}
	z = o
	A = 0
A:
	p = z
	q = A
	goto u
z:
	y = o + 12
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	A = at
	goto A
v:
	g = 0
	C = 1
	m.StepsLeft = b - 1
	av = Fn1438(m, q, k, l, g, g, g, C, n)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == C {
		goto y
	}
	D = av
	goto w
x:
	E = D
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 12884901889
	goto l
m:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	F = 1
	aK = m.G1
	if aK == F {
		G = e
		H = F
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, C, Y, Z, h, y, aa, ab, ac, ad, ae, af int32
	var ag, z, ah, ai, D, E, aj, F, G, H, ak, al, am, i, an, ao int32
	var ap, aq, ar, j, as, at, au, av, aw, A, I, B, J, K, ax, ay int32
	var az, aA, aB, aC, aD, f, aE, aF, g, aG, u, k, v, l, aH, L int32
	var aI, aJ, aK, aL, aM, w, e, d, aN, aO, N, aP, c, aQ, n, aR int32
	var aS, aT, aU, x, aV, aW, aX, aY, aZ, a0, o, p, q, r, s, a1 int32
	var a2, a3, a4, a5, a6, t, a7, a8, a9, O, P, ba, Q, bb, R, bc int32
	var bd, be, bf, bg, bh, S, bi, bj, bk int32
	T = m.G1
	if T == 2 {
		goto f
	}
	h = l0
	y = l2
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	z = 0
i:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto j
	}
	D = base.B2i32(uint32(h) < 2)
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	if E != 0 {
		goto n
	}
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	Q = h
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = Y
	y = Z
	goto g
d:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = R
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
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
	z = ag
	goto i
j:
	D = l1
	goto k
l:
	E = ah
	goto m
n:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(z == F) != 0 {
		goto s
	}
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	goto o
s:
	G = 0
	H = 1
	m.StepsLeft = b - 1
	Fn4903(m, h, G, H)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == H {
		R = G
		goto d
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = 0
	an = m.G1
	if an == 2 {
		goto v
	}
	A = y
	I = i
	B = i
	J = i
	K = i
w:
	ax = m.G1
	if ax == 2 {
		goto x
	}
	f = i
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	u = A
	k = I
	v = J
	l = K
A:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(f == L) != 0 {
		goto B
	}
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	w = u
	e = B
	d = v
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	c = w
G:
	aQ = m.G1
	if aQ == 0 {
		goto H
	}
	n = l
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
K:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
b:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	x = e
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
P:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
c:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	a0 = m.G1
	if a0 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = 1
	ba = m.G1
	if ba == P {
		R = P
		goto d
	}
	Q = O
	goto q
v:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = as
	I = aw
	B = at
	J = au
	K = av
	goto w
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = s
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	O = 0
	goto e
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto y
z:
	aF = m.G0
	g = aF - 16
	m.G0 = g
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 3
	u = g + 12
	k = g
	v = g + 8
	l = aG
	goto A
B:
	m.StepsLeft = b - 1
	Fn3337(m, u, v)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		o = u
		p = B
		q = v
		r = l
		s = 0
		goto a
	}
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	w = aM
	e = aL
	d = aK
	goto E
F:
	m.StepsLeft = b - 1
	aO = Fn1440(m, w, l, 15, 16)
	a = m.M
	b = m.StepsLeft
	N = 1
	aP = m.G1
	if aP == N {
		o = w
		p = e
		q = d
		r = l
		s = N
		goto a
	}
	c = aO
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	n = base.B2i32(e == 0)
	goto I
J:
	if n != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1499(m, c, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = c
		p = e
		q = d
		r = n
		s = 2
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	x = base.B2i32(d == 0)
	goto N
O:
	if x != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		o = c
		p = x
		q = d
		r = n
		s = 3
		goto a
	}
	goto c
R:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = c
		p = x
		q = d
		r = n
		s = 4
		goto a
	}
	goto S
T:
	m.G0 = k + 16
	O = c
	goto e
r:
	m.StepsLeft = b
	return Q
}
func Fn3387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, H, I, J, K, L, s, N, O, f, t, P, Q, R, S, T int32
	var U, V, u, W, X, i, Y, v, w, Z, aa, ab, ac, ad, d, ae int32
	var af, ag, ah, ai, j, k, l, n, x, aj, ak, al, am, an, ao, ap int32
	var y, aq, o, z, ar, A, B, p, q, as, C, g, D, at, au, E int32
	var av, aw, ax, ay, az, aA, aB, e, aC, aD, aE, F, aF, c, aG, aH int32
	var aI, aJ, aK, aL, aM, G, aN, aO, aP int32
	var h int64
	r = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	f = l0
	t = r
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	u = r
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	i = t
g:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(u == v) != 0 {
		goto h
	}
	c = f
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = N
	t = O
	goto c
k:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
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
	u = V
	goto e
f:
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	i = X
	goto g
h:
	w = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	j = i
	k = f
	l = 13
	n = 40
	x = w
m:
	aj = m.G1
	if aj == 2 {
		goto n
	}
	y = w
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	p = j
	q = x
q:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(y == C) != 0 {
		goto r
	}
	E = p
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = m.G1
	if aF == 1 {
		goto k
	}
	c = F
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = ae
	k = af
	l = ag
	n = ah
	x = ai
	goto m
u:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	F = 0
	goto a
n:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = ap
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if o != 0 {
		goto v
	}
	A = o
	B = 0
w:
	p = A
	q = B
	goto q
v:
	z = o + 12
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	A = z
	B = ar
	goto w
r:
	g = 0
	D = 1
	m.StepsLeft = b - 1
	at = Fn1438(m, q, k, l, g, g, g, D, n)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == D {
		goto u
	}
	E = at
	goto s
t:
	F = E
	goto a
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c+32))) = h
	*(*int64)(unsafe.Add(a, uint32(c+24))) = h
	*(*int64)(unsafe.Add(a, uint32(c+16))) = h
	*(*int64)(unsafe.Add(a, uint32(c+8))) = h
	m.StepsLeft = b
	return c
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, c, J, K, L, N, O, P, Q, g int32
	var R, q, S, T, U, r, V, W, X, h, Y, Z, aa, ab, ac, i int32
	var ad, ae, af, j, s, t, ag, ah, ai, aj, ak, al, am, u, an, e int32
	var ao, d, ap, aq, ar, as, at, au, v, av, aw, k, ax, w, ay, l int32
	var az, f, n, o, aA, x, y, aB, aC, aD, aE, aF, aG, aH, p, aI int32
	var aJ, aK, z, aL, A, aM, aN, aO, aP, aQ, B, aR, aS, aT, aU, aV int32
	C = m.G1
	if C == 2 {
		goto f
	}
	c = l0
g:
	J = m.G1
	if J == 2 {
		goto h
	}
	g = 0
i:
	R = m.G1
	if R != 0 {
		goto j
	}
	q = base.B2i32(c == 2)
k:
	S = m.G1
	if S == 0 {
		goto l
	}
m:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(g == r) != 0 {
		goto n
	}
o:
	W = m.G1
	if W == 0 {
		goto p
	}
c:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
f:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	c = I
	goto g
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = A
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + B
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + B
	m.StepsLeft = b
	return
h:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto i
j:
	q = l1
	goto k
l:
	if q != 0 {
		goto c
	}
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 == 13 {
		goto c
	}
e:
	goto m
n:
	m.StepsLeft = b - 1
	Fn1019(m, c, 13)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		A = 0
		goto d
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = 0
	Y = m.G1
	if Y == 2 {
		goto s
	}
	j = c
	s = h
	t = h
t:
	ag = m.G1
	if ag == 2 {
		goto u
	}
	u = h
v:
	an = m.G1
	if an == 0 {
		goto w
	}
	n = s
	o = t
x:
	aA = m.G1
	x = 0
	if base.B2i32(aA == x)|base.B2i32(u == x) != 0 {
		goto y
	}
a:
	z = 1
	aL = m.G1
	if aL == z {
		A = z
		goto d
	}
	goto r
s:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = ad
	s = ae
	t = af
	goto t
z:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	goto a
u:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	u = am
	goto v
w:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = ao
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap != 0 {
		goto B
	}
C:
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as&2147418113 == 1717960705 {
		goto D
	}
	v = d + 28
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(v) < uint32(av+aw<<2) {
		d = v
		goto A
	}
	f = 0
b:
	n = f
	o = e
	goto x
E:
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ax&2 != 0 {
		f = k
		goto b
	}
	w = k
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w-4)))
	l = ay & -4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az&2 == 0 {
		w = l
		goto F
	}
	f = l
	goto b
B:
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aq != 0 {
		goto E
	}
	goto C
D:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	f = au
	goto b
y:
	y = 1
	m.StepsLeft = b - 1
	Fn4951(m, o, n, y, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == y {
		goto z
	}
	goto a
	goto a
}
func Fn3447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, E, F, G, H, I, p, J, q, K, L, N, O, P, Q, R int32
	var r, S, f, s, T, d, U, g, V, W, X, Y, Z, h, aa, ab int32
	var t, u, ac, ad, ae, af, ag, ah, ai, i, aj, ak, al, e, j, am int32
	var v, an, ao, c, ap, aq, w, ar, as, x, y, at, au, av, aw, ax int32
	var ay, k, az, aA, aB, z, aC, A, aD, aE, aF, aG, aH, aI, aJ, B int32
	var aK, aL, aM int32
	var aN, C, D, l, aO, n float64
	var aP int64
	o = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	q = l0
	C = float64(0)
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	r = o
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	f = q
	s = o
	l = C
h:
	T = m.G1
	d = 0
	U = m.G1
	if base.B2i32(s&base.B2i32(T == d) == d)&(base.B2i32(U == d)|base.B2i32(r == d)) != 0 {
		goto i
	}
	A = f
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*float64)(unsafe.Add(a, uint32(p)+4))
	q = J
	C = aN
	goto d
l:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*float64)(unsafe.Add(a, uint32(B)+4)) = l
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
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
	r = R
	goto f
g:
	aP = *(*int64)(unsafe.Add(a, _consts[54]))
	D = base.F64_div(base.F64_convert_i64_u(aP), float64(1e+09))
	f = 2
	s = base.F64_eq(D, float64(0))
	l = D
	goto h
i:
	g = 0
	V = m.G1
	if V == 2 {
		goto m
	}
	n = l
	t = g
	u = g
n:
	ac = m.G1
	if ac == 2 {
		goto o
	}
	i = g
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	e = t
	j = u
r:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(i == v) != 0 {
		goto s
	}
	c = e
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto l
	}
	A = z
	goto j
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*float64)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = aO
	t = ab
	u = aa
	goto n
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*float64)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	z = 0
	goto a
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ai
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	e = al
	j = ak
	goto r
s:
	m.StepsLeft = b - 1
	an = Fn1440(m, e, j, 4, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		x = e
		y = 0
		goto b
	}
	c = an
	goto t
u:
	*(*float64)(unsafe.Add(a, uint32(c+8))) = n
	goto v
w:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ar = m.G1
	if ar == w {
		x = c
		y = w
		goto b
	}
	goto x
y:
	z = c
	goto a
k:
	m.StepsLeft = b
	return A
}
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, j, e, c, k, v, f, l, d, w, n, x, o, y, p, h int32
	var q, i, r, z, s, t, u int32
	g = 0
	if l2 <= g {
		goto a
	}
	j = l2 & 3
	e = l1 - l0
	if 4 <= uint32(l2) {
		goto b
	}
	q = g
c:
	i = l3 + q<<2
	r = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	s = l5 + z<<3
	*(*int32)(unsafe.Add(a, uint32(s))) = l0
	t = 4
	*(*int32)(unsafe.Add(a, uint32(s+t))) = e
	u = r - 1
	if u != 0 {
		i = i + t
		r = u
		goto d
	}
a:
	m.StepsLeft = b
	return 0
b:
	c = l3
	k = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 3
	l = l5 + v<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	d = 4
	*(*int32)(unsafe.Add(a, uint32(l+d))) = e
	w = *(*int32)(unsafe.Add(a, uint32(c+d)))
	n = l5 + w<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	*(*int32)(unsafe.Add(a, uint32(n+d))) = e
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = l5 + x<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	*(*int32)(unsafe.Add(a, uint32(o+d))) = e
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = l5 + y<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	*(*int32)(unsafe.Add(a, uint32(p+d))) = e
	h = k + d
	if l2&2147483644 != h {
		c = c + 16
		k = h
		goto e
	}
	if j == 0 {
		goto a
	}
	q = h
	goto c
}
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, s, t, u, v, w, x, o, p, j, y, z, A, h, d int32
	var B, C, D, E, F, G, q, r, k, H, I, J, K, L, e, l int32
	var N, i, O, f, n, P int32
	g = 0
	c = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	switch s {
	case 0:
		goto i
	case 1, 2:
		goto j
	default:
		f = g
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		n = 4
		goto d
	}
a:
	m.StepsLeft = b
	return f
d:
	P = *(*int32)(unsafe.Add(a, uint32(c+n)))
	c = P
	goto h
f:
	n = 8
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 1024 {
		goto f
	}
	f = g
	goto a
n:
	j = l2 + 52
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c+24)))
	h = 0
	d = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	switch B {
	case 0:
		goto p
	case 1, 2:
		goto q
	default:
		e = h
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		l = 4
		goto e
	}
b:
	i = e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	m.StepsLeft = b
	return i
j:
	if l1 != 0 {
		goto u
	}
	p = c
v:
	f = p
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if base.I32_popcnt(o) != 1 {
		f = g
		goto a
	}
	switch base.I32_ctz(o) {
	case 0, 2, 3:
		n = 24
		goto d
	case 1:
		goto n
	default:
		f = g
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x <= 0 {
		f = g
		goto a
	}
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(t) <= uint32(u) {
		f = g
		goto a
	}
	if l1 == 0 {
		goto w
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if v&1 != 0 {
		goto x
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2+52))))
	if w&1 != 0 {
		f = g
		goto a
	}
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b
	return c
u:
	p = 0
	goto v
e:
	N = *(*int32)(unsafe.Add(a, uint32(d+l)))
	d = N
	goto o
g:
	l = 8
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if L == 1024 {
		goto g
	}
	e = h
	goto b
y:
	k = l2 + 52
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	J = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	K = Fn3507(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	i = K
	goto c
q:
	if l1 != 0 {
		goto z
	}
	r = d
A:
	e = r
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if base.I32_popcnt(q) != 1 {
		e = h
		goto b
	}
	switch base.I32_ctz(q) {
	case 0, 2, 3:
		l = 24
		goto e
	case 1:
		goto y
	default:
		e = h
		goto b
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if G <= 0 {
		e = h
		goto b
	}
	goto g
p:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(C) <= uint32(D) {
		e = h
		goto b
	}
	if l1 == 0 {
		goto B
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if E&1 != 0 {
		goto C
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2+52))))
	if F&1 != 0 {
		e = h
		goto b
	}
	i = d
	goto c
B:
	i = d
	goto c
C:
	i = d
	goto c
z:
	r = 0
	goto A
}
func Fn3530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, i, H, n, I, J, d, K int32
	var o, L, N, O, P, Q, R, h, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	d = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = u
	g = v
	c = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	d = I
	goto h
i:
	if 0 < d {
		goto k
	}
	if -2 < d {
		goto l
	}
	o = g - f + (d ^ -1)
m:
	m.StepsLeft = b
	return o
k:
	m.StepsLeft = b
	return d
l:
	o = 1
	goto m
}
func Fn3536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, y, d, f, g, h int32
	var k, z, A, B, C, D, E, F, l, G, H, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 20
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = u
	f = v
	g = w
	h = x
	k = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(d+56)))
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn3554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, j, e, k, l, f, q, n, o, r, s, g, t, p int32
	var u, v, h int32
	d = 4
	*(*int32)(unsafe.Add(b, uint32(l0+d))) = l1
	if l1 <= d {
		goto b
	}
	c = l1
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	if c <= i {
		h = 0
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	f = l0 + 8
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	n = c << 2
	m.StepsLeft = a - 1
	o = Fn6055(m, q, n)
	b = m.M
	a = m.StepsLeft
	if o == l {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = o
	g = l0 + 12
	t = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	p = Fn6055(m, t, n)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(g))) = p
g:
	h = 0
a:
	m.StepsLeft = a
	return h
b:
	c = d
	goto c
d:
	j = c << 2
	m.StepsLeft = a - 1
	e = Fn6052(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = e
	if e == 0 {
		h = -5
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6052(m, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+12))) = k
	if k != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		goto g
	}
	m.StepsLeft = a - 1
	Fn6053(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -5
e:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn6053(m, r)
	b = m.M
	a = m.StepsLeft
	s = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	m.StepsLeft = a - 1
	Fn6053(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -5
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	Fn6053(m, u)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	Fn6053(m, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return -5
}
func Fn3567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, F, G, H, I, J, t, K, L, h, i, N, O, P, Q, R int32
	var S, T, u, U, V, v, w, d, j, x, y, W, z, k, X, Y int32
	var Z, aa, ab, e, ac, ad, ae, af, l, n, o, A, ag, ah, ai, aj int32
	var ak, al, am, B, an, ao, c, p, q, ap, C, r, aq, ar, as, at int32
	var au, av, aw, ax, ay, f, az, aA, aB, aC, aD, g, aE, aF, aG, D int32
	var aH, aI, aJ, aK, aL, aM, E, aN, aO, aP int32
	_ = aq
	s = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
	i = s
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	u = s
f:
	U = m.G1
	V = m.G1
	if V != 0 {
		goto g
	}
	v = h + 68
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = v
	j = w
	x = base.B2i32(w == 0)
h:
	if x != 0 {
		goto i
	}
	y = 1
j:
	if y == 0 {
		goto a
	}
	W = m.G1
	z = 0
	if base.B2i32(W == z)|base.B2i32(u == z) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
a:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = K
	i = L
	goto d
o:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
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
	u = T
	goto f
g:
	d = h
	j = i
	x = i
	goto h
i:
	y = U
	goto j
k:
	k = 0
	X = m.G1
	if X == 2 {
		goto p
	}
	l = j
	n = 2273
	o = k
	A = k
q:
	ag = m.G1
	if ag == 2 {
		goto r
	}
	B = k
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	p = n
	q = A
u:
	ap = m.G1
	C = 0
	if base.B2i32(ap == C)|base.B2i32(B == C) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aC = m.G1
	if aC == 1 {
		goto o
	}
	goto l
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = ac
	n = ad
	o = ae
	A = af
	goto q
y:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	goto b
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = am
	goto s
t:
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = c + 8
	q = c
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	aq = Fn3958(m, l, 2338, r, p, r)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto y
	}
	goto w
x:
	m.G0 = q + 16
	goto b
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	Fn1451(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(g+28)))
	m.StepsLeft = b - 1
	Fn1451(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b
	return D
}
func Fn3614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, s, f, t, u, d, g, v, w, x, y, z int32
	var A, B, h, C, D, i, E, c, j, F, G, H, k, I, l, J int32
	var K, L, N, O, P, Q, R, n, S, T, U int32
	e = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	d = l0
	g = e
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	h = e
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	c = g
	j = e
g:
	F = m.G1
	if F == 0 {
		goto h
	}
i:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(h == l) != 0 {
		goto j
	}
a:
	K = m.G1
	if K == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = t
	g = u
	goto c
m:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	h = B
	goto e
f:
	D = m.G0
	i = D - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	c = i
	j = base.B2i32(E == 2277)
	goto g
h:
	if j != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	k = 18874368
	if H&k != k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	goto i
j:
	m.StepsLeft = b - 1
	Fn3592(m, d, 16841036, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto m
	}
	goto a
k:
	m.G0 = c + 16
	goto l
}
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, y, U, V, z, s, W, X, Y, Z, aa, ab int32
	var ac, A, ad, ae, i, d, j, af, B, k, ag, ah, ai, aj, ak, t int32
	var al, am, an, e, C, D, ao, ap, aq, ar, as, at, au, f, av, aw int32
	var E, F, c, G, g, ax, ay, az, H, aA, aB, u, aC, l, aD, h int32
	var aE, aF, I, aG, n, aH, J, aI, o, aJ, aK, aL, v, aM, w, aN int32
	var aO, aP, p, q, r, aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, K int32
	var aZ, L, a0, N, a1, a2, a3, a4, a5, a6, a7, O, a8, a9, ba int32
	P = m.G1
	if P == 2 {
		goto d
	}
	z = l0
	s = l1
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	A = 0
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	d = z
	j = s
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(A == B) != 0 {
		goto j
	}
	L = j
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = U
	s = V
	goto e
m:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = j
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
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
	A = ac
	goto g
h:
	ae = m.G0
	i = ae - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	d = i
	j = i + 12
	goto i
j:
	k = 0
	ag = m.G1
	if ag == 2 {
		goto n
	}
	e = j
	C = k
	D = k
o:
	ao = m.G1
	if ao == 2 {
		goto p
	}
	f = k
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	c = C
	G = k
	g = D
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
u:
	az = m.G1
	H = 0
	if base.B2i32(az == H)|base.B2i32(f == H) != 0 {
		goto v
	}
	u = c
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
y:
	l = u
z:
	aD = m.G1
	if aD != 0 {
		goto A
	}
	h = g + 12
B:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	n = l
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	o = n
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	v = o
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	w = v
L:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aP = m.G1
	if aP == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		goto m
	}
	L = K
	goto k
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = al
	C = am
	D = an
	goto o
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = r
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	K = 0
	goto b
p:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto q
r:
	aw = m.G0
	E = aw - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c = F
	G = base.B2i32(F == 0)
	g = E
	goto s
t:
	if G != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 == 5 {
		l = c
		goto z
	}
c:
	goto u
v:
	m.StepsLeft = b - 1
	aA = Fn2845(m, c, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = e
		q = c
		r = 0
		goto a
	}
	u = aA
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto y
A:
	h = e
	goto B
C:
	m.StepsLeft = b - 1
	aF = Fn4059(m, l, h)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		p = h
		q = l
		r = I
		goto a
	}
	n = aF
	goto D
E:
	if n != 0 {
		v = n
		goto J
	}
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aI != 0 {
		w = J
		goto L
	}
	o = J
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		p = h
		q = o
		r = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = g + 16
	K = v
	goto b
M:
	m.StepsLeft = b - 1
	Fn1016(m, w, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = h
		q = w
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	m.G0 = d + 16
	m.StepsLeft = b
	return N
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var G, h, c, i, r, d, s, t, u, j, v, k, w, l, H, n int32
	var e, x, y, z, A, o, f, g, p, B, C, D, E, F, q int32
	if l2 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = l0
	c = l1
	i = l2
	r = G
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if uint32(d-91) < 4294967270 {
		goto f
	}
	s = d | 32
g:
	if base.I32_extend8_s(r) == s {
		goto h
	}
	y = h
	z = c
	A = i
	o = d
i:
	if o == 95 {
		goto b
	}
	if o&255 == 45 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return q
a:
	goto j
f:
	s = d
	goto g
h:
	t = h
	u = c
	j = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	if j == v {
		q = v
		goto a
	}
	k = 1
	w = j - k
	l = t + k
	H = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	n = u + k
	e = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if uint32(e-91) < 4294967270 {
		goto l
	}
	x = e | 32
m:
	if H == x {
		t = l
		u = n
		j = w
		goto k
	}
	y = l
	z = n
	A = w
	o = e
	goto i
l:
	x = e
	goto m
b:
	f = y
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + 1
	p = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 4294967269 < uint32(p&-33-91) {
		f = g
		goto c
	}
	if 4294967285 < uint32(p-58) {
		f = g
		goto c
	}
	B = p & 255
	if B == 95 {
		goto n
	}
	if B != 45 {
		m.StepsLeft = a
		return 0
	}
n:
	C = 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		q = C
		goto a
	}
	E = 1
	F = A - E
	if F != 0 {
		h = g
		c = z + E
		i = F
		r = D
		goto e
	}
	q = C
	goto a
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, o, p, h, i, c, q, r, d, s, E, F, t, u, G, j int32
	var v, H, w, e, x, f, g, y, I, z, k, J, A, B, K, l int32
	var C, L, D int32
	n = *(*int32)(unsafe.Add(b, uint32(l0+100)))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	p = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if p == 0 {
		x = o
		goto b
	}
	h = o
	i = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(i+12)))
	if 2 <= uint32(c) {
		goto g
	}
	if c != 1 {
		f = h
		g = i
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0+204)))
	d = 0
	if r == d {
		e = d
		goto a
	}
	s = 8
	E = *(*int32)(unsafe.Add(b, uint32(r+s)))
	F = *(*int32)(unsafe.Add(b, uint32(E+116)))
	t = *(*int32)(unsafe.Add(b, uint32(F+s)))
	u = *(*int32)(unsafe.Add(b, uint32(t+148)))
	if u == 0 {
		e = d
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(t+104)))
	j = G
	v = u
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	if l1 != H {
		goto i
	}
	e = 1
a:
	m.StepsLeft = a
	return e
c:
	if uint32(f) < 2 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if y <= 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	z = y
	k = I
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)))
	if l1 == J {
		goto k
	}
	A = z - 1
	if A != 0 {
		z = A
		k = k + 4
		goto j
	}
d:
	if uint32(g) < 2 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if B <= 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	l = K
	C = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(l)))
	if l1 == L {
		goto m
	}
	D = C - 1
	if D != 0 {
		l = l + 4
		C = D
		goto l
	}
e:
	m.StepsLeft = a
	return 0
b:
	f = x
	g = 0
	goto c
g:
	q = *(*int32)(unsafe.Add(b, uint32(h+12)))
	if c != 0 {
		h = q
		i = c
		goto f
	}
	x = q
	goto b
i:
	w = v - 1
	if w != 0 {
		j = j + 4
		v = w
		goto h
	}
	e = d
	goto a
k:
	m.StepsLeft = a
	return 1
m:
	m.StepsLeft = a
	return 1
}
func Fn3842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, d, f, g, h, w, x int32
	var y, z, A, B, C, D, i, E, F, j, G, k, l, H, I, J int32
	var K, L, N, e, O, P, Q int32
	n = m.G1
	if n == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = 0
b:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto c
	}
	i = 0
d:
	if base.B2i32(w == 0)|base.B2i32(i == 0) != 0 {
		goto e
	}
	j = h
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 16
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
	f = t
	g = u
	h = v
	goto b
h:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
	goto d
e:
	m.StepsLeft = b - 1
	E = Fn1043(m, d, 17206144)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto h
	}
	j = E
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k+204))) = f
	if g != 0 {
		goto i
	}
	l = 2
j:
	*(*int32)(unsafe.Add(a, uint32(k+212))) = l
	m.StepsLeft = b
	return d
i:
	l = 0
	goto j
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, g, h, k, x, y, z int32
	var A, B, C, D, l, E, F, c, G, d, e, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	g = l0
	h = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = u
	h = v
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	d = G
	e = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn5050(m, g, d, 2, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, g, h, k, x, y, z int32
	var A, B, C, D, l, E, F, c, G, d, e, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	g = l0
	h = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = u
	h = v
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	d = G
	e = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn5050(m, g, d, 3, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn3887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, i, v, w, c, j, x, y, z, A, B int32
	var C, D, k, E, d, l, F, e, g, G, n, H, I, o, h, J int32
	var K, L, N, O, P, Q, p, R, S, T int32
	f = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	j = f
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	k = f
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	d = j
	l = f
g:
	F = m.G1
	if F == 0 {
		goto h
	}
	g = d
i:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(k == n) != 0 {
		goto j
	}
	o = g
k:
	h = o
a:
	J = m.G1
	if J == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = v
	j = w
	goto c
m:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto e
f:
	d = 1
	l = base.B2i32(c == 0)
	goto g
h:
	if l != 0 {
		h = d
		goto a
	}
	if c&3 != 0 {
		h = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch e&31 - 1 {
	case 0:
		goto n
	case 1, 2:
		goto o
	default:
	}
	g = e
	goto i
o:
	m.StepsLeft = b
	return int32(uint32(e) >> 16)
n:
	m.StepsLeft = b
	return int32(uint32(e) >> 16)
j:
	m.StepsLeft = b - 1
	H = Fn4806(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto m
	}
	o = H
	goto k
l:
	m.StepsLeft = b
	return h
}
func Fn3957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, d, f, g, h, v, w int32
	var x, y, z, A, B, C, i, j, D, E, k, F, G, H, I, J int32
	var K, L, e, N, O, P int32
	l = m.G1
	if l == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	i = 0
d:
	if base.B2i32(v == 0)|base.B2i32(i == 0) != 0 {
		goto e
	}
	k = d
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 16
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = r
	f = s
	g = t
	h = u
	goto b
h:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 4
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 16
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto d
e:
	j = 1
	m.StepsLeft = b - 1
	D = Fn3958(m, d, f, g, h, j)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == j {
		goto h
	}
	k = D
	goto f
g:
	m.StepsLeft = b
	return k
}
func Fn3960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, g, e, j, x, y int32
	var z, A, B, C, D, k, E, F, G, h, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	j = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = e
	i = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	g = u
	e = v
	j = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G
	i = F
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, g, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn3991(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn3992(m, g, d, f)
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
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn3998(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn3998(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn4000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn3998(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, U, V, W, X, Y, n, Z, aa, ab, ac, z, o, F, p, ad int32
	var ae, af, ag, ah, ai, aj, G, ak, al, am, H, A, B, an, I, J int32
	var ao, ap, aq, ar, as, f, at, au, av, aw, ax, d, g, e, q, K int32
	var ay, az, aA, aB, aC, aD, aE, h, aF, aG, i, L, aH, aI, r, aJ int32
	var N, O, aK, aL, C, aM, s, j, aN, aO, k, aP, aQ, P, aR, c int32
	var aS, aT, aU, aV, aW, aX, Q, R, S, aY, aZ, D, a0, a1, a2, t int32
	var u, v, w, a3, a4, a5, a6, a7, a8, l, a9, ba, bb, E, bc, T int32
	var bd, be, bf, bg, bh, bi, bj, x, bk, bl, bm int32
	_ = aV
	y = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	z = l0
	o = l1
	F = y
	p = y
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	G = y
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	A = o
	B = F
h:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(G == I) != 0 {
		goto i
	}
	T = p
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = aa
	o = ab
	F = ac
	p = Z
	goto d
l:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = aj
	goto f
g:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	if o == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o+68)))
	H = am & 16777215
n:
	A = H
	B = al
	goto h
m:
	H = 0
	goto n
i:
	J = 0
	ao = m.G1
	if ao == 2 {
		goto o
	}
	d = B
	g = p
	e = z
	q = A
	K = J
p:
	ay = m.G1
	if ay == 2 {
		goto q
	}
	h = J
r:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto s
	}
	i = base.B2i32(e < 0)
t:
	if i != 0 {
		goto u
	}
	L = 1
v:
	if L != 0 {
		goto w
	}
	Q = d
	R = g
	S = i
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	D = Q
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		goto l
	}
	T = E
	goto j
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = at
	g = ax
	e = au
	q = av
	K = aw
	goto p
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	E = 0
	goto b
q:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	h = aE
	goto r
s:
	i = K
	goto t
u:
	L = aF
	goto v
w:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	r = g
E:
	aJ = m.G1
	N = 0
	if base.B2i32(aJ == N)|base.B2i32(h == N) != 0 {
		goto F
	}
	C = d
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	s = C
	j = r
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	k = i
K:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	c = s
M:
	aS = m.G1
	if aS == 0 {
		goto N
	}
O:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
Q:
	aX = m.G1
	if aX == 0 {
		goto R
	}
	Q = c
	R = j
	S = k
	goto x
D:
	if g != 0 {
		s = d
		j = g
		goto I
	}
	m.StepsLeft = b - 1
	aI = Fn611(m, q)
	a = m.M
	b = m.StepsLeft
	r = aI
	goto E
F:
	O = 0
	m.StepsLeft = b - 1
	aK = Fn3998(m, d, O, e, r)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		t = d
		u = r
		v = i
		w = O
		goto a
	}
	C = aK
	goto G
H:
	E = C
	goto b
J:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	k = aO
	goto K
L:
	m.StepsLeft = b - 1
	aQ = Fn1440(m, k, s, 8197, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aR = m.G1
	if aR == P {
		t = s
		u = j
		v = k
		w = P
		goto a
	}
	c = aQ
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT | 1073741824
	goto O
P:
	m.StepsLeft = b - 1
	aV = Fn626(m, c, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		t = c
		u = j
		v = k
		w = 2
		goto a
	}
	goto Q
R:
	E = c
	goto b
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aZ
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16903506, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = D
		u = R
		v = S
		w = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b
	return T
}
func Fn4023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, n, ai, aj, ak, c, o, C, al, am, an int32
	var ao, ap, aq, ar, p, as, at, g, au, h, av, D, i, aw, q, d int32
	var E, F, G, H, r, I, J, K, s, L, N, ax, e, O, t, ay int32
	var P, u, az, aA, aB, aC, aD, Q, aE, aF, R, S, aG, aH, aI, aJ int32
	var aK, aL, aM, T, aN, aO, j, aP, v, U, aQ, aR, w, x, f, aS int32
	var V, aT, aU, y, aV, W, aW, aX, X, k, aY, aZ, a0, a1, a2, a3 int32
	var a4, Y, a5, a6, a7, z, a8, A, a9, ba, Z, bb, aa, bc, ab, ac int32
	var bd, be, bf, bg, bh, bi, B, bj, bk, bl int32
	l = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	o = l
	C = l
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	p = l
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	t = C
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(p == P) != 0 {
		goto l
	}
	A = o
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	aa = c
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = ai
	o = ak
	C = aj
	goto g
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ab
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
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
	p = ar
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto q
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if au == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if av == 0 {
		e = h
		goto b
	}
	D = 3
	i = c + D
	if i&D == 0 {
		d = i
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aw == 0 {
		e = i
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		e = q
		goto b
	}
	d = q
a:
	E = d - 5
	F = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	r = F + G
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = r
		goto r
	}
	K = H
	s = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		K = N
		s = s + L
		goto s
	}
	e = N
b:
	O = e - c
t:
	t = O
	goto k
q:
	O = 0
	goto t
l:
	u = 0
	az = m.G1
	if az == 2 {
		goto u
	}
	R = u
	S = u
v:
	aG = m.G1
	if aG == 2 {
		goto w
	}
	T = u
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	j = S
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	x = R
	f = j
B:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(T == V) != 0 {
		goto C
	}
	y = x
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	X = f
F:
	k = X
c:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		ab = o
		ac = 0
		goto e
	}
	A = z
	goto m
u:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aF
	S = aE
	goto v
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	z = 0
	goto d
w:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = aM
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, _consts[60]))
	j = aO
	goto z
A:
	if j != 0 {
		k = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	if !(0 <= v) {
		x = v
		f = 0
		goto B
	}
	U = v & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if U < aQ {
		goto I
	}
	w = 0
J:
	*(*int32)(unsafe.Add(a, _consts[60])) = w
	z = w
	goto d
I:
	aR = *(*int32)(unsafe.Add(a, uint32(U*12)+uint32(_consts[8])))
	w = aR
	goto J
C:
	m.StepsLeft = b - 1
	aT = Fn642(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto H
	}
	y = aT
	goto D
E:
	if y < 0 {
		k = f
		goto c
	}
	W = y & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	if aW <= W {
		k = f
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W*12)+uint32(_consts[8])))
	X = aX
	goto F
G:
	z = k
	goto d
n:
	m.StepsLeft = b - 1
	ba = Fn4022(m, c, t, A)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		ab = A
		ac = Z
		goto e
	}
	aa = ba
	goto o
p:
	m.StepsLeft = b
	return aa
}
func Fn4024(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, am, an, ao, ap, aq, q, ar, as, at, c, r, F, au, av, aw int32
	var ax, ay, az, aA, s, aB, aC, h, aD, i, aE, G, j, aF, t, d int32
	var H, I, J, K, u, L, N, O, v, P, Q, aG, f, R, w, aH int32
	var S, e, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, T, U, V, W int32
	var aR, aS, aT, aU, aV, aW, aX, X, aY, aZ, x, l, Y, y, z, g int32
	var A, Z, a0, n, a1, aa, a2, a3, B, a4, ab, ac, ad, ae, af, C int32
	var a5, a6, a7, ag, a8, a9, ba, bb, bc, bd, o, be, bf, bg, ah, bh int32
	var D, bi, bj, ai, bk, aj, bl, ak, al, bm, bn, bo, bp, bq, br, E int32
	var bs, bt, bu int32
	p = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	c = l0
	r = p
	F = p
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	s = p
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	w = F
j:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(s == S) != 0 {
		goto k
	}
	D = r
l:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
	aj = c
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ar
	r = at
	F = as
	goto f
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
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
	s = aA
	goto h
i:
	if c&3 == 0 {
		d = c
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC == 0 {
		goto p
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aD == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aE == 0 {
		f = i
		goto b
	}
	G = 3
	j = c + G
	if j&G == 0 {
		d = j
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aF == 0 {
		f = j
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		f = t
		goto b
	}
	d = t
a:
	H = d - 5
	I = d - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	u = I + J
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = u
		goto q
	}
	O = K
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aG != 0 {
		O = Q
		v = v + P
		goto r
	}
	f = Q
b:
	R = f - c
s:
	w = R
	goto j
p:
	R = 0
	goto s
k:
	e = 0
	aI = m.G1
	if aI == 2 {
		goto t
	}
	T = e
	U = e
	V = e
	W = e
u:
	aR = m.G1
	if aR == 2 {
		goto v
	}
	X = e
w:
	aY = m.G1
	if aY == 0 {
		goto x
	}
	y = T
	z = U
	g = V
	A = W
	Z = e
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	n = y
A:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(X == aa) != 0 {
		goto B
	}
	B = n
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	af = B
E:
	C = af
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ak = r
		al = 0
		goto c
	}
	D = ah
	goto l
t:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = aN
	U = aQ
	V = aO
	W = aP
	goto u
H:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ah = 0
	goto d
v:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	X = aX
	goto w
x:
	aZ = m.G0
	x = aZ - 16
	m.G0 = x
	l = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	y = l
	z = Y
	g = x
	A = l
	Z = base.B2i32(Y == l)
	goto y
z:
	if Z != 0 {
		C = y
		goto F
	}
	n = g + 12
	goto A
B:
	m.StepsLeft = b - 1
	a2 = Fn3944(m, z, 16822849, n)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto H
	}
	B = a2
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = 0
	if ac < ab {
		goto I
	}
	ad = ac
J:
	if B != 0 {
		goto K
	}
	ae = 0
L:
	af = ae
	goto E
I:
	ad = ab
	goto J
K:
	ae = ad & 16777215
	goto L
G:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if C < a6 {
		goto M
	}
	ag = A
N:
	m.G0 = g + 16
	ah = ag
	goto d
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(C*12)+uint32(_consts[8])))
	ag = a7
	goto N
m:
	m.StepsLeft = b - 1
	bj = Fn4022(m, c, w, D)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bk = m.G1
	if bk == ai {
		ak = D
		al = ai
		goto c
	}
	aj = bj
	goto n
o:
	m.StepsLeft = b
	return aj
}
func Fn4050(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, q, r, s, t, g, u, v, d, h, w, x, y, z, A int32
	var B, C, i, D, j, b, k, E, F, G, l, H, I, f, J, n int32
	var K, L, N, O, P, Q, R, o, S, T, U int32
	e = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	d = l0
	h = e
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = e
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	b = h
	k = e
g:
	E = m.G1
	if E == 0 {
		goto h
	}
i:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto j
	}
	f = b
k:
	J = m.G1
	if J == 0 {
		goto l
	}
m:
	n = f
n:
	K = m.G1
	if K == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = u
	h = v
	goto c
p:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
	m.StepsLeft = c
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	b = j
	k = base.B2i32(j == 0)
	goto g
h:
	if k != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&31 == 5 {
		n = b
		goto n
	}
a:
	goto i
j:
	m.StepsLeft = c - 1
	H = Fn2845(m, b, 5, 16831442, 3265)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto p
	}
	f = H
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto m
o:
	m.StepsLeft = c
	return n
}
func Fn4069(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, o, p, q, r, b, s, t, u, v, w, x, y, f int32
	var z, d, A, g, B, e, C, h, i, D, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	k = m.G1
	if k == 2 {
		goto b
	}
	b = l0
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	f = 0
e:
	z = m.G1
	if z == 0 {
		goto f
	}
	e = b
g:
	C = m.G1
	h = 0
	if base.B2i32(C == h)|base.B2i32(f == h) != 0 {
		goto h
	}
i:
	E = m.G1
	if E == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	b = r
	goto c
k:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
	m.StepsLeft = c
	return 0
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto e
f:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	A = base.B2i32(d&31 == 27)
	if d&524288 != 0 {
		goto l
	}
	g = 1
m:
	if g == 0 {
		goto n
	}
	if d&31 == 27 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 524288
a:
	m.StepsLeft = c
	return b
n:
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	e = B
	goto g
l:
	g = A
	goto m
h:
	i = 0
	m.StepsLeft = c - 1
	Fn1016(m, e, 16831346, i)
	a = m.M
	c = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, e int32
	var A, f, B, C, g, h, D, E, F, d, G, i, j, H, I, J int32
	var K, L, N, O, k, P, Q, R, S, T int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	e = 0
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	h = l1
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	d = c
h:
	G = m.G1
	i = 0
	if base.B2i32(G == i)|base.B2i32(e == i) != 0 {
		goto i
	}
j:
	I = m.G1
	if I == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto b
m:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + k
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + k
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto d
e:
	f = c + 12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if B&32 != 0 {
		goto n
	}
	g = f
o:
	h = base.B2i32(g != l1)
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	g = C
	goto o
g:
	if h == 0 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	d = F
	goto h
p:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l2 == E {
		goto l
	}
	goto q
i:
	j = 0
	m.StepsLeft = b - 1
	Fn1016(m, d, 16859807, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto m
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4120(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, C, D, E, F, G, o, H, I, e, f, J, K, L, N, O int32
	var P, Q, g, R, p, S, T, U, V, W, X, Y, d, Z, aa, ab int32
	var ac, ad, ae, af, q, ag, r, h, ah, s, t, ai, aj, u, ak, al int32
	var am, an, ao, ap, v, aq, ar, as, at, au, w, av, c, aw, ax, x int32
	var ay, i, az, y, aA, aB, aC, z, A, aD, j, k, l, aE, aF, aG int32
	var aH, aI, aJ, B, aK, aL, aM int32
	n = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	f = n
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = n
f:
	R = m.G1
	p = 0
	if base.B2i32(R == p)|base.B2i32(g == p) != 0 {
		goto g
	}
	c = e
h:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto i
	}
	i = f
j:
	az = m.G1
	if i != 0 {
		goto k
	}
	y = 1
l:
	if y != 0 {
		goto m
	}
	A = c
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = H
	f = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto f
g:
	S = m.G1
	if S == 2 {
		goto p
	}
	d = e
q:
	Z = m.G1
	if Z == 2 {
		goto r
	}
	q = 0
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	h = d
u:
	ah = m.G1
	s = 0
	if base.B2i32(ah == s)|base.B2i32(q == s) != 0 {
		goto v
	}
	u = h
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G1
	if av == 1 {
		j = e
		k = f
		l = 0
		goto a
	}
	c = w
	goto h
p:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	d = Y
	goto q
y:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + v
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + v
	w = 0
	goto b
r:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af
	goto s
t:
	if 170 < uint32(d) {
		goto z
	}
	r = d
A:
	h = r
	goto u
z:
	r = int32(uint32(d) >> 4)
	goto A
v:
	t = 0
	m.StepsLeft = b - 1
	ai = Fn4333(m, h, t)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto y
	}
	u = ai
	goto w
x:
	w = u
	goto b
i:
	m.StepsLeft = b - 1
	ax = Fn4117(m, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ay = m.G1
	if ay == x {
		j = c
		k = f
		l = x
		goto a
	}
	i = ax
	goto j
k:
	y = az
	goto l
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	z = c
C:
	A = z
	goto n
B:
	m.StepsLeft = b - 1
	aB = Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = c
		k = i
		l = 2
		goto a
	}
	z = aB
	goto C
o:
	m.StepsLeft = b
	return A
}
func Fn4130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, I, J, K, L, r, N, O, f, s, P, Q, R, S, T int32
	var U, V, t, W, X, h, Y, u, v, Z, aa, ab, ac, ad, d, ae int32
	var af, ag, ah, ai, i, j, k, l, w, aj, ak, al, am, an, ao, ap int32
	var x, aq, n, y, ar, z, A, o, p, as, B, g, C, at, au, D int32
	var av, aw, ax, ay, az, aA, aB, e, aC, aD, aE, E, aF, c, aG, aH int32
	var aI, F, aJ, aK, aL, aM, aN, aO, aP, G, aQ, aR, aS int32
	q = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	f = l0
	s = q
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	t = q
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	h = s
g:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(t == u) != 0 {
		goto h
	}
	c = f
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = N
	s = O
	goto c
k:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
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
	t = V
	goto e
f:
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	h = X
	goto g
h:
	v = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	i = h
	j = f
	k = 5
	l = 12
	w = v
m:
	aj = m.G1
	if aj == 2 {
		goto n
	}
	x = v
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	o = i
	p = w
q:
	as = m.G1
	B = 0
	if base.B2i32(as == B)|base.B2i32(x == B) != 0 {
		goto r
	}
	D = o
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aF = m.G1
	if aF == 1 {
		goto k
	}
	c = E
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = ae
	j = af
	k = ag
	l = ah
	w = ai
	goto m
u:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	E = 0
	goto a
n:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	x = ap
	goto o
p:
	n = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if n != 0 {
		goto v
	}
	z = n
	A = 0
w:
	o = z
	p = A
	goto q
v:
	y = n + 12
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	A = ar
	goto w
r:
	g = 0
	C = 1
	m.StepsLeft = b - 1
	at = Fn1438(m, p, j, k, g, g, g, C, l)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == C {
		goto u
	}
	D = at
	goto s
t:
	E = D
	goto a
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	F = aI - 12
	if F != 0 {
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ&-3145729 | 1048576
	m.StepsLeft = b
	return c
x:
	base.MemoryFill(m, c+12, int32(0), F)
	goto y
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn4012(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn4200(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn4193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, k, u, v, c, g, w, x, y, z, A int32
	var B, C, d, D, l, E, F, e, G, H, n, I, f, J, K, L int32
	var h, i, N, O, P, Q, R, S, o, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	g = j
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	d = j
e:
	D = m.G1
	l = 0
	if base.B2i32(D == l)|base.B2i32(d == l) != 0 {
		goto f
	}
	e = g
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
	f = e
i:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 2) != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = u
	g = v
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn4271(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = g
		i = 0
		goto a
	}
	e = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn4066(m, c, 0, e)
	a = m.M
	b = m.StepsLeft
	n = 1
	I = m.G1
	if I == n {
		h = e
		i = n
		goto a
	}
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn4052(m, f, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		h = f
		i = 2
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return f
}
func Fn4207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, I, ai, aj, f, g, ak, al, am, an, ao, ap int32
	var aq, k, ar, J, h, as, at, au, av, aw, i, ax, ay, az, aA, aB int32
	var c, K, L, v, w, aC, aD, aE, aF, aG, aH, aI, l, aJ, N, n int32
	var o, aK, O, aL, P, aM, aN, d, aO, p, x, q, r, aP, Q, R int32
	var s, t, aQ, S, aR, aS, T, aT, U, y, aU, aV, V, aW, W, X int32
	var z, A, aX, aY, aZ, a0, Y, e, a1, Z, B, C, D, E, F, a2 int32
	var a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, aa, be, u, bf int32
	var bg, bh, bi, ab, bj, G, H, bk, bl, bm, bn, bo, bp, ac, bq, br int32
	var bs int32
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	g = l1
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	k = 0
h:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(k == J) != 0 {
		goto i
	}
j:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
	u = g
l:
	bf = m.G1
	if bf|u == 0 {
		goto m
	}
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
	ab = f
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = ai
	g = aj
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = H
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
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
	k = aq
	goto h
i:
	h = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	c = f
	K = h
	L = h
	v = h
	w = h
r:
	aC = m.G1
	if aC == 2 {
		goto s
	}
	l = h
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	n = K
	o = L
v:
	aK = m.G1
	if o != 0 {
		goto w
	}
	O = 1
x:
	if O == 0 {
		e = n
		goto a
	}
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(l == P) != 0 {
		goto y
	}
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = n
	x = o
	q = v
	r = w
B:
	aP = m.G1
	if aP == 0 {
		goto C
	}
	s = p
	t = x
D:
	aQ = m.G1
	if t != 0 {
		goto E
	}
	S = 1
F:
	if S != 0 {
		goto G
	}
	y = s
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	W = y
	X = t
J:
	z = W
	A = X
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Y = z
O:
	e = Y
a:
	a1 = m.G1
	Z = 3145728
	if base.B2i32(a1 == 0)&base.B2i32(e&Z == Z) != 0 {
		goto P
	}
d:
	bb = m.G1
	if bb == 1 {
		G = g
		H = 0
		goto b
	}
	goto j
q:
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
	c = ax
	K = aB
	L = ay
	v = aA
	w = az
	goto r
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = F
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	goto d
s:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	n = N
	o = base.B2i32(N&1074321408 == 0)
	goto v
w:
	O = aK
	goto x
y:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = n
		C = o
		D = v
		E = w
		F = 0
		goto c
	}
	goto z
A:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		e = d
		goto a
	}
	if d&1073745920 == 0 {
		e = d
		goto a
	}
	if c == 0 {
		e = d
		goto a
	}
	if c&3 != 0 {
		e = d
		goto a
	}
	if d&31 == 27 {
		e = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = d
	x = 1
	q = base.B2i32(uint32(d&532676608) < 12582912)
	r = aO
	goto B
C:
	if q != 0 {
		z = p
		A = x
		goto K
	}
	Q = 127
	R = int32(uint32(p)>>22) & Q
	s = R
	t = base.B2i32(R != Q)
	goto D
E:
	S = aQ
	goto F
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto Q
	}
	U = s
R:
	y = U
	goto H
Q:
	m.StepsLeft = b - 1
	aS = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aT = m.G1
	if aT == T {
		B = s
		C = t
		D = q
		E = r
		F = T
		goto c
	}
	U = aS
	goto R
I:
	m.StepsLeft = b - 1
	aV = Fn611(m, y)
	a = m.M
	b = m.StepsLeft
	V = aV + 12
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	W = V
	X = aW
	goto J
L:
	m.StepsLeft = b - 1
	Fn3975(m, c, r, 0, A)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		B = z
		C = A
		D = q
		E = r
		F = 2
		goto c
	}
	goto M
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = a0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = e & -3145729
	goto d
k:
	m.StepsLeft = b - 1
	bd = Fn4275(m, f, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		G = g
		H = aa
		goto b
	}
	u = bd
	goto l
m:
	m.StepsLeft = b
	return 2
n:
	m.StepsLeft = b - 1
	bh = Fn4095(m, f, u)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		G = u
		H = 2
		goto b
	}
	ab = bh
	goto o
p:
	m.StepsLeft = b
	return ab
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, d, g, h, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = w
	g = z
	h = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn4012(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn4277(m, e, g, h, 0)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn4210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, s, t, u, v, c, w, x, y, z, d, g, h, n, A int32
	var B, C, D, E, F, G, i, H, I, j, J, o, K, L, e, N int32
	var k, O, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	l = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	n = l
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = l
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = n
g:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(i == o) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = w
	g = z
	h = x
	n = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn4012(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	k = 1
	m.StepsLeft = b - 1
	O = Fn4277(m, e, g, h, k)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == k {
		p = e
		q = k
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn4211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn4012(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn4216(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn4212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, c, w, x, y, z, g, h, d, l, A int32
	var B, C, D, E, F, G, i, H, I, j, J, n, K, L, e, N int32
	var O, o, P, Q, p, q, R, S, T, U, V, W, f, X, Y, Z int32
	_ = O
	k = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	g = l0
	h = l1
	d = l2
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	i = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	j = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(i == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = w
	h = z
	d = x
	l = y
	goto c
a:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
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
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn4012(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = 0
		goto a
	}
	e = K
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn4217(m, g, h, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	P = m.G1
	if P == o {
		p = e
		q = o
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return e
}
func Fn4242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, ah, h int32
	var ai, v, aj, ak, al, am, an, ao, ap, d, aq, ar, as, at, au, av int32
	var aw, w, ax, ay, az, x, i, aA, y, z, aB, aC, A, aD, aE, aF int32
	var aG, aH, aI, B, aJ, aK, aL, aM, aN, l, aO, j, aP, aQ, C, aR int32
	var e, aS, D, E, aT, n, aU, aV, aW, aX, aY, o, aZ, a0, a1, f int32
	var F, G, a2, a3, a4, a5, a6, a7, a8, p, a9, ba, bb, k, q, bc int32
	var H, bd, be, c, bf, bg, bh, I, bi, bj, J, K, r, L, bk, N int32
	var O, P, Q, bl, bm, bn, bo, bp, bq, s, br, bs, bt, R, bu, S int32
	var bv, t, u, bw, bx, by, bz, bA, T, bB, bC, bD, bE, bF int32
	U = m.G1
	if U == 2 {
		goto f
	}
	g = l0
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	h = 0
i:
	ai = m.G1
	v = 0
	if base.B2i32(ai == v)|base.B2i32(h == v) != 0 {
		goto j
	}
	j = g
k:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	e = j
m:
	aS = m.G1
	D = 0
	if base.B2i32(aS == D)&base.B2i32(D <= e+1073741824) != 0 {
		goto n
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto o
	}
	S = e
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto g
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + T
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + T
	m.StepsLeft = b
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = ah
	goto i
j:
	aj = m.G1
	if aj == 2 {
		goto r
	}
	d = g
s:
	aq = m.G1
	if aq == 2 {
		goto t
	}
	w = 0
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	i = d
w:
	aA = m.G1
	y = 0
	if base.B2i32(aA == y)|base.B2i32(w == y) != 0 {
		goto x
	}
	A = i
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		t = g
		u = 0
		goto a
	}
	j = l
	goto k
r:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto s
A:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = z
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + B
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + B
	l = 0
	goto b
t:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto u
v:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay&31 == 20 {
		az = *(*int32)(unsafe.Add(a, uint32(d+12)))
		l = az
		goto b
	}
c:
	if 43775 < uint32(d) {
		goto B
	}
	x = 8
C:
	i = int32(uint32(d) >> (uint(x) % 32))
	goto w
B:
	x = 12
	goto C
x:
	z = 0
	m.StepsLeft = b - 1
	aB = Fn4333(m, i, z)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto A
	}
	A = aB
	goto y
z:
	l = A
	goto b
l:
	m.StepsLeft = b - 1
	aQ = Fn4045(m, j, 0)
	a = m.M
	b = m.StepsLeft
	C = 1
	aR = m.G1
	if aR == C {
		t = j
		u = C
		goto a
	}
	e = aQ
	goto m
n:
	E = 1
	m.StepsLeft = b
	return e<<(uint(E)%32) | E
o:
	n = 0
	aU = m.G1
	if aU == 2 {
		goto D
	}
	f = e
	F = n
	G = n
E:
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	p = n
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	k = F
	q = G
I:
	bc = m.G1
	H = 0
	if base.B2i32(bc == H)|base.B2i32(p == H) != 0 {
		goto J
	}
	c = k
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
M:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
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
		t = e
		u = 2
		goto a
	}
	S = R
	goto p
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = aZ
	F = a1
	G = a0
	goto E
e:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Q
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	R = 0
	goto d
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	p = a8
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	k = bb
	q = ba
	goto I
J:
	m.StepsLeft = b - 1
	bd = Fn1440(m, k, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		P = k
		Q = 0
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
	I = 1
	bi = m.G1
	if bi == I {
		P = c
		Q = I
		goto e
	}
	goto O
P:
	J = f >> 31
	K = J ^ f - J
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = K
	N = r
	O = 1
R:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = O
	if f < 0 {
		goto S
	}
T:
	R = c
	goto d
Q:
	L = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	N = L
	O = K
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = N & -8193
	goto T
q:
	m.StepsLeft = b
	return S
}
func Fn4349(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Q, R, S, T, U, u, V, W, c, v, X, Y, Z, aa, ab int32
	var ac, ad, w, ae, x, i, l, af, y, d, ag, ah, ai, aj, ak, e int32
	var al, am, an, ao, ap, f, n, z, A, B, aq, ar, as, at, au, av int32
	var aw, C, ax, ay, D, az, o, g, p, aA, q, aB, E, aC, aD, aE int32
	var F, r, G, aF, H, I, J, K, L, j, aG, aH, aI, aJ, aK, aL int32
	var aM, h, aN, aO, aP, N, aQ, k, aR, O, aS, aT, s, aU, aV, aW int32
	var aX, aY, aZ, P, a0, a1, a2 int32
	t = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	c = l0
	v = t
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	w = t
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	i = c
	l = v
j:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(w == y) != 0 {
		goto k
	}
	k = i
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = V
	v = W
	goto f
n:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	m.StepsLeft = b
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = ad
	goto h
i:
	if 170 < uint32(c) {
		goto o
	}
	x = c
p:
	i = x
	l = 0
	goto j
o:
	x = int32(uint32(c) >> 4)
	goto p
k:
	d = 0
	ag = m.G1
	if ag == 2 {
		goto q
	}
	f = i
	n = d
	z = d
	A = d
	B = d
r:
	aq = m.G1
	if aq == 2 {
		goto s
	}
	C = d
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	o = z
	g = A
	p = B
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	q = o
x:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(C == E) != 0 {
		goto y
	}
b:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G1
	if aQ == 1 {
		goto n
	}
	k = N
	goto l
q:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = al
	n = am
	z = an
	A = ap
	B = ao
	goto r
A:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
	N = 0
	goto c
s:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto t
u:
	ay = m.G0
	D = ay - 16
	m.G0 = D
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	o = az
	g = D
	p = 0
	goto v
w:
	if o != 0 {
		goto b
	}
	q = g + 12
	goto x
y:
	m.StepsLeft = b - 1
	Fn5339(m, q)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto A
	}
	goto b
z:
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(aE) <= uint32(f-1) {
		j = p
		goto a
	}
	F = int32(uint32(f) >> 9)
	r = *(*int32)(unsafe.Add(a, _consts[63]))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G&8192 != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	H = aF
C:
	I = 0
	if uint32(H) <= uint32(F) {
		j = I
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn193(m, r, F)
	a = m.M
	b = m.StepsLeft
	if J == 2 {
		j = I
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn193(m, J, n|f<<1&1022)
	a = m.M
	b = m.StepsLeft
	if K == 2 {
		goto D
	}
	L = K
E:
	j = L
a:
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if aG == 0 {
		goto F
	}
G:
	m.G0 = g + 16
	N = j
	goto c
B:
	H = int32(uint32(G)>>15) & 127
	goto C
D:
	L = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn5342(m, g+12)
	a = m.M
	b = m.StepsLeft
	goto G
m:
	if k == 0 {
		s = l
		goto d
	}
	O = k + 12
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aS&32 == 0 {
		s = O
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	s = aT
d:
	m.StepsLeft = b
	return s
}
func Fn4381(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ad, ae, af, ag, ah, H, ai, aj, I, x, ak, al, am, an, ao int32
	var ap, aq, J, ar, as, y, at, K, z, au, av, aw, ax, ay, l, az int32
	var aA, aB, aC, e, c, d, L, aD, aE, aF, aG, aH, aI, aJ, f, aK int32
	var N, O, g, aL, A, h, aM, P, Q, aN, aO, i, aP, aQ, j, k int32
	var aR, R, aS, S, aT, n, aU, o, aV, T, aW, aX, B, aY, U, V int32
	var C, W, aZ, X, Y, Z, aa, a0, a1, D, a2, a3, a4, p, q, r int32
	var s, t, a5, a6, a7, a8, a9, ba, u, bb, bc, bd, E, be, v, bf int32
	var ab, bg, bh, F, G, bi, bj, bk, bl, bm, bn, ac, bo, bp, bq int32
	w = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	I = w
	x = w
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	J = w
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	y = I
i:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(J == K) != 0 {
		goto j
	}
	v = x
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = ai
	x = aj
	goto e
m:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = x
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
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
	J = aq
	goto g
h:
	as = *(*int32)(unsafe.Add(a, _consts[64]))
	y = as
	goto i
j:
	z = 0
	au = m.G1
	if au == 2 {
		goto n
	}
	e = y
	c = 20
	d = 17208608
	L = z
o:
	aD = m.G1
	if aD == 2 {
		goto p
	}
	f = z
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	O = z
	g = L
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	h = g
u:
	aM = m.G1
	P = 0
	if base.B2i32(aM == P)|base.B2i32(f == P) != 0 {
		goto v
	}
	i = d
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	j = i
	k = h
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	n = j
z:
	aU = m.G1
	if aU != 0 {
		goto A
	}
	o = n + 16
B:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	B = c
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
F:
	U = o
	V = B
	C = n
	W = k
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	X = U
	Y = V
	Z = C
	aa = W
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	D = X
K:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	a4 = m.G1
	if a4 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G1
	if be == 1 {
		goto m
	}
	v = E
	goto k
n:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = az
	c = aA
	d = aB
	L = aC
	goto o
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = t
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	E = 0
	goto b
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = aJ
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(d+32)))
	O = base.B2i32(N&2 == 0)
	g = N
	goto s
t:
	if O != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		X = e
		Y = c
		Z = d
		aa = g
		goto I
	}
	A = c + 16
	if 320 < uint32(A) {
		j = d
		k = A
		goto c
	}
	h = A
	goto u
v:
	Q = 0
	m.StepsLeft = b - 1
	aN = Fn1446(m, e, 2, Q, d, h)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = e
		q = c
		r = d
		s = h
		t = Q
		goto a
	}
	i = aN
	goto w
x:
	aQ = base.B2i32(c == 0)
	if c == 0 {
		U = aQ
		V = c
		C = i
		W = h
		goto G
	}
	base.MemoryFill(m, i+16, int32(0), c)
	E = i
	goto b
y:
	R = 0
	m.StepsLeft = b - 1
	aS = Fn1446(m, e, R, R, j, 20)
	a = m.M
	b = m.StepsLeft
	S = 1
	aT = m.G1
	if aT == S {
		p = e
		q = c
		r = j
		s = k
		t = S
		goto a
	}
	n = aS
	goto z
A:
	o = e
	goto B
C:
	T = 1
	m.StepsLeft = b - 1
	aW = Fn1441(m, T, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == T {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	B = aW
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	goto F
H:
	E = C
	goto b
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	D = a1
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = D
		q = Y
		r = Z
		s = aa
		t = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = v + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bg&2 == 0 {
		goto O
	}
	F = ab
P:
	G = F + 12
	*(*int32)(unsafe.Add(a, uint32(F+16))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = G
	m.StepsLeft = b
	return v
O:
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = bh
	goto P
}
func Fn4382(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, H, ag, ah, w, x, ai, aj, ak, al, am int32
	var an, ao, ap, I, y, aq, ar, as, at, au, l, av, aw, ax, ay, e int32
	var c, d, J, az, aA, aB, aC, aD, aE, aF, f, aG, K, L, g, aH int32
	var z, h, aI, N, O, aJ, aK, i, aL, aM, j, k, aN, P, aO, Q int32
	var aP, n, aQ, o, aR, R, aS, aT, A, aU, S, T, B, U, aV, V int32
	var W, X, Y, aW, aX, C, aY, aZ, a0, p, q, r, s, t, a1, a2 int32
	var a3, a4, a5, a6, u, a7, a8, a9, D, ba, v, bb, Z, bc, bd, E int32
	var F, be, bf, bg, bh, bi, bj, aa, bk, bl, bm int32
	G = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	w = l0
	x = G
e:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto f
	}
	I = G
g:
	if base.B2i32(ai == 0)|base.B2i32(I == 0) != 0 {
		goto h
	}
	v = x
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = ag
	x = ah
	goto e
k:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = ap
	goto g
h:
	y = 0
	aq = m.G1
	if aq == 2 {
		goto l
	}
	e = w
	c = 20
	d = 17208608
	J = y
m:
	az = m.G1
	if az == 2 {
		goto n
	}
	f = y
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	L = y
	g = J
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	h = g
s:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(f == N) != 0 {
		goto t
	}
	i = d
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	j = i
	k = h
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	o = n + 16
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	A = c
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
D:
	S = o
	T = A
	B = n
	U = k
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	V = S
	W = T
	X = B
	Y = U
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	C = V
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		goto k
	}
	v = D
	goto i
l:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = av
	c = aw
	d = ax
	J = ay
	goto m
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	D = 0
	goto b
n:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = aF
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(d+32)))
	L = base.B2i32(K&2 == 0)
	g = K
	goto q
r:
	if L != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		V = e
		W = c
		X = d
		Y = g
		goto G
	}
	z = c + 16
	if 320 < uint32(z) {
		j = d
		k = z
		goto c
	}
	h = z
	goto s
t:
	O = 0
	m.StepsLeft = b - 1
	aJ = Fn1446(m, e, 2, O, d, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		p = e
		q = c
		r = d
		s = h
		t = O
		goto a
	}
	i = aJ
	goto u
v:
	aM = base.B2i32(c == 0)
	if c == 0 {
		S = aM
		T = c
		B = i
		U = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	D = i
	goto b
w:
	P = 0
	m.StepsLeft = b - 1
	aO = Fn1446(m, e, P, P, j, 20)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aP = m.G1
	if aP == Q {
		p = e
		q = c
		r = j
		s = k
		t = Q
		goto a
	}
	n = aO
	goto x
y:
	o = e
	goto z
A:
	R = 1
	m.StepsLeft = b - 1
	aS = Fn1441(m, R, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	A = aS
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto D
F:
	D = B
	goto b
H:
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aX
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		p = C
		q = W
		r = X
		s = Y
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = v + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bc&2 == 0 {
		goto M
	}
	E = Z
N:
	F = E + 12
	*(*int32)(unsafe.Add(a, uint32(E+16))) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = F
	m.StepsLeft = b
	return v
M:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	E = bd
	goto N
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, e, v, w, x, c, f, g, y, z, A, B int32
	var C, D, E, h, F, j, k, G, H, d, I, J, l, K, n, L int32
	var o, p, N, O, P, Q, R, S, i, T, U, V int32
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	h = 0
e:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(h == j) != 0 {
		goto f
	}
	d = c
g:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(h == 1) != 0 {
		goto h
	}
	n = d
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	g = x
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	h = E
	goto e
f:
	k = 1
	m.StepsLeft = b - 1
	G = Fn4387(m, c, k)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == k {
		o = c
		p = 0
		goto a
	}
	d = G
	goto g
h:
	m.StepsLeft = b - 1
	J = Fn1161(m, f, g, 2542, d)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		o = d
		p = l
		goto a
	}
	n = J
	goto i
j:
	m.StepsLeft = b
	return n
}
func Fn4410(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, g, u, v, c, h, w, x, y, z, A int32
	var B, C, i, D, E, j, F, k, e, l, G, H, f, I, n, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	h = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = d
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	e = h
	l = d
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	f = c
i:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(i == n) != 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	h = v
	goto c
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F | 2
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	e = k
	l = base.B2i32(k == 0)
	goto g
h:
	if l != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+88)))
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto a
	goto a
}
func Fn4443(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, u, c, h, v, w, x, y, z int32
	var A, B, i, C, D, E, j, F, k, G, d, e, H, l, I, J int32
	var K, L, N, O, P, n, Q, R, S int32
	f = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
	h = f
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	i = f
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	d = c
	e = h
g:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(i == l) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
	h = u
	goto c
i:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto e
f:
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	if D <= 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F | 8
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+88)))
	d = G
	e = k
	goto g
h:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, w, i, c, j, x, y, z, A int32
	var B, C, D, k, E, F, G, H, d, f, g, I, l, n, J, K int32
	var o, L, N, O, P, Q, R, S, h, T, U, V int32
	p = m.G1
	if p == 2 {
		goto a
	}
	i = l0
	c = l1
	j = l2
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = i
	f = c
	g = j
f:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = u
	c = v
	j = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	d = F
	f = H
	g = G
	goto f
g:
	n = 0
	m.StepsLeft = b - 1
	J = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, g, n)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn4513(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, H, ag, ah, x, y, ai, aj, ak, al, am int32
	var an, ao, ap, I, z, aq, ar, as, at, au, n, av, aw, ax, ay, e int32
	var c, d, J, az, aA, aB, aC, aD, aE, aF, g, aG, K, L, h, aH int32
	var A, i, aI, N, O, aJ, aK, j, aL, aM, k, l, aN, P, aO, Q int32
	var aP, o, aQ, p, aR, R, aS, aT, B, aU, S, T, C, U, aV, V int32
	var W, X, Y, aW, aX, D, aY, aZ, a0, q, r, s, t, u, a1, a2 int32
	var a3, a4, a5, a6, v, a7, a8, a9, E, ba, w, bb, Z, bc, bd, f int32
	var F, be, bf, bg, bh, bi, bj, aa, bk, bl, bm int32
	G = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	x = l0
	y = G
e:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto f
	}
	I = G
g:
	if base.B2i32(ai == 0)|base.B2i32(I == 0) != 0 {
		goto h
	}
	w = y
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = ag
	y = ah
	goto e
k:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = ap
	goto g
h:
	z = 0
	aq = m.G1
	if aq == 2 {
		goto l
	}
	e = x
	c = 40
	d = 17208792
	J = z
m:
	az = m.G1
	if az == 2 {
		goto n
	}
	g = z
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	L = z
	h = J
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	i = h
s:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(g == N) != 0 {
		goto t
	}
	j = d
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	k = j
	l = i
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	o = k
x:
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	p = o + 16
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	B = c
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
D:
	S = p
	T = B
	C = o
	U = l
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	V = S
	W = T
	X = C
	Y = U
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	D = V
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		goto k
	}
	w = E
	goto i
l:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = av
	c = aw
	d = ax
	J = ay
	goto m
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = u
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	E = 0
	goto b
n:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(d+32)))
	L = base.B2i32(K&2 == 0)
	h = K
	goto q
r:
	if L != 0 {
		k = d
		l = h
		goto c
	}
	if h&1 == 0 {
		V = e
		W = c
		X = d
		Y = h
		goto G
	}
	A = c + 16
	if 320 < uint32(A) {
		k = d
		l = A
		goto c
	}
	i = A
	goto s
t:
	O = 0
	m.StepsLeft = b - 1
	aJ = Fn1446(m, e, 2, O, d, i)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		q = e
		r = c
		s = d
		t = i
		u = O
		goto a
	}
	j = aJ
	goto u
v:
	aM = base.B2i32(c == 0)
	if c == 0 {
		S = aM
		T = c
		C = j
		U = i
		goto E
	}
	base.MemoryFill(m, j+16, int32(0), c)
	E = j
	goto b
w:
	P = 0
	m.StepsLeft = b - 1
	aO = Fn1446(m, e, P, P, k, 20)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aP = m.G1
	if aP == Q {
		q = e
		r = c
		s = k
		t = l
		u = Q
		goto a
	}
	o = aO
	goto x
y:
	p = e
	goto z
A:
	R = 1
	m.StepsLeft = b - 1
	aS = Fn1441(m, R, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
		q = p
		r = c
		s = o
		t = l
		u = 2
		goto a
	}
	B = aS
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto D
F:
	E = C
	goto b
H:
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	D = aX
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		q = D
		r = W
		s = X
		t = Y
		u = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = w + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w+12))))
	if bc&2 == 0 {
		goto M
	}
	f = Z
N:
	F = f + 28
	*(*int32)(unsafe.Add(a, uint32(f+32))) = F
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = f
	*(*int32)(unsafe.Add(a, uint32(F))) = F
	m.StepsLeft = b
	return w
M:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = bd
	goto N
}
func Fn4540(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, u, v, w, i, x, y, c, j, z, A, B, C, D int32
	var E, F, f, G, k, l, g, n, H, d, I, J, K, L, h, N int32
	var o, O, p, q, P, Q, R, S, T, U, r, V, W, X int32
	e = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	j = e
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	f = e
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	g = j
	n = e
h:
	H = m.G1
	d = 0
	I = m.G1
	if base.B2i32(n&base.B2i32(H == d) == d)&(base.B2i32(I == d)|base.B2i32(f == d)) != 0 {
		goto i
	}
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	h = c
l:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = x
	j = y
	goto d
b:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	g = l
	n = base.B2i32(l == 0)
	goto h
i:
	m.StepsLeft = b - 1
	Fn1466(m, g)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		p = c
		q = 0
		goto b
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = L
	goto l
m:
	m.StepsLeft = b - 1
	Fn1466(m, h)
	a = m.M
	b = m.StepsLeft
	o = 1
	O = m.G1
	if O == o {
		p = h
		q = o
		goto b
	}
	goto a
	goto a
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, i, R, S, T, j, c, k, U, V, W, X int32
	var Y, Z, aa, l, ab, d, ac, v, w, ad, ae, af, ag, ah, e, ai int32
	var aj, ak, al, f, n, o, x, am, an, ao, ap, aq, ar, as, y, at int32
	var au, p, av, z, aw, ax, A, ay, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH, B, aI, q, aJ, aK, aL, aM, aN, aO, C, aP, aQ, h, r int32
	var aR, aS, aT, aU, aV, aW, aX, s, aY, D, aZ, a0, t, a1, E, a2 int32
	var a3, F, G, a4, a5, a6, a7, a8, a9, H, ba, bb, bc, I, bd, be int32
	var J, K, bf, bg, bh, bi, bj, bk, u, bl, bm, bn int32
	L = m.G1
	if L == 2 {
		goto d
	}
	j = l0
	c = l2
	k = l3
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = 0
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	d = j
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(l == v) != 0 {
		goto j
	}
	q = d
k:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
m:
	be = m.G1
	if be == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = R
	c = S
	k = T
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto g
h:
	if j != 0 {
		goto o
	}
	d = l1 - c
	goto i
j:
	w = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	f = d
	n = c
	o = k
	x = w
q:
	am = m.G1
	if am == 2 {
		goto r
	}
	y = w
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	p = x
u:
	av = m.G1
	z = 0
	if base.B2i32(av == z)|base.B2i32(y == z) != 0 {
		goto v
	}
	A = f
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		J = d
		K = 0
		goto a
	}
	q = B
	goto k
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ai
	n = aj
	o = ak
	x = al
	goto q
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	B = 0
	goto b
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = as
	goto s
t:
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	p = au
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn3998(m, p, f, n, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	A = aw
	goto w
x:
	B = A
	goto b
l:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	h = 68
	r = q
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	s = 0
C:
	aY = m.G1
	D = 0
	if base.B2i32(aY == D)|base.B2i32(s == D) != 0 {
		goto D
	}
	t = h
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
I:
	I = 1
	bd = m.G1
	if bd == I {
		J = q
		K = I
		goto a
	}
	goto m
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = aP
	r = aQ
	goto A
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto I
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	s = aX
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn1110(m, h, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		F = h
		G = 0
		goto c
	}
	t = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn1138(m, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	a2 = m.G1
	if a2 == E {
		F = t
		G = E
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4572(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, d, f, i, w, x, y int32
	var z, A, B, C, j, D, E, k, c, F, l, n, G, H, I, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	var U int64
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	f = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(j == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = t
	f = u
	i = v
	goto b
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	E = m.G0
	k = E - 16
	m.G0 = k
	c = k
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	Fn4573(m, c, f, n)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == n {
		goto k
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	J = base.I32_div_s(I, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(J)
	m.G0 = c + 16
	goto j
}
func Fn4581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ab, ac, ad, ae, af, G, ag, ah, x, y, ai, aj, ak, al, am int32
	var an, ao, ap, H, z, aq, ar, as, at, au, l, av, aw, ax, ay, e int32
	var c, d, I, az, aA, aB, aC, aD, aE, aF, f, aG, J, K, g, aH int32
	var A, h, aI, L, N, aJ, aK, i, aL, aM, j, k, aN, O, aO, P int32
	var aP, n, aQ, o, aR, Q, aS, aT, B, aU, R, S, C, T, aV, U int32
	var V, W, X, aW, aX, D, aY, aZ, a0, p, q, r, s, t, a1, a2 int32
	var a3, a4, a5, a6, u, a7, a8, a9, E, ba, v, bb, Y, bc, bd, w int32
	var Z, be, bf, bg, bh, bi, bj, bk, bl, aa, bm, bn, bo int32
	F = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	x = l0
	y = F
e:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto f
	}
	H = F
g:
	if base.B2i32(ai == 0)|base.B2i32(H == 0) != 0 {
		goto h
	}
	v = y
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+4))
	x = ag
	y = ah
	goto e
k:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = ap
	goto g
h:
	z = 0
	aq = m.G1
	if aq == 2 {
		goto l
	}
	e = x
	c = 32
	d = 17209152
	I = z
m:
	az = m.G1
	if az == 2 {
		goto n
	}
	f = z
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	K = z
	g = I
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	h = g
s:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(f == L) != 0 {
		goto t
	}
	i = d
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	j = i
	k = h
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	n = j
x:
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	o = n + 16
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	B = c
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
D:
	R = o
	S = B
	C = n
	T = k
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	U = R
	V = S
	W = C
	X = T
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	D = U
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		goto k
	}
	v = E
	goto i
l:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = av
	c = aw
	d = ax
	I = ay
	goto m
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	E = 0
	goto b
n:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = aF
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(d+32)))
	K = base.B2i32(J&2 == 0)
	g = J
	goto q
r:
	if K != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		U = e
		V = c
		W = d
		X = g
		goto G
	}
	A = c + 16
	if 320 < uint32(A) {
		j = d
		k = A
		goto c
	}
	h = A
	goto s
t:
	N = 0
	m.StepsLeft = b - 1
	aJ = Fn1446(m, e, 2, N, d, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		p = e
		q = c
		r = d
		s = h
		t = N
		goto a
	}
	i = aJ
	goto u
v:
	aM = base.B2i32(c == 0)
	if c == 0 {
		R = aM
		S = c
		C = i
		T = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	E = i
	goto b
w:
	O = 0
	m.StepsLeft = b - 1
	aO = Fn1446(m, e, O, O, j, 20)
	a = m.M
	b = m.StepsLeft
	P = 1
	aP = m.G1
	if aP == P {
		p = e
		q = c
		r = j
		s = k
		t = P
		goto a
	}
	n = aO
	goto x
y:
	o = e
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	aS = Fn1441(m, Q, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == Q {
		p = o
		q = c
		r = n
		s = k
		t = 2
		goto a
	}
	B = aS
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	goto D
F:
	E = C
	goto b
H:
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	D = aX
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		p = D
		q = V
		r = W
		s = X
		t = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Y = v + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if bc&2 == 0 {
		goto M
	}
	w = Y
N:
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	*(*int32)(unsafe.Add(a, uint32(w+20))) = 2
	Z = w + 28
	be = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bf = be&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bf)
	m.StepsLeft = b
	return v
M:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	w = bd
	goto N
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, f, v, w, x, j, g, c, y, z, A, B int32
	var C, D, E, h, F, G, d, H, k, I, J, e, K, L, l, N int32
	var n, O, o, p, P, Q, R, S, T, U, i, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	j = l0
	g = l1
	c = l2
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	h = 0
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	d = j
g:
	H = m.G1
	k = 0
	if base.B2i32(H == k)|base.B2i32(h == k) != 0 {
		goto h
	}
	e = d
i:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
	n = e
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = v
	g = w
	c = x
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	h = E
	goto e
f:
	G = *(*int32)(unsafe.Add(a, _consts[66]))
	d = G
	goto g
h:
	m.StepsLeft = b - 1
	I = Fn4347(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		o = d
		p = 0
		goto a
	}
	e = I
	goto i
j:
	m.StepsLeft = b - 1
	L = Fn4652(m, c, g, c, 0, e, 2)
	a = m.M
	b = m.StepsLeft
	l = 1
	N = m.G1
	if N == l {
		o = e
		p = l
		goto a
	}
	n = L
	goto k
l:
	m.StepsLeft = b
	return n
}
func Fn4701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, h, E, F, G, i, j, r, H, I, J int32
	var K, L, N, O, s, P, Q, c, d, k, R, t, S, T, U, V int32
	var W, e, X, Y, Z, aa, f, l, n, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, v, aj, ak, w, al, am, an, ao, ap, aq, ar, g, as int32
	var at, au, x, av, y, aw, ax, ay, az, aA, aB, aC, p, aD, aE, aF int32
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = q
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = j
	k = r
g:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	aw = m.G1
	if aw == 0 {
		goto j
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
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = E
	j = F
	r = G
	goto c
k:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = O
	goto e
f:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = c + 12
	k = c
	goto g
h:
	S = m.G1
	if S == 2 {
		goto l
	}
	f = i
	l = 145
	n = d
	o = 1
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	y = x
	goto i
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = X
	l = Y
	n = aa
	o = Z
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	x = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto o
p:
	v = 0
	m.StepsLeft = b - 1
	aj = Fn4948(m, f, l, o, n, v)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto s
	}
	w = aj
	goto q
r:
	x = w
	goto a
j:
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn4745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, q, af, ag, ah, c, r, C, ai, aj, ak int32
	var al, am, an, ao, D, ap, aq, j, ar, k, as, E, l, at, s, d int32
	var F, G, H, I, t, J, K, L, u, N, O, au, g, P, e, av int32
	var Q, R, aw, ax, ay, az, aA, S, aB, aC, f, T, aD, aE, aF, aG int32
	var aH, aI, aJ, n, aK, o, aL, aM, aN, h, aO, U, aP, aQ, i, aR int32
	var v, w, aS, V, aT, aU, W, X, aV, aW, aX, x, y, z, aY, aZ int32
	var a0, a1, a2, a3, Y, a4, a5, a6, Z, a7, A, a8, a9, ba, bb, bc int32
	var bd, be, B, bf, bg, bh int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	c = l0
	r = p
	C = p
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	D = p
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	e = C
k:
	av = m.G1
	Q = 0
	if base.B2i32(av == Q)|base.B2i32(D == Q) != 0 {
		goto l
	}
	A = r
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = af
	r = ah
	C = ag
	goto g
o:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = b
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	D = ao
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq == 0 {
		goto p
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ar == 0 {
		g = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as == 0 {
		g = k
		goto b
	}
	E = 3
	l = c + E
	if l&E == 0 {
		d = l
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if at == 0 {
		g = l
		goto b
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto b
	}
	d = s
a:
	F = d - 5
	G = d - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	I = F + H
	t = G + H
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = t
		goto q
	}
	L = I
	u = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if au != 0 {
		L = O
		u = u + N
		goto r
	}
	g = O
b:
	P = g - c
s:
	e = P + 1
	goto k
p:
	P = 0
	goto s
l:
	R = 0
	aw = m.G1
	if aw == 2 {
		goto t
	}
	f = e
	T = R
u:
	aD = m.G1
	if aD == 2 {
		goto v
	}
	n = R
w:
	aK = m.G1
	if aK != 0 {
		goto x
	}
	o = base.B2i32(f < 0)
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	h = o
A:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(n == U) != 0 {
		goto B
	}
	i = f
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	v = i
	w = h
E:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	W = v
	X = w
I:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
K:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = m.G1
	if a7 == 1 {
		goto o
	}
	A = Z
	goto m
t:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f = aB
	T = aC
	goto u
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = z
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	Z = 0
	goto d
v:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	n = aJ
	goto w
x:
	o = T
	goto y
z:
	if o != 0 {
		v = f
		w = o
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, _consts[24]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+552)))
	h = aN
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn1430(m, h, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		x = f
		y = h
		z = 0
		goto c
	}
	i = aP
	goto C
D:
	if i == 0 {
		W = i
		X = h
		goto I
	}
	Z = i
	goto d
F:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	V = 1
	aT = m.G1
	if aT == V {
		x = v
		y = w
		z = V
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		x = W
		y = X
		z = 2
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if e == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, A, c, e)
e:
	m.StepsLeft = b
	return A
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, l, R, S, T, n, o, e, U, V, W, X int32
	var Y, Z, aa, f, ab, z, g, ac, ad, ae, af, ag, h, ah, ai, aj int32
	var ak, i, p, q, r, al, am, an, ao, ap, aq, ar, s, as, at, j int32
	var au, A, B, av, aw, c, ax, ay, az, aA, t, u, v, aB, aC, C int32
	var aD, D, aE, E, F, G, H, I, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, aN, J, aO, d, aP, K, aQ, aR, aS, w, x, aT, aU, aV, aW int32
	var aX, aY, y, aZ, a0, a1 int32
	L = m.G1
	if L == 2 {
		goto e
	}
	n = l0
	o = l1
	e = l2
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	f = 0
h:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(f == z) != 0 {
		goto i
	}
	d = e
j:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
l:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = R
	o = S
	e = T
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = b
	return
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto h
i:
	g = 0
	ac = m.G1
	if ac == 2 {
		goto n
	}
	i = e
	p = g
	q = g
	r = g
o:
	al = m.G1
	if al == 2 {
		goto p
	}
	s = g
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	j = i
s:
	au = m.G1
	A = 0
	if base.B2i32(au == A)|base.B2i32(s == A) != 0 {
		goto t
	}
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	c = j
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	t = p
	u = q
	v = r
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	D = c
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = m.G1
	if aO == 1 {
		w = e
		x = 0
		goto a
	}
	d = J
	goto j
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = ah
	p = ak
	q = ai
	r = aj
	goto o
d:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	J = 0
	goto c
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto q
r:
	if i != 0 {
		c = i
		goto w
	}
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	j = at
	goto s
t:
	B = 0
	m.StepsLeft = b - 1
	Fn1016(m, j, 16820794, B)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		E = j
		F = p
		G = q
		H = r
		I = B
		goto d
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	az = Fn6046(m, c)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	t = az
	u = aA
	v = ay
	goto y
z:
	m.StepsLeft = b - 1
	aC = Fn3998(m, v, c, t, u)
	a = m.M
	b = m.StepsLeft
	C = 1
	aD = m.G1
	if aD == C {
		E = c
		F = t
		G = u
		H = v
		I = C
		goto d
	}
	D = aC
	goto A
B:
	J = D
	goto c
k:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	K = 1
	aQ = m.G1
	if aQ == K {
		w = d
		x = K
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4767(m, n, o, d)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = d
		x = 2
		goto a
	}
	goto b
	goto b
}
func Fn4781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, E, al, am, i, F, an, ao, ap, aq, ar, as int32
	var at, q, au, av, G, e, aw, H, I, ax, ay, az, aA, aB, J, aC int32
	var aD, j, k, aE, aF, aG, aH, aI, aJ, aK, l, aL, K, aM, aN, d int32
	var aO, aP, L, aQ, r, aR, N, aS, aT, aU, O, P, aV, s, t, u int32
	var aW, aX, aY, aZ, a0, a1, Q, a2, a3, a4, R, a5, v, a6, a7, n int32
	var a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, o, g, S, T, U int32
	var bi, bj, bk, bl, bm, bn, bo, w, bp, bq, V, br, bs, c, x, bt int32
	var bu, bv, p, y, bw, W, X, bx, by, z, bz, bA, bB, A, B, C int32
	var bC, D, bD, bE, bF, Y, Z, aa, ab, bG, bH, bI, bJ, bK, bL, h int32
	var bM, bN, bO, ac, bP, bQ, ad, ae, bR, bS, bT, bU, bV, bW, af, bX int32
	var bY, bZ int32
	_ = bD
	ag = m.G1
	if ag == 2 {
		goto g
	}
	i = l0
	F = l1
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	q = 0
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	e = F
l:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(q == H) != 0 {
		goto m
	}
	v = i
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = al
	F = am
	goto h
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ae
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto j
k:
	av = m.G0
	G = av - 16
	m.G0 = G
	e = G
	goto l
m:
	I = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	j = i
	k = I
u:
	aE = m.G1
	if aE == 2 {
		goto v
	}
	l = I
w:
	aL = m.G1
	K = 0
	if base.B2i32(aL == K)|base.B2i32(l == K) != 0 {
		goto x
	}
	d = j
y:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
	r = k
A:
	aR = m.G1
	if r != 0 {
		goto B
	}
	N = 1
C:
	if N != 0 {
		goto D
	}
	P = d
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
		ad = i
		ae = 0
		goto b
	}
	v = R
	goto n
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = aC
	k = aD
	goto u
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	R = 0
	goto c
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto w
x:
	m.StepsLeft = b - 1
	aM = Fn4332(m, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		s = j
		t = k
		u = 0
		goto a
	}
	d = aM
	goto y
z:
	m.StepsLeft = b - 1
	aP = Fn4117(m, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aQ = m.G1
	if aQ == L {
		s = d
		t = k
		u = L
		goto a
	}
	r = aP
	goto A
B:
	N = aR
	goto C
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	O = d
H:
	P = O
	goto E
G:
	m.StepsLeft = b - 1
	aT = Fn4104(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = d
		t = r
		u = 2
		goto a
	}
	O = aT
	goto H
F:
	R = P
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	goto p
q:
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	o = 16855721
	g = e
	S = n
	T = n
	U = n
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	w = n
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	c = S
	x = T
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	p = x
	y = U
P:
	bw = m.G1
	W = 0
	if base.B2i32(bw == W)|base.B2i32(w == W) != 0 {
		goto Q
	}
	z = g
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	A = o
	B = z
	C = p
T:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(w == 1) != 0 {
		goto U
	}
d:
	bF = m.G1
	if bF == 0 {
		goto V
	}
e:
	ac = 1
	bP = m.G1
	if bP == ac {
		ad = v
		ae = ac
		goto b
	}
	goto r
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bd
	g = bh
	S = be
	T = bf
	U = bg
	goto J
f:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	goto e
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	w = bo
	goto L
M:
	bq = m.G0
	V = bq - 16
	m.G0 = V
	m.StepsLeft = b - 1
	br = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	c = V
	x = base.B2i32(bs&-3 == 0)
	goto N
O:
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	bu = Fn5106(m, c+8)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bu
	y = bv
	goto P
Q:
	X = 0
	m.StepsLeft = b - 1
	bx = Fn1023(m, X, p, y, o, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		Y = o
		Z = g
		aa = p
		ab = X
		goto f
	}
	z = bx
	goto R
S:
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	A = bA
	B = bB
	C = c + 12
	goto T
U:
	D = 1
	m.StepsLeft = b - 1
	bD = Fn5004(m, A, B, D, C)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == D {
		Y = A
		Z = B
		aa = C
		ab = D
		goto f
	}
	goto d
V:
	m.G0 = c + 16
	goto e
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
}
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, f, p, q, e, d, r, s, t, u, v, w int32
	var x, y, g, z, A, h, B, c, C, D, E, F, G, H, i, I int32
	var J, K int32
	j = m.G1
	if j == 2 {
		goto a
	}
	e = l0
	d = l1
b:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto c
	}
	g = 0
d:
	if base.B2i32(r == 0)|base.B2i32(g == 0) != 0 {
		goto e
	}
	h = d
f:
	B = m.G1
	if B == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = p
	d = q
	goto b
i:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = b
	return
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto d
e:
	m.StepsLeft = b - 1
	z = Fn4784(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto i
	}
	h = z
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 2771
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 2772
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 2773
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2774
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	goto h
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, t, W, X, Y, B, f, u, Z, aa, ab, ac int32
	var ad, ae, af, v, ag, ah, C, g, ai, D, aj, ak, al, am, an, ao int32
	var ap, h, aq, ar, as, at, au, av, aw, ax, E, ay, az, F, aA, aB int32
	var aC, aD, aE, aF, G, aG, aH, aI, aJ, aK, H, aL, w, aM, aN, I int32
	var aO, aP, aQ, aR, aS, i, aT, aU, aV, aW, c, j, k, J, aX, aY int32
	var aZ, a0, a1, a2, a3, d, a4, a5, x, e, a6, K, a7, a8, l, a9 int32
	var ba, bb, L, bc, y, bd, be, n, o, bf, N, bg, bh, z, bi, bj int32
	var bk, p, q, r, bl, bm, bn, bo, bp, bq, s, br, bs, bt, O, bu int32
	var bv, P, Q, bw, bx, by, bz, bA, bB, A, bC, bD, bE int32
	R = m.G1
	if R == 2 {
		goto d
	}
	B = l0
	f = l1
	u = l2
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	v = 0
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	g = B
i:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto j
	}
	w = u
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(v == 1) != 0 {
		goto n
	}
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = W
	f = X
	u = Y
	goto e
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = Q
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	v = af
	goto g
h:
	ah = m.G0
	C = ah - 16
	m.G0 = C
	g = C
	goto i
j:
	aj = m.G1
	if aj == 2 {
		goto q
	}
	h = f
r:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto s
	}
	E = 0
t:
	if base.B2i32(aq == 0)|base.B2i32(E == 0) != 0 {
		goto u
	}
	F = h
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G1
	if aL == 1 {
		P = u
		Q = 0
		goto b
	}
	w = H
	goto k
q:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto r
x:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + G
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = h
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + G
	H = 0
	goto c
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax
	goto t
u:
	m.StepsLeft = b - 1
	ay = Fn4120(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto x
	}
	F = ay
	goto v
w:
	H = F
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	goto m
n:
	I = 0
	aO = m.G1
	if aO == 2 {
		goto y
	}
	c = f
	j = 16845436
	k = g
	J = I
z:
	aX = m.G1
	if aX == 2 {
		goto A
	}
	d = I
B:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	e = J
D:
	a6 = m.G1
	K = 0
	if base.B2i32(a6 == K)|base.B2i32(d == K) != 0 {
		goto E
	}
	l = j
F:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	y = c
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	n = y
	o = l
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
	z = n
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
R:
	O = 1
	bu = m.G1
	if bu == O {
		P = w
		Q = O
		goto b
	}
	goto o
y:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aT
	j = aW
	k = aU
	J = aV
	goto z
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = r
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto R
A:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	d = a3
	goto B
C:
	a5 = m.G0
	x = a5 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	e = x
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn3931(m, j, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		p = c
		q = j
		r = 0
		goto a
	}
	l = a7
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	goto H
I:
	m.StepsLeft = b - 1
	bb = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	bc = m.G1
	if bc == L {
		p = c
		q = l
		r = L
		goto a
	}
	y = bb
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	be = *(*int32)(unsafe.Add(a, _consts[67]))
	n = e + 8
	o = be
	goto L
M:
	N = 2
	m.StepsLeft = b - 1
	bg = Fn2836(m, N, n, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		p = n
		q = o
		r = N
		goto a
	}
	z = bg
	goto N
O:
	m.StepsLeft = b - 1
	Fn1138(m, z)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		p = z
		q = o
		r = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4799(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, e, x, y, z, f, c, l, A, B, C int32
	var D, E, F, G, g, H, I, h, d, J, n, o, K, L, i, N int32
	var p, O, P, q, r, Q, R, S, T, U, V, j, W, X, Y int32
	k = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	f = l0
	c = l1
	l = k
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	g = k
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	d = l
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(g == n) != 0 {
		goto h
	}
	i = c
i:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = x
	c = z
	l = y
	goto c
a:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	g = G
	goto e
f:
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	d = h
	goto g
h:
	o = 1
	m.StepsLeft = b - 1
	K = Fn171(m, o, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == o {
		q = c
		r = 0
		goto a
	}
	i = K
	goto i
j:
	m.StepsLeft = b - 1
	Fn5074(m, f, i)
	a = m.M
	b = m.StepsLeft
	p = 1
	O = m.G1
	if O == p {
		q = i
		r = p
		goto a
	}
	goto k
l:
	m.G0 = d + 16
	goto m
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, d, g, e, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, f, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = e
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	e = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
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
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	H = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn4823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, g, u, v, c, d, w, x, y, z, A, B int32
	var C, e, D, h, E, i, F, j, G, H, f, I, J, k, K, L int32
	var l, n, N, O, P, Q, R, S, o, T, U, V int32
	_ = J
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	d = l2
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	e = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	h = l1
g:
	E = m.G1
	if h != 0 {
		goto h
	}
	i = 1
i:
	if i != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	d = v
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = C
	goto e
f:
	h = base.B2i32(base.B2i32(c&14 == 2)&base.B2i32(170 < uint32(c)) == 0)
	goto g
h:
	i = E
	goto i
j:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(e == j) != 0 {
		goto m
	}
	f = c
n:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	goto k
m:
	m.StepsLeft = b - 1
	G = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		l = c
		n = 0
		goto a
	}
	f = G
	goto n
o:
	m.StepsLeft = b - 1
	J = Fn183(m, d, f)
	a = m.M
	b = m.StepsLeft
	k = 1
	K = m.G1
	if K == k {
		l = f
		n = k
		goto a
	}
	goto p
l:
	m.StepsLeft = b
	return 0
}
func Fn4825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, h, E, F, G, i, j, r, H, I, J int32
	var K, L, N, O, s, P, Q, c, d, k, R, t, S, T, U, V int32
	var W, e, X, Y, Z, aa, f, l, n, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, v, aj, ak, w, al, am, an, ao, ap, aq, ar, g, as int32
	var at, au, x, av, y, aw, ax, ay, az, aA, aB, aC, aD, aE, p, aF int32
	var aG, aH int32
	_ = ax
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = q
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = j
	k = r
g:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	aw = m.G1
	if aw == 0 {
		goto j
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
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = E
	j = F
	r = G
	goto c
k:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = O
	goto e
f:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = c + 12
	k = c
	goto g
h:
	S = m.G1
	if S == 2 {
		goto l
	}
	f = i
	l = 2881
	n = 1
	o = d
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	y = x
	goto i
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = X
	l = Y
	n = Z
	o = aa
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	x = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	aj = Fn4948(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == v {
		goto s
	}
	w = aj
	goto q
r:
	x = w
	goto a
j:
	ax = 17868144
	ay = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ay + 1
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, h, u, v, c, d, w, x, y, z, A int32
	var B, C, e, D, i, E, F, G, j, H, I, f, J, K, k, L int32
	var N, l, n, O, P, Q, R, S, T, o, U, V, W int32
	_ = K
	g = 0
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
	d = l2
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	e = g
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	i = g
h:
	E = m.G1
	if E == 0 {
		goto i
	}
j:
	G = m.G1
	j = 0
	if base.B2i32(G == j)|base.B2i32(e == j) != 0 {
		goto k
	}
	f = c
l:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
a:
	N = m.G1
	if N == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = u
	d = v
	goto d
b:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 8
	m.StepsLeft = b
	return 0
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = C
	goto f
g:
	i = base.B2i32(base.B2i32(c&14 == 10)&base.B2i32(170 < uint32(c)) == 0)
	goto h
i:
	if i != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F == 1 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	H = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		l = c
		n = 0
		goto b
	}
	f = H
	goto l
m:
	m.StepsLeft = b - 1
	K = Fn183(m, d, f)
	a = m.M
	b = m.StepsLeft
	k = 1
	L = m.G1
	if L == k {
		l = f
		n = k
		goto b
	}
	goto a
n:
	m.StepsLeft = b
	return 0
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, r, I, J, h, d, K, L, N, O, P int32
	var Q, R, s, S, t, c, u, T, U, V, W, v, w, X, Y, Z int32
	var aa, ab, e, ac, ad, ae, af, ag, i, j, g, k, l, ah, ai, aj int32
	var ak, al, am, an, n, ao, x, ap, aq, o, ar, as, p, at, au, y int32
	var av, aw, z, A, B, ax, ay, az, aA, aB, aC, f, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ int32
	_ = au
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	h = l1
	d = l2
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	s = q
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	c = h
	u = q
i:
	T = m.G1
	if T == 0 {
		goto j
	}
k:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(s == v) != 0 {
		goto l
	}
a:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = I
	d = J
	goto e
n:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	c = t
	u = base.B2i32(t == 0)
	goto i
j:
	if u != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&30 != 2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+75))))
	if V&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	goto k
l:
	w = 0
	X = m.G1
	if X == 2 {
		goto o
	}
	i = 2803
	j = c
	g = d
	k = d
	l = w
p:
	ah = m.G1
	if ah == 2 {
		goto q
	}
	n = w
r:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(n == x) != 0 {
		goto s
	}
	o = g
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	p = l
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	aw = m.G1
	if aw == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = m.G1
	if aG == 1 {
		goto n
	}
	goto a
o:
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
	i = ac
	j = ag
	g = ad
	k = ae
	l = af
	goto p
c:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = B
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
	goto b
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	n = an
	goto r
s:
	m.StepsLeft = b - 1
	ap = Fn1459(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		z = g
		A = l
		B = 0
		goto c
	}
	o = ap
	goto t
u:
	m.StepsLeft = b - 1
	as = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	p = as
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn4446(m, i, j, o, k, 0, p)
	a = m.M
	b = m.StepsLeft
	y = 1
	av = m.G1
	if av == y {
		z = o
		A = p
		B = y
		goto c
	}
	goto x
m:
	m.StepsLeft = b
	return 0
}
func Fn4900(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, c, j, k, z, A, B int32
	var C, D, E, F, l, G, H, I, n, J, f, g, o, K, L, h int32
	var N, p, q, O, P, Q, R, S, T, U, V, W, i, X, Y, Z int32
	_ = O
	d = 0
	r = m.G1
	if r == 2 {
		goto b
	}
	c = l0
	j = d
	k = d
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = d
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	f = j
	g = k
	o = d
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	h = c
i:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
		goto j
	}
a:
	Q = m.G1
	if Q == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = w
	j = y
	k = x
	goto c
m:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = *(*int32)(unsafe.Add(a, uint32(c+20)))
	n = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	f = J
	g = n
	o = base.B2i32(H&(I^-1) == 0)
	goto g
h:
	if o != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = L
	goto i
j:
	q = 0
	m.StepsLeft = b - 1
	O = Fn4380(m, h, q)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto m
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 28
	goto l
}
func Fn4904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, G, H, I, J, K, e, L, N, O, P, d, g, h, n, Q int32
	var R, S, T, U, V, W, o, X, Y, i, Z, p, j, aa, ab, ac int32
	var ad, ae, q, af, ag, b, r, ah, ai, aj, ak, al, am, an, s, ao int32
	var ap, t, aq, u, k, ar, as, v, at, w, au, av, x, aw, ax, y int32
	var ay, az, aA, aB, z, A, aC, B, C, aD, D, E, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, F, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, f, aY, aZ, a0 int32
	l = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	n = l
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	o = l
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	i = n
g:
	Z = m.G1
	p = 0
	if base.B2i32(Z == p)|base.B2i32(o == p) != 0 {
		goto h
	}
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
k:
	m.StepsLeft = c
	return
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = L
	g = N
	h = O
	n = P
	goto c
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = c
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = Y
	goto g
h:
	j = 0
	aa = m.G1
	if aa == 2 {
		goto m
	}
	b = i
	r = j
n:
	ah = m.G1
	if ah == 2 {
		goto o
	}
	s = j
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	u = j
	k = r
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	ax = m.G1
	y = 0
	if base.B2i32(ax == y)|base.B2i32(s == y) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		goto a
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
a:
	aP = m.G1
	if aP == 1 {
		goto l
	}
	goto i
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = af
	r = ag
	goto n
y:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	goto a
o:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	s = an
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	t = *(*int32)(unsafe.Add(a, uint32(ap+552)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t+13))))
	u = base.B2i32(aq&8 == 0)
	k = t
	goto r
s:
	if u != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	v = b & 65535
	at = base.I32_div_u_s(v, int32(640))
	w = as + at<<2
	au = *(*int32)(unsafe.Add(a, uint32(w+456)))
	av = base.I32_div_u_s(v, int32(20))
	x = int32(1) << (uint(av) % 32)
	if au&x == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w+1280)))
	if aw&x != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = c - 1
	Fn1503(m, k, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	goto v
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB&32 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	A = b & 65535
	aC = base.I32_div_u_s(A, int32(640))
	B = z + aC<<2 + 1692
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = base.I32_div_u_s(A, int32(20))
	D = int32(1) << (uint(aD) % 32)
	if C&D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(D) | int64(C))
	E = z + 12
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aF = aE | 2
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aF)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(g<<2+d))) = h
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR & -9
	goto k
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, d, u, v, w, c, e, f, x, y, z, A int32
	var B, C, D, g, E, i, F, j, k, G, H, I, J, l, K, n int32
	var L, o, N, O, P, Q, R, S, h, T, U, V int32
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	e = l1
	f = l2
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = 0
e:
	E = m.G1
	if c != 0 {
		goto f
	}
	i = 1
g:
	if i != 0 {
		goto h
	}
i:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	n = c
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = u
	e = v
	f = w
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto e
f:
	i = E
	goto g
h:
	F = m.G1
	j = 0
	if base.B2i32(F == j)|base.B2i32(g == j) != 0 {
		goto m
	}
n:
	H = m.G1
	if H == 0 {
		goto o
	}
	goto i
m:
	k = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, k)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		o = k
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	J = Fn4924(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		o = l
		goto a
	}
	n = J
	goto k
l:
	m.StepsLeft = b
	return n
}
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, g, c, k, y, d, z int32
	var A, B, C, D, E, F, G, l, n, H, I, e, J, o, K, p int32
	var h, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	g = l0
	c = l1
	k = j
c:
	y = m.G1
	if y != 0 {
		goto d
	}
	d = 0
e:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto f
	}
	l = j
g:
	if base.B2i32(z == 0)|base.B2i32(l == 0) != 0 {
		goto h
	}
	e = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = v
	c = w
	k = x
	goto c
d:
	d = k
	goto e
f:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto g
h:
	n = 0
	m.StepsLeft = b - 1
	H = Fn4915(m, g, c, n)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto k
	}
	e = H
	goto i
j:
	if e == 0 {
		h = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		h = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K&15 != 7 {
		goto l
	}
	p = 0
m:
	h = p
a:
	m.StepsLeft = b
	return h
l:
	p = e
	goto m
}
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, L, N, O, P, Q, i, R, S, T, U, l, n, j, o, V int32
	var W, X, Y, Z, aa, ab, p, ac, z, q, ad, ae, af, ag, ah, r int32
	var ai, aj, ak, c, s, t, al, am, an, ao, ap, aq, ar, u, as, A int32
	var at, au, d, av, e, aw, ax, f, g, ay, h, B, C, az, aA, D int32
	var aB, aC, E, F, G, H, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var I, aM, w, aN, x, aO, aP, J, K, aQ, aR, aS, aT, aU, aV, k int32
	var aW, aX, aY int32
	_ = aA
	y = 0
	L = m.G1
	if L == 2 {
		goto f
	}
	l = l0
	n = l1
	j = l2
	o = y
g:
	V = m.G1
	if V == 2 {
		goto h
	}
	p = y
i:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	w = o
k:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = R
	n = S
	j = T
	o = U
	goto g
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = b
	return 0
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto i
j:
	q = 0
	ad = m.G1
	if ad == 2 {
		goto o
	}
	c = j
	s = q
	t = q
p:
	al = m.G1
	if al == 2 {
		goto q
	}
	u = q
r:
	as = m.G1
	A = 0
	if base.B2i32(as == A)|base.B2i32(u == A) != 0 {
		goto s
	}
	d = s
t:
	av = m.G1
	if av != 0 {
		goto u
	}
	e = base.B2i32(c == 0)
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	B = c
	C = e
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G1
	if aM == 1 {
		J = o
		K = 0
		goto c
	}
	w = I
	goto k
o:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ai
	s = ak
	t = aj
	goto p
e:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = H
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	I = 0
	goto d
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = ar
	goto r
s:
	m.StepsLeft = b - 1
	at = Fn498(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		E = c
		F = s
		G = t
		H = 0
		goto e
	}
	d = at
	goto t
u:
	e = t
	goto v
w:
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if f == 0 {
		h = e
		goto b
	}
	if f&3 != 0 {
		h = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&31 == 27 {
		h = g
		goto b
	}
	if g&8192 == 0 {
		h = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if d == ay {
		goto a
	}
	h = g
b:
	B = f
	C = h
	goto x
y:
	m.StepsLeft = b - 1
	aA = Fn458(m, d)
	a = m.M
	b = m.StepsLeft
	D = 1
	aB = m.G1
	if aB == D {
		E = B
		F = d
		G = C
		H = D
		goto e
	}
	goto a
z:
	I = d
	goto d
l:
	x = 1
	m.StepsLeft = b - 1
	Fn5031(m, w, l, n, x)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == x {
		J = w
		K = x
		goto c
	}
	goto m
n:
	m.StepsLeft = b
	return j
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, L, N, O, P, Q, i, R, S, T, U, l, n, j, o, V int32
	var W, X, Y, Z, aa, ab, p, ac, y, q, ad, ae, af, ag, ah, r int32
	var ai, aj, ak, c, s, t, al, am, an, ao, ap, aq, ar, u, as, z int32
	var at, au, d, av, e, aw, ax, f, g, ay, h, A, B, az, aA, C int32
	var aB, aC, D, E, F, G, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var H, aM, w, aN, I, aO, aP, J, K, aQ, aR, aS, aT, aU, aV, k int32
	var aW, aX, aY int32
	_ = aA
	x = 0
	L = m.G1
	if L == 2 {
		goto f
	}
	l = l0
	n = l1
	j = l2
	o = x
g:
	V = m.G1
	if V == 2 {
		goto h
	}
	p = x
i:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(p == y) != 0 {
		goto j
	}
	w = o
k:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = R
	n = S
	j = T
	o = U
	goto g
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = b
	return 0
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto i
j:
	q = 0
	ad = m.G1
	if ad == 2 {
		goto o
	}
	c = j
	s = q
	t = q
p:
	al = m.G1
	if al == 2 {
		goto q
	}
	u = q
r:
	as = m.G1
	z = 0
	if base.B2i32(as == z)|base.B2i32(u == z) != 0 {
		goto s
	}
	d = s
t:
	av = m.G1
	if av != 0 {
		goto u
	}
	e = base.B2i32(c == 0)
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	A = c
	B = e
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G1
	if aM == 1 {
		J = o
		K = 0
		goto c
	}
	w = H
	goto k
o:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ai
	s = ak
	t = aj
	goto p
e:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = G
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = D
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	H = 0
	goto d
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	u = ar
	goto r
s:
	m.StepsLeft = b - 1
	at = Fn498(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		D = c
		E = s
		F = t
		G = 0
		goto e
	}
	d = at
	goto t
u:
	e = t
	goto v
w:
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if f == 0 {
		h = e
		goto b
	}
	if f&3 != 0 {
		h = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&31 == 27 {
		h = g
		goto b
	}
	if g&8192 == 0 {
		h = g
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if d == ay {
		goto a
	}
	h = g
b:
	A = f
	B = h
	goto x
y:
	m.StepsLeft = b - 1
	aA = Fn458(m, d)
	a = m.M
	b = m.StepsLeft
	C = 1
	aB = m.G1
	if aB == C {
		D = A
		E = d
		F = B
		G = C
		goto e
	}
	goto a
z:
	H = d
	goto d
l:
	m.StepsLeft = b - 1
	Fn5031(m, w, l, n, 2)
	a = m.M
	b = m.StepsLeft
	I = 1
	aO = m.G1
	if aO == I {
		J = w
		K = I
		goto c
	}
	goto m
n:
	m.StepsLeft = b
	return j
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, f, G, H, I, d, g, h, J, K, L, N int32
	var O, P, Q, i, R, o, j, S, T, U, V, W, p, X, Y, q int32
	var r, Z, aa, ab, ac, ad, ae, af, s, ag, ah, t, ai, aj, ak, c int32
	var e, al, am, an, u, ao, v, ap, aq, ar, as, at, au, av, w, aw int32
	var ax, ay, x, az, k, aA, l, aB, aC, y, aD, z, A, aE, aF, aG int32
	var aH, aI, aJ, n, aK, aL, aM int32
	B = m.G1
	if B == 2 {
		goto c
	}
	d = l0
	g = l1
	h = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	i = 0
f:
	R = m.G1
	o = 0
	if base.B2i32(R == o)|base.B2i32(i == o) != 0 {
		goto g
	}
	k = h
h:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto i
	}
	y = d
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = G
	g = H
	h = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = Q
	goto f
g:
	j = 0
	S = m.G1
	if S == 2 {
		goto l
	}
	q = j
	r = j
m:
	Z = m.G1
	if Z == 2 {
		goto n
	}
	s = j
o:
	ag = m.G1
	if ag == 0 {
		goto p
	}
	c = q
	e = r
q:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	an = m.G1
	u = 0
	if base.B2i32(an == u)|base.B2i32(s == u) != 0 {
		goto t
	}
u:
	v = e
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		z = h
		A = 0
		goto a
	}
	k = x
	goto h
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = Y
	r = X
	goto m
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	x = 0
	goto b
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
	ah = m.G0
	t = ah - 16
	m.G0 = t
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+48)))
	c = t
	e = ak
	goto q
r:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 16863893
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	v = am
	goto v
t:
	m.StepsLeft = b - 1
	Fn1029(m, 16843709, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto x
	}
	goto u
w:
	m.G0 = c + 16
	x = v
	goto b
i:
	l = 1
	m.StepsLeft = b - 1
	aB = Fn5030(m, d, g, k, l)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == l {
		z = k
		A = l
		goto a
	}
	y = aB
	goto j
k:
	m.StepsLeft = b
	return y
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, f, G, H, I, d, g, h, J, K, L, N int32
	var O, P, Q, i, R, n, j, S, T, U, V, W, o, X, Y, p int32
	var q, Z, aa, ab, ac, ad, ae, af, r, ag, ah, s, ai, aj, ak, c int32
	var e, al, am, an, t, ao, u, ap, aq, ar, as, at, au, av, v, aw int32
	var ax, ay, w, az, k, aA, aB, x, aC, y, aD, z, A, aE, aF, aG int32
	var aH, aI, aJ, l, aK, aL, aM int32
	B = m.G1
	if B == 2 {
		goto c
	}
	d = l0
	g = l1
	h = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	i = 0
f:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(i == n) != 0 {
		goto g
	}
	k = h
h:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto i
	}
	y = d
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = G
	g = H
	h = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = Q
	goto f
g:
	j = 0
	S = m.G1
	if S == 2 {
		goto l
	}
	p = j
	q = j
m:
	Z = m.G1
	if Z == 2 {
		goto n
	}
	r = j
o:
	ag = m.G1
	if ag == 0 {
		goto p
	}
	c = p
	e = q
q:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	an = m.G1
	t = 0
	if base.B2i32(an == t)|base.B2i32(r == t) != 0 {
		goto t
	}
u:
	u = e
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		z = h
		A = 0
		goto a
	}
	k = w
	goto h
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = Y
	q = X
	goto m
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	w = 0
	goto b
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	r = af
	goto o
p:
	ah = m.G0
	s = ah - 16
	m.G0 = s
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+48)))
	c = s
	e = ak
	goto q
r:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 16836259
		goto s
	}
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	u = am
	goto v
t:
	m.StepsLeft = b - 1
	Fn1029(m, 16843709, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto x
	}
	goto u
w:
	m.G0 = c + 16
	w = u
	goto b
i:
	m.StepsLeft = b - 1
	aB = Fn5030(m, d, g, k, 2)
	a = m.M
	b = m.StepsLeft
	x = 1
	aC = m.G1
	if aC == x {
		z = k
		A = x
		goto a
	}
	y = aB
	goto j
k:
	m.StepsLeft = b
	return y
}
func Fn5067(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, e, x, y, z, A, c, k, l, n, B int32
	var C, D, E, F, G, H, o, I, J, K, L, N, f, h, i, j int32
	var O, p, q, P, Q, r, R, S, T, U, V, W, X, g, Y, Z int32
	var aa int32
	d = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	k = d
	l = d
	n = d
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	o = d
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	f = c
	h = k
	i = l
	j = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	r = f
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = x
	k = A
	l = y
	n = z
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 16
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = N
	h = L
	i = J
	j = K
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	P = Fn4928(m, i, j, h, f, 10, q)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	r = P
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, y, z, A, B, C, d, D, E, F, G, g, h, i, j, H int32
	var I, J, K, L, N, O, P, s, k, Q, R, S, T, U, l, V int32
	var W, X, n, o, t, Y, Z, aa, ab, ac, ad, ae, u, af, ag, e int32
	var p, ah, v, ai, aj, w, ak, al, am, an, ao, ap, aq, q, ar, as int32
	var at, x, au, c, av, aw, ax, ay, az, aA, aB, f, aC, aD, aE int32
	r = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	g = l0
	h = l1
	i = l2
	j = r
c:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto d
	}
	s = r
e:
	if base.B2i32(H == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	c = j
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = D
	h = E
	i = F
	j = G
	goto c
i:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = P
	goto e
f:
	k = 0
	Q = m.G1
	if Q == 2 {
		goto j
	}
	n = 3
	o = k
	t = k
k:
	Y = m.G1
	if Y == 2 {
		goto l
	}
	u = k
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	e = n
	p = t
o:
	ah = m.G1
	v = 0
	if base.B2i32(ah == v)|base.B2i32(u == v) != 0 {
		goto p
	}
	w = e
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	au = m.G1
	if au == 1 {
		goto i
	}
	c = x
	goto g
j:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = V
	o = W
	t = X
	goto k
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	x = 0
	goto a
l:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	u = ae
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	e = n<<12 | 26
	p = ag
	goto o
p:
	m.StepsLeft = b - 1
	ai = Fn1440(m, p, o, e, 20)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto s
	}
	w = ai
	goto q
r:
	x = w
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	m.StepsLeft = b
	return c
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, c, v, w, x, y, z, f, g, h, k int32
	var l, A, B, C, D, E, F, G, n, H, o, I, i, j, J, p int32
	var K, L, N, O, P, Q, R, S, d, T, U, V int32
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	k = e
	l = e
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = e
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
	j = l
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(n == p) != 0 {
		goto g
	}
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	g = w
	h = x
	k = z
	l = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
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
	n = G
	goto d
e:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o+69))))
	i = o
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	Fn5103(m, i, f, g, h, j)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5122(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, c, q, r, s, t, j, u, v, f, w, k, x, g, y int32
	var z, l, e, A, n, o, h, B, C, i int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto f
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&2147418113 == 1717960705 {
		goto g
	}
	j = c + 28
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(j) < uint32(u+v<<2) {
		c = j
		goto e
	}
c:
	n = d + 52
h:
	o = 2
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		i = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&61440 != 8192 {
		i = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = C
d:
	m.StepsLeft = b
	return i
a:
	A = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if A == e {
		goto c
	}
	n = e - 8
	goto h
g:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if l == 0 {
		goto c
	}
	e = l
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w&2 != 0 {
		e = f
		goto a
	}
	k = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(k-4)))
	g = x & -4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y&2 == 0 {
		k = g
		goto j
	}
	e = g
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5124(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, c, q, r, s, t, j, u, v, f, w, k, x, g, y int32
	var z, l, e, A, n, o, h, B, C, i int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto f
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&2147418113 == 1717960705 {
		goto g
	}
	j = c + 28
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(j) < uint32(u+v<<2) {
		c = j
		goto e
	}
c:
	n = d + 52
h:
	o = 2
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		i = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&61440 != 8192 {
		i = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = C
d:
	m.StepsLeft = b
	return i
a:
	A = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if A == e {
		goto c
	}
	n = e - 8
	goto h
g:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if l == 0 {
		goto c
	}
	e = l
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w&2 != 0 {
		e = f
		goto a
	}
	k = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(k-4)))
	g = x & -4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y&2 == 0 {
		k = g
		goto j
	}
	e = g
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, e, f, g, h, i int32
	var x, y, z, A, B, C, D, k, E, j, F, l, G, H, I, J int32
	var K, L, N, O, d, P, Q, R int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	j = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 20
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = s
	f = t
	g = u
	h = v
	i = w
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 20
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = 0
	j = i | 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn5103(m, e, f, g, h, j)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, z, f, h, d, k int32
	var l, A, B, C, D, E, F, G, n, H, I, J, K, i, j, L int32
	var o, N, O, p, P, Q, R, S, T, U, V, e, W, X, Y int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	h = l1
	d = l2
	k = g
	l = g
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = g
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
	j = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = f
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	h = w
	d = x
	k = z
	l = y
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 20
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
	n = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = K
	j = J
	goto f
g:
	m.StepsLeft = b - 1
	N = Fn5194(m, f, h, d, j, i)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	p = N
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, t, X, Y, Z, A, u, l, aa, ab, ac, ad int32
	var ae, af, ag, B, ah, C, D, ai, aj, v, n, ak, E, o, al, am int32
	var an, ao, ap, p, aq, ar, as, at, d, e, F, G, au, av, aw, ax int32
	var ay, az, aA, q, aB, H, g, c, aC, h, I, f, J, aD, aE, K int32
	var aF, aG, aH, L, i, aI, aJ, N, aK, O, aL, aM, aN, r, aO, aP int32
	var P, aQ, aR, j, k, aS, aT, aU, w, x, y, aV, aW, aX, aY, aZ int32
	var a0, s, a1, a2, a3, Q, a4, R, a5, a6, a7, a8, a9, ba, bb, bc int32
	var z, bd, be, bf int32
	S = m.G1
	if S == 2 {
		goto f
	}
	A = l0
	u = l1
	l = l2
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	B = 0
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	v = A
	n = u
k:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(B == E) != 0 {
		goto l
	}
	R = l
m:
	a5 = m.G1
	if a5 == 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+8))
	A = X
	u = Y
	l = Z
	goto g
o:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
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
	C = 4
	D = u + C
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-C)))
	v = aj
	n = D
	goto k
l:
	o = 0
	al = m.G1
	if al == 2 {
		goto p
	}
	d = l
	e = v
	F = o
	G = o
q:
	au = m.G1
	if au == 2 {
		goto r
	}
	q = o
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	g = F
	c = G
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	f = g
	J = o
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
y:
	aE = m.G1
	K = 0
	if base.B2i32(aE == K)|base.B2i32(q == K) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	L = f
C:
	i = L
d:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	r = d
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
G:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
b:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	j = r
	k = i
a:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(q == 2) != 0 {
		goto J
	}
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = m.G1
	if a4 == 1 {
		goto o
	}
	R = Q
	goto m
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = aq
	e = ar
	F = at
	G = as
	goto q
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	Q = 0
	goto e
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	q = aA
	goto s
t:
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = base.B2i32(H == 0)
	c = H
	goto u
v:
	if g != 0 {
		j = d
		k = g
		goto a
	}
	if c&3 != 0 {
		j = d
		k = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	I = h & 31
	if I == 27 {
		j = d
		k = h
		goto a
	}
	if h&2048 != 0 {
		j = d
		k = h
		goto a
	}
	f = h
	J = base.B2i32(I != 5)
	goto w
x:
	if J != 0 {
		i = f
		goto d
	}
	if f&49152 == 0 {
		i = f
		goto d
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = d
		x = f
		y = 0
		goto c
	}
	goto A
B:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aH
	goto C
D:
	if i&1040384 != 0 {
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	N = aJ
N:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	O = 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK+O)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+O)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*int32)(unsafe.Add(a, uint32(N+aN<<2))) = e
	r = base.B2i32(e == 0)
	goto E
M:
	N = c + 8
	goto N
F:
	if r != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn1499(m, c, e)
	a = m.M
	b = m.StepsLeft
	P = 1
	aQ = m.G1
	if aQ == P {
		w = r
		x = i
		y = P
		goto c
	}
	goto b
I:
	Q = e
	goto e
J:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		w = j
		x = k
		y = 2
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 - 8
	m.StepsLeft = b
	return R
}
func Fn5212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, c, u, v, w, x, f, g, d, h, y, z int32
	var A, B, C, D, E, i, F, k, G, H, j, I, l, J, K, n int32
	var o, L, N, O, P, Q, R, e, S, T, U int32
	p = m.G1
	if p == 2 {
		goto b
	}
	f = l0
	g = l1
	d = l2
	h = l3
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	i = 0
e:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(i == k) != 0 {
		goto f
	}
	j = d
g:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(i == 1) != 0 {
		goto h
	}
i:
	K = m.G1
	if K == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = u
	g = v
	d = w
	h = x
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	i = E
	goto e
f:
	m.StepsLeft = b - 1
	G = Fn512(m, d, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		n = d
		o = 0
		goto a
	}
	j = G
	goto g
h:
	m.StepsLeft = b - 1
	Fn5211(m, f, g, j)
	a = m.M
	b = m.StepsLeft
	l = 1
	J = m.G1
	if J == l {
		n = j
		o = l
		goto a
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, z, e, g, f, h int32
	var l, A, B, C, D, E, F, G, n, H, I, J, i, j, K, o int32
	var L, N, p, O, P, Q, R, S, T, U, d, V, W, X int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	e = l0
	g = l1
	f = l2
	h = l3
	l = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = k
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = f
	j = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = v
	g = w
	f = x
	h = y
	l = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 20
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
	n = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = J
	j = I
	goto f
g:
	m.StepsLeft = b - 1
	L = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, g, j, i)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	p = L
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, c, G, H, I, J, d, e, h, i, K, L int32
	var N, O, P, Q, R, j, S, q, r, T, U, V, W, X, k, Y int32
	var Z, aa, f, l, s, ab, ac, ad, ae, af, ag, ah, t, ai, aj, n int32
	var ak, u, al, am, v, an, ao, ap, aq, ar, as, at, o, au, av, aw int32
	var w, ax, p, ay, az, x, aA, y, aB, z, A, aC, aD, aE, aF, aG int32
	var aH, g, aI, aJ, aK int32
	B = m.G1
	if B == 2 {
		goto c
	}
	d = l0
	e = l1
	h = l2
	i = l3
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	j = 0
f:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(j == q) != 0 {
		goto g
	}
	p = e
h:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto i
	}
	y = d
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = G
	e = H
	h = I
	i = J
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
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
	j = R
	goto f
g:
	r = 0
	T = m.G1
	if T == 2 {
		goto l
	}
	f = e
	l = h
	s = r
m:
	ab = m.G1
	if ab == 2 {
		goto n
	}
	t = r
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	n = s
q:
	ak = m.G1
	u = 0
	if base.B2i32(ak == u)|base.B2i32(t == u) != 0 {
		goto r
	}
	v = f
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ax = m.G1
	if ax == 1 {
		z = e
		A = 0
		goto a
	}
	p = w
	goto h
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = Y
	l = Z
	s = aa
	goto m
u:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	w = 0
	goto b
n:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	t = ah
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	n = aj
	goto q
r:
	m.StepsLeft = b - 1
	al = Fn172(m, n, f, l)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto u
	}
	v = al
	goto s
t:
	w = v
	goto b
i:
	m.StepsLeft = b - 1
	az = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	b = m.StepsLeft
	x = 1
	aA = m.G1
	if aA == x {
		z = p
		A = x
		goto a
	}
	y = az
	goto j
k:
	m.StepsLeft = b
	return y
}
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, d, j, e, g, x, y int32
	var z, A, B, C, D, k, E, F, G, h, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	j = l1
	e = l2
	g = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = j
	i = e
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
	j = u
	e = v
	g = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = F
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, h, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn5329(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, d int32
	var C, j, D, E, g, F, G, e, H, I, k, J, f, K, L, N int32
	var l, O, h, i, P, Q, R, S, T, n, U, V, W, X, Y int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	d = 0
e:
	C = m.G1
	j = 0
	if base.B2i32(C == j)|base.B2i32(d == j) != 0 {
		goto f
	}
	g = c
g:
	F = m.G1
	if F == 0 {
		goto h
	}
	e = g
i:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
	f = e
k:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
	l = f
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = T + n
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + n
	m.StepsLeft = b
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto e
f:
	m.StepsLeft = b - 1
	D = Fn1043(m, c, 17213940)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		h = c
		i = 0
		goto a
	}
	g = D
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	e = G
	goto i
j:
	m.StepsLeft = b - 1
	I = Fn5315(m, e)
	a = m.M
	b = m.StepsLeft
	k = 1
	J = m.G1
	if J == k {
		h = e
		i = k
		goto a
	}
	f = I
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4105(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		h = f
		i = 2
		goto a
	}
	l = L
	goto m
n:
	m.StepsLeft = b
	return l
}
func Fn5368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, g, w, x, y, z, A, B, C, f int32
	var D, E, F, c, G, H, d, I, h, i, J, K, e, L, N, j int32
	var O, k, P, l, n, Q, R, S, T, U, o, V, W, X, Y, Z int32
	p = m.G1
	if p == 2 {
		goto b
	}
	g = l0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	f = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	c = g
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	d = c
i:
	I = m.G1
	h = 0
	if base.B2i32(I == h)|base.B2i32(f == h) != 0 {
		goto j
	}
k:
	K = m.G1
	if K == 0 {
		goto l
	}
	e = d
m:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	k = e
o:
	P = m.G1
	if P == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = v
	goto c
a:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = n
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = U + o
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + o
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto e
f:
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(E+56)))
	c = F
	goto g
h:
	if c != 0 {
		e = c
		goto m
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	d = H
	goto i
j:
	i = 0
	m.StepsLeft = b - 1
	Fn1016(m, d, 16850702, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		l = d
		n = i
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	N = Fn5353(m, e)
	a = m.M
	b = m.StepsLeft
	j = 1
	O = m.G1
	if O == j {
		l = e
		n = j
		goto a
	}
	k = N
	goto o
p:
	m.StepsLeft = b
	return k
}
func Fn5397(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, L, N, d, O, P, Q, R, S, T, U, h int32
	var V, q, W, X, i, Y, Z, j, r, e, aa, k, ab, ac, ad, ae int32
	var af, l, ag, ah, ai, f, s, t, aj, ak, al, am, an, ao, ap, n int32
	var aq, ar, as, g, o, at, u, au, av, c, aw, ax, ay, v, az, aA int32
	var w, aB, x, y, z, aC, aD, aE, aF, aG, aH, p, aI, aJ, aK, A int32
	var B, aL, C, aM, D, E, aN, aO, aP, aQ, aR, F, aS, aT, aU, aV int32
	var aW int32
	G = m.G1
	if G == 2 {
		goto d
	}
	d = l0
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	h = 0
g:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(h == q) != 0 {
		goto h
	}
	i = d
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	e = i
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	C = e
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + F
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + F
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn1043(m, d, 17214452)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		D = d
		E = 0
		goto a
	}
	i = W
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if !(uint32(j) <= 1073741823) {
		e = j
		goto k
	}
	r = 1
	m.StepsLeft = b
	return j<<(uint(r)%32) | r
l:
	k = 0
	ab = m.G1
	if ab == 2 {
		goto o
	}
	f = e
	s = k
	t = k
p:
	aj = m.G1
	if aj == 2 {
		goto q
	}
	n = k
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
	g = s
	o = t
t:
	at = m.G1
	u = 0
	if base.B2i32(at == u)|base.B2i32(n == u) != 0 {
		goto u
	}
	c = g
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	aL = m.G1
	if aL == B {
		D = e
		E = B
		goto a
	}
	C = A
	goto m
o:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = ag
	s = ai
	t = ah
	goto p
c:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = z
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	A = 0
	goto b
q:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	g = as
	o = ar
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn1440(m, g, o, 10, 20)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		y = g
		z = 0
		goto c
	}
	c = au
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax&-253953 | 57344
	goto x
y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	az = m.G1
	if az == v {
		y = c
		z = v
		goto c
	}
	goto z
A:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&16384 != 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	x = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = x
	A = c
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = w&-229377 | 32768
	x = f
	goto C
n:
	m.StepsLeft = b
	return C
}
func Fn5404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, j, P, Q, R, c, k, l, S, T, U int32
	var V, W, X, Y, n, Z, w, aa, ab, f, ac, ad, o, ae, x, af int32
	var ag, ah, ai, aj, g, ak, al, am, an, p, q, r, y, ao, ap, aq int32
	var ar, as, at, au, z, av, aw, d, s, t, ax, A, u, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, h, aH, aI, aJ, B, aK, aL, e, C, D int32
	var aM, aN, E, F, aO, G, H, I, aP, aQ, aR, aS, aT, aU, v, aV int32
	var aW, aX int32
	_ = ay
	i = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	k = i
	l = i
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	n = i
g:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(n == w) != 0 {
		goto h
	}
	f = k
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	o = l
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = P
	k = R
	l = Q
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = I
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn1043(m, c, 17214496)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		G = k
		H = l
		I = 0
		goto a
	}
	f = aa
	goto i
j:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ad
	goto k
l:
	x = 0
	af = m.G1
	if af == 2 {
		goto o
	}
	p = o
	q = 3095
	r = c
	y = x
p:
	ao = m.G1
	if ao == 2 {
		goto q
	}
	z = x
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	s = q
	t = y
t:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	aK = m.G1
	if aK == B {
		G = f
		H = o
		I = B
		goto a
	}
	goto m
o:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = ak
	q = al
	r = am
	y = an
	goto p
x:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = u
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	goto b
q:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto r
s:
	aw = m.G0
	d = aw - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	s = d + 8
	t = d
	goto t
u:
	u = 0
	m.StepsLeft = b - 1
	ay = Fn3958(m, p, 2338, u, s, u)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto x
	}
	goto v
w:
	m.G0 = t + 16
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = C
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if D == C {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[69])))
	E = aN << 2
	if E == 0 {
		goto c
	}
	base.MemoryFill(m, D, int32(0), E)
c:
	F = e + 4
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
	m.StepsLeft = b
	return c
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, al, am, r, s, G, an, ao, ap int32
	var aq, ar, as, at, H, au, I, t, i, J, av, K, u, aw, L, v int32
	var ax, ay, az, aA, aB, l, aC, aD, aE, aF, b, c, N, O, aG, aH int32
	var aI, aJ, aK, aL, aM, w, aN, x, y, aO, P, Q, z, n, aP, R int32
	var aQ, g, aR, aS, S, T, A, aT, U, aU, aV, B, aW, d, f, aX int32
	var V, W, X, aY, j, aZ, k, C, a0, a1, Y, a2, Z, a3, aa, h int32
	var a4, ab, ac, ad, a5, a6, a7, a8, a9, ba, o, bb, bc, bd, D, be int32
	var ae, E, bf, bg, bh, bi, bj, bk, bl, F, bm, bn, bo int32
	p = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	r = l0
	s = l1
	G = p
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	H = p
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	t = r
	i = G
	J = p
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = s
n:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(H == L) != 0 {
		goto o
	}
	ae = i
p:
	E = ae
e:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = ak
	s = al
	G = am
	goto h
r:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	m.StepsLeft = e
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	H = at
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	t = I
	i = 1
	J = base.B2i32(I == 10)
	goto l
m:
	if J != 0 {
		E = i
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 10 {
		E = i
		goto e
	}
	u = K
	goto n
o:
	v = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	b = t
	c = u
	N = v
	O = v
t:
	aG = m.G1
	if aG == 2 {
		goto u
	}
	w = v
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	x = N
	y = O
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	z = x
	n = y
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	A = z
B:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(w == U) != 0 {
		goto C
	}
	B = b
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	d = B
	f = A
a:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	C = f
G:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
	Z = d
I:
	a3 = m.G1
	if a3 != 0 {
		goto J
	}
	aa = base.B2i32(Z == 0)
K:
	h = aa
b:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = m.G1
	if be == 1 {
		goto r
	}
	ae = D
	goto p
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = aC
	c = aF
	N = aD
	O = aE
	goto t
f:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ad
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	D = 0
	goto d
u:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	w = aM
	goto v
w:
	x = 0
	y = base.B2i32(b == c)
	goto x
y:
	if y != 0 {
		h = x
		goto b
	}
	P = 0
	Q = base.B2i32(b == P)
	z = Q
	n = Q | base.B2i32(b&3 != P)
	goto z
A:
	if n != 0 {
		d = b
		f = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		d = b
		f = aQ
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if g != aR {
		d = b
		f = g
		goto a
	}
	if c == 0 {
		d = b
		f = g
		goto a
	}
	if c&3 != 0 {
		d = b
		f = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&31 != 5 {
		d = b
		f = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = base.B2i32(S != g)
	if S != g {
		d = b
		f = T
		goto a
	}
	A = T
	goto B
C:
	m.StepsLeft = e - 1
	aU = Fn4084(m, b, c)
	a = m.M
	e = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		ab = b
		ac = A
		ad = 0
		goto f
	}
	B = aU
	goto D
E:
	D = B
	goto d
F:
	V = -1
	if d == 10 {
		h = V
		goto b
	}
	if c == 10 {
		h = V
		goto b
	}
	W = base.B2i32(d&255 == 14)
	if W == 0 {
		goto M
	}
N:
	j = 1
	if c&255 == 14 {
		h = j
		goto b
	}
	if c == 0 {
		k = j
		goto c
	}
	if c&3 != 0 {
		k = j
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 == 20 {
		h = j
		goto b
	}
	k = j
c:
	C = k
	goto G
M:
	if n != 0 {
		k = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = base.B2i32(X&31 != 20)
	if X&31 != 20 {
		k = aY
		goto c
	}
	goto N
H:
	m.StepsLeft = e - 1
	a1 = Fn2801(m, d, c)
	a = m.M
	e = m.StepsLeft
	Y = 1
	a2 = m.G1
	if a2 == Y {
		ab = d
		ac = C
		ad = Y
		goto f
	}
	Z = a1
	goto I
J:
	aa = C
	goto K
L:
	D = h
	goto d
q:
	m.StepsLeft = e
	return E
}
func Fn5567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, e, d, z, A, B, C, D int32
	var E, F, i, G, H, j, I, J, k, l, K, L, N, O, P, Q int32
	var R, n, S, T, U, V, W, X, Y, o, Z, aa, c, f, ab, p int32
	var ac, ad, ae, af, ag, ah, ai, aj, q, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, r, az, aA, aB int32
	_ = ac
	g = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	e = l0
	d = l1
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	i = g
d:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto e
	}
	j = base.B2i32(d == 0)
f:
	if G|j == 0 {
		goto g
	}
h:
	J = m.G1
	k = 0
	if base.B2i32(J == k)|base.B2i32(i == k) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = x
	d = y
	goto b
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	i = F
	goto d
e:
	j = g
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(d) <= uint32(I) {
		goto l
	}
	goto h
i:
	l = 0
	K = m.G1
	if K == 2 {
		goto o
	}
	n = l
p:
	S = m.G1
	if S == 2 {
		goto q
	}
	o = l
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	f = n
t:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(o == p) != 0 {
		goto u
	}
v:
	ae = m.G1
	if ae == 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto j
o:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = R
	goto p
y:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + q
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + q
	goto x
q:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto r
s:
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 200
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16787404
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864252
	*(*int32)(unsafe.Add(a, uint32(c))) = 16834021
	f = c
	goto t
u:
	m.StepsLeft = b - 1
	ac = Fn6012(m, 17843864, 16936608, f)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return as + d<<3 - 8
}
func Fn5574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, z, k, g, c, l, A, n, o, p, q, d, r, s, t int32
	var u, h, i, v, w, x, y, e int32
	j = 12
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if f != z {
		goto c
	}
	if f != 0 {
		goto d
	}
	g = 1
e:
	if f != 0 {
		goto f
	}
	c = -1
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) < uint32(r) {
		e = c
		goto a
	}
	if uint32(r) < uint32(d) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 0 {
		goto b
	}
	if d == 0 {
		goto i
	}
	t = d<<2 - 4
	u = d
	h = s + t
	i = l + t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(v) < uint32(w) {
		e = c
		goto a
	}
	if uint32(w) < uint32(v) {
		goto b
	}
	x = 4
	y = u - 1
	if y != 0 {
		u = y
		h = h - x
		i = i - x
		goto j
	}
	m.StepsLeft = b
	return 0
c:
	if f != 0 {
		goto k
	}
	k = 1
l:
	m.StepsLeft = b
	return k
k:
	k = -1
	goto l
d:
	g = -1
	goto e
f:
	c = 1
	goto g
a:
	m.StepsLeft = b
	return e
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 0 {
		e = c
		goto a
	}
	n = 8
	o = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	if uint32(o) < uint32(p) {
		e = c
		goto a
	}
	if uint32(p) < uint32(o) {
		goto m
	}
	q = 0
n:
	m.StepsLeft = b
	return q
m:
	q = g
	goto n
b:
	e = g
	goto a
i:
	m.StepsLeft = b
	return 0
}
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, l, B, n, d, C, D, e, i, f int32
	var g, E, h, j, F, o, p, G, H, I, J, K, L, N, q, O int32
	var P, Q, R, S, T, U, r, V, W, c, k, X, s, Y, Z, aa int32
	var ab, ac, ad, ae, af, t, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	_, _ = E, Y
	u = m.G1
	if u == 2 {
		goto a
	}
	l = 0
b:
	B = m.G1
	if B == 0 {
		goto c
	}
d:
	F = m.G1
	o = 0
	if base.B2i32(F == o)|base.B2i32(l == o) != 0 {
		goto e
	}
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	m.StepsLeft = b
	return 0
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = A
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(n) <= uint32(l1)) {
		goto d
	}
	d = l1 - n
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = 0
	i = C - 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(uint32(i-e)>>1) + e
	g = *(*int32)(unsafe.Add(a, uint32(D+f<<2)))
	if g == d {
		goto j
	}
	E = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto k
	}
	h = e
l:
	if uint32(g) < uint32(d) {
		goto m
	}
	j = f - 1
n:
	if uint32(h) <= uint32(j) {
		e = h
		i = j
		goto i
	}
	m.StepsLeft = b
	return h + l2 - 1
j:
	m.StepsLeft = b
	return l2 + f
k:
	h = f + 1
	goto l
m:
	j = i
	goto n
e:
	p = 0
	G = m.G1
	if G == 2 {
		goto o
	}
	q = p
p:
	O = m.G1
	if O == 2 {
		goto q
	}
	r = p
r:
	V = m.G1
	if V == 0 {
		goto s
	}
	k = q
t:
	X = m.G1
	s = 0
	if base.B2i32(X == s)|base.B2i32(r == s) != 0 {
		goto u
	}
v:
	aa = m.G1
	if aa == 0 {
		goto w
	}
x:
	al = m.G1
	if al == 1 {
		goto h
	}
	goto f
o:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	q = N
	goto p
y:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + t
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + t
	goto x
q:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	r = U
	goto r
s:
	W = m.G0
	c = W - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 63
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16841497
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864100
	*(*int32)(unsafe.Add(a, uint32(c))) = 16783780
	k = c
	goto t
u:
	m.StepsLeft = b - 1
	Y = Fn6012(m, 17843864, 16936608, k)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, g, y, z, A, d, e, f, B, C, D int32
	var E, F, G, H, k, I, J, l, K, n, o, L, N, O, P, Q int32
	var R, S, p, T, U, V, W, X, Y, Z, q, aa, ab, c, h, ac int32
	var r, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, i, az, aA, aB int32
	_ = ad
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	e = l1
	f = l2
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = j
d:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto e
	}
	l = base.B2i32(uint32(e) <= uint32(f))
f:
	if base.B2i32(I == 0)&l == 0 {
		goto g
	}
h:
	as = m.G1
	if as == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = y
	e = z
	f = A
	goto b
k:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto d
e:
	l = j
	goto f
g:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	goto h
l:
	o = 0
	L = m.G1
	if L == 2 {
		goto o
	}
	p = o
p:
	T = m.G1
	if T == 2 {
		goto q
	}
	q = o
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
	h = p
t:
	ac = m.G1
	r = 0
	if base.B2i32(ac == r)|base.B2i32(q == r) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
x:
	aq = m.G1
	if aq == 1 {
		goto k
	}
	goto m
o:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto p
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	goto x
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = Z
	goto r
s:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16788098
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864318
	*(*int32)(unsafe.Add(a, uint32(c))) = 16854282
	h = c
	goto t
u:
	m.StepsLeft = b - 1
	ad = Fn6012(m, 17843864, 16936608, h)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f - e
	goto j
}
func Fn5597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, f, z, A, B, C, g, D, h, i int32
	var d, j, E, F, k, G, H, l, n, I, J, K, L, N, O, P int32
	var o, Q, R, S, T, U, V, W, p, X, Y, c, e, Z, q, aa int32
	var ab, ac, ad, ae, af, ag, ah, r, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	_ = aa
	s = m.G1
	if s == 2 {
		goto a
	}
	f = 0
b:
	z = m.G1
	if z == 0 {
		goto c
	}
d:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(f == l) != 0 {
		goto e
	}
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	m.StepsLeft = b
	return
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto b
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	m.StepsLeft = b - 1
	Fn5547(m, l1, A)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != -1 {
		goto j
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn5548(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	m.StepsLeft = b - 1
	Fn5548(m, l1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5548(m, l1, g)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
k:
	h = 0
	i = h
	d = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 4
	E = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	F = *(*int32)(unsafe.Add(a, uint32(E+d)))
	m.StepsLeft = b - 1
	Fn5548(m, l1, F)
	a = m.M
	b = m.StepsLeft
	k = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(k) < uint32(G) {
		i = k
		d = d + j
		goto m
	}
	goto l
e:
	n = 0
	I = m.G1
	if I == 2 {
		goto n
	}
	o = n
o:
	Q = m.G1
	if Q == 2 {
		goto p
	}
	p = n
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	e = o
s:
	Z = m.G1
	q = 0
	if base.B2i32(Z == q)|base.B2i32(p == q) != 0 {
		goto t
	}
u:
	ac = m.G1
	if ac == 0 {
		goto v
	}
w:
	an = m.G1
	if an == 1 {
		goto h
	}
	goto f
n:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	o = P
	goto o
x:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + r
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + r
	goto w
p:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto q
r:
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16890977
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(c))) = 16868851
	e = c
	goto s
t:
	m.StepsLeft = b - 1
	aa = Fn6012(m, 17843864, 16936608, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto x
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5841(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, h, l, i, n, o, p, q, r, j, k, s, g int32
	var t, u, v, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 867 < uint32(d-102) {
		b = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if 867 < uint32(e-102) {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if 867 < uint32(f-102) {
				b = c
			} else {
				h = 7
				l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(h)%32)))+uint32(_consts[70]))))
				i = 127
				n = int32(*(*uint8)(unsafe.Add(a, uint32(d&i)+uint32(_consts[70]))))
				o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(h)%32)))+uint32(_consts[70]))))
				p = int32(*(*uint8)(unsafe.Add(a, uint32(e&i)+uint32(_consts[70]))))
				q = int32(*(*uint8)(unsafe.Add(a, uint32(f&i)+uint32(_consts[70]))))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(h)%32)))+uint32(_consts[70]))))
				j = l + (n + (o + (p + (q + r))))
				if 25 < uint32(j) {
					b = c
				} else {
					k = j + 21
					if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&106102737862656 == 0 {
						b = c
					} else {
						s = int32(*(*int16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[71]))))
						g = s * 24
						t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
						if d != t {
							b = c
						} else {
							u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
							if e != u {
								b = c
							} else {
								v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
								if f != v {
									b = c
								} else {
									b = g + 17279052
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, e, j, k, l, n int32
	var t, u, v, o int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	if c < 0 {
		f = -1
		if c == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	if l1 == l0+1 {
		p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[76])))
		return 0 - p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	d = int32(*(*int8)(unsafe.Add(a, uint32(q|c<<8)+uint32(_consts[75]))))
	if d < 0 {
		h = -1
		if d == h {
			i = 2
		} else {
			i = h
		}
		return i
	}
	if l1 == l0+2 {
		r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[76])))
		return 1 - r
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	e = int32(*(*int8)(unsafe.Add(a, uint32(s|d<<8)+uint32(_consts[75]))))
	if e < 0 {
		j = -1
		if e == j {
			k = 3
		} else {
			k = j
		}
		return k
	}
	l = l0 + 3
	if l1 == l {
		n = 2
		t = *(*int32)(unsafe.Add(a, uint32(b<<(uint(n)%32))+uint32(_consts[76])))
		return n - t
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|e<<8)+uint32(_consts[75]))))
	if v == 255 {
		o = 4
	} else {
		o = -1
	}
	return o
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, i, j, d, e, k, l, c, n, o, p, f int32
	a = l0
	if uint32(a) <= 127 {
		goto d
	}
	if uint32(a) <= 2047 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		goto g
	}
	j = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
	d = 63
	e = 128
	k = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+2))) = uint8(k)
	l = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(l)
	c = l1 + 3
b:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
	return c - l1 + 1
c:
	return f
a:
	f = 1
	goto c
d:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	goto a
g:
	switch a + 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		f = -401
		goto c
	}
e:
	g = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	c = l1 + 1
	goto b
f:
	h = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
	i = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(i)
	c = l1 + 2
	goto b
i:
	p = 255
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(p)
	goto a
h:
	o = 254
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	goto a
}
func Fn5873(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, s, g, t, u, h, i, v, w, x, y, z int32
	var A, B, j, C, D, c, f, d, E, k, l, F, G, H, I, J int32
	var K, L, N, O, n, P, Q, R int32
	var S, T int64
	_ = F
	e = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	h = e
	i = e
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	j = e
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	f = h
	d = i
f:
	E = m.G1
	k = 0
	if base.B2i32(E == k)|base.B2i32(j == k) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	i = t
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = B
	goto d
e:
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	f = c + 8
	d = c
	goto f
g:
	l = 1
	m.StepsLeft = b - 1
	F = Fn5906(m, l, 0, f)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == l {
		goto j
	}
	goto h
i:
	S = *(*int64)(unsafe.Add(a, _consts[77]))
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return T - S
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, e, f, g, h, v, w int32
	var x, y, z, A, B, C, j, D, E, k, F, G, H, I, J, K int32
	var L, d, N, O, P int32
	var Q, i int64
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	i = l3
	h = l4
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = e
f:
	F = m.G1
	if F == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 24
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = r
	f = s
	g = t
	i = Q
	h = u
	goto b
h:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 4
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 24
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	m.StepsLeft = b - 1
	D = m.Wasi_snapshot_preview1.Fd_readdir(m, e, f, g, i, h)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto h
	}
	k = D
	goto f
g:
	m.StepsLeft = b
	return k & 65535
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, e, O, P, Q, R, S, h, l, c, n int32
	var t, T, U, V, W, X, Y, Z, u, aa, ab, i, ac, j, ad, v int32
	var k, ae, o, d, w, x, y, z, p, A, B, C, q, D, E, af int32
	var f, F, r, ag, G, ah, ai, H, aj, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	h = l0
	l = l1
	c = l2
	n = l3
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	u = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	r = t
h:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto i
	}
	H = h
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = O
	l = P
	c = Q
	n = R
	t = S
	goto d
l:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = Z
	goto f
g:
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto m
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		f = j
		goto b
	}
	v = 3
	k = c + v
	if k&v == 0 {
		d = k
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		f = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto n
	}
	C = z
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af != 0 {
		C = E
		q = q + D
		goto o
	}
	f = E
b:
	F = f - c
p:
	r = F
	goto h
m:
	F = 0
	goto p
i:
	m.StepsLeft = b - 1
	ah = m.Wasi_snapshot_preview1.Path_filestat_get(m, h, l, c, r, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto l
	}
	H = ah
	goto j
k:
	m.StepsLeft = b
	return H & 65535
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
	g = v
	c = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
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
	l = E
	goto d
e:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn5876(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn6014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, e, u, v, w, d, c, k, x, y, z int32
	var A, B, C, D, l, E, f, F, g, G, h, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	c = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = u
	c = w
	k = v
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	f = d & 255
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f == F {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != G {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 1
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
		m.StepsLeft = b
		return f
	}
k:
	h = f
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn6013(m, c, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.StepsLeft = b
	return o
}
