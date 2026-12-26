package p84

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p74"
	"math"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6052(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn37(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6053(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn53(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn1145(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn80(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, j, k, d, l, f, n, o, g, p, q, r, e, s, h int32
	var t, u, i, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if w != 0 {
		} else {
			if c == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[0]))
				if j != 0 {
					k = *(*int32)(unsafe.Add(a, uint32(j+552)))
					m.StepsLeft = b - 1
					d = Fn6057(m, c)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn6053(m, c)
					a = m.M
					b = m.StepsLeft
					if d == 0 {
					} else {
						l = k + 4
						f = *(*int32)(unsafe.Add(a, uint32(l)))
						if uint32(f) < uint32(d) {
							n = f
						} else {
							n = d
						}
						*(*int32)(unsafe.Add(a, uint32(l))) = f - n
						o = k + 632
						g = *(*int32)(unsafe.Add(a, uint32(o)))
						if uint32(g) < uint32(d) {
							p = g
						} else {
							p = d
						}
						*(*int32)(unsafe.Add(a, uint32(o))) = g - p
					}
				} else {
					m.StepsLeft = b - 1
					Fn6053(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	if l0 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		if q != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(q+552)))
			m.StepsLeft = b - 1
			e = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if e == 0 {
			} else {
				s = r + 4
				h = *(*int32)(unsafe.Add(a, uint32(s)))
				if uint32(h) < uint32(e) {
					t = h
				} else {
					t = e
				}
				*(*int32)(unsafe.Add(a, uint32(s))) = h - t
				u = r + 632
				i = *(*int32)(unsafe.Add(a, uint32(u)))
				if uint32(i) < uint32(e) {
					v = i
				} else {
					v = e
				}
				*(*int32)(unsafe.Add(a, uint32(u))) = i - v
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn81(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	return a + 340
}
func Fn91(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, l, f, n, o, g, p, q, r, d, s, h, t int32
	var u, i, v int32
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j+552)))
				m.StepsLeft = b - 1
				c = Fn6057(m, e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, e)
				a = m.M
				b = m.StepsLeft
				if c == 0 {
				} else {
					l = k + 4
					f = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(f) < uint32(c) {
						n = f
					} else {
						n = c
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = f - n
					o = k + 632
					g = *(*int32)(unsafe.Add(a, uint32(o)))
					if uint32(g) < uint32(c) {
						p = g
					} else {
						p = c
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = g - p
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
		if l0 == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			if q != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(q+552)))
				m.StepsLeft = b - 1
				d = Fn6057(m, l0)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, l0)
				a = m.M
				b = m.StepsLeft
				if d == 0 {
				} else {
					s = r + 4
					h = *(*int32)(unsafe.Add(a, uint32(s)))
					if uint32(h) < uint32(d) {
						t = h
					} else {
						t = d
					}
					*(*int32)(unsafe.Add(a, uint32(s))) = h - t
					u = r + 632
					i = *(*int32)(unsafe.Add(a, uint32(u)))
					if uint32(i) < uint32(d) {
						v = i
					} else {
						v = d
					}
					*(*int32)(unsafe.Add(a, uint32(u))) = i - v
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, l0)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn92(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a<<2 + 16
}
func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, j, N, O, P, Q, R, S, T, U int32
	var t, d, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, h, f, u int32
	var v, w, af, ag, ah, ai, aj, ak, al, k, am, an, x, ao, ap, c int32
	var l, aq, ar, as, i, n, at, y, z, au, av, o, aw, ax, ay, p int32
	var q, r, az, s, aA, aB, aC, A, B, C, D, aD, aE, aF, aG, aH int32
	var aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E, aT, aU, aV int32
	var aW, aX int32
	_ = aA
	F = m.G1
	if F == 2 {
		goto d
	}
	j = l2
e:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto f
	}
	t = 0
g:
	if base.B2i32(N == 0)|base.B2i32(t == 0) != 0 {
		goto h
	}
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = L
	goto e
k:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + E
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + E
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
	t = U
	goto g
h:
	d = 0
	V = m.G1
	if V == 2 {
		goto l
	}
	h = 16866196
	f = d
	u = d
	v = d
	w = d
m:
	af = m.G1
	if af == 2 {
		goto n
	}
	k = d
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	c = u
	l = v
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	i = l
	n = w
s:
	at = m.G1
	y = 0
	if base.B2i32(at == y)|base.B2i32(k == y) != 0 {
		goto t
	}
	o = f
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	p = h
	q = o
	r = i
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
a:
	aC = m.G1
	if aC == 0 {
		goto y
	}
b:
	aM = m.G1
	if aM == 1 {
		goto k
	}
	goto i
l:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aa
	f = ae
	u = ab
	v = ac
	w = ad
	goto m
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	goto b
n:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto o
p:
	an = m.G0
	x = an - 16
	m.G0 = x
	m.StepsLeft = b - 1
	ao = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	c = x
	l = base.B2i32(ap == 2)
	goto q
r:
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	ar = Fn5106(m, c+8)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ar
	n = as
	goto s
t:
	z = 0
	m.StepsLeft = b - 1
	au = Fn1023(m, z, i, n, h, f)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		A = h
		B = f
		C = i
		D = z
		goto c
	}
	o = au
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	p = ax
	q = ay
	r = c + 12
	goto w
x:
	s = 1
	m.StepsLeft = b - 1
	aA = Fn5004(m, p, q, s, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == s {
		A = p
		B = q
		C = r
		D = s
		goto c
	}
	goto a
y:
	m.G0 = c + 16
	goto b
j:
	m.StepsLeft = b
	return j
}
func Fn150(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn152(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, g, c, o, p, h, d, q, r, i, e, s, t, j int32
	var f, u, v, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		g = b
	} else {
		if b&3 != 0 {
			g = b
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l&31 != 30 {
				g = b
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b+8)))
				g = n
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		h = c
	} else {
		if c&3 != 0 {
			h = c
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if o&31 != 30 {
				h = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(c+8)))
				h = p
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		i = d
	} else {
		if d&3 != 0 {
			i = d
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(d)))
			if q&31 != 30 {
				i = d
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(d+8)))
				i = r
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		j = e
	} else {
		if e&3 != 0 {
			j = e
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(e)))
			if s&31 != 30 {
				j = e
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(e+8)))
				j = t
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		k = f
	} else {
		if f&3 != 0 {
			k = f
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(f)))
			if u&31 != 30 {
				k = f
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f+8)))
				k = v
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	return
}
func Fn160(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a int32
	b = *(*int32)(unsafe.Add(d, uint32(l0)))
	if b&8192 != 0 {
		return int32(uint32(b)>>13)&508 + 8
	}
	c = 20
	if b&16777216 != 0 {
		a = c
	} else {
		if b&6144 != 0 {
			a = c
		} else {
			if l0 == 0 {
				a = c
			} else {
				if l0&3 != 0 {
					a = c
				} else {
					if b&31 == 27 {
						a = c
					} else {
						e = *(*int32)(unsafe.Add(d, uint32(l0+12)))
						a = e<<2 + 8
					}
				}
			}
		}
	}
	return a
}
func Fn161(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b&32 != 0 {
		return l0 + 8
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	return c
}
func Fn162(m *base.Module, l0 int32) {
	return
}
func Fn163(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	c := m.M
	var f, e, g, h, i, j, k, b, l, n, o int32
	var d int64
	if l1 == 0 {
	} else {
		f = l1 & 7
		if f == 0 {
			j = l0
			k = l1
		} else {
			e = l0
			g = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*int32)(unsafe.Add(c, uint32(e))) = 2
				h = e + 4
				i = g - 1
				if i != 0 {
					e = h
					g = i
					continue
				}
				break
				break
			}
			j = h
			k = l1 & -8
		}
		if uint32(l1) < 8 {
		} else {
			b = j
			l = k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				d = 8589934594
				*(*int64)(unsafe.Add(c, uint32(b))) = d
				*(*int64)(unsafe.Add(c, uint32(b+24))) = d
				*(*int64)(unsafe.Add(c, uint32(b+16))) = d
				n = 8
				*(*int64)(unsafe.Add(c, uint32(b+n))) = d
				o = l - n
				if o != 0 {
					b = b + 32
					l = o
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&12288 != 4096 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&12288 != 4096 {
		goto a
	}
	b = 12
	g = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	if g != h {
		goto a
	}
	c = 8
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	if i == j {
		d = 6
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn169(m, e, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l2
	return l0
}
func Fn193(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, i, j, f, a, d, g, h, k, b int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&8192 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	f = i
	a = j
c:
	d = 2
	if a == 0 {
		b = d
		goto a
	}
	if l1 < 0 {
		goto d
	}
	if a <= l1 {
		b = d
		goto a
	}
	h = l1
e:
	k = *(*int32)(unsafe.Add(c, uint32(f+h<<2)))
	b = k
a:
	return b
b:
	f = l0 + 8
	a = int32(uint32(e)>>15) & 127
	goto c
d:
	g = a + l1
	if 0 <= g {
		h = g
		goto e
	}
	b = d
	goto a
}
func Fn260(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&8192 != 0 {
		b = int32(uint32(a)>>15) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+8)))
		b = e
	}
	if b != 0 {
		c = 0
	} else {
		c = 6
	}
	return c
}
func Fn265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T, U int32
	var q, e, V, W, X, Y, Z, r, aa, ab, c, s, ac, ad, ae, af int32
	var ag, ah, ai, f, aj, l, ak, t, g, h, n, al, u, v, am, an int32
	var w, ao, ap, x, aq, ar, as, at, i, y, j, k, au, o, z, av int32
	var A, aw, ax, ay, p, az, aA, aB, aC, aD, aE, B, aF, aG, aH, C int32
	var aI, D, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT int32
	F = m.G1
	if F == 2 {
		goto f
	}
	d = l0
g:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto h
	}
	q = 0
i:
	if base.B2i32(N == 0)|base.B2i32(q == 0) != 0 {
		goto j
	}
	D = d
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = L
	goto g
m:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + E
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + E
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
	q = U
	goto i
j:
	e = 0
	V = m.G1
	if V == 2 {
		goto n
	}
	c = d
	s = e
o:
	ac = m.G1
	if ac == 2 {
		goto p
	}
	f = e
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	g = s
	h = e
	n = e
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	v = n
u:
	am = m.G1
	if am == 0 {
		goto v
	}
w:
	an = m.G1
	w = 0
	if base.B2i32(an == w)|base.B2i32(f == w) != 0 {
		goto x
	}
b:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	ar = m.G1
	if ar == 0 {
		goto A
	}
a:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = m.G1
	if aI == 1 {
		goto m
	}
	D = C
	goto k
n:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aa
	s = ab
	goto o
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = p
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	C = 0
	goto d
p:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	f = ai
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&8192 != 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = ak
F:
	g = t
	h = l
	n = base.B2i32(c == 0)
	goto s
E:
	t = int32(uint32(l)>>15) & 127
	goto F
t:
	if n != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	u = h & 31
	if u == 27 {
		goto a
	}
	if h&2048 != 0 {
		goto a
	}
	v = base.B2i32(u != 5)
	goto u
v:
	if v != 0 {
		goto b
	}
	if h&49152 == 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = 0
		goto c
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	aq = m.G1
	if aq == x {
		p = x
		goto c
	}
	goto z
A:
	if g < 2 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if as&32 != 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = at
H:
	y = g<<2 + i
	if uint32(y-4) <= uint32(i) {
		goto e
	}
	j = y - 8
	k = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	o = 4
	z = j + o
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	A = k + o
	if uint32(A) < uint32(j) {
		j = j - o
		k = A
		goto I
	}
e:
	C = c
	goto d
G:
	i = c + 8
	goto H
B:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = 2
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return D
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1))) = l2
		*(*int32)(unsafe.Add(b, uint32(l0))) = l2
		a = 0
	}
	return a
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5057(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if c != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			return f
		}
		return 2
	}
	if b&4161536 == 0 {
		return 2
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	return d
}
func Fn338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, e, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		goto a
	}
	d = int32(uint32(b)>>15) & 127
	if d == 0 {
		goto b
	}
	e = d
	f = l1 + 8
c:
	h = *(*int32)(unsafe.Add(a, uint32(f+e<<2-4)))
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = c
	f = g
	goto c
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c != 0 {
		goto d
	}
	return 2
b:
	return 2
}
func Fn424(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var r, aE, aF, k, s, l, t, b, n, u, v, f, aG int32
	var w, x, y, z, A, B, o, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, p, T, U, V, c, aH, W, aI, X int64
	var aJ, Y, aK, Z, aL, aa, aM, ab, aN, q, ac, g, ad, ae, h, af int64
	var d, ag, ah, i, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&16384 == 0 {
		goto g
	}
	k = l0 + 8
	s = int32(uint32(r)>>15) & 7
h:
	l = s << 2
	w = *(*int64)(unsafe.Add(a, _consts[4]))
	x = w ^ 7816392313619706465
	y = w ^ 8317987319222330741
	t = l & -8
	b = k + t
	z = *(*int64)(unsafe.Add(a, _consts[5]))
	A = z ^ 8387220255154660723
	B = z ^ 7237128888997146477
	if t != 0 {
		goto i
	}
	p = B
	T = x
	U = y
	V = A
j:
	c = base.I64_extend_i32_u(l) << 56
	switch l&7 - 1 {
	case 0:
		ab = c
		goto a
	case 1:
		aa = c
		goto b
	case 2:
		Z = c
		goto c
	case 3:
		Y = c
		goto d
	case 4:
		X = c
		goto e
	case 5:
		W = c
		goto f
	case 6:
		goto k
	default:
		q = c
	}
l:
	ac = q ^ V
	g = 16
	ad = T + ac
	ae = base.I64_rotl(ac, g) ^ ad
	h = 21
	af = p + U
	d = 32
	ag = ae + base.I64_rotl(af, d)
	ah = base.I64_rotl(ae, h) ^ ag
	i = 13
	ai = af ^ base.I64_rotl(p, i)
	aj = ad + ai
	ak = base.I64_rotl(aj, d) ^ 255 + ah
	al = base.I64_rotl(ah, g) ^ ak
	j = 17
	am = aj ^ base.I64_rotl(ai, j)
	an = am + (q ^ ag)
	ao = base.I64_rotl(an, d) + al
	ap = base.I64_rotl(al, h) ^ ao
	aq = an ^ base.I64_rotl(am, i)
	ar = aq + ak
	as = base.I64_rotl(ar, d) + ap
	at = base.I64_rotl(ap, g) ^ as
	au = base.I64_rotl(aq, j) ^ ar
	av = au + ao
	aw = base.I64_rotl(av, d) + at
	ax = base.I64_rotl(at, h) ^ aw
	ay = base.I64_rotl(au, i) ^ av
	az = ay + as
	aA = base.I64_rotl(az, d) + ax
	aB = base.I64_rotl(ay, j) ^ az
	aC = base.I64_rotl(aB, i) ^ (aB + aw)
	aD = aC + aA
	v = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(ax, g)^aA, h) ^ base.I64_rotl(aC, j) ^ base.I64_rotl(aD, d) ^ aD)
	f = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = e
	return (int32(uint32(v)>>(uint(f)%32))&1073741824|(int32(uint32(aG)>>13)&f^v&1073741823))<<(uint(f)%32) | f
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aE
	s = aF
	goto h
i:
	n = k
	o = B
	C = x
	D = y
	E = A
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	F = *(*int64)(unsafe.Add(a, uint32(n)))
	G = F ^ E
	H = G + C
	I = o + D
	J = I ^ base.I64_rotl(o, int64(13))
	K = H + J
	L = K ^ base.I64_rotl(J, int64(17))
	N = base.I64_rotl(G, int64(16)) ^ H
	O = 32
	P = N + base.I64_rotl(I, O)
	Q = base.I64_rotl(N, int64(21)) ^ P
	R = base.I64_rotl(K, O)
	S = F ^ P
	u = n + 8
	if u != b {
		n = u
		o = L
		C = R
		D = S
		E = Q
		goto m
	}
	p = L
	T = R
	U = S
	V = Q
	goto j
a:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = ab | aN
	goto l
b:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ab = aM<<8 | aa
	goto a
c:
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aa = aL<<16 | Z
	goto b
d:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	Z = aK<<24 | Y
	goto c
e:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	Y = aJ<<32 | X
	goto d
f:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = aI<<40 | W
	goto e
k:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	W = aH<<48 | c
	goto f
}
func Fn426(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn430(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&16384 == b {
		goto a
	}
	if c&229376 == 0 {
		goto b
	}
	d = l0 + 8
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	return (b - g&1) & 6
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = f
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto d
	}
	return 0
b:
	return 0
}
func Fn431(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&16384 == 0 {
		goto b
	}
	if b&229376 == 0 {
		goto a
	}
	c = l0 + 8
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g&1 != 0 {
		d = 0
		goto d
	}
a:
	d = 6
d:
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = f
	goto c
}
func Fn437(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn439(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, n, f, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
		} else {
		}
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0+44))) = h
		if c == h {
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[0]))
			if i != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(i+552)))
				m.StepsLeft = b - 1
				d = Fn6057(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
				if d == 0 {
				} else {
					k = j + 4
					e = *(*int32)(unsafe.Add(a, uint32(k)))
					if uint32(e) < uint32(d) {
						l = e
					} else {
						l = d
					}
					*(*int32)(unsafe.Add(a, uint32(k))) = e - l
					n = j + 632
					f = *(*int32)(unsafe.Add(a, uint32(n)))
					if uint32(f) < uint32(d) {
						o = f
					} else {
						o = d
					}
					*(*int32)(unsafe.Add(a, uint32(n))) = f - o
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn440(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, f, j, k, d, l, g, n, o, h, p int32
	i = l0 + 48
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c+4)))
		f = *(*int32)(unsafe.Add(a, uint32(c+8)))
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(f+4))) = e
		} else {
		}
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e+8))) = f
		} else {
		}
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j+552)))
				m.StepsLeft = b - 1
				d = Fn6057(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
				if d == 0 {
				} else {
					l = k + 4
					g = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(g) < uint32(d) {
						n = g
					} else {
						n = d
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = g - n
					o = k + 632
					h = *(*int32)(unsafe.Add(a, uint32(o)))
					if uint32(h) < uint32(d) {
						p = h
					} else {
						p = d
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = h - p
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return
}
func Fn441(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, f, j, k, d, l, g, n, o, h, p int32
	i = l0 + 52
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c+4)))
		f = *(*int32)(unsafe.Add(a, uint32(c+8)))
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(f+4))) = e
		} else {
		}
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e+8))) = f
		} else {
		}
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j+552)))
				m.StepsLeft = b - 1
				d = Fn6057(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
				if d == 0 {
				} else {
					l = k + 4
					g = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(g) < uint32(d) {
						n = g
					} else {
						n = d
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = g - n
					o = k + 632
					h = *(*int32)(unsafe.Add(a, uint32(o)))
					if uint32(h) < uint32(d) {
						p = h
					} else {
						p = d
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = h - p
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, e, z, A, B, C, D, E, F, G int32
	var i, j, H, I, J, K, L, k, N, O, f, l, P, Q, R, S int32
	var T, U, V, n, W, X, g, Y, Z, aa, h, c, ab, ac, d, ad int32
	var o, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, q, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, r, az, aA, aB, aC, aD int32
	var aE, aF int64
	_, _ = ae, ah
	s = m.G1
	if s == 2 {
		goto c
	}
	e = l0
d:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(z == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto d
j:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + r
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + r
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto f
g:
	j = 0
	H = m.G1
	if H == 2 {
		goto k
	}
	f = e
	l = j
l:
	P = m.G1
	if P == 2 {
		goto m
	}
	n = j
n:
	W = m.G1
	if W == 0 {
		goto o
	}
	h = f
	c = l
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	d = h
r:
	ad = m.G1
	o = 0
	if base.B2i32(ad == o)|base.B2i32(n == o) != 0 {
		goto s
	}
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
a:
	ai = m.G1
	if ai == 0 {
		goto v
	}
b:
	as = m.G1
	if as == 1 {
		goto j
	}
	goto h
k:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = N
	l = O
	goto l
w:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	goto b
m:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	n = V
	goto n
o:
	X = m.G0
	g = X - 16
	m.G0 = g
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+588)))
	m.StepsLeft = b - 1
	aa = Fn4372(m, Z, f, g+12)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(aa == 0)
	c = g
	goto p
q:
	if h != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ac
	goto r
s:
	p = 0
	m.StepsLeft = b - 1
	ae = Fn3959(m, d, 2833, p)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto w
	}
	goto t
u:
	ah = 17868120
	aE = *(*int64)(unsafe.Add(a, _consts[6]))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(d+12))))
	*(*int64)(unsafe.Add(a, _consts[6])) = aE + aF
	goto a
v:
	m.G0 = c + 16
	goto b
i:
	m.StepsLeft = b
	return 0
}
func Fn529(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn530(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn534(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 17863916
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 17865128
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	return e
e:
	b = 17863836
	goto f
}
func Fn569(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn588(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn540(m, c, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn589(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, c, z, A, B, C, D, E, F, G int32
	var g, h, H, I, J, K, L, i, N, O, d, j, P, Q, R, S int32
	var T, U, V, k, W, X, e, f, Y, l, Z, aa, n, ab, ac, ad int32
	var ae, af, ag, ah, o, ai, aj, ak, p, al, q, am, an, ao, ap, aq int32
	var ar, r, as, at, au, av, aw int32
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
c:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(z == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
	q = c
g:
	am = m.G1
	if am == 0 {
		goto h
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
	c = y
	goto c
i:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + r
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + r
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
	g = G
	goto e
f:
	h = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	d = 1
	j = h
k:
	P = m.G1
	if P == 2 {
		goto l
	}
	k = h
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	f = j
o:
	Y = m.G1
	l = 0
	if base.B2i32(Y == l)|base.B2i32(k == l) != 0 {
		goto p
	}
	n = d
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = m.G1
	if al == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = N
	j = O
	goto k
s:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	p = 0
	goto a
l:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto m
n:
	X = m.G0
	e = X - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = e
	goto o
p:
	m.StepsLeft = b - 1
	Z = Fn171(m, 2, f)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto s
	}
	n = Z
	goto q
r:
	m.G0 = f + 16
	p = n
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn600(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn601(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn611(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, e, f, b int32
	a = 0
	if l0 < a {
		b = a
	} else {
		c = l0 & 16777215
		e = *(*int32)(unsafe.Add(d, _consts[9]))
		if e <= c {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(d, uint32(c*12)+uint32(_consts[10])))
			b = f
		}
	}
	return b
}
func Fn616(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var k, f, H, I, J, K, L, g, N, O, P, e, h, l, Q, R int32
	var S, T, U, V, W, n, X, Y, c, Z, o, aa, ab, i, ac, ad int32
	var ae, af, ag, ah, ai, j, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
	s = m.G1
	if s == 2 {
		goto c
	}
	d = l0
d:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto e
	}
	k = 0
f:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto g
	}
	q = d
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto d
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto f
g:
	f = 0
	H = m.G1
	if H == 2 {
		goto k
	}
	e = d
	h = f
	l = f
l:
	Q = m.G1
	if Q == 2 {
		goto m
	}
	n = f
n:
	X = m.G1
	if X == 0 {
		goto o
	}
	c = l
p:
	Z = m.G1
	o = 0
	if base.B2i32(Z == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	i = h
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto j
	}
	q = p
	goto h
k:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = N
	h = P
	l = O
	goto l
t:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
m:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto n
o:
	m.StepsLeft = b - 1
	Y = Fn6046(m, e)
	a = m.M
	b = m.StepsLeft
	c = Y + 1
	goto p
q:
	m.StepsLeft = b - 1
	aa = Fn1509(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto t
	}
	i = aa
	goto r
s:
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, i, e, c)
b:
	p = i
	goto a
i:
	m.StepsLeft = b
	return q
}
func Fn619(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn620(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn622(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f int32
	if l0&3 != 0 {
		goto b
	}
	c = l0
c:
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = d & 31
	if 20 < uint32(a) {
		goto a
	}
	if int32(1)<<(uint(a)%32)&1050720 != 0 {
		goto e
	}
	if a != 12 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(e-1) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if f != 17109184 {
		goto a
	}
	return 1
b:
	c = 0
	goto c
d:
	return base.B2i32(l0&255 == 14)
a:
	return 0
e:
	return 1
}
func Fn641(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if l0 <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[11]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn650(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	if b != 0 {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[13]))
		if e < 0 {
			d = b
		} else {
			f = e & 16777215
			g = *(*int32)(unsafe.Add(a, _consts[9]))
			if f < g {
				h = *(*int32)(unsafe.Add(a, uint32(f*12)+uint32(_consts[10])))
				c = h
			} else {
				c = 0
			}
			*(*int32)(unsafe.Add(a, _consts[12])) = c
			d = c
		}
	}
	return d
}
func Fn651(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn649(m, 17841624, c, 16825503)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, c, x, y, z, A, B, C, D, E int32
	var h, i, F, G, H, I, J, j, K, L, d, k, N, O, P, Q int32
	var R, S, T, l, U, V, e, W, f, g, X, n, Y, Z, aa, ab int32
	var ac, ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, p int32
	var aq, ar, as, at, au int32
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
b:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(x == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	goto b
h:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + p
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + p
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
	h = E
	goto d
e:
	i = 0
	F = m.G1
	if F == 2 {
		goto i
	}
	d = c
	k = i
j:
	N = m.G1
	if N == 2 {
		goto k
	}
	l = i
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	f = d
	g = k
n:
	X = m.G1
	n = 0
	if base.B2i32(X == n)|base.B2i32(l == n) != 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 1 {
		goto h
	}
	goto f
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = K
	k = L
	goto j
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
	goto r
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto l
m:
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	f = W
	g = e
	goto n
o:
	m.StepsLeft = b - 1
	Fn1016(m, f, 16922110, g)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn664(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn665(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai, aj int32
	var A, f, ak, al, am, an, ao, o, ap, aq, ar, B, C, D, as, at int32
	var au, av, aw, ax, ay, p, az, E, F, aA, g, q, c, aB, G, r int32
	var h, aC, s, aD, aE, t, d, aF, H, aG, aH, i, aI, u, aJ, aK int32
	var I, J, j, v, aL, k, w, aM, aN, l, K, aO, x, L, y, N int32
	var aP, O, aQ, aR, e, aS, P, Q, R, aT, aU, aV, aW, aX, aY, z int32
	var aZ, a0, a1, S, a2, T, a3, a4, a5, a6, a7, a8, U, a9, ba, bb int32
	var bc, bd int32
	V = m.G1
	if V == 2 {
		goto e
	}
	n = l0
f:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto g
	}
	A = 0
h:
	if base.B2i32(ac == 0)|base.B2i32(A == 0) != 0 {
		goto i
	}
	T = n
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto f
l:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + U
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + U
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = aj
	goto h
i:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto m
	}
	B = f
	C = f
	D = f
n:
	as = m.G1
	if as == 2 {
		goto o
	}
	p = f
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	g = B
	q = C
	c = D
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	r = g
	h = q
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	d = r
v:
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(p == H) != 0 {
		goto w
	}
	i = h
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	I = d
	J = i
z:
	j = I
	v = J
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	k = j
	w = v
b:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	y = k
	N = w
D:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	e = y
a:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = m.G1
	if a2 == 1 {
		goto l
	}
	T = S
	goto j
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = ap
	C = ar
	D = aq
	goto n
d:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	S = 0
	goto c
o:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto p
q:
	E = m.G0
	F = E - 16
	m.G0 = F
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	g = aA
	q = E
	c = F
	goto r
s:
	if g != 0 {
		k = g
		w = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	r = base.B2i32(G < 0)
	h = G
	goto t
u:
	if r != 0 {
		d = 2
		goto v
	}
	s = h & 16777215
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	if s < aD {
		goto I
	}
	t = 0
J:
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	j = t
	v = s
	goto A
I:
	aE = *(*int32)(unsafe.Add(a, uint32(s*12)+uint32(_consts[10])))
	t = aE
	goto J
w:
	m.StepsLeft = b - 1
	aG = Fn642(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		P = d
		Q = h
		R = 0
		goto d
	}
	i = aG
	goto x
y:
	if i < 0 {
		e = d
		goto a
	}
	u = i & 16777215
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if aJ <= u {
		e = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u*12)+uint32(_consts[10])))
	I = aK
	J = u
	goto z
B:
	if j != 0 {
		k = j
		w = v
		goto b
	}
	e = 2
	goto a
C:
	aN = *(*int32)(unsafe.Add(a, uint32(k+68)))
	l = aN & 16777215
	K = base.B2i32(255 < uint32(l))
	if K == 0 {
		goto K
	}
	L = K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	y = L
	N = l
	goto D
K:
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	x = Fn193(m, aO, l)
	a = m.M
	b = m.StepsLeft
	if x != 2 {
		e = x
		goto a
	}
	L = x
	goto L
E:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		P = y
		Q = N
		R = O
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = c + 16
	S = e
	goto c
k:
	m.StepsLeft = b
	return T
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l1
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn808(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn822(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[18]))))
	return int32(uint32(a)>>3) & 1
}
func Fn830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, f, o, p, g, h, i, j, c, d, q, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if e != 0 {
		goto c
	}
d:
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = 0
	m.StepsLeft = b - 1
	Fn835(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	i = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn1451(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	Fn1451(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	m.StepsLeft = b - 1
	Fn1451(m, p)
	a = m.M
	b = m.StepsLeft
	g = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1451(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto b
f:
	m.StepsLeft = b - 1
	Fn1451(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	if q == c {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = d
	if d == 0 {
		goto a
	}
	l = k
k:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
a:
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[22])) = d
	if d != 0 {
		l = f
		goto k
	}
	goto a
	goto a
}
func Fn862(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	b = *(*int32)(unsafe.Add(a, uint32(d+28)))
	e = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if e != 0 {
		c = 2
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b+136)))
		c = f
	}
	return c
}
func Fn868(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, l, g, w, c, ao, ap, n, o, aq, x, y, u, ar int32
	var z, p, A, B, C, D, h, j, E, as, at, F, au, av, G, aw int32
	var ax, H, I, ay, J, az, K, aA, aB, aC, L, N, aD, aE, O, aF int32
	var aG, P, Q, aH, aI, R, d, aJ, aK, q, S, f, aL, aM, r, s int32
	var aN, T, U, v, aO, V, t, W, X, Y, Z, i, k, aa, aP, aQ int32
	var ab, aR, aS, ac, aT, aU, ad, ae, aV, af, aW, ag, aX, aY, aZ, ah int32
	var ai, a0, a1, aj, a2, a3, ak, al, a4, a5 int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if e == 0 {
		l = e
	} else {
		if e&3 != 0 {
			l = e
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(e)))
			if am&31 != 30 {
				l = e
			} else {
				an = *(*int32)(unsafe.Add(a, uint32(e+8)))
				l = an
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if g == 0 {
	} else {
		w = g + 12
		c = *(*int32)(unsafe.Add(a, uint32(w)))
		if c != 0 {
			if c == 0 {
				n = c
			} else {
				if c&3 != 0 {
					n = c
				} else {
					ao = *(*int32)(unsafe.Add(a, uint32(c)))
					if ao&31 != 30 {
						n = c
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
						n = ap
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(w))) = n
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(g+44)))
			if o == 0 {
			} else {
				aq = *(*int32)(unsafe.Add(a, uint32(g+48)))
				x = 2
				y = o + aq<<(uint(x)%32)
				u = *(*int32)(unsafe.Add(a, uint32(g+52)))
				ar = *(*int32)(unsafe.Add(a, uint32(u+4)))
				z = (ar - o) >> (uint(x) % 32)
				if 0 < z {
					p = o
					A = z
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						B = *(*int32)(unsafe.Add(a, uint32(p)))
						m.StepsLeft = b - 1
						C = Fn1485(m, B)
						a = m.M
						b = m.StepsLeft
						if B != C {
							*(*int32)(unsafe.Add(a, uint32(p))) = C
						} else {
						}
						D = A - 1
						if D != 0 {
							p = p + 4
							A = D
							continue
						}
						break
						break
					}
				} else {
				}
				if u == y {
				} else {
					h = u
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						j = *(*int32)(unsafe.Add(a, uint32(h+16)))
						E = h + 12
						as = *(*int32)(unsafe.Add(a, uint32(E)))
						m.StepsLeft = b - 1
						at = Fn1485(m, as)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(E))) = at
						F = h + 8
						au = *(*int32)(unsafe.Add(a, uint32(F)))
						m.StepsLeft = b - 1
						av = Fn1485(m, au)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(F))) = av
						G = h + 20
						aw = *(*int32)(unsafe.Add(a, uint32(G)))
						m.StepsLeft = b - 1
						ax = Fn1485(m, aw)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(G))) = ax
						H = *(*int32)(unsafe.Add(a, uint32(j)))
						if H&2 != 0 {
						} else {
							I = 4
							ay = *(*int32)(unsafe.Add(a, uint32(j-I)))
							J = ay & -4
							az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
							if az&I != 0 {
								K = J + 4
								aA = *(*int32)(unsafe.Add(a, uint32(K)))
								m.StepsLeft = b - 1
								aB = Fn1485(m, aA)
								a = m.M
								b = m.StepsLeft
								*(*int32)(unsafe.Add(a, uint32(K))) = aB
								aC = *(*int32)(unsafe.Add(a, uint32(j)))
								L = aC
							} else {
								L = H
							}
							if L&4 == 0 {
							} else {
								N = j + 4
								aD = *(*int32)(unsafe.Add(a, uint32(N)))
								m.StepsLeft = b - 1
								aE = Fn1485(m, aD)
								a = m.M
								b = m.StepsLeft
								*(*int32)(unsafe.Add(a, uint32(N))) = aE
								O = j - 8
								aF = *(*int32)(unsafe.Add(a, uint32(O)))
								m.StepsLeft = b - 1
								aG = Fn1485(m, aF)
								a = m.M
								b = m.StepsLeft
								*(*int32)(unsafe.Add(a, uint32(O))) = aG
							}
						}
						P = h + 28
						if P != y {
							h = P
							continue
						}
						break
						break
					}
				}
			}
			Q = g + 88
			aH = *(*int32)(unsafe.Add(a, uint32(Q)))
			m.StepsLeft = b - 1
			aI = Fn1485(m, aH)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(Q))) = aI
		}
	}
	R = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	if d != 0 {
		if d == 0 {
			q = d
		} else {
			if d&3 != 0 {
				q = d
			} else {
				aJ = *(*int32)(unsafe.Add(a, uint32(d)))
				if aJ&31 != 30 {
					q = d
				} else {
					aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
					q = aK
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(R))) = q
	} else {
	}
	S = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	if f == 0 {
		r = f
	} else {
		if f&3 != 0 {
			r = f
		} else {
			aL = *(*int32)(unsafe.Add(a, uint32(f)))
			if aL&31 != 30 {
				r = f
			} else {
				aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
				r = aM
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if s == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		T = 2
		U = s + aN<<(uint(T)%32)
		v = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		aO = *(*int32)(unsafe.Add(a, uint32(v+4)))
		V = (aO - s) >> (uint(T) % 32)
		if 0 < V {
			t = s
			W = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				X = *(*int32)(unsafe.Add(a, uint32(t)))
				m.StepsLeft = b - 1
				Y = Fn1485(m, X)
				a = m.M
				b = m.StepsLeft
				if X != Y {
					*(*int32)(unsafe.Add(a, uint32(t))) = Y
				} else {
				}
				Z = W - 1
				if Z != 0 {
					t = t + 4
					W = Z
					continue
				}
				break
				break
			}
		} else {
		}
		if v == U {
		} else {
			i = v
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				k = *(*int32)(unsafe.Add(a, uint32(i+16)))
				aa = i + 12
				aP = *(*int32)(unsafe.Add(a, uint32(aa)))
				m.StepsLeft = b - 1
				aQ = Fn1485(m, aP)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
				ab = i + 8
				aR = *(*int32)(unsafe.Add(a, uint32(ab)))
				m.StepsLeft = b - 1
				aS = Fn1485(m, aR)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(ab))) = aS
				ac = i + 20
				aT = *(*int32)(unsafe.Add(a, uint32(ac)))
				m.StepsLeft = b - 1
				aU = Fn1485(m, aT)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(ac))) = aU
				ad = *(*int32)(unsafe.Add(a, uint32(k)))
				if ad&2 != 0 {
				} else {
					ae = 4
					aV = *(*int32)(unsafe.Add(a, uint32(k-ae)))
					af = aV & -4
					aW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
					if aW&ae != 0 {
						ag = af + 4
						aX = *(*int32)(unsafe.Add(a, uint32(ag)))
						m.StepsLeft = b - 1
						aY = Fn1485(m, aX)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(ag))) = aY
						aZ = *(*int32)(unsafe.Add(a, uint32(k)))
						ah = aZ
					} else {
						ah = ad
					}
					if ah&4 == 0 {
					} else {
						ai = k + 4
						a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
						m.StepsLeft = b - 1
						a1 = Fn1485(m, a0)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(ai))) = a1
						aj = k - 8
						a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
						m.StepsLeft = b - 1
						a3 = Fn1485(m, a2)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(aj))) = a3
					}
				}
				ak = i + 28
				if ak != U {
					i = ak
					continue
				}
				break
				break
			}
		}
	}
	al = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	a5 = Fn1485(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	m.StepsLeft = b
	return
}
func Fn881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var e, d, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	e = 0
d:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	d = 0
	m.StepsLeft = b - 1
	x = Fn883(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn890(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var l, g, J, K, L, N, O, d, P, Q, R, S, e, h, i, n int32
	var T, U, V, W, X, Y, Z, o, aa, ab, j, ac, p, k, ad, ae int32
	var q, af, ag, ah, ai, aj, ak, al, f, am, an, ao, r, ap, s, aq int32
	var ar, as, at, au, av, t, aw, ax, ay, az, aA int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(B == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
	s = c
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + t
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + t
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto e
f:
	g = 0
	J = m.G1
	if J == 2 {
		goto j
	}
	e = 588
	h = c
	i = g
	n = g
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = g
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = n
o:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(o == p) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	s = r
	goto g
j:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	h = Q
	i = R
	n = S
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	r = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto o
p:
	k = 0
	m.StepsLeft = b - 1
	ad = Fn4446(m, e, h, k, i, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	q = ad
	goto q
r:
	r = q
	goto a
h:
	m.StepsLeft = b
	return s
}
func Fn933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var l, g, J, K, L, N, O, d, P, Q, R, S, e, h, i, n int32
	var T, U, V, W, X, Y, Z, o, aa, ab, j, ac, p, k, ad, ae int32
	var q, af, ag, ah, ai, aj, ak, al, f, am, an, ao, r, ap, s, aq int32
	var ar, as, at, au, av, t, aw, ax, ay, az, aA int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(B == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
	s = c
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + t
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + t
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto e
f:
	g = 0
	J = m.G1
	if J == 2 {
		goto j
	}
	e = 598
	h = c
	i = g
	n = g
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = g
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = n
o:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(o == p) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	s = r
	goto g
j:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	h = Q
	i = R
	n = S
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	r = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto o
p:
	k = 0
	m.StepsLeft = b - 1
	ad = Fn4446(m, e, h, k, i, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	q = ad
	goto q
r:
	r = q
	goto a
h:
	m.StepsLeft = b
	return s
}
func Fn940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var l, g, J, K, L, N, O, d, P, Q, R, S, e, h, i, n int32
	var T, U, V, W, X, Y, Z, o, aa, ab, j, ac, p, k, ad, ae int32
	var q, af, ag, ah, ai, aj, ak, al, f, am, an, ao, r, ap, s, aq int32
	var ar, as, at, au, av, t, aw, ax, ay, az, aA int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(B == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
	s = c
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + t
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + t
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto e
f:
	g = 0
	J = m.G1
	if J == 2 {
		goto j
	}
	e = 600
	h = c
	i = g
	n = g
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = g
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = n
o:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(o == p) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	s = r
	goto g
j:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	h = Q
	i = R
	n = S
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	r = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto o
p:
	k = 0
	m.StepsLeft = b - 1
	ad = Fn4446(m, e, h, k, i, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	q = ad
	goto q
r:
	r = q
	goto a
h:
	m.StepsLeft = b
	return s
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn891(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn931(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn938(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, a int32
	b = 0
	if l0&255 == 14 {
		a = b
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d&31 == 20 {
		a = b
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0
	a = 1
a:
	return a
}
func Fn976(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, d, f, c, i, j, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = b
	} else {
		if b&3 != 0 {
			d = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g&31 != 30 {
				d = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+8)))
				d = h
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	f = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		e = c
	} else {
		if c&3 != 0 {
			e = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			if i&31 != 30 {
				e = c
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(c+8)))
				e = j
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return
}
func Fn996(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l1+12)))
	if b != 2 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn1009(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn1466(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn1010(m *base.Module, l0 int32) {
	c := m.M
	var a, d, e, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a == 0 {
		b = a
	} else {
		if a&3 != 0 {
			b = a
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(a)))
			if d&31 != 30 {
				b = a
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(a+8)))
				b = e
			}
		}
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	return
}
func Fn1011(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn1012(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn1021(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[26]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn1039(m *base.Module, l0 int32) int32 {
	var a, b int32
	if uint32(l0) <= 28 {
		if int32(1)<<(uint(l0)%32)&58785793 != 0 {
			a = 0
		} else {
			a = l0*10 + 17109824
		}
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn1042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, g, d, c, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(g-1) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d == 0 {
		goto a
	}
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == l1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if e != 0 {
		c = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
}
func Fn1057(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn2799(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1059(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, e, D, E, F, G, H, I, J, K int32
	var g, c, L, N, O, P, Q, R, S, h, T, U, V, W, X, Y int32
	var Z, i, aa, ab, j, f, k, l, ac, n, ad, ae, af, ag, d, ah int32
	var o, ai, aj, p, q, ak, al, am, an, ao, ap, r, aq, ar, as, at int32
	var au, s, av, t, aw, u, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
c:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(D == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
	t = e
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = C
	goto c
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + v
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + v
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
	g = K
	goto e
f:
	c = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	h = c
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	i = c
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	f = h
	k = c
	l = c
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	d = f
q:
	ah = m.G1
	o = 0
	if base.B2i32(ah == o)|base.B2i32(i == o) != 0 {
		goto r
	}
	p = d
s:
	q = p
t:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto i
	}
	t = s
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto k
v:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + r
	s = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	f = 0
	k = j
	l = base.B2i32(ab == j)
	goto o
p:
	if l == 0 {
		goto w
	}
x:
	af = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	ag = Fn6009(m, af)
	a = m.M
	b = m.StepsLeft
	d = ag
	goto q
w:
	n = 8
	ad = *(*int32)(unsafe.Add(a, uint32(k+n)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+n)))
	if 0 <= ae {
		q = f
		goto t
	}
	goto x
r:
	m.StepsLeft = b - 1
	ai = Fn5925(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto v
	}
	p = ai
	goto s
u:
	s = q
	goto a
h:
	if t != 0 {
		goto y
	}
	u = 0
z:
	m.StepsLeft = b
	return u
y:
	u = 6
	goto z
}
func Fn1078(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, C int32
	var f, D, E, F, G, H, g, I, J, d, e, K, L, N, O, P int32
	var Q, R, S, h, T, U, i, V, W, X, Y, Z, aa, ab, j, ac int32
	var ad, ae, k, af, l, ag, ah, ai, aj, ak, al, n, am, an, ao, ap int32
	var aq int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
c:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(v == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
	l = c
g:
	ag = m.G1
	if ag == 0 {
		goto h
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
i:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + n
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + n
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
	D = m.G1
	if D == 2 {
		goto j
	}
	d = c
	e = 3633
k:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto l
	}
	h = 0
m:
	if base.B2i32(K == 0)|base.B2i32(h == 0) != 0 {
		goto n
	}
	i = d
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G1
	if af == 1 {
		goto i
	}
	l = k
	goto g
j:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = I
	e = J
	goto k
q:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	k = 0
	goto a
l:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn4807(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto q
	}
	i = T
	goto o
p:
	k = i
	goto a
h:
	m.StepsLeft = b
	return l
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1084(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn1128(m *base.Module, l0 int32) {
	a := m.M
	var b, j, k, e, h, c, l, n, f, i, d, o, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		e = b
	} else {
		if b&3 != 0 {
			e = b
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if j&31 != 30 {
				e = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(b+8)))
				e = k
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	h = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		f = c
	} else {
		if c&3 != 0 {
			f = c
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			if l&31 != 30 {
				f = c
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(c+8)))
				f = n
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	i = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		g = d
	} else {
		if d&3 != 0 {
			g = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			if o&31 != 30 {
				g = d
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(d+8)))
				g = p
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	return
}
func Fn1138(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn1149(m, c, 6, 10)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1155(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, i, e, j, d, k, f, l int32
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = *(*int32)(unsafe.Add(a, uint32(h+16)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i&2 == 0 {
		e = c
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(e-4)))
			d = j & -4
			k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			if k&2 == 0 {
				e = d
				continue
			}
			break
			break
		}
		f = d
	} else {
		f = c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-4)))
	m.StepsLeft = b
	return base.B2i32(l != 0)
}
func Fn1156(m *base.Module) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	return int32(uint32(e)>>10) & 1
}
func Fn1157(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, l, D, E, F, d, G, n, H, e int32
	var I, o, J, K, p, q, r, L, N, O, P, Q, f, R, S, T int32
	var c, g, h, U, V, W, X, Y, Z, aa, i, ab, s, ac, ad, j int32
	var ae, t, af, ag, u, v, ah, ai, aj, ak, al, am, k, an, ao, ap int32
	var aq, ar, as, at, au, av, aw int32
	w = m.G1
	if w == 2 {
		goto b
	}
	l = 0
c:
	D = m.G1
	if D == 0 {
		goto d
	}
e:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(l == p) != 0 {
		goto f
	}
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	m.StepsLeft = b
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto c
d:
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	d = *(*int32)(unsafe.Add(a, uint32(F+16)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G&2 == 0 {
		goto k
	}
	o = d
l:
	J = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if J != 0 {
		goto i
	}
	goto e
k:
	n = d
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(n-4)))
	e = H & -4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I&2 == 0 {
		n = e
		goto m
	}
	o = e
	goto l
f:
	q = 2
	r = 0
	L = m.G1
	if L == q {
		goto n
	}
	c = 16820854
	g = q
	h = r
o:
	U = m.G1
	if U == 2 {
		goto p
	}
	i = r
q:
	ab = m.G1
	s = 0
	if base.B2i32(ab == s)|base.B2i32(i == s) != 0 {
		goto r
	}
	j = c
s:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	ag = m.G1
	if ag == 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	goto g
n:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = R
	g = S
	h = T
	goto o
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
	goto w
p:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = aa
	goto q
r:
	m.StepsLeft = b - 1
	ac = Fn5131(m, c, g, h)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		u = c
		v = 0
		goto a
	}
	j = ac
	goto s
t:
	m.StepsLeft = b - 1
	Fn1138(m, j)
	a = m.M
	b = m.StepsLeft
	t = 1
	af = m.G1
	if af == t {
		u = j
		v = t
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1162(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var l, q, r, f, s, g, h, t, u, i, v, n, d, e, w, j int32
	var x, o, b, k, y, z, p int32
	l = 0
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	f = *(*int32)(unsafe.Add(a, uint32(r+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s&2 == l {
		goto b
	}
	n = f
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if e == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(w)>>12)&15 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	k = b
f:
	if k != 0 {
		goto g
	}
	p = l
h:
	m.StepsLeft = c
	return p
b:
	g = f
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(g-4)))
	i = u & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v&2 == 0 {
		g = i
		goto i
	}
	n = i
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&61440 == 24576 {
		b = h
		goto a
	}
	goto k
d:
	j = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if j == 0 {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x&61440 == 24576 {
		goto l
	}
	o = 0
m:
	b = o
	goto a
e:
	k = e
	goto f
l:
	o = j
	goto m
g:
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	z = *(*int32)(unsafe.Add(a, uint32(y+20)))
	p = z
	goto h
}
func Fn1163(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var l, q, r, f, s, g, h, t, u, i, v, n, d, e, w, j int32
	var x, o, b, k, y, p int32
	l = 0
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	f = *(*int32)(unsafe.Add(a, uint32(r+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s&2 == l {
		goto b
	}
	n = f
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if e == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(w)>>12)&15 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	k = b
f:
	if k != 0 {
		goto g
	}
	p = l
h:
	m.StepsLeft = c
	return p
b:
	g = f
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(g-4)))
	i = u & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v&2 == 0 {
		g = i
		goto i
	}
	n = i
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&61440 == 24576 {
		b = h
		goto a
	}
	goto k
d:
	j = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if j == 0 {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x&61440 == 24576 {
		goto l
	}
	o = 0
m:
	b = o
	goto a
e:
	k = e
	goto f
l:
	o = j
	goto m
g:
	y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	p = y
	goto h
}
func Fn1164(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var f, t, g, h, u, i, j, v, w, k, x, o, d, e, y, l int32
	var z, p, c, n, A, q, r, B, C, s int32
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+16)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u&2 == 0 {
		goto d
	}
	o = h
e:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if e == d {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(y)>>12)&15 - 2 {
	case 0:
		goto f
	default:
		c = d
	case 4:
		goto g
	}
a:
	n = c
h:
	if n != 0 {
		goto i
	}
b:
	r = g + 28
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(r) < uint32(B+C<<2) {
		g = r
		goto c
	}
	s = 0
j:
	m.StepsLeft = b
	return s
d:
	i = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if j != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(i-4)))
	k = w & -4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x&2 == 0 {
		i = k
		goto k
	}
	o = k
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v&61440 == 24576 {
		c = j
		goto a
	}
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if l == 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z&61440 == 24576 {
		goto n
	}
	p = 0
o:
	c = p
	goto a
g:
	n = e
	goto h
n:
	p = l
	goto o
i:
	A = *(*int32)(unsafe.Add(a, uint32(n+8)))
	q = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if q != 0 {
		s = q
		goto j
	}
	goto b
	goto b
}
func Fn1169(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+60)))
	return c
}
func Fn1201(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = l0
	return
}
func Fn1235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q, R int32
	var q, e, S, T, U, V, W, f, X, Y, Z, aa, g, r, s, t int32
	var ab, ac, ad, ae, af, ag, ah, u, ai, v, w, l, c, n, aj, o int32
	var h, p, ak, x, al, am, i, an, ao, y, z, ap, aq, ar, as, at int32
	var au, av, j, aw, ax, ay, k, az, A, aA, aB, aC, aD, aE, aF, B int32
	var aG, aH, aI, aJ, aK int32
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	q = 0
e:
	if base.B2i32(J == 0)|base.B2i32(q == 0) != 0 {
		goto f
	}
	A = d
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto c
i:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + B
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + B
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
	q = R
	goto e
f:
	e = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	g = d
	r = e
	s = e
	t = e
k:
	ab = m.G1
	if ab == 2 {
		goto l
	}
	u = e
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	l = r
	c = s
	n = t
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	h = l
	p = n
q:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(u == x) != 0 {
		goto r
	}
	i = h
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	y = i
u:
	z = y
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto i
	}
	A = k
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = X
	r = Z
	s = Y
	t = aa
	goto k
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	k = 0
	goto a
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto m
n:
	m.StepsLeft = b - 1
	v = Fn6052(m, 40)
	a = m.M
	b = m.StepsLeft
	w = 0
	l = w
	c = v
	n = base.B2i32(v == w)
	goto o
p:
	if n != 0 {
		z = l
		goto v
	}
	m.StepsLeft = b - 1
	o = Fn6052(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if o != 0 {
		h = o
		p = c + 28
		goto q
	}
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto a
r:
	m.StepsLeft = b - 1
	al = Fn5910(m, g, h, 4096, 0, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto x
	}
	i = al
	goto s
t:
	if i == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		y = c
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6053(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[29])) = i
	k = 0
	goto a
w:
	k = z
	goto a
h:
	m.StepsLeft = b
	return A
}
func Fn1237(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn1241(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, w, ab, ac, ad, ae, af, ag, ah, ai int32
	var D, x, aj, ak, al, am, an, y, ao, ap, aq, c, E, t, ar, as int32
	var at, au, av, aw, ax, f, ay, j, az, k, u, l, d, aA, F, z int32
	var aB, G, aC, v, aD, aE, H, aF, g, aG, aH, I, n, J, K, aI int32
	var aJ, aK, o, aL, A, L, N, O, P, aM, e, h, i, aN, aO, aP int32
	var Q, R, S, aQ, aR, B, aS, aT, aU, p, q, r, s, aV, aW, aX int32
	var aY, aZ, a0, C, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd, be, bf int32
	U = m.G1
	if U == 2 {
		goto e
	}
	w = l2
f:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto g
	}
	D = 0
h:
	if base.B2i32(ab == 0)|base.B2i32(D == 0) != 0 {
		goto i
	}
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aa
	goto f
l:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = w
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + T
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = ai
	goto h
i:
	x = 0
	aj = m.G1
	if aj == 2 {
		goto m
	}
	c = w
	E = x
	t = x
n:
	ar = m.G1
	if ar == 2 {
		goto o
	}
	f = x
p:
	ay = m.G1
	if ay != 0 {
		goto q
	}
	j = base.B2i32(c == 0)
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	l = j
	d = t
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	z = l
v:
	aB = m.G1
	G = 0
	if base.B2i32(aB == G)|base.B2i32(f == G) != 0 {
		goto w
	}
x:
	v = z
c:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	g = c
z:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	n = I
	J = base.B2i32(I == 0)
B:
	if J != 0 {
		goto C
	}
	K = 1
D:
	if K != 0 {
		goto E
	}
	O = g
	P = n
F:
	aM = m.G1
	if aM == 0 {
		goto d
	}
	e = O
	h = P
	i = d
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	Q = e
	R = h
	S = i
J:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
	B = Q
L:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	aU = m.G1
	if aU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto j
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ao
	E = aq
	t = ap
	goto n
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = s
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto d
o:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = ax
	goto p
q:
	j = E
	goto r
s:
	if j != 0 {
		e = c
		h = j
		i = t
		goto b
	}
	if c&3 != 0 {
		e = c
		h = j
		i = t
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	u = k & 31
	if u == 27 {
		e = c
		h = k
		i = u
		goto b
	}
	if k&2048 != 0 {
		e = c
		h = k
		i = u
		goto b
	}
	l = k
	d = base.B2i32(u != 5)
	goto t
u:
	if d != 0 {
		v = l
		goto c
	}
	F = base.B2i32(l&49152 == 0)
	if l&49152 == 0 {
		v = F
		goto c
	}
	z = F
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		p = c
		q = z
		r = d
		s = 0
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn1043(m, c, 17110624)
	a = m.M
	b = m.StepsLeft
	H = 1
	aF = m.G1
	if aF == H {
		p = c
		q = v
		r = d
		s = H
		goto a
	}
	g = aE
	goto z
A:
	n = v
	J = d
	goto B
C:
	K = aG
	goto D
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	o = n
Q:
	aL = m.G1
	if aL == 0 {
		goto R
	}
	N = g
S:
	O = N
	P = o
	goto F
P:
	m.StepsLeft = b - 1
	aJ = Fn5884(m, n)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		p = g
		q = n
		r = d
		s = 2
		goto a
	}
	o = aJ
	goto Q
R:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	L = base.B2i32(o < A)
	if o < A {
		Q = L
		R = o
		S = d
		goto J
	}
	N = L
	goto S
G:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = e
		q = h
		r = i
		s = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	B = aR
	goto L
M:
	m.StepsLeft = b - 1
	Fn1111(m, B, 16808517)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = B
		q = R
		r = S
		s = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b
	return 2
}
func Fn1252(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5932(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, k, l, r, n, g, c, o, h, i, j, d, p, e, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(q+k)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(r+k)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if g != c {
		e = g
		f = c
		goto a
	}
	o = 1
	h = l + o
	i = n + o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	p = 1
	if j == d {
		h = h + p
		i = i + p
		goto b
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e
}
func Fn1271(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, d, v, w, x, y, z, A, B, g int32
	var C, h, e, D, i, E, F, G, H, I, J, K, c, L, N, O int32
	var P, Q, R, S, j, T, U, V, W, f, X, k, Y, Z, aa, ab int32
	var ac, ad, ae, af, l, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var n, ar, as, at, au, av int32
	_ = Y
	o = m.G1
	if o == 2 {
		goto c
	}
	d = l0
d:
	v = m.G1
	if v == 2 {
		goto e
	}
	g = 0
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	e = d
h:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(g == i) != 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
j:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + n
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + n
	m.StepsLeft = b
	return
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto b
	}
	e = h
	goto h
i:
	E = m.G1
	if E == 2 {
		goto k
	}
	c = e
l:
	L = m.G1
	if L == 2 {
		goto m
	}
	j = 0
n:
	T = m.G1
	if T == 0 {
		goto o
	}
	f = c
p:
	X = m.G1
	k = 0
	if base.B2i32(X == k)|base.B2i32(j == k) != 0 {
		goto q
	}
r:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = m.G1
	if al == 1 {
		goto j
	}
	goto b
k:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	c = K
	goto l
s:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + l
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + l
	goto a
m:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	j = S
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn6053(m, V)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn6053(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	f = U
	goto p
q:
	m.StepsLeft = b - 1
	Y = Fn5905(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	goto r
	goto a
}
func Fn1274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5920(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1291(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn1299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn1300(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn1373(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn1411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 52
	return -1
}
func Fn1413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 58
	return -1
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5931(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1418(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 52
	return -1
}
func Fn1419(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 58
	return -1
}
func Fn1421(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	return -1
}
func Fn1436(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	return c
}
func Fn1448(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0) < 321)
}
func Fn1451(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, o, e, p int32
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f+552)))
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	i = h & 3
	if i == 1 {
		goto b
	}
	j = -8
	if i != 0 {
		goto d
	}
	k = j
e:
	c = h&j + k
f:
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	l = g + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(c) {
		goto g
	}
	n = c
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = d - n
	o = g + 632
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(e) < uint32(c) {
		goto i
	}
	p = c
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = e - p
	goto a
b:
	c = 0
	goto f
d:
	k = -4
	goto e
g:
	n = d
	goto h
i:
	p = e
	goto j
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, c, l, d, n, o, e, p int32
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(f+552)))
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	i = h & 3
	if i == 1 {
		goto b
	}
	j = -8
	if i != 0 {
		goto d
	}
	k = j
e:
	c = h&j + k
f:
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	l = g + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(c) {
		goto g
	}
	n = c
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = d - n
	o = g + 632
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(e) < uint32(c) {
		goto i
	}
	p = c
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = e - p
	goto a
b:
	c = 0
	goto f
d:
	k = -4
	goto e
g:
	n = d
	goto h
i:
	p = e
	goto j
}
func Fn1463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + c*12 + 16
	return 0
}
func Fn1464(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, e, f, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G0
	*(*int32)(unsafe.Add(c, uint32(a+12))) = e - 4
	f = *(*int32)(unsafe.Add(c, uint32(a)+12))
	if uint32(l0) < uint32(f) {
		b = 1
	} else {
		b = -1
	}
	*(*int32)(unsafe.Add(c, _consts[30])) = b
	m.G0 = a + 16
	return b
}
func Fn1465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, b, c, e int32
	d = l0 + 80
	f = m.G0
	*(*int32)(unsafe.Add(a, uint32(d))) = f - 4
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if uint32(b) < uint32(c) {
		e = (c - b) >> 2
	} else {
		e = (b-c)>>2 + 1
	}
	return base.B2i32(uint32(int32(uint32(g)>>2)-2048) < uint32(e))
}
func Fn1470(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn1471(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn1476(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var j, e, k, l, f, n, o, p, d, g, b, h, q, i int32
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(j+552)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	f = l0 & 65535
	n = base.I32_div_u_s(f, int32(640))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<2+456)))
	p = base.I32_div_u_s(f, int32(20))
	if int32(uint32(o)>>(uint(p)%32))&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+1160)))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	b = d + 8
	h = g
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
a:
	m.StepsLeft = c
	return
c:
	i = h - 1
	if i == 0 {
		goto a
	}
	b = b + 4
	h = i
	goto b
}
func Fn1478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn1471(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn1483(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, o, D, E, F, G, H, I int32
	var J, K, p, q, g, L, N, O, P, Q, e, R, S, T, U, h int32
	var i, j, r, V, W, X, Y, Z, aa, ab, s, ac, ad, c, k, l int32
	var ae, t, n, af, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	_ = af
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	o = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(D == o)|base.B2i32(p == 0) != 0 {
		goto f
	}
	q = o
g:
	if q != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto c
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto e
f:
	q = C | d
	goto g
h:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	h = d
	i = 943
	j = g
	r = g
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	s = g
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	k = i
	l = r
p:
	ae = m.G1
	t = 0
	if base.B2i32(ae == t)|base.B2i32(s == t) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto i
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R
	i = S
	j = T
	r = U
	goto l
t:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
	goto a
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto n
o:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	af = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn1485(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	if l0 == 0 {
		a = l0
	} else {
		if l0&3 != 0 {
			a = l0
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c&31 != 30 {
				a = l0
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
				a = d
			}
		}
	}
	return a
}
func Fn1491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = l1
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	return
}
func Fn1500(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, i, G, d, f, H, o, g, I, j, b, p, J, K, q, L int32
	var e, N, r, s, t, u, h, O, v, P, w, Q, R, k, x, y int32
	var S, T, l, z, A, U, V, B, W, X, C, Y, D, Z, aa, n int32
	var E, ab, ac int32
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(F+552)))
	G = m.G0
	d = G - 16
	m.G0 = d
	f = l0 & -65536
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	o = l0 & 65535
	g = base.I32_div_u_s(o, int32(640))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2+44)))
	j = base.I32_div_u_s(o, int32(20))
	b = int32(1) << (uint(j) % 32)
	if I&b != 0 {
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		J = *(*int32)(unsafe.Add(a, _consts[33]))
		if J == p {
			m.StepsLeft = c - 1
			Fn5340(m, d+8)
			a = m.M
			c = m.StepsLeft
			K = *(*int32)(unsafe.Add(a, uint32(d)+8))
			q = K
		} else {
			q = 0
		}
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if L&32 != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(f)))
			N = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
			if N&8 != 0 {
			} else {
				r = e + g<<2 + 1692
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				if s&b == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(r))) = s & int32(int64(b)^int64(int32(-1)))
				}
			}
			t = 2
			u = e + g<<(uint(t)%32)
			h = u + 868
			O = *(*int32)(unsafe.Add(a, uint32(h)))
			v = -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O & int32(int64(b)^int64(v))
			P = base.I32_div_u_s(l0&65535, int32(320))
			w = e + P<<(uint(t)%32) + 2516
			Q = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = Q & int32(int64(int32(3)<<(uint(j<<1)%32))^int64(v))
			R = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = R & -33
			k = u + 456
			x = *(*int32)(unsafe.Add(a, uint32(k)))
			if x&b != 0 {
				y = i + 624
				S = *(*int32)(unsafe.Add(a, uint32(y)))
				*(*int32)(unsafe.Add(a, uint32(y))) = S - 1
				T = *(*int32)(unsafe.Add(a, uint32(k)))
				l = T
			} else {
				l = x
			}
			if l&b == 0 {
				*(*int32)(unsafe.Add(a, uint32(k))) = int32(int64(l) | int64(b))
			} else {
			}
			z = *(*int32)(unsafe.Add(a, uint32(h)))
			if z&b != 0 {
				n = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(z) | int64(b))
				A = e + 12
				U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
				V = U | 4
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(V)
				B = i + 616
				W = *(*int32)(unsafe.Add(a, uint32(B)))
				*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
				X = *(*int32)(unsafe.Add(a, uint32(f)))
				n = X
			}
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(f)))
			Y = base.I32_div_u_s(l0&65535, int32(320))
			D = C + Y<<2 + 2516
			Z = *(*int32)(unsafe.Add(a, uint32(D)))
			*(*int32)(unsafe.Add(a, uint32(D))) = Z & int32(int64(int32(3)<<(uint(j<<1)%32))^int64(int32(-1)))
			aa = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = aa & -33
			n = C
		}
		E = n + g<<2 + 44
		ab = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = int32(int64(ab) | int64(b))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		ac = *(*int32)(unsafe.Add(a, _consts[33]))
		if ac != 0 {
		} else {
			m.StepsLeft = c - 1
			Fn5342(m, d+12)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return
}
func Fn1504(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, f, d, c, j int32
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = *(*int32)(unsafe.Add(b, uint32(g+552)))
	e = h + 1168
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = i + f
	d = base.I32_wrap_i64(base.I64_extend_i32_u(f) * base.I64_extend_i32_u(int32(44)))
	m.StepsLeft = a - 1
	c = Fn6052(m, d)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
		if j&3 == 0 {
		} else {
			if d == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), d)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn1505(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, o, N, p, c, O, q, r, d, s, t, e, P, u int32
	var v, f, w, x, g, Q, y, z, h, A, B, i, C, R, D, E int32
	var j, F, G, k, S, H, I, l, J int32
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(K+552)))
	o = L + 1168
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	p = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == n {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		q = O + 32
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if r != 0 {
			d = r
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				s = *(*int32)(unsafe.Add(a, uint32(d+4)))
				if s != 0 {
					d = s
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(d+4))) = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(q))) = c
		}
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	t = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		u = P + 32
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		if v != 0 {
			f = v
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				w = *(*int32)(unsafe.Add(a, uint32(f+4)))
				if w != 0 {
					f = w
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(f+4))) = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(u))) = e
		}
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	x = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		y = Q + 32
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		if z != 0 {
			h = z
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				A = *(*int32)(unsafe.Add(a, uint32(h+4)))
				if A != 0 {
					h = A
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(h+4))) = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(y))) = g
		}
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	B = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
	} else {
		C = 32
		R = *(*int32)(unsafe.Add(a, uint32(l0+C)))
		D = R + C
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		if E != 0 {
			j = E
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				F = *(*int32)(unsafe.Add(a, uint32(j+4)))
				if F != 0 {
					j = F
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(j+4))) = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(D))) = i
		}
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	G = l0 + 36
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		H = S + 32
		I = *(*int32)(unsafe.Add(a, uint32(H)))
		if I != 0 {
			l = I
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				J = *(*int32)(unsafe.Add(a, uint32(l+4)))
				if J != 0 {
					l = J
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l+4))) = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(H))) = k
		}
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn1513(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+4))))
	if d == 1 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = e + 12
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		g = f & 65519
		*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(g)
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn6053(m, h)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	m.StepsLeft = a - 1
	Fn6053(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn6053(m, j)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	Fn6053(m, k)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn6053(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, e, f, c, b int32
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(d, uint32(l1)))
			if e&31 != 30 {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(d, uint32(l1+8)))
				if f != l1 {
					c = 4
				} else {
					c = 0
				}
				b = c
			}
		}
	}
	return b
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)))
	if a == 0 {
		b = a
	} else {
		if a&3 != 0 {
			b = a
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(a)))
			if d&31 != 30 {
				b = a
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(a+8)))
				b = e
			}
		}
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = b
	return 0
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var e, f, b, g, h, d, a int32
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&31 != 30 {
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if f != l0 {
		a = 4
		goto a
	}
b:
	b = 0
	if l1 == b {
		a = b
		goto a
	}
	if l1&3 != 0 {
		a = b
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	if g&31 != 30 {
		a = b
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1+8)))
	if h != l1 {
		goto c
	}
	d = 0
d:
	a = d
a:
	return a
c:
	d = 4
	goto d
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, d, c, g, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		if b&3 != 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if f&31 != 30 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(b+8)))
				if b == d {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = d
				}
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		if c&3 != 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if g&31 != 30 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c+8)))
				if e == c {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = e
				}
			}
		}
	}
	return 0
}
func Fn1523(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, d, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			d = *(*int32)(unsafe.Add(e, uint32(l0)))
			if d&31 == 30 {
				c = 4
			} else {
				c = 0
			}
			b = c
		}
	}
	return b
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == 0 {
	} else {
		if a&3 != 0 {
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(a)))
			if c&31 != 30 {
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(a+8)))
				*(*int32)(unsafe.Add(b, uint32(l0))) = d
			}
		}
	}
	return 0
}
func Fn1525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, j, f, k, g, l, d, h, e, n, o, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
		if c&3 != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if j&31 != 30 {
			} else {
				f = 8
				k = *(*int32)(unsafe.Add(a, uint32(c+f)))
				*(*int32)(unsafe.Add(a, uint32(l0+f))) = k
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if 0 < g {
		l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		d = l + 8
		h = g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if e == 0 {
			} else {
				if e&3 != 0 {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(e)))
					if n&31 != 30 {
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(e+8)))
						*(*int32)(unsafe.Add(a, uint32(d))) = o
					}
				}
			}
			i = h - 1
			if i != 0 {
				d = d + 12
				h = i
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn1526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, e, b, h, i, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
	} else {
		if c&3 != 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if f&31 != 30 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c+8)))
				*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
			}
		}
	}
	e = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		d = b
	} else {
		if b&3 != 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if h&31 != 30 {
				d = b
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b+8)))
				d = i
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	return 0
}
func Fn1531(m *base.Module) int32 {
	a := m.M
	var b, d, e, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b+552)))
		e = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
		c = int32(uint32(e)>>5) & 1
	} else {
		c = 0
	}
	return c
}
func Fn1532(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = *(*int32)(unsafe.Add(a, uint32(c+536)))
	return d
}
func Fn1534(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	return b + (c + (d + (e + f))) - (g + (h + (i + (j + (k + (l + (n + (o + (p + q)))))))))
}
func Fn1535(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+316)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	return b + (c + (d + (e + (f + (g + (h + (i + (j + k))) - (l + (n + (o + (p + q)))))))))
}
func Fn1536(m *base.Module) int32 {
	a := m.M
	var d, e, b, c, f int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+552)))
	b = e + 12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	f = c & 65527
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	return c << 28 >> 31 & 6
}
func Fn1537(m *base.Module) int32 {
	a := m.M
	var d, e, b, c, f int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+552)))
	b = e + 12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	f = c | 8
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	return c << 28 >> 31 & 6
}
func Fn1549(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 1
	g = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(l0)
	e = base.I32_wrap_i64(g)
	if uint32(d|l0) < 65536 {
		b = e
	} else {
		if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
			f = -1
		} else {
			f = e
		}
		b = f
	}
	m.StepsLeft = a - 1
	c = Fn6052(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+552)))
	b = e + 12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	f = c & 65527
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	return c << 28 >> 31 & 6
}
func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = *(*int32)(unsafe.Add(a, uint32(c+600)))
	return d
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, d, g int32
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(e+552)))
	*(*int32)(unsafe.Add(a, uint32(b+600))) = l2
	c = b + 12
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l2&-3 != 0 {
		d = 256
	} else {
		d = 0
	}
	g = f&65279 | d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	return l2
}
func Fn1561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, e, d int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if c == b {
		d = b
	} else {
		if c&3 != 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h&31 == 8 {
				e = 6
			} else {
				e = 0
			}
			d = e
		}
	}
	return d
}
func Fn1564(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, g, a, d, h, i, e, b int32
	f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(c, uint32(f+16)))
	a = *(*int32)(unsafe.Add(c, uint32(g-12)))
	if a&255 == 14 {
		b = 0
	} else {
		d = 6
		if a == 0 {
			b = d
		} else {
			if a&3 != 0 {
				b = d
			} else {
				h = *(*int32)(unsafe.Add(c, uint32(a)))
				if h&31 == 20 {
					b = 0
				} else {
					i = *(*int32)(unsafe.Add(c, uint32(a)))
					if i&31 != 8 {
						e = 6
					} else {
						e = 0
					}
					b = e
				}
			}
		}
	}
	return b
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, d, e, k int32
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+552)))
	b = 12
	c = g + b
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	d = *(*int32)(unsafe.Add(a, uint32(j-b)))
	if d&-3 != 0 {
		e = 4096
	} else {
		e = 0
	}
	k = h&61439 | e
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	return d
}
func Fn1567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	return d << 27 >> 31 & 6
}
func Fn1575(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+552)))
	e = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if e != 0 {
		b = 6
	} else {
		b = 0
	}
	return b
}
func Fn1576(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(c+552)))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = 1
	return 2
}
func Fn1578(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(d+552)))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+484))) = c
	*(*int32)(unsafe.Add(a, uint32(b+472))) = c
	return 2
}
func Fn1579(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g int32
	var e int64
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	c = *(*int32)(unsafe.Add(b, uint32(f+552)))
	e = 0
	*(*int64)(unsafe.Add(b, uint32(c+488))) = e
	d = c + 480
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	m.StepsLeft = a - 1
	Fn6053(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn1586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c&32 != 0 {
		b = l1 + 8
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		b = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+l0<<2)))
	return e
}
func Fn1588(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, B int32
	var e, C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q int32
	var R, f, S, T, g, U, h, V, W, X, Y, Z, i, aa, ab, ac int32
	var ad, ae, j, af, k, ag, ah, ai, aj, ak, al, l, am, an, ao, ap int32
	var aq int32
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
c:
	u = m.G1
	v = m.G1
	if v == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(u == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	k = c
g:
	ag = m.G1
	if ag == 0 {
		goto h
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
i:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + l
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + l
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
	C = m.G1
	if C == 2 {
		goto j
	}
	d = c
k:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto l
	}
	f = 0
m:
	if base.B2i32(J == 0)|base.B2i32(f == 0) != 0 {
		goto n
	}
	g = d
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G1
	if af == 1 {
		goto i
	}
	k = j
	goto g
j:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto k
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + i
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + i
	j = 0
	goto a
l:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
	goto m
n:
	m.StepsLeft = b - 1
	S = Fn1616(m, d, 1005)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto q
	}
	g = S
	goto o
p:
	h = 1
	j = g<<(uint(h)%32) | h
	goto a
h:
	m.StepsLeft = b
	return k >> 1
}
func Fn1604(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	return b + (c + (d + (e + f)))
}
func Fn1605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto a
	}
	d = c
b:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto c
	}
d:
	o = m.G1
	if o == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return 0
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto b
c:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto f
	}
	goto d
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1610(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn2812(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1613(m *base.Module, l0 float64) int32 {
	e := m.StepsLeft
	b := m.M
	var at, a, o, p, j, q int32
	var r, s float64
	var t, u, k, v, w, x, y, z, A, B, C, D, l, E, F, G int64
	var H, I, J, c, au, K, av, L, aw, N, ax, O, ay, P, az, Q int64
	var aA, n, R, f, S, T, g, U, d, V, W, h, X, Y, Z, aa int64
	var i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as int64
	at = m.G0
	a = at - 16
	m.G0 = a
	r = float64(0)
	if base.F64_eq(l0, r) != 0 {
		goto g
	}
	s = l0
h:
	*(*float64)(unsafe.Add(b, uint32(a)+8)) = s
	o = 8
	t = *(*int64)(unsafe.Add(b, _consts[4]))
	p = a + 16
	u = *(*int64)(unsafe.Add(b, _consts[5]))
	j = a + o
	k = u ^ 7237128888997146477
	v = t ^ 7816392313619706465
	w = t ^ 8317987319222330741
	x = u ^ 8387220255154660723
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	y = *(*int64)(unsafe.Add(b, uint32(j)))
	z = y ^ x
	A = z + v
	B = k + w
	C = B ^ base.I64_rotl(k, int64(13))
	D = A + C
	l = D ^ base.I64_rotl(C, int64(17))
	E = base.I64_rotl(z, int64(16)) ^ A
	F = 32
	G = E + base.I64_rotl(B, F)
	H = base.I64_rotl(E, int64(21)) ^ G
	I = base.I64_rotl(D, F)
	J = y ^ G
	q = j + 8
	if q != p {
		j = q
		k = l
		v = I
		w = J
		x = H
		goto i
	}
	c = base.I64_extend_i32_u(o) << 56
	switch int32(-1) {
	case 0:
		Q = c
		goto a
	case 1:
		P = c
		goto b
	case 2:
		O = c
		goto c
	case 3:
		N = c
		goto d
	case 4:
		L = c
		goto e
	case 5:
		K = c
		goto f
	case 6:
		goto j
	default:
		n = c
	}
k:
	R = n ^ H
	f = 16
	S = I + R
	T = base.I64_rotl(R, f) ^ S
	g = 21
	U = l + J
	d = 32
	V = T + base.I64_rotl(U, d)
	W = base.I64_rotl(T, g) ^ V
	h = 13
	X = U ^ base.I64_rotl(l, h)
	Y = S + X
	Z = base.I64_rotl(Y, d) ^ 255 + W
	aa = base.I64_rotl(W, f) ^ Z
	i = 17
	ab = Y ^ base.I64_rotl(X, i)
	ac = ab + (n ^ V)
	ad = base.I64_rotl(ac, d) + aa
	ae = base.I64_rotl(aa, g) ^ ad
	af = ac ^ base.I64_rotl(ab, h)
	ag = af + Z
	ah = base.I64_rotl(ag, d) + ae
	ai = base.I64_rotl(ae, f) ^ ah
	aj = base.I64_rotl(af, i) ^ ag
	ak = aj + ad
	al = base.I64_rotl(ak, d) + ai
	am = base.I64_rotl(ai, g) ^ al
	an = base.I64_rotl(aj, h) ^ ak
	ao = an + ah
	ap = base.I64_rotl(ao, d) + am
	aq = base.I64_rotl(an, i) ^ ao
	ar = base.I64_rotl(aq, h) ^ (aq + al)
	as = ar + ap
	m.G0 = a + 16
	m.StepsLeft = e
	return base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(am, f)^ap, g) ^ base.I64_rotl(ar, i) ^ base.I64_rotl(as, d) ^ as)
g:
	s = r
	goto h
a:
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(p))))
	n = Q | aA
	goto k
b:
	az = int64(*(*uint8)(unsafe.Add(b, uint32(a+17))))
	Q = az<<8 | P
	goto a
c:
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(a+18))))
	P = ay<<16 | O
	goto b
d:
	ax = int64(*(*uint8)(unsafe.Add(b, uint32(a+19))))
	O = ax<<24 | N
	goto c
e:
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(a+20))))
	N = aw<<32 | L
	goto d
f:
	av = int64(*(*uint8)(unsafe.Add(b, uint32(a+21))))
	L = av<<40 | K
	goto e
j:
	au = int64(*(*uint8)(unsafe.Add(b, uint32(a+22))))
	K = au<<48 | c
	goto f
}
func Fn1614(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1616(m, c, 1005)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1621(m *base.Module, l0 int32) int32 {
	c := m.M
	var o, a, p int32
	var d, f, b, g, h, e, i, j, k, l, n, q, r int64
	o = m.G0
	a = o - 16
	m.G0 = a
	p = *(*int32)(unsafe.Add(c, _consts[34]))
	d = base.I64_extend_i32_u(p+l0) + 2198850233
	f = 0
	b = 32
	g = 772520036
	h = int64(uint64(d) >> (uint(b) % 64))
	e = 4294967295
	i = 3924458997
	j = d & e
	k = i * j
	l = int64(uint64(k)>>(uint(b)%64)) + i*h
	n = j*g + l&e
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = d*f + f + g*h + int64(uint64(l)>>(uint(b)%64)) + int64(uint64(n)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint32(a))) = k&e | n<<(uint(b)%64)
	q = *(*int64)(unsafe.Add(c, uint32(a)))
	r = *(*int64)(unsafe.Add(c, uint32(a)+8))
	m.G0 = a + 16
	return base.I32_wrap_i64(q ^ r)
}
func Fn1628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, Y, Z, A, aa, ab, ac, ad, ae, af, ag, ah int32
	var C, e, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, g, D, E int32
	var F, n, as, at, au, av, aw, ax, ay, h, az, G, H, o, i, d int32
	var aA, aB, p, aC, I, J, aD, aE, c, aF, aG, q, aH, aI, K, aJ int32
	var j, aK, aL, L, k, r, s, aM, t, aN, aO, aP, B, aQ, aR, aS int32
	var N, aT, aU, O, P, Q, R, aV, u, v, w, x, y, z, aW, aX int32
	var aY, aZ, a0, a1, l, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, S int32
	var bc, bd, be, bf, bg int32
	T = m.G1
	if T == 2 {
		goto c
	}
	A = l0
d:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto e
	}
	C = 0
f:
	if base.B2i32(aa == 0)|base.B2i32(C == 0) != 0 {
		goto g
	}
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = Z
	goto d
j:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + S
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + S
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = ah
	goto f
g:
	e = 0
	ai = m.G1
	if ai == 2 {
		goto k
	}
	g = A
	D = e
	E = e
	F = e
	n = e
l:
	as = m.G1
	if as == 2 {
		goto m
	}
	h = e
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	o = D
	i = E
	d = F
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	p = g
r:
	aC = m.G1
	I = 0
	if base.B2i32(aC == I)|base.B2i32(h == I) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	c = p
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	q = o
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	j = q
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	k = i
	r = d
	s = n
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	t = j
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		goto b
	}
	B = t
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	N = B
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	O = N
K:
	P = c
	Q = O
	R = r
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
b:
	a5 = m.G1
	if a5 == 1 {
		goto j
	}
	goto h
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = an
	D = ar
	E = ao
	F = ap
	n = aq
	goto l
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	goto b
m:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(uint32(G) >> 25)
	o = G
	i = base.B2i32(H == 127)
	d = H
	goto p
q:
	if i != 0 {
		c = g
		goto v
	}
	if d != 0 {
		P = g
		Q = o
		R = d
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, _consts[36]))
	p = aB
	goto r
s:
	J = 0
	m.StepsLeft = b - 1
	Fn1016(m, p, 16780831, J)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = p
		v = o
		w = i
		x = d
		y = n
		z = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	q = aG
	goto x
y:
	m.StepsLeft = b - 1
	aI = Fn4808(m, c, q)
	a = m.M
	b = m.StepsLeft
	K = 1
	aJ = m.G1
	if aJ == K {
		u = c
		v = q
		w = i
		x = d
		y = n
		z = K
		goto a
	}
	j = aI
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	L = j >> 1
	k = aL
	r = L
	s = base.B2i32(uint32(L) < 128)
	goto B
C:
	if s != 0 {
		B = j
		goto G
	}
	t = j | 1 - 2
	goto D
E:
	m.StepsLeft = b - 1
	Fn4819(m, c, k, t)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		u = c
		v = t
		w = k
		x = r
		y = s
		z = 2
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	aR = Fn4809(m, c, k)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = c
		v = B
		w = k
		x = r
		y = s
		z = 3
		goto a
	}
	N = aR
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aU
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q&33554431 | R<<25 - 33554432
	goto b
i:
	m.StepsLeft = b
	return 0
}
func Fn1637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1638(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+24)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn1668(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+24)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn1670(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, f, c, d int32
	a = 0
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b&32768 == a {
		c = int32(uint32(b)>>16) & 15
	} else {
		f = *(*int32)(unsafe.Add(e, uint32(l0+24)))
		c = f
	}
	if c != 0 {
		d = a
	} else {
		d = 6
	}
	return d
}
func Fn1680(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if d&128 != 0 {
		e = *(*int32)(unsafe.Add(c, uint32(l0+20)))
		if e == 17111232 {
			a = 6
		} else {
			a = 0
		}
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn1683(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, x, y, z, A, B, C, D, e, E, F, G, H, I, J, K int32
	var L, i, j, N, O, P, Q, R, k, S, T, d, f, U, V, W int32
	var X, Y, Z, aa, g, ab, l, ac, ad, b, ae, n, af, ag, ah, o int32
	var ai, p, aj, q, r, s, ak, al, am, an, ao, ap, t, aq, ar, as int32
	var u, at, v, au, av, aw, ax, ay, az, w, aA, aB, aC, aD, aE int32
	h = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	e = h
d:
	E = m.G1
	F = m.G1
	if F == 2 {
		goto e
	}
	i = h
f:
	if base.B2i32(E == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	v = e
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
	goto d
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + w
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + w
	m.StepsLeft = c
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	i = L
	goto f
g:
	j = 0
	N = m.G1
	if N == 2 {
		goto k
	}
	d = 17111232
	f = j
l:
	U = m.G1
	if U == 2 {
		goto m
	}
	g = j
n:
	ab = m.G1
	l = 0
	if base.B2i32(ab == l)|base.B2i32(g == l) != 0 {
		goto o
	}
	b = f
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	p = d
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	at = m.G1
	if at == 1 {
		goto j
	}
	v = u
	goto h
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = S
	f = T
	goto l
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 8
	u = 0
	goto a
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto n
o:
	m.StepsLeft = c - 1
	ac = Fn1509(m, 32)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		r = f
		s = 0
		goto b
	}
	b = ac
	goto p
q:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(n)
	af = 770
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto r
s:
	m.StepsLeft = c - 1
	ah = Fn1509(m, 48)
	a = m.M
	c = m.StepsLeft
	o = 1
	ai = m.G1
	if ai == o {
		r = b
		s = o
		goto b
	}
	p = ah
	goto t
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	u = b
	goto a
i:
	m.StepsLeft = c
	return v
}
func Fn1698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn2941(m, 1136, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn1704(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			if c&31 == 27 {
				a = b
			} else {
				if c&16384 == 0 {
					a = b
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(l0+8)))
					a = e
				}
			}
		}
	}
	return a
}
func Fn1739(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn1765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var i, j, H, I, J, K, L, e, N, O, P, c, f, k, Q, R int32
	var S, T, U, V, W, l, X, Y, g, Z, n, aa, ab, o, ac, ad int32
	var ae, af, ag, ah, ai, h, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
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
	q = d
g:
	an = m.G1
	if an == 0 {
		goto h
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
	d = y
	goto c
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	j = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	c = 16869088
	f = 3
	k = j
k:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	l = j
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = k
o:
	Z = m.G1
	n = 0
	if base.B2i32(Z == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	o = c
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = N
	f = O
	k = P
	goto k
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Y
	goto o
p:
	m.StepsLeft = b - 1
	aa = Fn4007(m, g, c, f, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	o = aa
	goto q
r:
	p = o
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn1769(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn1689(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn1770(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1814(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1774(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1690(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l1
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn5057(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn5057(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn1854(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn1469(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn1860(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn1864(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, i, d, j, k, c, l, g, n, o, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if e != 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(e+16))) = f
		i = e + 8
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = f
		if d == f {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j+552)))
				m.StepsLeft = b - 1
				c = Fn6057(m, d)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, d)
				a = m.M
				b = m.StepsLeft
				if c == 0 {
				} else {
					l = k + 4
					g = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(g) < uint32(c) {
						n = g
					} else {
						n = c
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = g - n
					o = k + 632
					h = *(*int32)(unsafe.Add(a, uint32(o)))
					if uint32(h) < uint32(c) {
						p = h
					} else {
						p = c
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = h - p
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1868(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
g:
	x = m.G1
	if x == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
i:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn4376(m, c, 1204, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto i
	}
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn1451(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
	goto a
}
func Fn1869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn1903(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn1902(m, c, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1920(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, ac, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, A int32
	var ap, aq, B, f, ar, as, at, au, av, g, aw, ax, ay, az, c, C int32
	var o, p, aA, aB, aC, aD, aE, aF, aG, h, aH, aI, i, aJ, D, q int32
	var aK, E, F, aL, aM, G, H, I, J, K, L, j, k, l, aN, N int32
	var aO, O, aP, aQ, aR, P, Q, R, S, r, s, t, aS, T, aT, aU int32
	var aV, aW, u, v, w, x, aX, aY, aZ, a0, a1, a2, n, a3, a4, a5 int32
	var a6, a7, U, V, e, W, y, X, Y, z, Z, a8, a9, ba, bb, bc int32
	var aa, bd, be, bf, bg, bh int32
	ab = m.G1
	if ab == 2 {
		goto d
	}
	d = l0
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	A = 0
g:
	ap = m.G1
	if ap|d != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto e
j:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + aa
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = d
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + aa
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
	A = ao
	goto g
h:
	aq = m.G1
	B = 0
	if base.B2i32(aq == B)|base.B2i32(A == B) != 0 {
		goto k
	}
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
n:
	goto i
k:
	f = 0
	ar = m.G1
	if ar == 2 {
		goto o
	}
	c = d
	C = f
	o = f
	p = f
p:
	aA = m.G1
	if aA == 2 {
		goto q
	}
	h = f
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	i = C
t:
	aJ = m.G1
	if i != 0 {
		goto u
	}
	D = 1
v:
	q = 0
	aK = m.G1
	if base.B2i32(aK == q)|base.B2i32(h == q) != 0 {
		goto w
	}
	E = q
x:
	if E != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	j = i
	k = o
	l = p
B:
	aN = m.G1
	N = 0
	if k&base.B2i32(aN == N) == N {
		goto C
	}
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	r = j
	s = k
	t = l
F:
	aS = m.G1
	T = 0
	if s&base.B2i32(aS == T) == T {
		goto G
	}
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
c:
	a6 = m.G1
	if a6 == 1 {
		goto j
	}
	goto l
o:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = aw
	C = ax
	o = az
	p = ay
	goto p
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	goto c
q:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	h = aG
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 2
	aI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = base.B2i32(aI < 0)
	goto t
u:
	D = aJ
	goto v
w:
	E = D
	goto x
y:
	F = 1
	m.StepsLeft = b - 1
	Fn1922(m, c, F)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == F {
		u = i
		v = o
		w = p
		x = 0
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c+124))) = 2
	G = c + 48
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto J
	}
K:
	I = c + 32
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto L
	}
M:
	K = c + 84
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = K
	k = base.B2i32(L == 0)
	l = L
	goto B
J:
	m.StepsLeft = b - 1
	Fn1451(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn1451(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto M
C:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
Q:
	goto D
N:
	m.StepsLeft = b - 1
	Fn4682(m, l)
	a = m.M
	b = m.StepsLeft
	O = 1
	aP = m.G1
	if aP == O {
		u = j
		v = k
		w = l
		x = O
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto Q
E:
	P = c + 88
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto R
	}
S:
	R = c + 104
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = R
	s = base.B2i32(S == 0)
	t = S
	goto F
R:
	m.StepsLeft = b - 1
	Fn1451(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto S
G:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto T
	}
U:
	aV = m.G1
	if aV == 0 {
		goto V
	}
W:
	goto H
T:
	m.StepsLeft = b - 1
	Fn4682(m, t)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		u = r
		v = s
		w = t
		x = 2
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto c
m:
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
b:
	goto n
X:
	V = *(*int32)(unsafe.Add(a, uint32(U+552)))
	m.StepsLeft = b - 1
	e = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	W = V + 4
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(y) < uint32(e) {
		goto Y
	}
	X = e
Z:
	*(*int32)(unsafe.Add(a, uint32(W))) = y - X
	Y = V + 632
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(z) < uint32(e) {
		goto aa
	}
	Z = e
ab:
	*(*int32)(unsafe.Add(a, uint32(Y))) = z - Z
	goto b
Y:
	X = y
	goto Z
aa:
	Z = z
	goto ab
}
func Fn1942(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn1957(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 17860504
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	b = 16
	f = *(*int32)(unsafe.Add(a, uint32(e+b)))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = c
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	h = *(*int32)(unsafe.Add(a, uint32(g+b)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	return
}
func Fn1965(m *base.Module) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	return e
}
func Fn1994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, c, q, r, s, t, j, u, v, f, w, k, x, g, y int32
	var z, l, e, A, n, o, h, B, C, i int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, D, E, f, F, G, H, I, J, K, L, N int32
	var p, g, O, P, Q, R, S, h, T, U, V, i, q, r, W, X int32
	var Y, Z, aa, ab, ac, s, ad, d, ae, c, af, ag, ah, ai, aj, ak int32
	var t, al, am, j, an, u, ao, k, ap, e, l, n, aq, v, w, ar int32
	var as, at, au, av, aw, ax, o, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var x, aH, aI, aJ, aK, aL int32
	y = m.G1
	if y == 2 {
		goto c
	}
	f = l0
d:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto e
	}
	p = 0
f:
	if base.B2i32(F == 0)|base.B2i32(p == 0) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = E
	goto d
i:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + x
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + x
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto f
g:
	g = 0
	O = m.G1
	if O == 2 {
		goto j
	}
	i = f
	q = g
	r = g
k:
	W = m.G1
	if W == 2 {
		goto l
	}
	s = g
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	l = q
	n = r
o:
	aq = m.G1
	v = 0
	if base.B2i32(aq == v)|base.B2i32(s == v) != 0 {
		goto p
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	goto h
j:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = T
	q = U
	r = V
	goto k
q:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	goto a
l:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = ac
	goto m
n:
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = ae
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != 0 {
		goto s
	}
t:
	ah = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai&2147418113 == 1717960705 {
		goto u
	}
	t = c + 28
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(t) < uint32(al+am<<2) {
		c = t
		goto r
	}
	e = 0
b:
	l = e
	n = d
	goto o
v:
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if an&2 != 0 {
		e = j
		goto b
	}
	u = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u-4)))
	k = ao & -4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ap&2 == 0 {
		u = k
		goto w
	}
	e = k
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ag != 0 {
		goto v
	}
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	e = ak
	goto b
p:
	w = 0
	m.StepsLeft = b - 1
	Fn4951(m, n, l, w, i)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto q
	}
	goto a
	goto a
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		e = 17860512
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 17860512
		} else {
			d = c + 184
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn2051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		e = 17860516
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 17860516
		} else {
			d = c + 188
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn2053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		e = 17860520
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 17860520
		} else {
			d = c + 192
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, d int32
	var c int64
	e = 0
	f = 16
	g = l0 + f
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d+f))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	return l0
}
func Fn2058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, d, A, B, C, D, E, F, G, H int32
	var i, j, I, J, K, L, N, e, O, P, Q, c, f, k, R, S int32
	var T, U, V, W, X, l, Y, Z, g, aa, n, o, ab, ac, p, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, al, am, q, an, r, ao, ap, aq int32
	var ar, as, at, s, au, av, aw, ax, ay int32
	t = m.G1
	if t == 2 {
		goto b
	}
	d = l0
c:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(A == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
	r = d
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = z
	goto c
i:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + s
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + s
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto e
f:
	j = 0
	I = m.G1
	if I == 2 {
		goto j
	}
	c = 16876581
	f = 4
	k = j
k:
	R = m.G1
	if R == 2 {
		goto l
	}
	l = j
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
	g = k
o:
	aa = m.G1
	n = 0
	if base.B2i32(aa == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	p = c
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	an = m.G1
	if an == 1 {
		goto i
	}
	r = q
	goto g
j:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = O
	f = P
	k = Q
	goto k
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	q = 0
	goto a
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Z
	goto o
p:
	o = 0
	m.StepsLeft = b - 1
	ab = Fn4007(m, g, c, f, o)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto s
	}
	p = ab
	goto q
r:
	q = p
	goto a
h:
	m.StepsLeft = b
	return r
}
func Fn2059(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 16
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = *(*int32)(unsafe.Add(b, uint32(c+a)))
	return d
}
func Fn2082(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c+42))))
	if d != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2084(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, D, E, e, F, G, H, I int32
	var J int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + e
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn1958(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b
	return z
}
func Fn2089(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn2096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn2101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	return e
}
func Fn2153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6007(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn2163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, d, v, w, x, y, z, A, B, C int32
	var h, D, E, F, G, H, I, J, c, K, L, N, O, P, Q, R int32
	var e, S, i, T, U, f, V, g, W, X, j, k, Y, Z, aa, ab int32
	var ac, l, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar, as, at int32
	_ = W
	o = m.G1
	if o == 2 {
		goto c
	}
	d = l0
d:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto e
	}
	h = 0
f:
	if base.B2i32(v == 0)|base.B2i32(h == 0) != 0 {
		goto g
	}
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
j:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + n
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + n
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
	h = C
	goto f
g:
	D = m.G1
	if D == 2 {
		goto k
	}
	c = d
l:
	K = m.G1
	if K == 2 {
		goto m
	}
	e = 0
n:
	S = m.G1
	i = 0
	if base.B2i32(S == i)|base.B2i32(e == i) != 0 {
		goto o
	}
	f = c
p:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
a:
	ai = m.G1
	if ai == 1 {
		goto j
	}
	goto h
k:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	c = J
	goto l
b:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + l
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + l
	goto a
m:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto n
o:
	m.StepsLeft = b - 1
	T = Fn1043(m, c, 17212264)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		j = c
		k = 0
		goto b
	}
	f = T
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	W = Fn4380(m, f, g)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == g {
		j = f
		k = g
		goto b
	}
	goto a
i:
	m.StepsLeft = b
	return 0
}
func Fn2166(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn2168(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn1469(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn2169(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, f, g, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		d = l0 + 8
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e&2 != 0 {
			m.StepsLeft = b - 1
			Fn6053(m, c)
			a = m.M
			b = m.StepsLeft
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			f = h
		} else {
			f = e
		}
		if f&4 != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)))
			i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			j = *(*int32)(unsafe.Add(a, uint32(g-8)))
			if i != j {
				*(*int32)(unsafe.Add(a, _consts[29])) = 28
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, g-24)
				a = m.M
				b = m.StepsLeft
			}
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 8589934592
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2170(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		return 16
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c + 16
}
func Fn2243(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		base.MemoryCopy(m, c, d, b)
	} else {
	}
	return 0
}
func Fn2262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, k, l, g, h, n, e, i, o, j, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+116)))
	g = *(*int32)(unsafe.Add(a, uint32(l+f)))
	h = *(*int32)(unsafe.Add(a, uint32(g+148)))
	if h == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+104)))
	e = n
	i = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != o {
		goto c
	}
	d = 1
a:
	m.StepsLeft = b
	return d
c:
	j = i - 1
	if j != 0 {
		e = e + 4
		i = j
		goto b
	}
	d = c
	goto a
}
func Fn2270(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c+16)))
		m.StepsLeft = a - 1
		Fn1451(m, d)
		b = m.M
		a = m.StepsLeft
		e = *(*int32)(unsafe.Add(b, uint32(c+28)))
		m.StepsLeft = a - 1
		Fn1451(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1451(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2317(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn2368(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, d, e int32
	b = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(b)))
	switch int32(uint32(d)>>8)&127 - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 20, 41, 46, 47, 48, 49, 53, 56:
		goto b
	default:
	case 40:
		goto c
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
c:
	e = *(*int32)(unsafe.Add(c, uint32(b+24)))
	b = e
	goto a
}
func Fn2374(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i int32
	e = l0 + 8
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c+16)))
		m.StepsLeft = a - 1
		Fn1451(m, f)
		b = m.M
		a = m.StepsLeft
		g = *(*int32)(unsafe.Add(b, uint32(c+28)))
		m.StepsLeft = a - 1
		Fn1451(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1451(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(e))) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d+16)))
		m.StepsLeft = a - 1
		Fn1451(m, h)
		b = m.M
		a = m.StepsLeft
		i = *(*int32)(unsafe.Add(b, uint32(d+28)))
		m.StepsLeft = a - 1
		Fn1451(m, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1451(m, d)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, j, k, f, c, d, g, l, n, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		j = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if j != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[39])))
			f = k<<2 + 32
		} else {
			f = 32
		}
		c = int32(int64(f) + int64(int32(12)<<(uint(e)%32)))
	} else {
		c = 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		l = *(*int32)(unsafe.Add(a, uint32(d+16)))
		if l != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[39])))
			h = n<<2 + 32
		} else {
			h = 32
		}
		i = int32(int64(h)+int64(int32(12)<<(uint(g)%32))) + c
	} else {
		i = c
	}
	return i
}
func Fn2436(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[40])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn2448(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	a = *(*int32)(unsafe.Add(b, uint32(f+52)))
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto a
	}
	if a&3 != 0 {
		goto a
	}
	if c&31 == 5 {
		e = a
		goto b
	}
a:
	if c&8192 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(a+16)))
	d = g
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h
b:
	return e
c:
	d = a + 8
	goto d
}
func Fn2449(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	a = *(*int32)(unsafe.Add(b, uint32(f+52)))
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto a
	}
	if a&3 != 0 {
		goto a
	}
	if c&31 == 5 {
		e = a
		goto b
	}
a:
	if c&8192 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(a+16)))
	d = g
d:
	h = *(*int32)(unsafe.Add(b, uint32(d+4)))
	e = h
b:
	return e
c:
	d = a + 8
	goto d
}
func Fn2450(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b+56)))
	return c
}
func Fn2452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn2445(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&127007 != 114714 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 2816
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn2463(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, E, F, G, H, I, J, K, L, t, g, N, O, P, Q, R int32
	var h, S, T, U, V, k, l, u, v, W, X, Y, Z, aa, ab, ac int32
	var n, ad, ae, d, af, o, w, ag, i, e, b, p, ah, x, ai, aj int32
	var ak, y, al, z, q, r, am, an, A, ao, ap, B, C, D, aq, ar int32
	var as, at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var f int64
	_ = an
	s = 0
	E = m.G1
	F = m.G1
	if F == 2 {
		goto c
	}
	t = s
d:
	if base.B2i32(E == s)|base.B2i32(t == 0) != 0 {
		goto e
	}
f:
	m.StepsLeft = c
	return
g:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = L
	goto d
e:
	g = 0
	N = m.G1
	if N == 2 {
		goto h
	}
	k = 1528
	l = g
	u = g
	v = g
i:
	W = m.G1
	if W == 2 {
		goto j
	}
	n = g
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	i = k
	e = l
	b = u
	p = v
m:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(n == x) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	q = i
	r = e
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
a:
	az = m.G1
	if az == 1 {
		goto g
	}
	goto f
h:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = S
	l = T
	u = U
	v = V
	goto i
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	goto a
j:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto k
l:
	ae = m.G0
	d = ae + -64
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(af+552)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	w = o + 12
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	i = ag
	e = w
	b = d
	p = o
	goto m
n:
	m.StepsLeft = c - 1
	Fn1511(m, p)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		B = i
		C = e
		D = 0
		goto b
	}
	goto o
p:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	y = 16
	al = ak | y
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(al)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(i&y == 0))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	z = b + 4
	q = z
	r = z
	goto q
r:
	m.StepsLeft = c - 1
	an = Fn1161(m, 953, q, 954, r)
	a = m.M
	c = m.StepsLeft
	A = 1
	ao = m.G1
	if ao == A {
		B = q
		C = r
		D = A
		goto b
	}
	goto s
t:
	m.G0 = b - -64
	goto a
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&192543 != 180250 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 2816
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l1 == 0 {
	} else {
		if l1&3 != 0 {
		} else {
			if l1 == 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, _consts[0]))
				if f != 0 {
					g = *(*int32)(unsafe.Add(b, uint32(f+552)))
					m.StepsLeft = a - 1
					c = Fn6057(m, l1)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn6053(m, l1)
					b = m.M
					a = m.StepsLeft
					if c == 0 {
					} else {
						h = g + 4
						d = *(*int32)(unsafe.Add(b, uint32(h)))
						if uint32(d) < uint32(c) {
							i = d
						} else {
							i = c
						}
						*(*int32)(unsafe.Add(b, uint32(h))) = d - i
						j = g + 632
						e = *(*int32)(unsafe.Add(b, uint32(j)))
						if uint32(e) < uint32(c) {
							k = e
						} else {
							k = c
						}
						*(*int32)(unsafe.Add(b, uint32(j))) = e - k
					}
				} else {
					m.StepsLeft = a - 1
					Fn6053(m, l1)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn2505(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, i, x, y, z, A, B, C, D, E int32
	var j, F, G, H, I, J, k, K, L, e, f, N, O, P, Q, R int32
	var S, T, d, U, l, V, W, c, X, n, Y, Z, aa, ab, ac, ad int32
	var ae, g, h, af, ag, ah, ai, aj, ak, o, al, am, an, ao, ap, aq int32
	var ar, as, at, au, p, av, aw, ax, ay, az int32
	_ = aa
	q = m.G1
	if q == 2 {
		goto b
	}
	i = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	j = 0
e:
	if base.B2i32(x == 0)|base.B2i32(j == 0) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	m.StepsLeft = b
	return
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = w
	goto c
i:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + p
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = i
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + p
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
	j = E
	goto e
f:
	F = m.G1
	if F == 2 {
		goto j
	}
	e = i
	f = 16844081
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	d = 0
m:
	U = m.G1
	l = 0
	if base.B2i32(U == l)|base.B2i32(d == l) != 0 {
		goto n
	}
	c = f
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
s:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 1 {
		goto i
	}
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = K
	f = L
	goto k
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
	goto w
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto m
n:
	m.StepsLeft = b - 1
	V = Fn4031(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		g = f
		h = 0
		goto a
	}
	c = V
	goto o
p:
	m.StepsLeft = b - 1
	Fn1017(m, c, 16920861)
	a = m.M
	b = m.StepsLeft
	n = 1
	Y = m.G1
	if Y == n {
		g = c
		h = n
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	aa = Fn4080(m, c, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		g = c
		h = 2
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn1105(m, e, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		g = c
		h = 3
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn2514(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(d)
	return
}
func Fn2524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1+208)))
	return a
}
func Fn2525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+224)))
	return c
}
func Fn2539(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, o, p, i, g, q, r, j, k, d, s, t, l, e, u int32
	var v, n, f, w, x int32
	h = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c+16)))
		m.StepsLeft = b - 1
		Fn1451(m, o)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(c+28)))
		m.StepsLeft = b - 1
		Fn1451(m, p)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1451(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = l0 + 12
		g = *(*int32)(unsafe.Add(a, uint32(i)))
		q = *(*int32)(unsafe.Add(a, uint32(g+16)))
		m.StepsLeft = b - 1
		Fn1451(m, q)
		a = m.M
		b = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(g+28)))
		m.StepsLeft = b - 1
		Fn1451(m, r)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1451(m, g)
		a = m.M
		b = m.StepsLeft
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = j
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		k = l0 + 16
		d = *(*int32)(unsafe.Add(a, uint32(k)))
		if d != 0 {
			s = *(*int32)(unsafe.Add(a, uint32(d+16)))
			m.StepsLeft = b - 1
			Fn1451(m, s)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint32(d+28)))
			m.StepsLeft = b - 1
			Fn1451(m, t)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1451(m, d)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(k))) = 0
		} else {
		}
		l = l0 + 20
		e = *(*int32)(unsafe.Add(a, uint32(l)))
		if e != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(e+16)))
			m.StepsLeft = b - 1
			Fn1451(m, u)
			a = m.M
			b = m.StepsLeft
			v = *(*int32)(unsafe.Add(a, uint32(e+28)))
			m.StepsLeft = b - 1
			Fn1451(m, v)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1451(m, e)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
		} else {
		}
		n = l0 + 24
		f = *(*int32)(unsafe.Add(a, uint32(n)))
		if f == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(f+16)))
			m.StepsLeft = b - 1
			Fn1451(m, w)
			a = m.M
			b = m.StepsLeft
			x = *(*int32)(unsafe.Add(a, uint32(f+28)))
			m.StepsLeft = b - 1
			Fn1451(m, x)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1451(m, f)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(n))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn2541(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, g, p, q, h, r, s, e, z, A, t int32
	var i, B, C, u, v, j, D, E, w, x, f, F, G int32
	var y int64
	k = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[0]))
		if l != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(l+552)))
			m.StepsLeft = b - 1
			c = Fn6057(m, d)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, d)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
			} else {
				o = n + 4
				g = *(*int32)(unsafe.Add(a, uint32(o)))
				if uint32(g) < uint32(c) {
					p = g
				} else {
					p = c
				}
				*(*int32)(unsafe.Add(a, uint32(o))) = g - p
				q = n + 632
				h = *(*int32)(unsafe.Add(a, uint32(q)))
				if uint32(h) < uint32(c) {
					r = h
				} else {
					r = c
				}
				*(*int32)(unsafe.Add(a, uint32(q))) = h - r
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = y
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	s = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(e+16)))
		m.StepsLeft = b - 1
		Fn1451(m, z)
		a = m.M
		b = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(e+28)))
		m.StepsLeft = b - 1
		Fn1451(m, A)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1451(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = l0 + 24
		i = *(*int32)(unsafe.Add(a, uint32(t)))
		B = *(*int32)(unsafe.Add(a, uint32(i+16)))
		m.StepsLeft = b - 1
		Fn1451(m, B)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(i+28)))
		m.StepsLeft = b - 1
		Fn1451(m, C)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1451(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = 28
		v = l0 + u
		j = *(*int32)(unsafe.Add(a, uint32(v)))
		D = *(*int32)(unsafe.Add(a, uint32(j+16)))
		m.StepsLeft = b - 1
		Fn1451(m, D)
		a = m.M
		b = m.StepsLeft
		E = *(*int32)(unsafe.Add(a, uint32(j+u)))
		m.StepsLeft = b - 1
		Fn1451(m, E)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1451(m, j)
		a = m.M
		b = m.StepsLeft
		w = 0
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		x = l0 + 36
		f = *(*int32)(unsafe.Add(a, uint32(x)))
		if f == w {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(f+16)))
			m.StepsLeft = b - 1
			Fn1451(m, F)
			a = m.M
			b = m.StepsLeft
			G = *(*int32)(unsafe.Add(a, uint32(f+28)))
			m.StepsLeft = b - 1
			Fn1451(m, G)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1451(m, f)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(x))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn2543(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		return c & 31
	}
a:
	a = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(a) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a)%32))&1) != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[41])))
		return d
	}
	return l0&1 | 20
}
func Fn2544(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, o, D, E, F, G, H, I int32
	var J, K, p, q, g, L, N, O, P, Q, e, R, S, T, U, h int32
	var i, j, r, V, W, X, Y, Z, aa, ab, s, ac, ad, c, k, l int32
	var ae, t, n, af, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	_ = af
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	o = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(D == o)|base.B2i32(p == 0) != 0 {
		goto f
	}
	q = o
g:
	if q != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto c
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto e
f:
	q = C | d
	goto g
h:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	h = d
	i = 1588
	j = g
	r = g
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	s = g
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	k = i
	l = r
p:
	ae = m.G1
	t = 0
	if base.B2i32(ae == t)|base.B2i32(s == t) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto i
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R
	i = S
	j = T
	r = U
	goto l
t:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
	goto a
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto n
o:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	af = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn2546(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, c, A, B, C, D, E, F, G, H int32
	var o, g, I, J, K, L, N, e, O, P, Q, R, h, i, j, p int32
	var S, T, U, V, W, X, Y, q, Z, aa, d, k, l, ab, r, n int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, s, ax, ay, az, aA, aB int32
	_ = ac
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
d:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(A == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
a:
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
	c = z
	goto d
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + s
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + s
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto f
g:
	g = 0
	I = m.G1
	if I == 2 {
		goto k
	}
	h = c
	i = 1589
	j = g
	p = g
l:
	S = m.G1
	if S == 2 {
		goto m
	}
	q = g
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	k = i
	l = p
p:
	ab = m.G1
	r = 0
	if base.B2i32(ab == r)|base.B2i32(q == r) != 0 {
		goto q
	}
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G1
	if ao == 1 {
		goto j
	}
	goto h
k:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = O
	i = P
	j = Q
	p = R
	goto l
t:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	goto b
m:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	q = Y
	goto n
o:
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = d + 8
	l = d
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ac = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn1451(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn1451(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
	goto a
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l1)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn2548(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[39])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	return int32(int64(c)+int64(int32(12)<<(uint(b)%32))) + f<<4
}
func Fn2549(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, o, D, E, F, G, H, I int32
	var J, K, p, q, g, L, N, O, P, Q, e, R, S, T, U, h int32
	var i, j, r, V, W, X, Y, Z, aa, ab, s, ac, ad, c, k, l int32
	var ae, t, n, af, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	_ = af
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	o = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(D == o)|base.B2i32(p == 0) != 0 {
		goto f
	}
	q = o
g:
	if q != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto c
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto e
f:
	q = C | d
	goto g
h:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	h = d
	i = 1590
	j = g
	r = g
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	s = g
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	k = i
	l = r
p:
	ae = m.G1
	t = 0
	if base.B2i32(ae == t)|base.B2i32(s == t) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto i
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R
	i = S
	j = T
	r = U
	goto l
t:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
	goto a
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto n
o:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	af = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, d, f, c, i, j, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		d = b
	} else {
		if b&3 != 0 {
			d = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g&31 != 30 {
				d = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+8)))
				d = h
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = l1 + 4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		e = c
	} else {
		if c&3 != 0 {
			e = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			if i&31 != 30 {
				e = c
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(c+8)))
				e = j
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return 0
}
func Fn2566(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, n, g, h, i, j, k, l int32
	d = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
	} else {
		m.StepsLeft = b - 1
		Fn3942(m, e)
		a = m.M
		b = m.StepsLeft
		c = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		f = l0 + 12
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		m.StepsLeft = b - 1
		Fn3942(m, n)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
		*(*int32)(unsafe.Add(a, uint32(f))) = c
		g = l0 + 16
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if h != 0 {
			m.StepsLeft = b - 1
			Fn3942(m, h)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
		} else {
		}
		i = l0 + 20
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		if j != 0 {
			m.StepsLeft = b - 1
			Fn3942(m, j)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
		} else {
		}
		k = l0 + 24
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		if l == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn3942(m, l)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(k))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn2567(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, w, x, l, c, d, n, y, z, o, e, f, p, A, B int32
	var q, g, h, r, C, D, s, i, j, t, E, F, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		w = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if w != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[39])))
			l = x<<2 + 32
		} else {
			l = 32
		}
		c = int32(int64(l) + int64(int32(12)<<(uint(k)%32)))
	} else {
		c = 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		y = *(*int32)(unsafe.Add(a, uint32(d+16)))
		if y != 0 {
			z = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[39])))
			o = z<<2 + 32
		} else {
			o = 32
		}
		e = int32(int64(o)+int64(int32(12)<<(uint(n)%32))) + c
	} else {
		e = c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f != 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		A = *(*int32)(unsafe.Add(a, uint32(f+16)))
		if A != 0 {
			B = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[39])))
			q = B<<2 + 32
		} else {
			q = 32
		}
		g = int32(int64(q)+int64(int32(12)<<(uint(p)%32))) + e
	} else {
		g = e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if h != 0 {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		C = *(*int32)(unsafe.Add(a, uint32(h+16)))
		if C != 0 {
			D = *(*int32)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[39])))
			s = D<<2 + 32
		} else {
			s = 32
		}
		i = int32(int64(s)+int64(int32(12)<<(uint(r)%32))) + g
	} else {
		i = g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j != 0 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		E = *(*int32)(unsafe.Add(a, uint32(j+16)))
		if E != 0 {
			F = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[39])))
			u = F<<2 + 32
		} else {
			u = 32
		}
		v = int32(int64(u)+int64(int32(12)<<(uint(t)%32))) + i
	} else {
		v = i
	}
	return v
}
func Fn2573(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, s, t, j, c, d, k, u, v, l, e, f, n, w, x int32
	var o, g, h, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		s = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if s != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[39])))
			j = t<<2 + 32
		} else {
			j = 32
		}
		c = int32(int64(j) + int64(int32(12)<<(uint(i)%32)))
	} else {
		c = 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		u = *(*int32)(unsafe.Add(a, uint32(d+16)))
		if u != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[39])))
			l = v<<2 + 32
		} else {
			l = 32
		}
		e = int32(int64(l)+int64(int32(12)<<(uint(k)%32))) + c
	} else {
		e = c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if f != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		w = *(*int32)(unsafe.Add(a, uint32(f+16)))
		if w != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[39])))
			o = x<<2 + 32
		} else {
			o = 32
		}
		g = int32(int64(o)+int64(int32(12)<<(uint(n)%32))) + e
	} else {
		g = e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if h != 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		y = *(*int32)(unsafe.Add(a, uint32(h+16)))
		if y != 0 {
			z = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[39])))
			q = z<<2 + 32
		} else {
			q = 32
		}
		r = int32(int64(q)+int64(int32(12)<<(uint(p)%32))) + g
	} else {
		r = g
	}
	return r
}
func Fn2621(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, o, C, D, E, F, G, H, I, p int32
	var J, K, f, L, q, g, N, O, P, Q, R, d, S, T, U, V int32
	var h, i, j, r, W, X, Y, Z, aa, ab, ac, s, ad, ae, c, k int32
	var l, af, t, n, ag, ah, ai, aj, ak, al, am, an, ao, e, ap, aq int32
	var ar, as, at, au, av, aw, ax, u, ay, az, aA, aB, aC int32
	_ = ag
	v = m.G1
	if v == 2 {
		goto b
	}
	o = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	p = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	f = o
g:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(p == q) != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = B
	goto c
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + u
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = f
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + u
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
	p = I
	goto e
f:
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	f = K
	goto g
h:
	g = 0
	N = m.G1
	if N == 2 {
		goto k
	}
	h = f
	i = 1630
	j = g
	r = g
l:
	W = m.G1
	if W == 2 {
		goto m
	}
	s = g
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	k = i
	l = r
p:
	af = m.G1
	t = 0
	if base.B2i32(af == t)|base.B2i32(s == t) != 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto j
	}
	goto i
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = S
	i = T
	j = U
	r = V
	goto l
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	goto a
m:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = ac
	goto n
o:
	ae = m.G0
	c = ae - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ag = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn1469(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn2624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 << 8 & 32512
	return
}
func Fn2628(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	m.StepsLeft = a - 1
	Fn2629(m, l0)
	b = m.M
	a = m.StepsLeft
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn2630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&-32513 | l1<<8&32512
	return
}
func Fn2643(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l0&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 229376
	if k == 0 {
		b = g
		goto a
	}
	l = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = d
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l0 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 7
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn2654(m *base.Module, l0 float64, l1 float64) int32 {
	var a int32
	if base.F64_ne(l0, l0)|base.F64_ne(l1, l1) != 0 {
		return 2
	}
	if base.F64_eq(l0, l1) != 0 {
		return 1
	}
	if base.F64_gt(l0, l1) != 0 {
		return 3
	}
	if base.F64_lt(l0, l1) != 0 {
		a = -1
	} else {
		a = 2
	}
	return a
}
func Fn2659(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, e, b int32
	var g, h float64
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(l1)))
			if f&31 != 4 {
				b = a
			} else {
				d = 8
				g = *(*float64)(unsafe.Add(c, uint32(l0+d)))
				h = *(*float64)(unsafe.Add(c, uint32(l1+d)))
				if base.F64_eq(g, h) != 0 {
					e = 6
				} else {
					e = 0
				}
				b = e
			}
		}
	}
	return b
}
func Fn2661(m *base.Module, l0 int32) int32 {
	d := m.M
	var a float64
	var b, c int32
	a = *(*float64)(unsafe.Add(d, uint32(l0+8)))
	if base.F64_lt(a, float64(0)) != 0 {
		b = -1
	} else {
		b = 3
	}
	if base.F64_ne(base.F64_abs(a), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = 2
	} else {
		c = b
	}
	return c
}
func Fn2662(m *base.Module, l0 int32) int32 {
	c := m.M
	var b int64
	var a int32
	b = *(*int64)(unsafe.Add(c, uint32(l0+8)))
	if uint64(b&9223372036854775807) < 9218868437227405312 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2683(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l0&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&16384 == c {
		goto c
	}
	if d&229376 == 0 {
		goto d
	}
	e = l0 + 8
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l0 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn2714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, c, z, A, B, C, D, E, F, G int32
	var i, j, H, I, J, K, L, e, N, O, P, d, f, k, Q, R int32
	var S, T, U, V, W, l, X, Y, g, Z, n, aa, ab, o, ac, ad int32
	var ae, af, ag, ah, ai, h, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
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
	q = c
g:
	an = m.G1
	if an == 0 {
		goto h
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
	c = y
	goto c
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	j = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	d = 1
	f = c
	k = j
k:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	l = j
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = k
o:
	Z = m.G1
	n = 0
	if base.B2i32(Z == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	o = d
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = N
	f = O
	k = P
	goto k
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	g = Y
	goto o
p:
	m.StepsLeft = b - 1
	aa = Fn527(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	o = aa
	goto q
r:
	p = o
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn2716(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn2722(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var k, l, J, K, L, N, O, d, P, Q, R, S, e, g, h, n int32
	var T, U, V, W, X, Y, Z, o, aa, ab, i, ac, p, j, ad, ae int32
	var q, af, ag, ah, ai, aj, ak, al, f, am, an, ao, r, ap, s, aq int32
	var ar, as, at, au, av, t, aw, ax, ay, az, aA int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	k = 0
e:
	if base.B2i32(B == 0)|base.B2i32(k == 0) != 0 {
		goto f
	}
	s = c
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + t
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + t
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto e
f:
	l = 0
	J = m.G1
	if J == 2 {
		goto j
	}
	e = 1726
	g = c
	h = 3377
	n = l
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = l
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	i = n
o:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(o == p) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	s = r
	goto g
j:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	g = Q
	h = R
	n = S
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	r = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	i = ab
	goto o
p:
	j = 0
	m.StepsLeft = b - 1
	ad = Fn4446(m, e, g, j, h, j, i)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	q = ad
	goto q
r:
	r = q
	goto a
h:
	m.StepsLeft = b
	return s
}
func Fn2723(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, O, P, i, Q, R, S, T, U, V, W, X int32
	var r, j, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, d, e, s int32
	var t, u, ai, aj, ak, al, am, an, ao, n, ap, aq, v, k, l, f int32
	var ar, w, as, x, at, au, g, av, o, aw, ax, p, ay, az, y, q int32
	var aA, z, A, B, aB, C, D, E, aC, aD, aE, aF, aG, aH, h, aI int32
	var aJ, aK, F, aL, G, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV int32
	var aW int32
	I = m.G1
	if I == 2 {
		goto c
	}
	i = l0
d:
	Q = m.G1
	R = m.G1
	if R == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(Q == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
	G = i
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto d
j:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + H
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = i
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + H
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
	r = X
	goto f
g:
	j = 0
	Y = m.G1
	if Y == 2 {
		goto k
	}
	d = i
	e = 1
	s = j
	t = j
	u = j
l:
	ai = m.G1
	if ai == 2 {
		goto m
	}
	n = j
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	k = s
	l = t
	f = u
p:
	ar = m.G1
	if l != 0 {
		goto q
	}
	w = 1
r:
	if w != 0 {
		goto s
	}
	B = k
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aL = m.G1
	if aL == 1 {
		goto j
	}
	G = F
	goto h
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ad
	e = ah
	s = ae
	t = af
	u = ag
	goto l
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	F = 0
	goto a
m:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto n
o:
	aq = m.G0
	v = aq - 16
	m.G0 = v
	k = 6
	l = base.B2i32(d == e)
	f = v
	goto p
q:
	w = ar
	goto r
s:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(n == x) != 0 {
		goto v
	}
	g = k
w:
	av = m.G1
	if av != 0 {
		goto x
	}
	o = base.B2i32(g != 10)
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	y = g
C:
	q = y
D:
	aA = m.G1
	if aA != 0 {
		goto E
	}
	if q&-3 != 0 {
		goto F
	}
	z = 0
G:
	A = z
H:
	B = A
	goto t
v:
	m.StepsLeft = b - 1
	at = Fn4917(m, d, e)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = k
		D = l
		E = 0
		goto b
	}
	g = at
	goto w
x:
	o = l
	goto y
z:
	if o != 0 {
		q = g
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto A
B:
	p = 1
	m.StepsLeft = b - 1
	ay = Fn5050(m, d, 140, p, f)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == p {
		C = g
		D = o
		E = p
		goto b
	}
	y = ay
	goto C
E:
	A = q
	goto H
F:
	z = 6
	goto G
u:
	m.G0 = f + 16
	F = B
	goto a
i:
	m.StepsLeft = b
	return G
}
func Fn2761(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g float64
	var j, b, h, i, c int32
	e = *(*float64)(unsafe.Add(d, uint32(l0+8)))
	j = m.G0
	b = j - 16
	m.G0 = b
	f = float64(0)
	if base.F64_eq(e, f) != 0 {
		g = f
	} else {
		g = e
	}
	*(*float64)(unsafe.Add(d, uint32(b)+8)) = g
	h = 8
	m.StepsLeft = a - 1
	i = Fn3228(m, b+h, h)
	d = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	c = 1
	m.StepsLeft = a
	return (int32(uint32(i)>>(uint(c)%32))&1073741824|i&1073741823)<<(uint(c)%32) | c
}
func Fn2767(m *base.Module, l0 int32) int32 {
	c := m.M
	var a float64
	var b int32
	a = *(*float64)(unsafe.Add(c, uint32(l0+8)))
	if base.F64_ne(a, a) != 0 {
		b = 6
	} else {
		b = 0
	}
	return b
}
func Fn2779(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e int32
	if l1&1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c&16384 == 0 {
		goto c
	}
	if c&229376 == 0 {
		goto a
	}
	d = l1 + 8
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&1 != 0 {
		e = 0
		goto e
	}
a:
	e = 6
e:
	return e
b:
	if l1&2 != 0 {
		goto f
	}
	b = 6
g:
	return b
f:
	b = 0
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	d = g
	goto d
}
func Fn2785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l1&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&16384 == c {
		goto c
	}
	if d&229376 == 0 {
		goto d
	}
	e = l1 + 8
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l1 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn2789(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l1&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 229376
	if k == 0 {
		b = g
		goto a
	}
	l = l1 + 8
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = d
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l1 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 7
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn2793(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+8)))
	if base.F64_eq(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+8)))
	if base.F64_gt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2795(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+8)))
	if base.F64_lt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2796(m *base.Module, l0 int32) int32 {
	return l0<<2 + 8
}
func Fn2797(m *base.Module, l0 int32) int32 {
	a := m.M
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
		}
	}
	return l0
}
func Fn2802(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2803(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn2805(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, e, f, d int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	a = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a&3 == 0 {
		goto e
	}
a:
	f = *(*int32)(unsafe.Add(c, uint32(a)))
	if f&31 != 28 {
		m.StepsLeft = b
		return a
	}
f:
	d = *(*int32)(unsafe.Add(c, uint32(a+8)))
	if d != 0 {
		a = d
		goto d
	}
	goto c
e:
	e = *(*int32)(unsafe.Add(c, uint32(a)))
	if e&8223 == 8194 {
		goto f
	}
	goto a
	goto a
}
func Fn2806(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, c, g, h int32
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	b = l0 + 4
a:
	f = *(*int32)(unsafe.Add(d, uint32(b)))
	if f != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
b:
	switch l0 {
	case 0:
		b = 17863916
		goto a
	default:
	case 2:
		goto e
	case 6:
		goto f
	}
	if l0&1 != 0 {
		goto g
	}
	e = 17865128
h:
	b = e
	goto a
f:
	b = 17863912
	goto a
e:
	b = 17863908
	goto a
g:
	e = 17863836
	goto h
d:
	c = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(d, uint32(c)))
	if base.B2i32(c&3 == 0)&base.B2i32(g&8223 == 8194) != 0 {
		goto j
	}
	if g&31 != 28 {
		m.StepsLeft = a
		return c
	}
j:
	h = *(*int32)(unsafe.Add(d, uint32(c+8)))
	if h != 0 {
		c = h
		goto i
	}
	goto c
	goto c
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn2826(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&31 == 27 {
		goto a
	}
	b = 0
	if a&2048 == b {
		c = b
		goto b
	}
a:
	c = 6
b:
	return c
}
func Fn2827(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[44]))
	return a
}
func Fn2828(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[45]))
	return a
}
func Fn2829(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[46]))
	return a
}
func Fn2851(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var d, e, f, y, z, g, A, B, C, D, E, F, h, G, H, I int32
	var J, K int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(q == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + h
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + h
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto d
e:
	e = 0
	f = 1
	m.StepsLeft = b - 1
	y = Fn2852(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == f {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn2860(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn2861(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn2875(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, i, J, K, L, N, O, P, Q, R int32
	var q, j, S, T, U, V, W, k, X, Y, Z, c, l, n, aa, ab int32
	var ac, ad, ae, af, ag, o, ah, r, ai, aj, d, ak, e, al, am, f int32
	var g, an, h, s, t, ao, ap, u, aq, ar, v, w, x, y, as, at int32
	var au, av, aw, ax, p, ay, az, aA, z, aB, A, aC, aD, aE, aF, aG int32
	var aH, B, aI, aJ, aK, aL, aM int32
	_ = ap
	C = m.G1
	if C == 2 {
		goto e
	}
	i = l0
f:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto g
	}
	q = 0
h:
	if base.B2i32(J == 0)|base.B2i32(q == 0) != 0 {
		goto i
	}
	A = i
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto f
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + B
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + B
	m.StepsLeft = b
	return 0
g:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = R
	goto h
i:
	j = 0
	S = m.G1
	if S == 2 {
		goto m
	}
	c = i
	l = j
	n = j
n:
	aa = m.G1
	if aa == 2 {
		goto o
	}
	o = j
p:
	ah = m.G1
	r = 0
	if base.B2i32(ah == r)|base.B2i32(o == r) != 0 {
		goto q
	}
	d = l
r:
	ak = m.G1
	if ak != 0 {
		goto s
	}
	e = base.B2i32(c == 0)
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	s = c
	t = e
v:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
a:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	A = z
	goto j
m:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = X
	l = Z
	n = Y
	goto n
d:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	z = 0
	goto c
o:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	o = ag
	goto p
q:
	m.StepsLeft = b - 1
	ai = Fn498(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = c
		w = l
		x = n
		y = 0
		goto d
	}
	d = ai
	goto r
s:
	e = n
	goto t
u:
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 2 {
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
	an = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if d == an {
		goto a
	}
	h = g
b:
	s = f
	t = h
	goto v
w:
	m.StepsLeft = b - 1
	ap = Fn458(m, d)
	a = m.M
	b = m.StepsLeft
	u = 1
	aq = m.G1
	if aq == u {
		v = s
		w = d
		x = t
		y = u
		goto d
	}
	goto a
x:
	z = d
	goto c
k:
	m.StepsLeft = b
	return A
}
func Fn2885(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, x, d, y, z, A, B, C, D, E, F int32
	var g, e, G, H, I, J, K, h, L, N, c, i, O, P, Q, R int32
	var S, T, U, j, V, W, f, X, k, Y, Z, l, aa, ab, ac, ad int32
	var ae, af, ag, n, ah, ai, aj, o, ak, p, al, am, an, ao, ap, aq int32
	var q, ar, as, at, au, av int32
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
c:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(y == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
	p = d
g:
	al = m.G1
	if al == 0 {
		goto h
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
	d = x
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + q
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + q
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
	g = F
	goto e
f:
	e = 0
	G = m.G1
	if G == 2 {
		goto j
	}
	c = e
	i = e
k:
	O = m.G1
	if O == 2 {
		goto l
	}
	j = e
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	f = i
o:
	X = m.G1
	k = 0
	if base.B2i32(X == k)|base.B2i32(j == k) != 0 {
		goto p
	}
	l = c
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	p = o
	goto g
j:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = L
	i = N
	goto k
s:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 8
	o = 0
	goto a
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto m
n:
	W = *(*int32)(unsafe.Add(a, _consts[47]))
	f = W
	goto o
p:
	m.StepsLeft = b - 1
	Y = Fn169(m, f, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	l = Y
	goto q
r:
	o = l
	goto a
h:
	m.StepsLeft = b
	return p
}
func Fn2886(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var h, e, H, I, J, K, L, i, N, O, j, k, P, Q, R, S int32
	var T, U, V, l, W, X, Y, c, f, Z, n, aa, ab, g, ac, ad int32
	var ae, af, ag, ah, ai, o, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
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
	h = 0
e:
	if base.B2i32(z == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
	q = d
g:
	an = m.G1
	if an == 0 {
		goto h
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
	d = y
	goto c
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	h = G
	goto e
f:
	e = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	j = e
	k = e
k:
	P = m.G1
	if P == 2 {
		goto l
	}
	l = e
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	c = j
	f = k
o:
	Z = m.G1
	n = 0
	if base.B2i32(Z == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	g = c
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = N
	k = O
	goto k
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 8
	p = 0
	goto a
l:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	c = Y
	f = X
	goto o
p:
	m.StepsLeft = b - 1
	aa = Fn1440(m, c, f, 8, 48)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	g = aa
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 2
	p = g
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn2887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var i, j, H, I, J, K, L, e, N, O, P, c, f, k, Q, R int32
	var S, T, U, V, W, l, X, Y, g, Z, n, aa, ab, o, ac, ad int32
	var ae, af, ag, ah, ai, h, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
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
	q = d
g:
	an = m.G1
	if an == 0 {
		goto h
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
	d = y
	goto c
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	j = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	c = 16824280
	f = 3
	k = j
k:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	l = j
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = k
o:
	Z = m.G1
	n = 0
	if base.B2i32(Z == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	o = c
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = N
	f = O
	k = P
	goto k
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Y
	goto o
p:
	m.StepsLeft = b - 1
	aa = Fn4007(m, g, c, f, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	o = aa
	goto q
r:
	p = o
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn2889(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn2907(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			if c&31 != 2 {
				b = a
			} else {
				b = c << 18 >> 31 & 6
			}
		}
	}
	return b
}
func Fn2910(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn2911(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn2914(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4119(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn2915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, f, c, g, h int32
	if l1 == 0 {
		goto b
	}
	if l1&3 != 0 {
		goto b
	}
	b = l1 + 4
a:
	f = *(*int32)(unsafe.Add(d, uint32(b)))
	if f != 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return 0
b:
	switch l1 {
	case 0:
		b = 17863916
		goto a
	default:
	case 2:
		goto e
	case 6:
		goto f
	}
	if l1&1 != 0 {
		goto g
	}
	e = 17865128
h:
	b = e
	goto a
f:
	b = 17863912
	goto a
e:
	b = 17863908
	goto a
g:
	e = 17863836
	goto h
d:
	c = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(d, uint32(c)))
	if base.B2i32(c&3 == 0)&base.B2i32(g&8223 == 8194) != 0 {
		goto j
	}
	if g&31 != 28 {
		m.StepsLeft = a
		return c
	}
j:
	h = *(*int32)(unsafe.Add(d, uint32(c+8)))
	if h != 0 {
		c = h
		goto i
	}
	goto c
	goto c
}
func Fn2917(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l1)))
	if a&31 == 27 {
		goto a
	}
	b = 0
	if a&2048 == b {
		c = b
		goto b
	}
a:
	c = 6
b:
	return c
}
func Fn2935(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, c, f, g, h int32
	d = 0
	if l0 == d {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i&31 != 12 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(j-1) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 17120188 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if f != 0 {
		c = f
		goto b
	}
a:
	g = 0
d:
	if g != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a
	return h
c:
	g = 1
	goto d
e:
	h = 6
	goto f
}
func Fn2936(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 16
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c+a))))
	return d << 30 >> 31 & 6
}
func Fn2938(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn2960(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, c, f, g, h int32
	d = 0
	if l0 == d {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i&31 != 12 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(j-1) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 17120260 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if f != 0 {
		c = f
		goto b
	}
a:
	g = 0
d:
	if g != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a
	return h
c:
	g = 1
	goto d
e:
	h = 6
	goto f
}
func Fn2989(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, D, E, d, F, G, H, I, J, K, L, N int32
	var o, i, O, P, Q, R, S, e, T, U, V, W, f, c, p, q int32
	var X, Y, Z, aa, ab, ac, ad, j, ae, af, ag, k, l, ah, r, ai int32
	var aj, g, ak, al, am, s, an, t, ao, u, v, ap, aq, ar, as, at int32
	var au, h, av, aw, ax, n, ay, w, az, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH, aI, aJ int32
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
d:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(F == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
	w = d
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	goto d
j:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + x
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + x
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
	o = N
	goto f
g:
	i = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	f = d
	c = 16834982
	p = i
	q = i
l:
	X = m.G1
	if X == 2 {
		goto m
	}
	j = i
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	k = p
	l = q
p:
	ah = m.G1
	r = 0
	if base.B2i32(ah == r)|base.B2i32(j == r) != 0 {
		goto q
	}
	g = c
r:
	ak = m.G1
	if ak|g == 0 {
		goto s
	}
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	t = f
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G1
	if ay == 1 {
		goto j
	}
	w = n
	goto h
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = T
	c = W
	p = U
	q = V
	goto l
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	n = 0
	goto a
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto n
o:
	m.StepsLeft = b - 1
	af = Fn6046(m, c)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, _consts[49]))
	k = ag
	l = af
	goto p
q:
	m.StepsLeft = b - 1
	ai = Fn4361(m, c, l, k)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = c
		v = 0
		goto b
	}
	g = ai
	goto r
s:
	n = 2
	goto a
t:
	m.StepsLeft = b - 1
	am = Fn4807(m, f, g, 2)
	a = m.M
	b = m.StepsLeft
	s = 1
	an = m.G1
	if an == s {
		u = g
		v = s
		goto b
	}
	t = am
	goto u
v:
	n = t
	goto a
i:
	m.StepsLeft = b
	return w
}
func Fn2990(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, D, E, d, F, G, H, I, J, K, L, N int32
	var o, i, O, P, Q, R, S, e, T, U, V, W, f, c, p, q int32
	var X, Y, Z, aa, ab, ac, ad, j, ae, af, ag, k, l, ah, r, ai int32
	var aj, g, ak, al, am, s, an, t, ao, u, v, ap, aq, ar, as, at int32
	var au, h, av, aw, ax, n, ay, w, az, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH, aI, aJ int32
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
d:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(F == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
	w = d
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	goto d
j:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + x
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + x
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
	o = N
	goto f
g:
	i = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	f = d
	c = 16816417
	p = i
	q = i
l:
	X = m.G1
	if X == 2 {
		goto m
	}
	j = i
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	k = p
	l = q
p:
	ah = m.G1
	r = 0
	if base.B2i32(ah == r)|base.B2i32(j == r) != 0 {
		goto q
	}
	g = c
r:
	ak = m.G1
	if ak|g == 0 {
		goto s
	}
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	t = f
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ay = m.G1
	if ay == 1 {
		goto j
	}
	w = n
	goto h
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = T
	c = W
	p = U
	q = V
	goto l
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	n = 0
	goto a
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto n
o:
	m.StepsLeft = b - 1
	af = Fn6046(m, c)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, _consts[49]))
	k = ag
	l = af
	goto p
q:
	m.StepsLeft = b - 1
	ai = Fn4361(m, c, l, k)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = c
		v = 0
		goto b
	}
	g = ai
	goto r
s:
	n = 2
	goto a
t:
	m.StepsLeft = b - 1
	am = Fn4807(m, f, g, 2)
	a = m.M
	b = m.StepsLeft
	s = 1
	an = m.G1
	if an == s {
		u = g
		v = s
		goto b
	}
	t = am
	goto u
v:
	n = t
	goto a
i:
	m.StepsLeft = b
	return w
}
func Fn3029(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, e, f, g int32
	d = l0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = *(*int32)(unsafe.Add(b, uint32(d+16)))
		e = *(*int32)(unsafe.Add(b, uint32(c+12)))
		if e != 3 {
			break
		}
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		d = g
		continue
		break
	}
	if e == 2 {
		m.StepsLeft = a
		return 10
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return f
}
func Fn3035(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if b == l0+24 {
		a = 36
	} else {
		a = 20
	}
	return a
}
func Fn3039(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, aa, ab, l, ac, ad, ae, af, ag, ah, ai, aj int32
	var C, w, ak, al, am, an, ao, n, ap, aq, ar, as, e, c, d, D int32
	var at, au, av, aw, ax, ay, az, f, aA, E, F, g, aB, x, h, aC int32
	var G, H, aD, aE, i, aF, aG, j, k, aH, I, aI, J, aJ, o, aK int32
	var p, aL, K, aM, aN, y, aO, L, N, z, O, aP, P, Q, R, S int32
	var aQ, aR, A, aS, aT, aU, q, r, s, t, u, aV, aW, aX, aY, aZ int32
	var a0, v, a1, a2, a3, B, a4, T, a5, a6, a7, a8, a9, ba, U, bb int32
	var bc, bd, be, bf int32
	V = m.G1
	if V == 2 {
		goto d
	}
	l = l0
e:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto f
	}
	C = 0
g:
	if base.B2i32(ac == 0)|base.B2i32(C == 0) != 0 {
		goto h
	}
	T = l
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + U
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = l
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + U
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	C = aj
	goto g
h:
	w = 0
	ak = m.G1
	if ak == 2 {
		goto l
	}
	e = l
	c = 12
	d = 17120428
	D = w
m:
	at = m.G1
	if at == 2 {
		goto n
	}
	f = w
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	F = w
	g = D
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	h = g
s:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(f == G) != 0 {
		goto t
	}
	i = d
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	j = i
	k = h
c:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	o = j
x:
	aK = m.G1
	if aK != 0 {
		goto y
	}
	p = o + 16
z:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	y = c
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
D:
	L = p
	N = y
	z = o
	O = k
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	P = L
	Q = N
	R = z
	S = O
G:
	aQ = m.G1
	if aQ == 0 {
		goto H
	}
	A = P
I:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 3) != 0 {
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
b:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	T = B
	goto i
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = ap
	c = aq
	d = ar
	D = as
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	B = 0
	goto b
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	f = az
	goto o
p:
	E = *(*int32)(unsafe.Add(a, uint32(d+32)))
	F = base.B2i32(E&2 == 0)
	g = E
	goto q
r:
	if F != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		P = e
		Q = c
		R = d
		S = g
		goto G
	}
	x = c + 16
	if 320 < uint32(x) {
		j = d
		k = x
		goto c
	}
	h = x
	goto s
t:
	H = 0
	m.StepsLeft = b - 1
	aD = Fn1446(m, e, 2, H, d, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = e
		r = c
		s = d
		t = h
		u = H
		goto a
	}
	i = aD
	goto u
v:
	aG = base.B2i32(c == 0)
	if c == 0 {
		L = aG
		N = c
		z = i
		O = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	B = i
	goto b
w:
	I = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, I, I, j, 20)
	a = m.M
	b = m.StepsLeft
	J = 1
	aJ = m.G1
	if aJ == J {
		q = e
		r = c
		s = j
		t = k
		u = J
		goto a
	}
	o = aI
	goto x
y:
	p = e
	goto z
A:
	K = 1
	m.StepsLeft = b - 1
	aM = Fn1441(m, K, c)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == K {
		q = p
		r = c
		s = o
		t = k
		u = 2
		goto a
	}
	y = aM
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	goto D
F:
	B = z
	goto b
H:
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	A = aR
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		q = A
		r = Q
		s = R
		t = S
		u = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b
	return T
}
func Fn3040(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 2
	return
}
func Fn3042(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 58
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = -1
	return 0
}
func Fn3046(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	return
}
func Fn3055(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, g, n, o, h, b, i, c, p, j, q, r, e, f, s, t int32
	var w, k, x, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto c
	}
	o = 1
	h = l + o
	b = l1
	i = g - o
	c = n
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		e = b
		f = c
		goto a
	}
	if p == 0 {
		e = b
		f = c
		goto a
	}
	if i == 0 {
		e = b
		f = c
		goto a
	}
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		c = r
		goto d
	}
	e = q
	f = 0
a:
	s = e
	t = f
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = t - w
f:
	if k != 0 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if x != 0 {
		goto h
	}
	u = 0
i:
	v = u
j:
	m.StepsLeft = d
	return v
b:
	k = 0
	goto f
c:
	s = l1
	t = 0
	goto e
g:
	v = k
	goto j
h:
	u = -1
	goto i
}
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn3066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn3073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+36)))
	return d
}
func Fn3082(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+36)))
	return d
}
func Fn3110(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, b, f, a, d, g, h int32
	e = *(*int32)(unsafe.Add(c, _consts[51]))
	if e < 0 {
		goto b
	}
	g = e
c:
	h = 1
	return g<<(uint(h)%32) | h
b:
	b = int32(*(*int16)(unsafe.Add(c, _consts[52])))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, _consts[29])) = 28
	a = -1
a:
	if a < 0 {
		goto e
	}
	d = a
f:
	*(*int32)(unsafe.Add(c, _consts[51])) = d
	g = d
	goto c
d:
	if -2 < b {
		goto g
	}
	switch b&255 - 1 {
	case 0:
		f = 200809
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 5, 6:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
g:
	f = b
h:
	a = f
	goto a
l:
	a = 0
	goto a
k:
	a = 1
	goto a
m:
	a = 2147483647
	goto a
j:
	a = 65536
	goto a
i:
	a = 131072
	goto a
e:
	d = 65536
	goto f
}
func Fn3115(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, A, B, C, l, c, D, E, F, G, H int32
	var f, I, J, K, n, o, p, L, N, O, P, Q, R, S, g, T int32
	var U, q, V, W, d, e, h, X, r, Y, Z, i, aa, ab, s, ac int32
	var ad, t, u, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	k = 0
	v = m.G1
	w = m.G1
	if w == 2 {
		goto b
	}
	l = k
c:
	if base.B2i32(v == k)|base.B2i32(l == 0) != 0 {
		goto d
	}
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	m.StepsLeft = b
	return 0
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto c
d:
	c = 0
	D = m.G1
	if D == 2 {
		goto h
	}
	n = c
	o = c
	p = c
i:
	L = m.G1
	if L == 2 {
		goto j
	}
	g = c
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	d = n
	e = o
	h = p
m:
	X = m.G1
	r = 0
	if base.B2i32(X == r)|base.B2i32(g == r) != 0 {
		goto n
	}
	i = d
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
u:
	an = m.G1
	if an == 1 {
		goto g
	}
	goto e
h:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = I
	o = J
	p = K
	goto i
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	goto u
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
	goto k
l:
	U = m.G0
	q = U - 16
	m.G0 = q
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	W = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn4332(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		t = d
		u = 0
		goto a
	}
	i = Y
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto q
r:
	m.StepsLeft = b - 1
	Fn1016(m, h, 16841908, e)
	a = m.M
	b = m.StepsLeft
	s = 1
	ac = m.G1
	if ac == s {
		t = i
		u = s
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, g, S, T, q, r, U, s, t, V int32
	var W, X, Y, Z, u, aa, ab, c, h, ac, ad, ae, af, ag, ah, ai int32
	var i, aj, v, ak, al, j, am, w, an, ao, x, y, ap, aq, ar, as int32
	var at, au, z, av, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, k int32
	var aG, aH, aI, A, B, C, aJ, aK, aL, aM, aN, aO, aP, l, aQ, aR int32
	var D, aS, aT, e, f, n, aU, E, aV, aW, o, aX, aY, F, aZ, a0 int32
	var G, H, a1, a2, a3, a4, a5, a6, p, a7, a8, a9, I, ba, bb, J int32
	var bc, bd, be, bf, bg int32
	K = m.G1
	if K == 2 {
		goto d
	}
	g = 0
e:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto f
	}
	q = 0
g:
	if q != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		goto j
	}
k:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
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
	g = R
	goto e
f:
	q = l0
	goto g
h:
	r = S
	goto i
j:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(g == s) != 0 {
		goto o
	}
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	goto k
o:
	t = 0
	V = m.G1
	if V == 2 {
		goto r
	}
	c = 63
	h = t
s:
	ac = m.G1
	if ac == 2 {
		goto t
	}
	i = t
u:
	aj = m.G1
	v = 0
	if base.B2i32(aj == v)|base.B2i32(i == v) != 0 {
		goto v
	}
	j = c
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	ao = m.G1
	if ao == 0 {
		goto z
	}
A:
	ay = m.G1
	if ay == 1 {
		J = 0
		goto a
	}
	goto p
r:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aa
	h = ab
	goto s
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = y
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 8
	goto A
t:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ai
	goto u
v:
	m.StepsLeft = b - 1
	ak = Fn1108(m, c, h)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		x = c
		y = 0
		goto b
	}
	j = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn1138(m, j)
	a = m.M
	b = m.StepsLeft
	w = 1
	an = m.G1
	if an == w {
		x = j
		y = w
		goto b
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
l:
	d = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	A = d
	B = d
	C = d
C:
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	l = d
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	e = A
	f = B
	n = C
G:
	aU = m.G1
	E = 0
	if base.B2i32(aU == E)|base.B2i32(l == E) != 0 {
		goto H
	}
	o = e
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
K:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
O:
	I = 1
	ba = m.G1
	if ba == I {
		J = I
		goto a
	}
	goto m
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = aG
	B = aH
	C = aI
	goto C
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	goto O
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto E
F:
	aR = m.G0
	D = aR - 16
	m.G0 = D
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	aT = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	e = aT
	f = D
	n = aS
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn4332(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		G = e
		H = 0
		goto c
	}
	o = aV
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16841908, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	aZ = m.G1
	if aZ == F {
		G = o
		H = F
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3121(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn3131(m *base.Module) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	b = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	return base.B2i32(d == f)
}
func Fn3132(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	return a
}
func Fn3144(m *base.Module) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		e = 17860516
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 17860516
		} else {
			d = c + 188
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn3145(m *base.Module) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		e = 17860520
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 17860520
		} else {
			d = c + 192
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn3150(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 256
	return 0
}
func Fn3152(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&256 != 0 {
		b = 1
		goto a
	}
	if l0 == 0 {
		goto c
	}
	if l0&3 != 0 {
		goto c
	}
	e = a & 31
	if base.B2i32(e != 28)&base.B2i32(a&30 != 2) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = a | 256
	return 1
a:
	return b
b:
	b = 0
	goto a
d:
	d = 2
	if a&2048 == 0 {
		b = d
		goto a
	}
	if e != 12 {
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	if 2 < uint32(f-1) {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g+33))))
	if h&1 == 0 {
		b = d
		goto a
	}
	goto b
c:
	if a&2048 != 0 {
		goto b
	}
	b = 2
	goto a
}
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 10
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 2
}
func Fn3170(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, _consts[33]))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn3171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b+156)))
	return c
}
func Fn3183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b+152)))
	return c
}
func Fn3186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, f, b, i, g, j, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = d + 28
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != 0 {
		c = 6
	} else {
		f = 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
		b = 0
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d+96))))
		if i&f == b {
			c = b
		} else {
			g = d + 100
			j = *(*int32)(unsafe.Add(a, uint32(g)))
			if j != 0 {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(g))) = 4
				c = b
			}
		}
	}
	return c
}
func Fn3195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = f
	} else {
		d = b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if d == h {
		e = 6
	} else {
		e = b
	}
	return e
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn1469(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn3203(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return (b+c)<<4 + 208
}
func Fn3209(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0+96))) = a
	return a
}
func Fn3210(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+96))))
	if c&7 == 0 {
	} else {
		b = l0 + 100
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if d != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 5
		}
	}
	return
}
func Fn3214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, j, B, k, l, d, n, o, C, D, E, c, F, e, G, H int32
	var p, q, r, f, g, s, t, u, v, I, w, x, J, y, K, L int32
	var h, z, N, O, P, i int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn6053(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	j = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+29))))
	if B != 0 {
		goto a
	}
	k = l0 - -64
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l <= 0 {
		goto a
	}
	d = l
	n = j
	o = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = base.I32_rem_s(c+D, C)
	e = E + F<<4
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 7 {
		goto g
	}
h:
	p = c + 1
	if p < d {
		c = p
		goto f
	}
	if o != 0 {
		g = d
		goto b
	}
a:
	goto d
i:
	if g <= 0 {
		goto a
	}
	s = l0 + 60
	t = l0 - -64
	u = l0 + 72
	v = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	J = base.I32_rem_s(w, x)
	y = I + J<<4
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if K != 5 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if L == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 5
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	i = P
l:
	if 0 < i {
		v = i
		goto j
	}
	goto a
b:
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	q = 1
	r = c + q
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if r < f {
		d = f
		n = r
		o = q
		goto e
	}
	g = f
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if H == l2+4 {
		goto m
	}
	goto h
k:
	h = 1
	z = v - h
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	N = base.I32_rem_s(w+h, x)
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O + h
	i = z
	goto l
}
func Fn3215(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[39])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<1 + 24
}
func Fn3227(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[34]))
	return a + l0
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var x, d, y, c, h, i, j, e, k, l, n, o, p, q, r, s int32
	var z, A, B, C, D, t, f, E, F, u, R, S, G, H, T, v int32
	var I, J, K, g, L, w, U, N, O, V, P, Q int32
	x = 4
	d = l0 + x
	y = 19650218
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	h = x
	j = y
	k = l0 + 20
	n = 1
	c = h
	i = j
	e = k
	l = n
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		o = 30
		p = 1812433253
		q = c + (int32(uint32(i)>>(uint(o)%32))^i)*p - 3
		*(*int32)(unsafe.Add(a, uint32(e-12))) = q
		r = c + (int32(uint32(q)>>(uint(o)%32))^q)*p - 2
		*(*int32)(unsafe.Add(a, uint32(e-8))) = r
		s = c + (int32(uint32(r)>>(uint(o)%32))^r)*p - 1
		*(*int32)(unsafe.Add(a, uint32(e-4))) = s
		if base.B2i32(c == 624) == 0 {
			z = (int32(uint32(s)>>30) ^ s) * 1812433253
			*(*int32)(unsafe.Add(a, uint32(e))) = c + z
			A = 4
			h = c + A
			j = z + (l + 3)
			k = e + 16
			n = l + A
			c = h
			i = j
			e = k
			l = n
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2504))) = 1
	B = l0 + 2500
	*(*int32)(unsafe.Add(a, uint32(B))) = B
	C = 624
	if l2 <= C {
		D = C
	} else {
		D = l2
	}
	t = 1
	f = 0
	E = D
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		F = 2
		u = d + t<<(uint(F)%32)
		R = *(*int32)(unsafe.Add(a, uint32(l1+f<<(uint(F)%32))))
		S = *(*int32)(unsafe.Add(a, uint32(u)))
		G = *(*int32)(unsafe.Add(a, uint32(u-4)))
		*(*int32)(unsafe.Add(a, uint32(u))) = R + f + (S ^ (int32(uint32(G)>>30)^G)*1664525)
		H = t + 1
		if 624 <= H {
			T = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = T
			v = 1
		} else {
			v = H
		}
		I = f + 1
		if I < l2 {
			J = I
		} else {
			J = 0
		}
		K = E - 1
		if K != 0 {
			t = v
			f = J
			E = K
			continue
		}
		break
		break
	}
	g = v
	L = -623
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		w = d + g<<2
		U = *(*int32)(unsafe.Add(a, uint32(w)))
		N = *(*int32)(unsafe.Add(a, uint32(w-4)))
		*(*int32)(unsafe.Add(a, uint32(w))) = U ^ (int32(uint32(N)>>30)^N)*1566083941 - g
		O = g + 1
		if 624 <= O {
			V = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			P = 1
		} else {
			P = O
		}
		Q = L + 1
		if Q != 0 {
			g = P
			L = Q
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	m.StepsLeft = b
	return
}
func Fn3257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, q, j, L, r, N, O, f, s, c, P, t, g, u, v, k int32
	var d, Q, w, x, y, l, h, z, A, B, R, i, n, C, S, D int32
	var E, T, F, o, G, p, H, I, J, K int32
	e = l0 + 4
	q = 0
	j = l0 + 2504
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if q < r {
		N = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
		p = N
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 624
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		f = q
		s = O
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = e + f
			P = *(*int32)(unsafe.Add(a, uint32(c+1588)))
			t = c + 4
			g = *(*int32)(unsafe.Add(a, uint32(t)))
			u = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = P ^ (0-g&u)&-1727483681 ^ int32(uint32(g&2147483646|s&-2147483648)>>(uint(u)%32))
			if f == 904 {
				break
			}
			T = *(*int32)(unsafe.Add(a, uint32(c+1592)))
			F = 8
			o = *(*int32)(unsafe.Add(a, uint32(c+F)))
			G = 1
			*(*int32)(unsafe.Add(a, uint32(t))) = T ^ (0-o&G)&-1727483681 ^ int32(uint32(o&2147483646|g&-2147483648)>>(uint(G)%32))
			f = f + F
			s = o
			continue
			break
		}
		v = g
		k = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = c + k
			Q = *(*int32)(unsafe.Add(a, uint32(d-904)))
			w = 0
			x = 8
			y = d + x
			l = *(*int32)(unsafe.Add(a, uint32(y)))
			h = 1
			z = -1727483681
			A = 2147483646
			B = -2147483648
			*(*int32)(unsafe.Add(a, uint32(d+4))) = Q ^ (w-l&h)&z ^ int32(uint32(l&A|v&B)>>(uint(h)%32))
			R = *(*int32)(unsafe.Add(a, uint32(d-900)))
			i = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(y))) = R ^ (w-i&h)&z ^ int32(uint32(i&A|l&B)>>(uint(h)%32))
			n = k + x
			if n != 1584 {
				v = i
				k = n
				continue
			}
			break
			break
		}
		C = c + n
		S = *(*int32)(unsafe.Add(a, uint32(C-904)))
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(C+4))) = S ^ (0-D&E)&-1727483681 ^ int32(uint32(D&2147483646|i&-2147483648)>>(uint(E)%32))
		p = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2500))) = p + 4
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(uint32(H)>>11) ^ H
	J = I<<7&-1658038656 ^ I
	K = J<<15&-272236544 ^ J
	m.StepsLeft = b
	return int32(uint32(K)>>18) ^ K
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var g, t, I, J, u, aC, K, aD, aE, h, L, c, aF, N, i, O int32
	var P, v, e, aG, Q, R, S, w, j, T, U, V, aH, k, x, W int32
	var aI, X, Y, aJ, Z, y, aa, z, ab, ac, ad, ae, af, ag, A, l int32
	var n, o, ah, B, aK, ai, aL, aM, p, aj, d, aN, ak, q, al, am int32
	var C, f, aO, an, ao, ap, D, r, aq, ar, as, aP, s, E, at, aQ int32
	var au, av, aR, aw, F, ax, G, ay, az, aA, aB, H, aS, aT int32
	if 4 <= uint32(l2) {
		g = l0 + 4
		t = l1
		I = l2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = 0
			u = l0 + 2504
			aC = *(*int32)(unsafe.Add(a, uint32(u)))
			K = aC - 1
			*(*int32)(unsafe.Add(a, uint32(u))) = K
			if J < K {
				aD = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
				z = aD
			} else {
				*(*int32)(unsafe.Add(a, uint32(u))) = 624
				aE = *(*int32)(unsafe.Add(a, uint32(g)))
				h = J
				L = aE
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					c = g + h
					aF = *(*int32)(unsafe.Add(a, uint32(c+1588)))
					N = c + 4
					i = *(*int32)(unsafe.Add(a, uint32(N)))
					O = 1
					*(*int32)(unsafe.Add(a, uint32(c))) = aF ^ (0-i&O)&-1727483681 ^ int32(uint32(i&2147483646|L&-2147483648)>>(uint(O)%32))
					if h == 904 {
						break
					}
					aJ = *(*int32)(unsafe.Add(a, uint32(c+1592)))
					Z = 8
					y = *(*int32)(unsafe.Add(a, uint32(c+Z)))
					aa = 1
					*(*int32)(unsafe.Add(a, uint32(N))) = aJ ^ (0-y&aa)&-1727483681 ^ int32(uint32(y&2147483646|i&-2147483648)>>(uint(aa)%32))
					h = h + Z
					L = y
					continue
					break
				}
				P = i
				v = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					e = c + v
					aG = *(*int32)(unsafe.Add(a, uint32(e-904)))
					Q = 0
					R = 8
					S = e + R
					w = *(*int32)(unsafe.Add(a, uint32(S)))
					j = 1
					T = -1727483681
					U = 2147483646
					V = -2147483648
					*(*int32)(unsafe.Add(a, uint32(e+4))) = aG ^ (Q-w&j)&T ^ int32(uint32(w&U|P&V)>>(uint(j)%32))
					aH = *(*int32)(unsafe.Add(a, uint32(e-900)))
					k = *(*int32)(unsafe.Add(a, uint32(e+12)))
					*(*int32)(unsafe.Add(a, uint32(S))) = aH ^ (Q-k&j)&T ^ int32(uint32(k&U|w&V)>>(uint(j)%32))
					x = v + R
					if x != 1584 {
						P = k
						v = x
						continue
					}
					break
					break
				}
				W = c + x
				aI = *(*int32)(unsafe.Add(a, uint32(W-904)))
				X = *(*int32)(unsafe.Add(a, uint32(g)))
				Y = 1
				*(*int32)(unsafe.Add(a, uint32(W+4))) = aI ^ (0-X&Y)&-1727483681 ^ int32(uint32(X&2147483646|k&-2147483648)>>(uint(Y)%32))
				z = g
			}
			*(*int32)(unsafe.Add(a, uint32(l0+2500))) = z + 4
			ab = *(*int32)(unsafe.Add(a, uint32(z)))
			ac = int32(uint32(ab)>>11) ^ ab
			ad = ac<<7&-1658038656 ^ ac
			ae = ad<<15&-272236544 ^ ad
			*(*int32)(unsafe.Add(a, uint32(t))) = int32(uint32(ae)>>18) ^ ae
			af = 4
			ag = t + af
			A = I - af
			if 3 < uint32(A) {
				t = ag
				I = A
				continue
			}
			break
			break
		}
		l = ag
		n = A
	} else {
		l = l1
		n = l2
	}
	if n == 0 {
	} else {
		o = l0 + 4
		ah = 0
		B = l0 + 2504
		aK = *(*int32)(unsafe.Add(a, uint32(B)))
		ai = aK - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = ai
		if ah < ai {
			aL = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
			G = aL
		} else {
			*(*int32)(unsafe.Add(a, uint32(B))) = 624
			aM = *(*int32)(unsafe.Add(a, uint32(o)))
			p = ah
			aj = aM
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = o + p
				aN = *(*int32)(unsafe.Add(a, uint32(d+1588)))
				ak = d + 4
				q = *(*int32)(unsafe.Add(a, uint32(ak)))
				al = 1
				*(*int32)(unsafe.Add(a, uint32(d))) = aN ^ (0-q&al)&-1727483681 ^ int32(uint32(q&2147483646|aj&-2147483648)>>(uint(al)%32))
				if p == 904 {
					break
				}
				aR = *(*int32)(unsafe.Add(a, uint32(d+1592)))
				aw = 8
				F = *(*int32)(unsafe.Add(a, uint32(d+aw)))
				ax = 1
				*(*int32)(unsafe.Add(a, uint32(ak))) = aR ^ (0-F&ax)&-1727483681 ^ int32(uint32(F&2147483646|q&-2147483648)>>(uint(ax)%32))
				p = p + aw
				aj = F
				continue
				break
			}
			am = q
			C = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = d + C
				aO = *(*int32)(unsafe.Add(a, uint32(f-904)))
				an = 0
				ao = 8
				ap = f + ao
				D = *(*int32)(unsafe.Add(a, uint32(ap)))
				r = 1
				aq = -1727483681
				ar = 2147483646
				as = -2147483648
				*(*int32)(unsafe.Add(a, uint32(f+4))) = aO ^ (an-D&r)&aq ^ int32(uint32(D&ar|am&as)>>(uint(r)%32))
				aP = *(*int32)(unsafe.Add(a, uint32(f-900)))
				s = *(*int32)(unsafe.Add(a, uint32(f+12)))
				*(*int32)(unsafe.Add(a, uint32(ap))) = aP ^ (an-s&r)&aq ^ int32(uint32(s&ar|D&as)>>(uint(r)%32))
				E = C + ao
				if E != 1584 {
					am = s
					C = E
					continue
				}
				break
				break
			}
			at = d + E
			aQ = *(*int32)(unsafe.Add(a, uint32(at-904)))
			au = *(*int32)(unsafe.Add(a, uint32(o)))
			av = 1
			*(*int32)(unsafe.Add(a, uint32(at+4))) = aQ ^ (0-au&av)&-1727483681 ^ int32(uint32(au&2147483646|s&-2147483648)>>(uint(av)%32))
			G = o
		}
		*(*int32)(unsafe.Add(a, uint32(l0+2500))) = G + 4
		ay = *(*int32)(unsafe.Add(a, uint32(G)))
		az = int32(uint32(ay)>>11) ^ ay
		aA = az<<7&-1658038656 ^ az
		aB = aA<<15&-272236544 ^ aA
		H = int32(uint32(aB)>>18) ^ aB
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
		if n == 1 {
		} else {
			aS = int32(uint32(H) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(aS)
			if n == 2 {
			} else {
				aT = int32(uint32(H) >> 16)
				*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aT)
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn3259(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn3282(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	if c&4064 != 0 {
		b = l0 + 8
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	return e
}
func Fn3291(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, c, B, C, D, E, F, G, H, I int32
	var l, g, J, K, L, N, O, d, P, Q, R, S, e, h, i, n int32
	var T, U, V, W, X, Y, Z, o, aa, ab, j, ac, p, k, ad, ae int32
	var q, af, ag, ah, ai, aj, ak, al, f, am, an, ao, r, ap, s, aq int32
	var ar, as, at, au, av, t, aw, ax, ay, az, aA int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
c:
	B = m.G1
	C = m.G1
	if C == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(B == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
	s = c
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + t
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + t
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = I
	goto e
f:
	g = 0
	J = m.G1
	if J == 2 {
		goto j
	}
	e = 2149
	h = c
	i = g
	n = g
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = g
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = n
o:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(o == p) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	s = r
	goto g
j:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = P
	h = Q
	i = R
	n = S
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	r = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	j = ab
	goto o
p:
	k = 0
	m.StepsLeft = b - 1
	ad = Fn4446(m, e, h, k, i, k, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	q = ad
	goto q
r:
	r = q
	goto a
h:
	m.StepsLeft = b
	return s
}
func Fn3292(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	if d&4064 != 0 {
		b = l0 + 8
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f&-3 != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn3288(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn3303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn5057(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn3361(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if a&1 != 0 {
		b = base.B2i32(1 < a)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = int32(uint32(e&32) >> 5)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn3362(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if a&1 != 0 {
		b = int32(uint32(a) >> 31)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = base.B2i32(e&32 == 0)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, h, i, f, j, k, g int32
	c = l0
	d = l1
	e = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[54]))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[54]))))
	g = j - k
	if g == 0 {
		c = c + f
		d = d + f
		e = e - f
		goto a
	}
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn3386(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			a = *(*int32)(unsafe.Add(b, uint32(l0)))
			if a&31 == 27 {
			} else {
				*(*int32)(unsafe.Add(b, uint32(l0))) = a & -16385
			}
		}
	}
	return
}
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, q, d, r, s, t, u, j, v, w, g, x, k, y, h, z int32
	var A, l, f, B, n, o, i, C, D, c, p int32
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto g
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u&2147418113 == 1717960705 {
		goto h
	}
	j = d + 28
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(j) < uint32(v+w<<2) {
		d = j
		goto f
	}
d:
	n = e + 52
i:
	o = 2
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		c = o
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C&61440 != 8192 {
		c = o
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c = D
e:
	if c == 2 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 == 27 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p | 16384
a:
	m.StepsLeft = b
	return c
b:
	B = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if B == f {
		goto d
	}
	n = f - 8
	goto i
h:
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if l == 0 {
		goto d
	}
	f = l
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x&2 != 0 {
		f = g
		goto b
	}
	k = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(k-4)))
	h = y & -4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z&2 == 0 {
		k = h
		goto k
	}
	f = h
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if s != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, d, e, f, p, q, r, s int32
	var t, u, v int32
	c = 0
	g = m.G1
	h = m.G1
	if h == 2 {
		goto a
	}
	d = c
b:
	if base.B2i32(g == c)|base.B2i32(d == 0) != 0 {
		goto c
	}
d:
	q = m.G1
	if q == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 4
	m.StepsLeft = b
	return 0
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = o
	goto b
c:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn1027(m, e, 16834514, f)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto f
	}
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, d, e, f, p, q, r, s int32
	var t, u int32
	c = 0
	g = m.G1
	h = m.G1
	if h == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(g == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 4
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = o
	goto c
d:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn1027(m, e, 16858327, f)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto e
	}
	goto a
	goto a
}
func Fn3438(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn3475(m, c, 47)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn3443(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&31 == 27 {
		goto a
	}
	if a&65536 != 0 {
		b = 6
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn3461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn3479(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn3463(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn3479(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn3488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn6052(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		m.StepsLeft = a
		return -5
	}
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = d
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = l1
	m.StepsLeft = a
	return d
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn3490(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, d, B, C, D, E, F, G, H, h int32
	var I, J, i, f, K, L, N, O, P, j, Q, R, c, k, S, T int32
	var U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, l, e, n, af int32
	var o, ag, p, ah, ai, aj, ak, q, al, r, am, an, ao, ap, aq, ar int32
	var s, as, at, au, av, aw, ax, ay, az, aA, aB, t, aC, aD, aE, aF int32
	var aG int32
	_ = ak
	u = m.G1
	if u == 2 {
		goto c
	}
	d = l0
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	h = 0
f:
	I = m.G1
	if I|d != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = A
	goto d
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + t
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = d
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + t
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = H
	goto f
g:
	J = m.G1
	i = 0
	if base.B2i32(J == i)|base.B2i32(h == i) != 0 {
		goto j
	}
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
m:
	goto h
j:
	f = 0
	K = m.G1
	if K == 2 {
		goto n
	}
	c = d
	k = f
o:
	S = m.G1
	if S == 2 {
		goto p
	}
	g = f
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	e = k
	n = f
s:
	af = m.G1
	o = 0
	if n&base.B2i32(af == o) == o {
		goto t
	}
u:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
a:
	av = m.G1
	if av == 1 {
		goto i
	}
	goto k
n:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = Q
	k = R
	goto o
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	goto a
p:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Y
	goto q
r:
	if c == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6053(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn6053(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c+364)))
	m.StepsLeft = b - 1
	Fn6053(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c+368)))
	m.StepsLeft = b - 1
	Fn6053(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn6053(m, ae)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c+392)))
	e = l
	n = base.B2i32(l == 0)
	goto s
t:
	ag = m.G1
	p = 0
	if base.B2i32(ag == p)|base.B2i32(g == p) != 0 {
		goto w
	}
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
z:
	goto u
w:
	m.StepsLeft = b - 1
	Fn3489(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		r = 0
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
	goto z
v:
	m.StepsLeft = b - 1
	ak = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	al = m.G1
	if al == q {
		r = q
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn3493(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, v, f, w, k, d, x, g, y, l, n, o, z, A, p int32
	var q, h, e, r, s, B, C, t, u, i int32
	j = 0
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	switch v - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		s = 24
		goto b
	case 3:
		goto j
	case 4, 5:
		goto k
	default:
		i = j
	}
c:
	m.StepsLeft = a
	return i
j:
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if u != 0 {
		c = u
		goto a
	}
	i = j
	goto c
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+5))))
	if C&8 != 0 {
		goto l
	}
	t = -209
m:
	m.StepsLeft = a
	return t
b:
	B = *(*int32)(unsafe.Add(b, uint32(c+s)))
	c = B
	goto a
i:
	s = 8
	goto b
k:
	f = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(f+4)))
	k = 0
	d = w
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	switch x - 4 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		o = 24
		goto e
	case 3:
		goto q
	case 4, 5:
		goto r
	default:
		h = k
	}
f:
	e = h
g:
	if e != 0 {
		i = e
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f+8)))
	if r != 0 {
		f = r
		goto n
	}
	m.StepsLeft = a
	return 0
q:
	q = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if q != 0 {
		d = q
		goto d
	}
	h = k
	goto f
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+5))))
	if A&8 != 0 {
		goto s
	}
	p = -209
t:
	e = p
	goto g
e:
	z = *(*int32)(unsafe.Add(b, uint32(d+o)))
	d = z
	goto d
p:
	o = 8
	goto e
r:
	g = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g+4)))
	m.StepsLeft = a - 1
	l = Fn3493(m, y)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		h = l
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(g+8)))
	if n != 0 {
		g = n
		goto u
	}
	e = 0
	goto g
s:
	p = 0
	goto t
l:
	t = 0
	goto m
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, g, c, n, h, d, o, e, p, i, j, k, q int32
	l = l1
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	c = g + 1
	if uint32(c) <= uint32(f) {
		goto a
	}
	h = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = h << 1
	if uint32(d) < uint32(c) {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = d
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn6055(m, o, d)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	p = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	i = e
	j = p
d:
	*(*uint8)(unsafe.Add(b, uint32(i+j))) = uint8(l)
	k = l0 + 4
	q = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(q) < uint32(c) {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
a:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = n
	j = g
	goto d
c:
	m.StepsLeft = a
	return -5
e:
	*(*int32)(unsafe.Add(b, uint32(k))) = c
	goto f
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, n, e, o, p, j, k, l, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	g = 4
	h = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	c = h + g
	if uint32(f) < uint32(c) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = p
	k = h
b:
	*(*int32)(unsafe.Add(b, uint32(j+k))) = l1
	l = l0 + 4
	q = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(q) < uint32(c) {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	i = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = i << 1
	if uint32(d) < uint32(c) {
		i = d
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = d
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn6055(m, n, d)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		o = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		j = e
		k = o
		goto b
	}
	m.StepsLeft = a
	return -5
c:
	*(*int32)(unsafe.Add(b, uint32(l))) = c
	goto d
}
func Fn3518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, g, c, h, d, n, e, o, p, i, j, k, q int32
	l = l1
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	c = g + 2
	if uint32(f) < uint32(c) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = p
	j = g
b:
	*(*uint16)(unsafe.Add(b, uint32(i+j))) = uint16(l)
	k = l0 + 4
	q = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(q) < uint32(c) {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	h = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = h << 1
	if uint32(d) < uint32(c) {
		h = d
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = d
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn6055(m, n, d)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		o = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		i = e
		j = o
		goto b
	}
	m.StepsLeft = a
	return -5
c:
	*(*int32)(unsafe.Add(b, uint32(k))) = c
	goto d
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, l, e, n, o, i, j, p, k, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = g + 1
	if uint32(f) < uint32(c) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = o
	j = g
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(p)
	k = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(q) < uint32(c) {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	h = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = h << 1
	if uint32(d) < uint32(c) {
		h = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn6055(m, l, d)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = e
		j = n
		goto b
	}
	m.StepsLeft = b
	return -5
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	goto d
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var c, k, d, e, f, l, n, o, g, q, b, h, i, r, p int32
	_ = q
	c = 0
	k = l0 + 4
	d = *(*int32)(unsafe.Add(j, uint32(l0)))
	if d != 0 {
		e = d
		f = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = e + f
			n = 1
			o = int32(uint32(l) >> (uint(n) % 32))
			g = *(*int32)(unsafe.Add(j, uint32(k+(l<<2|4))))
			q = base.B2i32(uint32(g) < uint32(l1))
			if uint32(g) < uint32(l1) {
				b = o + n
			} else {
				b = f
			}
			if uint32(g) < uint32(l1) {
				h = e
			} else {
				h = o
			}
			if uint32(b) < uint32(h) {
				e = h
				f = b
				continue
			}
			break
			break
		}
		i = b
	} else {
		i = c
	}
	if uint32(i) < uint32(d) {
		r = *(*int32)(unsafe.Add(j, uint32(k+i<<3)))
		p = base.B2i32(uint32(r) <= uint32(l1))
	} else {
		p = c
	}
	m.StepsLeft = a
	return p
}
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) < 26 {
		goto a
	}
	if 25 < uint32((b-97)&255) {
		d = 0
		goto b
	}
	c = -32
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = c + e
	d = 1
b:
	return d
a:
	c = 32
	goto c
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) < uint32(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn3544(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[56]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn3555(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var c int64
	if l0 != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		if 0 < d {
			e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
			m.StepsLeft = a - 1
			Fn6053(m, e)
			b = m.M
			a = m.StepsLeft
			f = *(*int32)(unsafe.Add(b, uint32(l0+12)))
			m.StepsLeft = a - 1
			Fn6053(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, c, d, n, i, e, f, o, p, j, k, l, g int32
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c-d != n-i {
		g = 1
		goto a
	}
	if uint32(d) < uint32(c) {
		goto c
	}
b:
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	e = d
	f = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = o - p
	if j != 0 {
		g = j
		goto a
	}
	k = 1
	l = e + k
	if l != c {
		e = l
		f = f + k
		goto d
	}
	goto b
	goto b
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn6053(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn6053(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6053(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6053(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn3571(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, i, f, c, j, k, g, l, h, n, o int32
	d = l1 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= e {
		i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		f = 0
		c = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(l2+j<<2)))
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			g = f + 1
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if g < l {
				f = g
				c = c + 4
				continue
			}
			break
			break
		}
	} else {
		if e != 1 {
		} else {
			h = l1 + 16
			n = *(*int32)(unsafe.Add(a, uint32(h)))
			o = *(*int32)(unsafe.Add(a, uint32(l2+n<<2)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn3576(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn6053(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn6053(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3577(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn6052(m, 44)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		d = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		*(*int32)(unsafe.Add(c, uint32(b+d))) = 0
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g int32
	m.StepsLeft = a - 1
	b = Fn6052(m, 44)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
	} else {
		e = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = e
		f = 0
		*(*int32)(unsafe.Add(c, uint32(b+e))) = f
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l1
		if l0 == f {
		} else {
			d = l0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(c, uint32(d+8)))
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(c, uint32(d+8))) = b
		}
	}
	m.StepsLeft = a
	return b
}
func Fn3579(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn6052(m, 44)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b))) = 9
		d = 0
		*(*int32)(unsafe.Add(c, uint32(b+8))) = d
		*(*int32)(unsafe.Add(c, uint32(b+4))) = d
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, e, A, g, f, i, r, s, t, u, B, h, C, v int32
	var D, E, k, w, F, j, x, G, H, l, d, y, I, n, J, z int32
	var o, K, L, N, O, P int32
	m.StepsLeft = b - 1
	c = Fn6052(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	q = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	e = l1 - l0
	if p < e {
		goto g
	}
h:
	l = 0
c:
	if l == 0 {
		goto i
	}
	if c == 0 {
		goto d
	}
	d = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(y-8) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn3575(m, J)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = z
		goto j
	}
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = A - g
	i = f + e
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = 0
	if base.B2i32(i < 24)&base.B2i32(r <= s) == s {
		goto l
	}
	w = g + f
	if e != 0 {
		goto m
	}
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(F)
e:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H + f + e
	goto h
b:
	x = j + f
	if e != 0 {
		goto o
	}
p:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	goto e
l:
	t = i + 16
	if t <= r {
		goto q
	}
	if c+20 == g {
		goto r
	}
	v = i + 17
	if g != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	E = Fn6052(m, v)
	a = m.M
	b = m.StepsLeft
	k = E
t:
	if k != 0 {
		j = k
		goto b
	}
	l = -5
	goto c
q:
	u = g + f
	if e != 0 {
		goto u
	}
v:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(B)
	goto e
u:
	base.MemoryCopy(m, u, l0, e)
	goto v
r:
	m.StepsLeft = b - 1
	h = Fn6052(m, i+17)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto w
	}
	if f <= 0 {
		j = h
		goto b
	}
	if f != 0 {
		goto x
	}
y:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(C)
	j = h
	goto b
w:
	l = -5
	goto c
x:
	base.MemoryCopy(m, h, g, f)
	goto y
s:
	m.StepsLeft = b - 1
	D = Fn6055(m, g, v)
	a = m.M
	b = m.StepsLeft
	k = D
	goto t
m:
	base.MemoryCopy(m, w, l0, e)
	goto n
o:
	base.MemoryCopy(m, x, l0, e)
	goto p
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn3575(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	O = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn6053(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn3575(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn3575(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	o = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	switch y {
	case 0:
	case 1:
		goto D
	default:
		goto a
	case 4:
		goto A
	case 5:
		goto C
	case 6:
		goto B
	case 7:
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if I == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n == 0 {
		goto a
	}
	if n == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l1
	return
}
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a int32
	m.StepsLeft = c - 1
	a = Fn6052(m, 44)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 6
		*(*int64)(unsafe.Add(b, uint32(a+8))) = 1
		*(*int32)(unsafe.Add(b, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(b, uint32(a+20))) = 4294967295
		if l1 != 0 {
			*(*int32)(unsafe.Add(b, uint32(a+4))) = 1024
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn3599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn6052(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int64)(unsafe.Add(c, uint32(a+8))) = 2
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
		*(*int32)(unsafe.Add(c, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn3623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, g, b, h int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(f+28)))
		if e == d {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = g
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+196)))
	return h
}
func Fn3624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, g, e, h, b, f int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(g+28)))
		if e == d {
			b = d
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = h
		}
	}
	if l0&-3 != 0 {
		f = 6
	} else {
		f = l0
	}
	*(*int32)(unsafe.Add(a, uint32(b+196))) = f
	return
}
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, e, i, b, f, j, g int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(h+28)))
		if e == d {
			b = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = i
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if uint32(f) <= 6 {
		j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[57])))
		g = j
	} else {
		g = 2
	}
	return g
}
func Fn3626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, g, b, h int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(f+28)))
		if e == d {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = g
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+200)))
	return h
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(f+28)))
		if e == d {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = g
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b+200))) = l0
	return
}
func Fn3629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+532)))
	return c
}
func Fn3651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var d, e, b, c, h, i, j, k, f, g, l int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	c = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if c != 0 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	k = 1
	if uint32((b-65)&255) < 26 {
		goto e
	}
	f = b
f:
	if uint32((c-65)&255) < 26 {
		goto g
	}
	g = c
h:
	if f == g&255 {
		d = d + k
		e = e + k
		goto a
	}
	if base.I32_extend8_s(g) < base.I32_extend8_s(f) {
		goto i
	}
	l = -1
j:
	m.StepsLeft = a
	return l
b:
	h = b
	goto c
d:
	if c&255 != 0 {
		goto k
	}
	i = 0
l:
	if b != 0 {
		goto m
	}
	j = i
n:
	m.StepsLeft = a
	return j
k:
	i = -1
	goto l
m:
	j = 1
	goto n
e:
	f = b | 32
	goto f
g:
	g = c | 32
	goto h
i:
	l = 1
	goto j
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	r := m.M
	var d, e, f, k, b, c, l, n, o, g, h, i, p, q, j int32
	d = 0
	if l2 == d {
		j = d
		goto a
	}
	e = l0
	f = l1
	k = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(r, uint32(e))))
	c = int32(*(*uint8)(unsafe.Add(r, uint32(f))))
	if c != 0 {
		goto c
	}
	l = 0
d:
	if l == 0 {
		goto e
	}
	if uint32((b-65)&255) < 26 {
		goto f
	}
	g = b
g:
	if uint32((c-65)&255) < 26 {
		goto h
	}
	h = c
i:
	if g == h&255 {
		goto j
	}
	if base.I32_extend8_s(h) < base.I32_extend8_s(g) {
		goto k
	}
	q = -1
l:
	j = q
a:
	m.StepsLeft = a
	return j
c:
	l = b
	goto d
e:
	if c&255 != 0 {
		goto m
	}
	n = 0
n:
	if b != 0 {
		goto o
	}
	o = n
p:
	m.StepsLeft = a
	return o
m:
	n = -1
	goto n
o:
	o = 1
	goto p
f:
	g = b | 32
	goto g
h:
	h = c | 32
	goto i
j:
	i = 1
	p = k - i
	if p == 0 {
		j = d
		goto a
	}
	e = e + i
	f = f + i
	k = p
	goto b
k:
	q = 1
	goto l
}
func Fn3654(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, l, f, n, o, g, p, q, r, d, s, h, t int32
	var u, i, v int32
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(j+552)))
				m.StepsLeft = b - 1
				c = Fn6057(m, e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, e)
				a = m.M
				b = m.StepsLeft
				if c == 0 {
				} else {
					l = k + 4
					f = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(f) < uint32(c) {
						n = f
					} else {
						n = c
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = f - n
					o = k + 632
					g = *(*int32)(unsafe.Add(a, uint32(o)))
					if uint32(g) < uint32(c) {
						p = g
					} else {
						p = c
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = g - p
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
		if l0 == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			if q != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(q+552)))
				m.StepsLeft = b - 1
				d = Fn6057(m, l0)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, l0)
				a = m.M
				b = m.StepsLeft
				if d == 0 {
				} else {
					s = r + 4
					h = *(*int32)(unsafe.Add(a, uint32(s)))
					if uint32(h) < uint32(d) {
						t = h
					} else {
						t = d
					}
					*(*int32)(unsafe.Add(a, uint32(s))) = h - t
					u = r + 632
					i = *(*int32)(unsafe.Add(a, uint32(u)))
					if uint32(i) < uint32(d) {
						v = i
					} else {
						v = d
					}
					*(*int32)(unsafe.Add(a, uint32(u))) = i - v
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, l0)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3734(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		switch int32(uint32(a)>>8)&127 - 19 {
		case 0, 2:
			*(*int32)(unsafe.Add(b, uint32(l0))) = a&32767 | l1<<15
		default:
		}
	}
	return
}
func Fn3750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ar, c, as, t, Q, u, v, R, S, T, w, k, x, l, U int32
	var at, y, au, av, e, n, f, V, aw, z, W, ax, X, Y, Z, ay int32
	var o, aa, az, ab, A, aA, g, p, d, B, C, D, aB, aC, h, q int32
	var i, ac, aD, E, ad, aE, ae, af, aF, r, ag, aG, ah, F, G, aH int32
	var H, aI, ai, aj, I, ak, al, s, am, an, ao, aJ, ap, J, aK, aq int32
	var aL, K, L, aM, j, N, O, aN int32
	P = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if l1 == P {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(as)>>8)&127 - 25 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aN | -2147483648
	goto a
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if 2 <= uint32(D) {
		goto p
	}
	ai = D
q:
	aj = 0
	if ai != 1 {
		j = aj
		goto b
	}
	if uint32(d) < 3728 {
		goto h
	}
	if d&14 != 0 {
		goto h
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-242) {
		j = aj
		goto b
	}
h:
	I = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if ak == I {
		K = I
		goto i
	}
	al = ak
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(al+8)))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = 4
	if base.B2i32(uint32(an) <= uint32(am-an))&base.B2i32(am != 2) != 0 {
		K = I
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+148)))
	if ao == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s+104)))
	ap = ao
	J = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if d != aK {
		goto t
	}
	K = 1
i:
	N = K
j:
	if N == 0 {
		goto a
	}
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Q = c + 12
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(v+8)))
	T = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if T == u {
		goto u
	}
	w = R
	k = S
	x = T
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 2 <= uint32(l) {
		goto w
	}
	if l != 1 {
		e = w
		n = k
		f = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	m.StepsLeft = b - 1
	av = Fn2262(m, t, au)
	a = m.M
	b = m.StepsLeft
	p = av
f:
	if p != 0 {
		goto g
	}
	goto a
e:
	if uint32(e) < 2 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if V <= 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aw
	W = V
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if t == ax {
		goto y
	}
	X = W - 1
	if X != 0 {
		z = z + 4
		W = X
		goto x
	}
k:
	Y = 0
	if uint32(f) < 2 {
		g = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Z <= 0 {
		g = Y
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	aa = Z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o+ay)))
	if az == t {
		goto A
	}
	ab = aa - 1
	if ab != 0 {
		o = o + 4
		aa = ab
		goto z
	}
	p = 0
	goto f
u:
	e = R
	n = S
	f = u
	goto e
w:
	U = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if k != 0 {
		goto B
	}
	y = 0
C:
	if l != 0 {
		w = U
		k = y
		x = l
		goto v
	}
	e = U
	n = y
	f = u
	goto e
B:
	at = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = at
	goto C
y:
	p = 1
	goto f
c:
	p = g
	goto f
A:
	A = 1
	if Q == 0 {
		g = A
		goto c
	}
	if n == 0 {
		g = A
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + o
	g = A
	goto c
b:
	N = j
	goto j
D:
	L = 1
	if B == 0 {
		j = L
		goto b
	}
	if h == 0 {
		j = L
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + r
	j = L
	goto b
p:
	aB = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	h = aB
	q = D
	i = aC
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ac <= 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aD
	ad = ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if d == aE {
		goto G
	}
	ae = ad - 1
	if ae != 0 {
		E = E + 4
		ad = ae
		goto F
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < af {
		goto H
	}
I:
	F = *(*int32)(unsafe.Add(a, uint32(q+12)))
	G = 0
	if B == G {
		H = G
		goto m
	}
	if h == 0 {
		H = G
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	H = aH
m:
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(F) {
		h = H
		q = F
		i = aI
		goto E
	}
	ai = F
	goto q
G:
	N = 1
	goto j
H:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ag = af
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	if aG == d {
		goto D
	}
	ah = ag - 1
	if ah != 0 {
		r = r + 4
		ag = ah
		goto J
	}
	goto I
d:
	aL = *(*int32)(unsafe.Add(a, uint32(s+112)))
	al = aL
	goto r
t:
	aq = ap - 1
	if aq != 0 {
		ap = aq
		J = J + 4
		goto s
	}
	goto d
	goto d
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, b, f, k, l, c, n, g, o, h, i int32
	var p int64
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d+28)))
		e = j
	} else {
		e = l0
	}
	b = 28
	f = l0 + b
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + l
	c = 32
	*(*int32)(unsafe.Add(a, uint32(e+c))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	if g != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(g+28)))
		h = o
	} else {
		h = l1
	}
	*(*int32)(unsafe.Add(a, uint32(n+b))) = h
	i = 12
	p = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = p
	return l0
}
func Fn3789(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	switch int32(uint32(b)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn3808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, e, b, h, i, f, j int32
	if l1 == -1 {
	} else {
		c = l0 + 208
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = g & -9
		d = l0 + 40
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		b = e - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if uint32(b) <= uint32(h) {
		} else {
			i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if i != 10 {
			} else {
				f = e - 2
				j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if j != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+40))) = f
				}
			}
		}
	}
	return
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l2 == l {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == 0 {
		goto d
	}
	o = 1
	i = h + o
	b = l1
	j = l2 - o
	c = n
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		e = b
		f = c
		goto a
	}
	if p == 0 {
		e = b
		f = c
		goto a
	}
	if j == 0 {
		e = b
		f = c
		goto a
	}
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + k
		b = q
		j = j - k
		c = r
		goto e
	}
	e = q
	f = 0
a:
	s = e
	t = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = t - x
g:
	if u != 0 {
		g = l
		goto b
	}
	v = 1
	w = l2 + h
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(y) <= uint32(w) {
		g = v
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch z {
	case 0, 4, 9, 10, 11, 12, 13, 26, 32:
		g = v
		goto b
	default:
	}
	g = 0
b:
	m.StepsLeft = d
	return g
c:
	u = 0
	goto g
d:
	s = l1
	t = 0
	goto f
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, H, d, e, f, I, J, g, K, L, x, y, h, z, N int32
	var A, i, j, k, O, P, l, Q, R, B, C, n, o, p, S, T int32
	var q, U, V, D, E, r, s, t, W, X, u, Y, Z, F, G, c int32
	if 6 <= l2 {
		goto d
	}
	if l2 != 5 {
		goto b
	}
c:
	h = l2 - 4
	z = l1 + h
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N != 45 {
		goto b
	}
	A = z + 1
	i = A
	j = 16795859
	k = 3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[54]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[54]))))
	B = Q - R
	if B == 0 {
		i = i + l
		j = j + l
		k = k - l
		goto e
	}
	C = B
g:
	if C == 0 {
		c = h
		goto a
	}
	n = A
	o = 16864085
	p = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	q = 1
	U = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[54]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[54]))))
	D = U - V
	if D == 0 {
		n = n + q
		o = o + q
		p = p - q
		goto h
	}
	E = D
j:
	if E != 0 {
		goto b
	}
	if l2 != 8 {
		c = h
		goto a
	}
	r = l1
	s = 16864080
	t = 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	u = 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X)+uint32(_consts[54]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[54]))))
	F = Y - Z
	if F == 0 {
		r = r + u
		s = s + u
		t = t - u
		goto k
	}
	G = F
m:
	if G != 0 {
		c = 4
		goto a
	}
b:
	c = l2
a:
	m.StepsLeft = b
	return c
d:
	v = l2 - 5
	w = l1 + v
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if H != 45 {
		goto c
	}
	d = w + 1
	e = 16779780
	f = 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[54]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[54]))))
	x = K - L
	if x == 0 {
		d = d + g
		e = e + g
		f = f - g
		goto n
	}
	y = x
p:
	if y != 0 {
		goto c
	}
	c = v
	goto a
o:
	y = 0
	goto p
f:
	C = 0
	goto g
i:
	E = 0
	goto j
l:
	G = 0
	goto m
}
func Fn3831(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
		a = 0
	case 23:
		goto f
	}
g:
	return a
d:
	a = 102
	goto g
e:
	return 114
c:
	return 118
a:
	return 116
b:
	return 110
f:
	return 115
}
func Fn3838(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, i, j, f, c, k, r, l, n, g, s, t, o, d, p int32
	var e int32
	if l0 == 0 {
		e = 1
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch int32(uint32(q)>>8)&127 - 43 {
	case 0:
		j = l0
		goto e
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto b
	case 2:
		goto g
	default:
		e = h
	}
a:
	m.StepsLeft = a
	return e
b:
	e = 1
	goto a
e:
	f = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f+24)))
	if c == 0 {
		d = 1
		goto c
	}
	k = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	switch int32(uint32(r)>>8)&127 - 43 {
	case 0:
		n = c
		goto f
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto d
	case 2:
		goto i
	default:
		d = k
	}
c:
	if d == 0 {
		e = h
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(f+32)))
	if p != 0 {
		f = p
		goto h
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if i == 0 {
		goto b
	}
	j = i
	goto e
d:
	d = 1
	goto c
f:
	g = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(g+24)))
	m.StepsLeft = a - 1
	t = Fn3838(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		d = k
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(g+32)))
	if o != 0 {
		g = o
		goto j
	}
	goto d
i:
	l = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if l == 0 {
		goto d
	}
	n = l
	goto f
}
func Fn3864(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	a = 1
	return b<<(uint(a)%32) | a
}
func Fn3870(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, n, f, g, c, h, i, j, o, d, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e+80)))
	f = n + 232
	g = *(*int32)(unsafe.Add(a, uint32(e+100)))
	if g != 0 {
		c = g
		h = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(a, uint32(c+4)))
			if j != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(j+8)))
				d = o<<2 + i
			} else {
				d = i
			}
			k = *(*int32)(unsafe.Add(a, uint32(c+12)))
			if k != 0 {
				c = k
				h = d
				continue
			}
			break
			break
		}
		l = d
	} else {
		l = f
	}
	m.StepsLeft = b
	return l
}
func Fn3871(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2629(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1451(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3872(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+136)))
	return d
}
func Fn3875(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+136))) = a
	return a
}
func Fn3876(m *base.Module) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	b = *(*int32)(unsafe.Add(a, uint32(d+28)))
	e = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if e != 0 {
		c = 2
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b+136)))
		c = f
	}
	return c
}
func Fn3884(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[58]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.I32_div_s(l0-c, int32(24))
	return d & 65535
}
func Fn3885(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[58]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c + l0*24
}
func Fn3886(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[58]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+18))))
	return c + d*24
}
func Fn3888(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, i, d, e, f, g int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0+18))))
	if c == 65535 {
		m.StepsLeft = a
		return 1
	}
	h = *(*int32)(unsafe.Add(b, _consts[58]))
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	d = 1
	e = c
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = d + 1
		g = int32(*(*uint16)(unsafe.Add(b, uint32(i+e*24+18))))
		if g != 65535 {
			d = f
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return f
}
func Fn3890(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	return base.B2i32(a == 2)
}
func Fn3896(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, t, u, c, l, n, v, w, o, x, y, d, p, e int32
	var q, h, z, A, f, r, g, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i == 0 {
		goto c
	}
	s = i
d:
	m.StepsLeft = b
	return s
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0+18))))
	if j == 65535 {
		goto e
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u + j*24
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if l == k {
		goto f
	}
	q = l
g:
	h = q
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if z != 1 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.StepsLeft = b - 1
	f = Fn3902(m, h, A, l0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		g = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r&1 != 0 {
		goto j
	}
k:
	g = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g
	s = g
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+18))))
	if n == 65535 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	o = Fn3896(m, w+n*24)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if x != 1 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	d = Fn3902(m, o, y, c)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		e = 0
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p&1 != 0 {
		goto n
	}
o:
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	q = e
	goto g
l:
	h = 0
	goto h
m:
	e = o
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = p & -2
	goto o
i:
	g = h
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = r & -2
	goto k
}
func Fn3903(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[59])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn3941(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, d, e, h int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == b {
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[39])))
		d = g << 2
		if d == 0 {
		} else {
			base.MemoryFill(m, c, int32(0), d)
		}
	}
	e = l0 + 4
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	return
}
func Fn3942(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, c, q, h, r, s, i, t, g, u, v, d, w, j int32
	var x, y, k, z, A, B, e, C, l, D, E, n, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, _consts[0]))
		if o != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(o+552)))
			m.StepsLeft = b - 1
			c = Fn6057(m, f)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, f)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
			} else {
				q = p + 4
				h = *(*int32)(unsafe.Add(a, uint32(q)))
				if uint32(h) < uint32(c) {
					r = h
				} else {
					r = c
				}
				*(*int32)(unsafe.Add(a, uint32(q))) = h - r
				s = p + 632
				i = *(*int32)(unsafe.Add(a, uint32(s)))
				if uint32(i) < uint32(c) {
					t = i
				} else {
					t = c
				}
				*(*int32)(unsafe.Add(a, uint32(s))) = i - t
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		if u != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(u+552)))
			m.StepsLeft = b - 1
			d = Fn6057(m, g)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, g)
			a = m.M
			b = m.StepsLeft
			if d == 0 {
			} else {
				w = v + 4
				j = *(*int32)(unsafe.Add(a, uint32(w)))
				if uint32(j) < uint32(d) {
					x = j
				} else {
					x = d
				}
				*(*int32)(unsafe.Add(a, uint32(w))) = j - x
				y = v + 632
				k = *(*int32)(unsafe.Add(a, uint32(y)))
				if uint32(k) < uint32(d) {
					z = k
				} else {
					z = d
				}
				*(*int32)(unsafe.Add(a, uint32(y))) = k - z
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	if l0 == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		if A != 0 {
			B = *(*int32)(unsafe.Add(a, uint32(A+552)))
			m.StepsLeft = b - 1
			e = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if e == 0 {
			} else {
				C = B + 4
				l = *(*int32)(unsafe.Add(a, uint32(C)))
				if uint32(l) < uint32(e) {
					D = l
				} else {
					D = e
				}
				*(*int32)(unsafe.Add(a, uint32(C))) = l - D
				E = B + 632
				n = *(*int32)(unsafe.Add(a, uint32(E)))
				if uint32(n) < uint32(e) {
					F = n
				} else {
					F = e
				}
				*(*int32)(unsafe.Add(a, uint32(E))) = n - F
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn3943(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[39])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	return int32(int64(c) + int64(int32(12)<<(uint(b)%32)))
}
func Fn3962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, g, j, l, d, h, e, n, k, o, b, f int32
	i = l2 << 2
	if i == 0 {
		f = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if uint32(j) <= uint32(g) {
		f = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	d = l + g*12
	h = g + 1
	e = l1
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != -1 {
		goto c
	}
	b = e
d:
	if uint32(j) <= uint32(h) {
		f = b
		goto a
	}
	if b != i+l1 {
		d = d + 12
		h = h + 1
		e = b
		goto b
	}
	f = b
a:
	m.StepsLeft = c
	return (f - l1) >> 2
c:
	k = 4
	o = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	b = e + k
	goto d
}
func Fn3964(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = l0 + l1
	b = int32(uint32(a*-862048943)>>15) | a*1520566272 ^ l0
	return int32(uint32(b*461845907)>>21) | b*967612416
}
func Fn3965(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 16
	b = (int32(uint32(l0)>>(uint(a)%32)) ^ l0) * -2048144789
	c = (int32(uint32(b)>>13) ^ b) * -1028477387
	return int32(uint32(c)>>(uint(a)%32)) ^ c
}
func Fn3966(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn3967(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if g != b {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if j == c {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d
}
func Fn3971(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a9, o, ba, p, bb, R, q, bc, z, f, S, T, U, V, A, W int32
	var X, Y, B, Z, aa, bd, j, c, g, ab, d, ac, r, ad, ae, C int32
	var D, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, E, be, av, bf, aw, bg, ax, k, F, ay, G, t, u, v int32
	var az, aA, aB, aC, aD, H, I, J, K, w, aE, aF, aG, L, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, N, h, x, e int32
	var O, aV, bh, l, bi, aW, bj, aX, bk, aY, P, aZ, i, n, y, a0 int32
	var bl, a1, bm, a2, bn, a3, Q, a4, a5, a6, a7, a8 int32
	_ = bh
	if l0&3 == 0 {
		f = l0
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 == 0 {
		goto l
	}
	o = l0 + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 0 {
		j = o
		goto b
	}
	p = l0 + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bb == 0 {
		j = p
		goto b
	}
	R = 3
	q = l0 + R
	if q&R == 0 {
		f = q
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bc == 0 {
		j = q
		goto b
	}
	z = l0 + 4
	if z&3 != 0 {
		j = z
		goto b
	}
	f = z
a:
	S = f - 5
	T = f - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	A = T + U
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = A
		goto m
	}
	Y = V
	B = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bd != 0 {
		Y = aa
		B = B + Z
		goto n
	}
	j = aa
b:
	c = j - l0
o:
	g = -2128831035
	ab = 0
	if uint32(c) < 4 {
		goto p
	}
	d = l0 & 3
	switch d - 1 {
	case 0:
		goto q
	case 1:
		av = ab
		goto d
	case 2:
		aw = ab
		goto e
	default:
	}
	ac = 4
	r = c - ac
	if r&ac != 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ g
	C = l0 + 4
	D = int32(uint32(ae*461845907)>>21) | ae*967612416
	af = r
s:
	if uint32(r) < 4 {
		i = C
		n = D
		y = r
		goto c
	}
	s = C
	ag = D
	ah = af
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aj = -862048943
	ak = 15
	al = 1520566272
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = int32(uint32(am*aj)>>(uint(ak)%32)) | am*al ^ ag
	ao = 461845907
	ap = 21
	aq = 967612416
	ar = int32(uint32(ai*aj)>>(uint(ak)%32)) | ai*al ^ (int32(uint32(an*ao)>>(uint(ap)%32)) | an*aq)
	as = int32(uint32(ar*ao)>>(uint(ap)%32)) | ar*aq
	at = 8
	au = s + at
	E = ah - at
	if 3 < uint32(E) {
		s = au
		ag = as
		ah = E
		goto t
	}
	i = au
	n = as
	y = E
c:
	a0 = 0
	switch y - 1 {
	case 0:
		a2 = a0
		goto f
	case 1:
		a1 = a0
		goto g
	case 2:
		goto u
	default:
		a4 = n
	}
v:
	a5 = c ^ a4
	a6 = 16
	a7 = (int32(uint32(a5)>>(uint(a6)%32)) ^ a5) * -2048144789
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477387
	m.StepsLeft = b
	return int32(uint32(a8)>>(uint(a6)%32)) ^ a8
l:
	c = 0
	goto o
h:
	a4 = (a3 ^ Q - base.I32_rotl(Q, int32(7))) * 461845907
	goto v
p:
	i = l0
	n = g
	y = c
	goto c
e:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ax = 3
	k = d << (uint(ax) % 32)
	F = (aw | bg) << (uint(k) % 32)
	ay = 4
	G = ay - d
	t = G << (uint(ax) % 32)
	u = l0 + G
	v = c - G
	if uint32(v) < uint32(ay) {
		h = u
		x = g
		e = v
		O = F
		goto i
	}
	az = c + d
	if az&4 == 0 {
		goto w
	}
	H = u
	I = g
	J = v
	K = F
x:
	if az&-4 == 8 {
		h = H
		x = I
		e = J
		O = K
		goto i
	}
	w = H
	aE = I
	aF = J
	aG = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = int32(int64(L<<(uint(t)%32)) | int64(int32(uint32(aH)>>(uint(k)%32))))
	aJ = -862048943
	aK = 15
	aL = 1520566272
	aM = int32(int64(int32(uint32(aG)>>(uint(k)%32))) | int64(aH<<(uint(t)%32)))
	aN = int32(uint32(aM*aJ)>>(uint(aK)%32)) | aM*aL ^ aE
	aO = 461845907
	aP = 21
	aQ = 967612416
	aR = int32(uint32(aI*aJ)>>(uint(aK)%32)) | aI*aL ^ (int32(uint32(aN*aO)>>(uint(aP)%32)) | aN*aQ)
	aS = int32(uint32(aR*aO)>>(uint(aP)%32)) | aR*aQ
	aT = 8
	aU = w + aT
	N = aF - aT
	if 3 < uint32(N) {
		w = aU
		aE = aS
		aF = N
		aG = L
		goto y
	}
	h = aU
	x = aS
	e = N
	O = L
i:
	aV = 0
	bh = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto z
	}
	l = d
A:
	switch l - 1 {
	case 0:
		aX = aV
		goto j
	case 1:
		aW = aV
		goto k
	case 2:
		goto B
	default:
		aY = l
	}
C:
	P = int32(int64(aY<<(uint(t)%32)) | int64(int32(uint32(O)>>(uint(k)%32))))
	if uint32(e) < uint32(d) {
		a3 = x
		Q = P
		goto h
	}
	aZ = P*1520566272 | int32(uint32(P*-862048943)>>15) ^ x
	i = h + l
	n = int32(uint32(aZ*461845907)>>21) | aZ*967612416
	y = e - l
	goto c
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	aw = bf<<8 | av
	goto e
q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	av = be << 16
	goto d
r:
	C = l0
	D = g
	af = c
	goto s
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(int64(int32(uint32(F)>>(uint(k)%32))) | int64(aA<<(uint(t)%32)))
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ g
	aD = 4
	H = u + aD
	I = int32(uint32(aC*461845907)>>21) | aC*967612416
	J = v - aD
	K = aA
	goto x
z:
	l = e
	goto A
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aY = aX | bk
	goto C
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aX = bj<<8 | aW
	goto j
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aW = bi << 16
	goto k
f:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a3 = n
	Q = a2 | bn
	goto h
g:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = bm<<8 | a1
	goto f
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a1 = bl << 16
	goto g
}
func Fn3972(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var d, c, b, e, f, g, h int32
	d = int32(*(*uint8)(unsafe.Add(i, uint32(l0))))
	if d == 0 {
		m.StepsLeft = a
		return -2128831035
	}
	c = l0 + 1
	b = d
	e = -2128831035
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32((b-65)&255) < 26 {
			f = b | 32
		} else {
			f = b
		}
		g = (f ^ e) * 16777619
		h = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
		if h != 0 {
			c = c + 1
			b = h
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn4124(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn3979(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4142(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if b != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4172(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af int32
	var E, g, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, B, e int32
	var k, F, l, n, ar, as, at, au, av, aw, ax, h, ay, az, o, p int32
	var c, aA, G, aB, aC, H, aD, aE, q, aF, I, aG, aH, C, J, aI int32
	var aJ, K, L, aK, r, s, t, aL, aM, aN, i, aO, D, aP, aQ, u int32
	var aR, aS, aT, v, aU, N, w, x, y, z, A, aV, aW, aX, aY, aZ int32
	var a0, f, a1, a2, a3, O, a4, P, a5, a6, a7, a8, a9, ba, Q, bb int32
	var bc, bd, be, bf int32
	R = m.G1
	if R == 2 {
		goto d
	}
	j = l0
e:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto f
	}
	E = 0
g:
	if base.B2i32(Y == 0)|base.B2i32(E == 0) != 0 {
		goto h
	}
	P = j
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = X
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Q
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = af
	goto g
h:
	g = 0
	ag = m.G1
	if ag == 2 {
		goto l
	}
	B = j
	e = 16
	k = g
	F = g
	l = g
	n = g
m:
	ar = m.G1
	if ar == 2 {
		goto n
	}
	h = g
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = B
	c = F
q:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)|base.B2i32(h == G) != 0 {
		goto r
	}
	H = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = H
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	r = q
	s = l
	t = n
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	i = r
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	D = base.B2i32(k == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	u = i
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	v = u
b:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	P = O
	goto i
l:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = al
	e = aq
	k = am
	F = an
	l = ao
	n = ap
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = A
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	O = 0
	goto c
n:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto o
p:
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	p = o + 12
	c = o
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn4050(m, p)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = p
		x = e
		y = l
		z = n
		A = 0
		goto a
	}
	H = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aE
	goto u
v:
	m.StepsLeft = b - 1
	Fn4054(m, q)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		w = q
		x = e
		y = l
		z = n
		A = I
		goto a
	}
	goto w
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = C + 12
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aI&32 != 0 {
		goto J
	}
	K = J
K:
	if k != 0 {
		goto L
	}
	L = c + 8
M:
	aK = *(*int32)(unsafe.Add(a, uint32(C+8)))
	r = aK
	s = K
	t = L
	goto y
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto K
L:
	L = 0
	goto M
z:
	m.StepsLeft = b - 1
	aM = Fn371(m, s, r, t, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = r
		x = e
		y = s
		z = t
		A = 2
		goto a
	}
	i = aM
	goto A
B:
	D = e
	goto C
D:
	if D != 0 {
		v = i
		goto b
	}
	if i != 2 {
		v = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = aQ
	goto E
F:
	m.StepsLeft = b - 1
	Fn376(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = u
		x = D
		y = s
		z = t
		A = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 16
	if v == 2 {
		goto N
	}
	N = v
O:
	O = N
	goto c
N:
	N = 1
	goto O
j:
	m.StepsLeft = b
	return P
}
func Fn4173(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af int32
	var E, g, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, B, e int32
	var k, F, l, n, ar, as, at, au, av, aw, ax, h, ay, az, o, p int32
	var c, aA, G, aB, aC, H, aD, aE, q, aF, I, aG, aH, C, J, aI int32
	var aJ, K, L, aK, r, s, t, aL, aM, aN, i, aO, D, aP, aQ, u int32
	var aR, aS, aT, v, aU, N, w, x, y, z, A, aV, aW, aX, aY, aZ int32
	var a0, f, a1, a2, a3, O, a4, P, a5, a6, a7, a8, a9, ba, Q, bb int32
	var bc, bd, be, bf int32
	R = m.G1
	if R == 2 {
		goto d
	}
	j = l0
e:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto f
	}
	E = 0
g:
	if base.B2i32(Y == 0)|base.B2i32(E == 0) != 0 {
		goto h
	}
	P = j
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = X
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Q
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = af
	goto g
h:
	g = 0
	ag = m.G1
	if ag == 2 {
		goto l
	}
	B = j
	e = -8
	k = g
	F = g
	l = g
	n = g
m:
	ar = m.G1
	if ar == 2 {
		goto n
	}
	h = g
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = B
	c = F
q:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)|base.B2i32(h == G) != 0 {
		goto r
	}
	H = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = H
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	r = q
	s = l
	t = n
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	i = r
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	D = base.B2i32(k == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	u = i
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	v = u
b:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	P = O
	goto i
l:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = al
	e = aq
	k = am
	F = an
	l = ao
	n = ap
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = A
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	O = 0
	goto c
n:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto o
p:
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	p = o + 12
	c = o
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn4050(m, p)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = p
		x = e
		y = l
		z = n
		A = 0
		goto a
	}
	H = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aE
	goto u
v:
	m.StepsLeft = b - 1
	Fn4054(m, q)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		w = q
		x = e
		y = l
		z = n
		A = I
		goto a
	}
	goto w
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = C + 12
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aI&32 != 0 {
		goto J
	}
	K = J
K:
	if k != 0 {
		goto L
	}
	L = c + 8
M:
	aK = *(*int32)(unsafe.Add(a, uint32(C+8)))
	r = aK
	s = K
	t = L
	goto y
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto K
L:
	L = 0
	goto M
z:
	m.StepsLeft = b - 1
	aM = Fn371(m, s, r, t, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = r
		x = e
		y = s
		z = t
		A = 2
		goto a
	}
	i = aM
	goto A
B:
	D = e
	goto C
D:
	if D != 0 {
		v = i
		goto b
	}
	if i != 2 {
		v = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = aQ
	goto E
F:
	m.StepsLeft = b - 1
	Fn376(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = u
		x = D
		y = s
		z = t
		A = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 16
	if v == 2 {
		goto N
	}
	N = v
O:
	O = N
	goto c
N:
	N = 1
	goto O
j:
	m.StepsLeft = b
	return P
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	a = 1
	return b<<(uint(a)%32) | a
}
func Fn4282(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, e, k, l, f, n int32
	if l0 != 0 {
		c = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(c+8)))
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(b, _consts[0]))
				if h != 0 {
					i = *(*int32)(unsafe.Add(b, uint32(h+552)))
					m.StepsLeft = a - 1
					d = Fn6057(m, c)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn6053(m, c)
					b = m.M
					a = m.StepsLeft
					if d == 0 {
					} else {
						j = i + 4
						e = *(*int32)(unsafe.Add(b, uint32(j)))
						if uint32(e) < uint32(d) {
							k = e
						} else {
							k = d
						}
						*(*int32)(unsafe.Add(b, uint32(j))) = e - k
						l = i + 632
						f = *(*int32)(unsafe.Add(b, uint32(l)))
						if uint32(f) < uint32(d) {
							n = f
						} else {
							n = d
						}
						*(*int32)(unsafe.Add(b, uint32(l))) = f - n
					}
				} else {
					m.StepsLeft = a - 1
					Fn6053(m, c)
					b = m.M
					a = m.StepsLeft
				}
			}
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4304(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&1040384 != 0 {
		b = int32(uint32(a)>>13) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+8)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn4328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&1040384 != 0 {
		b = int32(uint32(a)>>13) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+8)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn4353(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(170 < uint32(l0))
}
func Fn4354(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(170 < uint32(l0))
}
func Fn4355(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(170 < uint32(l0))
}
func Fn4356(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(170 < uint32(l0))
}
func Fn4357(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+16)))
	a = c
b:
	b = base.B2i32(a&14 == 10)
c:
	return b
a:
	if uint32(l0) < 43776 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn4358(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+16)))
	a = c
b:
	b = base.B2i32(a&14 == 8)
c:
	return b
a:
	if uint32(l0) < 43776 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn4370(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, c, l, f, n, o, g, p, q, r, d, s, h, t int32
	var u, i, v int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		if j != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(j+552)))
			m.StepsLeft = b - 1
			c = Fn6057(m, e)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, e)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
			} else {
				l = k + 4
				f = *(*int32)(unsafe.Add(a, uint32(l)))
				if uint32(f) < uint32(c) {
					n = f
				} else {
					n = c
				}
				*(*int32)(unsafe.Add(a, uint32(l))) = f - n
				o = k + 632
				g = *(*int32)(unsafe.Add(a, uint32(o)))
				if uint32(g) < uint32(c) {
					p = g
				} else {
					p = c
				}
				*(*int32)(unsafe.Add(a, uint32(o))) = g - p
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	if l0 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		if q != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(q+552)))
			m.StepsLeft = b - 1
			d = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if d == 0 {
			} else {
				s = r + 4
				h = *(*int32)(unsafe.Add(a, uint32(s)))
				if uint32(h) < uint32(d) {
					t = h
				} else {
					t = d
				}
				*(*int32)(unsafe.Add(a, uint32(s))) = h - t
				u = r + 632
				i = *(*int32)(unsafe.Add(a, uint32(u)))
				if uint32(i) < uint32(d) {
					v = i
				} else {
					v = d
				}
				*(*int32)(unsafe.Add(a, uint32(u))) = i - v
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn4371(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, j, c, e, k, l, f, n, o, g, p, q, h, r, s, t int32
	var i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= d {
		i = d
		goto a
	}
	if 170 < uint32(l1) {
		goto b
	}
	c = l1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = 1
	l = j - k
	f = c & l
	n = *(*int32)(unsafe.Add(a, uint32(e+f<<3)))
	if c != int32(uint32(n)>>(uint(k)%32)) {
		goto d
	}
	s = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(e+s<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	i = 1
a:
	m.StepsLeft = b
	return i
b:
	c = int32(uint32(l1) >> 4)
	goto c
d:
	o = f
	g = 1
	p = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p&1 == 0 {
		i = d
		goto a
	}
	q = 1
	h = (o + g) & l
	r = *(*int32)(unsafe.Add(a, uint32(e+h<<3)))
	if c != int32(uint32(r)>>(uint(q)%32)) {
		o = h
		g = g + q
		p = r
		goto f
	}
	s = h
	goto e
}
func Fn4386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn4387(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4389(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	return 2
}
func Fn4396(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn4387(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4408(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = e + 24
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f - 1
	return 0
}
func Fn4418(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn4426(m *base.Module) int32 {
	d := m.M
	var a, c, e, b int32
	a = 0
	c = *(*int32)(unsafe.Add(d, _consts[60]))
	if c == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(c+60)))
		if e != 0 {
			b = a
		} else {
			b = 1
		}
	}
	return b
}
func Fn4429(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, f, d int32
	a = 1
	b = l0 + 68
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if c&a != 0 {
		d = a
	} else {
		f = c | 1
		*(*uint8)(unsafe.Add(e, uint32(b))) = uint8(f)
		d = 0
	}
	return d
}
func Fn4430(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = l0 + 68
	b = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if b&1 != 0 {
		e = b & 254
		*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(e)
		c = 1
	} else {
		c = 0
	}
	return c
}
func Fn4432(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	return d
}
func Fn4442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, d, p, q, r, s, t, u int32
	var v, w, e, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	if o != 0 {
		goto c
	}
	d = c + 16
d:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto e
	}
	e = 0
f:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto g
	}
h:
	y = m.G1
	if y == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
c:
	d = c
	goto d
e:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto f
g:
	m.StepsLeft = b - 1
	Fn4424(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return -1
}
func Fn4444(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+540)))
	return c
}
func Fn4452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[33]))
	if b != 0 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(d+28)))
		f = *(*int32)(unsafe.Add(a, uint32(e+12)))
		c = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+144)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	return h
}
func Fn4453(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	return d
}
func Fn4457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, V, W, X, Y, Z, aa, ab, ac, E, f, ad, ae, af, ag, ah int32
	var j, ai, aj, ak, F, k, l, al, am, an, ao, ap, aq, ar, n, as int32
	var G, o, at, d, H, au, p, q, r, av, g, s, t, aw, ax, I int32
	var J, K, e, h, c, ay, L, az, aA, aB, aC, u, aD, i, aE, N int32
	var O, P, v, w, x, aF, y, aG, aH, z, A, aI, aJ, B, aK, aL int32
	var Q, aM, R, S, T, U, aN, aO, aP, aQ, aR, aS, C, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2 int32
	_, _ = az, aL
	D = 0
	V = m.G1
	W = m.G1
	if W == 2 {
		goto e
	}
	E = D
f:
	if base.B2i32(V == D)|base.B2i32(E == 0) != 0 {
		goto g
	}
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	E = ac
	goto f
g:
	f = 0
	ad = m.G1
	if ad == 2 {
		goto k
	}
	F = f
	k = f
	l = f
l:
	al = m.G1
	if al == 2 {
		goto m
	}
	n = f
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	g = F
	s = k
	t = l
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	e = g
	h = s
	c = t
r:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(n == L) != 0 {
		goto s
	}
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	O = e
	P = h
v:
	v = O
	w = P
	x = c
b:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	z = v
	A = x
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	B = z
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
a:
	aW = m.G1
	if aW == 1 {
		goto j
	}
	goto h
k:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = ai
	k = ak
	l = aj
	goto l
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = S
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	goto a
m:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = ar
	goto n
o:
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	if G != 0 {
		p = G
		q = k
		r = l
		goto d
	}
	o = 0
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	d = *(*int32)(unsafe.Add(a, uint32(at+28)))
	H = base.B2i32(d == o)
	if d == o {
		p = o
		q = H
		r = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	p = au
	q = H
	r = d
d:
	m.StepsLeft = b - 1
	av = Fn3132(m, p)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(av == 1)
	s = q
	t = r
	goto p
q:
	if g != 0 {
		v = g
		w = s
		x = t
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	I = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	J = I + 24
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61]))) = 0
	e = J
	h = K + 88
	c = I
	goto r
s:
	m.StepsLeft = b - 1
	az = Fn5860(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		R = e
		S = h
		T = c
		U = 0
		goto c
	}
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4418(m, aC+80)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = aD + 140
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == aE {
		v = u
		w = i
		x = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	N = c + 56
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = N
	P = i
	goto v
w:
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(y+20)))
	z = y
	A = base.B2i32(aG&(aH^-1) == 0)
	goto x
y:
	if A != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z+28)))
	B = aJ
	goto z
A:
	m.StepsLeft = b - 1
	aL = Fn4380(m, B, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aM = m.G1
	if aM == Q {
		R = B
		S = w
		T = A
		U = Q
		goto c
	}
	goto a
i:
	m.StepsLeft = b
	return 2
}
func Fn4459(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+172))))
	return e << 30 >> 31 & 6
}
func Fn4460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	e = *(*int32)(unsafe.Add(a, uint32(d+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b = f + 172
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l1&-3 != 0 {
		c = 2
	} else {
		c = 0
	}
	h = g&253 | c
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	return l1
}
func Fn4461(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+172))))
	return e << 29 >> 31 & 6
}
func Fn4462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	e = *(*int32)(unsafe.Add(a, uint32(d+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b = f + 172
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l1&-3 != 0 {
		c = 4
	} else {
		c = 0
	}
	h = g&251 | c
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	return l1
}
func Fn4463(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	b = 28
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+172))))
	return f << (uint(b) % 32) >> 31 & 6
}
func Fn4464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	e = *(*int32)(unsafe.Add(a, uint32(d+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b = f + 172
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l1&-3 != 0 {
		c = 8
	} else {
		c = 0
	}
	h = g&247 | c
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	return l1
}
func Fn4506(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 14 >> 31 & 6
}
func Fn4533(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+548)))
	return c
}
func Fn4542(m *base.Module, l0 int32) int32 {
	return 20
}
func Fn4543(m *base.Module, l0 int32) {
	b := m.M
	var e, d, a, f, g, c int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		d = l0 + 4
		a = *(*int32)(unsafe.Add(b, uint32(d)))
		if a == 0 {
			c = a
		} else {
			if a&3 != 0 {
				c = a
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(a)))
				if f&31 != 30 {
					c = a
				} else {
					g = *(*int32)(unsafe.Add(b, uint32(a+8)))
					c = g
				}
			}
		}
		*(*int32)(unsafe.Add(b, uint32(d))) = c
	} else {
	}
	return
}
func Fn4544(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	d = 20
	f = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	e = f + d
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g - 1
	return 0
}
func Fn4545(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn1469(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4546(m *base.Module, l0 int32) int32 {
	return 40
}
func Fn4547(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn1469(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn4549(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, g, f, d, c, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+52))))
	f = 3
	if g&f == f {
		goto a
	}
	d = e + 108
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != h {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
a:
	m.StepsLeft = b
	return 2
}
func Fn4555(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[62])) = a
	*(*uint8)(unsafe.Add(b, _consts[63])) = uint8(a)
	return
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, c, A, B, C, D, E, F, G, H int32
	var o, g, I, J, K, L, N, e, O, P, Q, R, h, i, j, p int32
	var S, T, U, V, W, X, Y, q, Z, aa, d, k, l, ab, r, n int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, s, ax, ay, az, aA, aB int32
	_ = ac
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l1
c:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto d
	}
	o = 0
e:
	if base.B2i32(A == 0)|base.B2i32(o == 0) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = z
	goto c
i:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + s
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + s
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto e
f:
	g = 0
	I = m.G1
	if I == 2 {
		goto j
	}
	h = c
	i = 2726
	j = g
	p = g
k:
	S = m.G1
	if S == 2 {
		goto l
	}
	q = g
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	k = i
	l = p
o:
	ab = m.G1
	r = 0
	if base.B2i32(ab == r)|base.B2i32(q == r) != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = m.G1
	if ao == 1 {
		goto i
	}
	goto g
j:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = O
	i = P
	j = Q
	p = R
	goto k
s:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	goto a
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	q = Y
	goto m
n:
	aa = m.G0
	d = aa - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = d + 8
	l = d
	goto o
p:
	n = 0
	m.StepsLeft = b - 1
	ac = Fn3958(m, h, 2338, n, k, n)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto s
	}
	goto q
r:
	m.G0 = l + 16
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn1451(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn1451(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 2
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l1)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn4704(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4689(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4707(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, D, E, c, F, G, H, I, J, K, L, N int32
	var n, g, O, P, Q, R, S, h, T, U, V, i, j, d, W, X int32
	var Y, Z, aa, ab, ac, k, ad, ae, o, af, ag, e, ah, p, q, ai int32
	var aj, f, ak, al, r, am, s, an, t, u, ao, ap, aq, ar, as, at int32
	var l, au, av, aw, v, ax, w, ay, az, aA, aB, aC, aD, x, aE, aF int32
	var aG, aH, aI int32
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
d:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto e
	}
	n = 0
f:
	if base.B2i32(F == 0)|base.B2i32(n == 0) != 0 {
		goto g
	}
	w = c
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c = E
	goto d
j:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + x
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + x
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
	n = N
	goto f
g:
	g = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	i = c
	j = g
	d = 17211280
l:
	W = m.G1
	if W == 2 {
		goto m
	}
	k = g
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	o = g
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	e = i
r:
	ah = m.G1
	p = 0
	if base.B2i32(ah == p)|base.B2i32(k == p) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	f = e
v:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	s = f
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = m.G1
	if ax == 1 {
		goto j
	}
	w = v
	goto h
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = T
	j = U
	d = V
	goto l
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	v = 0
	goto a
m:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	k = ac
	goto n
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	o = base.B2i32(ae&2 == 0)
	goto p
q:
	if o != 0 {
		f = i
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	e = ag
	goto r
s:
	q = 0
	m.StepsLeft = b - 1
	Fn1016(m, e, 16865465, q)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = e
		u = q
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	al = Fn1446(m, f, 0, j, d, 20)
	a = m.M
	b = m.StepsLeft
	r = 1
	am = m.G1
	if am == r {
		t = f
		u = r
		goto b
	}
	s = al
	goto x
y:
	v = s
	goto a
i:
	m.StepsLeft = b
	return w
}
func Fn4737(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn4682(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn4738(m *base.Module, l0 int32) int32 {
	return 104
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, g, b, d, h, i, j, k, e, f int32
	c = 0
	if l1 == c {
		goto b
	}
	g = l1
	b = l0
	d = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(l, uint32(b))))
	if uint32((h-56)&255) < 248 {
		e = b
		f = d
		goto a
	}
	i = (h-48)&255 | d<<3
	j = 1
	k = g - j
	if k != 0 {
		g = k
		b = b + j
		d = i
		goto c
	}
	e = l0 + l1
	f = i
a:
	*(*int32)(unsafe.Add(l, uint32(l2))) = e - l0
	m.StepsLeft = a
	return f
b:
	e = l0
	f = c
	goto a
}
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, h, b, d, n, i, j, k, l, e, f int32
	c = 0
	if l1 == c {
		goto b
	}
	h = l1
	b = l0
	d = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	i = int32(*(*uint8)(unsafe.Add(g, uint32(n)+uint32(_consts[64]))))
	if 15 < uint32(i) {
		e = b
		f = d
		goto a
	}
	j = 1
	k = d<<4 | i
	l = h - j
	if l != 0 {
		h = l
		b = b + j
		d = k
		goto c
	}
	e = l0 + l1
	f = k
a:
	*(*int32)(unsafe.Add(g, uint32(l2))) = e - l0
	m.StepsLeft = a
	return f
b:
	e = l0
	f = c
	goto a
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var f, g, a, b, q, h, l, e, i, n, j, k, o, p int32
	f = 0
	*(*int32)(unsafe.Add(d, uint32(l4))) = f
	if l1 != 0 {
		goto c
	}
	o = f
	p = f
d:
	*(*int32)(unsafe.Add(d, uint32(l3))) = p
	m.StepsLeft = c
	return o
c:
	g = l1
	a = 0
	b = l0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	h = int32(*(*int8)(unsafe.Add(d, uint32(q)+uint32(_consts[64]))))
	if h == -1 {
		goto e
	}
	if l2 <= h {
		goto f
	}
	l = l2 * a
	e = l + h
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(a))>>32) == 0)&base.B2i32(uint32(l) <= uint32(e)) == 0 {
		goto g
	}
h:
	i = b + 1
	if g < 0 {
		a = e
		b = i
		goto a
	}
	n = g - 1
	if n != 0 {
		g = n
		a = e
		b = i
		goto a
	}
	j = e
	k = i
b:
	o = j
	p = k - l0
	goto d
e:
	j = a
	k = b
	goto b
f:
	j = a
	k = b
	goto b
g:
	*(*int32)(unsafe.Add(d, uint32(l4))) = 1
	goto h
}
func Fn4758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b)
	c = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if c == b {
		return 2
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+75))))
	e = d & 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
	return c
}
func Fn4759(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0+76)))
	if a != 0 {
		b = a
	} else {
		b = 2
	}
	return b
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, o, p, d, q, r, s, e, t, h, u, v, i, w, x int32
	var y, f, z, j, A, B, k, C, D, E, g, F, l, G, H, n int32
	var I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c+28)))
		if p != 0 {
			d = p
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				q = *(*int32)(unsafe.Add(a, uint32(d+12)))
				if d == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, _consts[0]))
					if r != 0 {
						s = *(*int32)(unsafe.Add(a, uint32(r+552)))
						m.StepsLeft = b - 1
						e = Fn6057(m, d)
						a = m.M
						b = m.StepsLeft
						m.StepsLeft = b - 1
						Fn6053(m, d)
						a = m.M
						b = m.StepsLeft
						if e == 0 {
						} else {
							t = s + 4
							h = *(*int32)(unsafe.Add(a, uint32(t)))
							if uint32(h) < uint32(e) {
								u = h
							} else {
								u = e
							}
							*(*int32)(unsafe.Add(a, uint32(t))) = h - u
							v = s + 632
							i = *(*int32)(unsafe.Add(a, uint32(v)))
							if uint32(i) < uint32(e) {
								w = i
							} else {
								w = e
							}
							*(*int32)(unsafe.Add(a, uint32(v))) = i - w
						}
					} else {
						m.StepsLeft = b - 1
						Fn6053(m, d)
						a = m.M
						b = m.StepsLeft
					}
				}
				if q != 0 {
					d = q
					continue
				}
				break
				break
			}
		} else {
		}
		if c == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, _consts[0]))
			if x != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(x+552)))
				m.StepsLeft = b - 1
				f = Fn6057(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
				if f == 0 {
				} else {
					z = y + 4
					j = *(*int32)(unsafe.Add(a, uint32(z)))
					if uint32(j) < uint32(f) {
						A = j
					} else {
						A = f
					}
					*(*int32)(unsafe.Add(a, uint32(z))) = j - A
					B = y + 632
					k = *(*int32)(unsafe.Add(a, uint32(B)))
					if uint32(k) < uint32(f) {
						C = k
					} else {
						C = f
					}
					*(*int32)(unsafe.Add(a, uint32(B))) = k - C
				}
			} else {
				m.StepsLeft = b - 1
				Fn6053(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	if l0 == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, _consts[0]))
		if D != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(D+552)))
			m.StepsLeft = b - 1
			g = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if g == 0 {
			} else {
				F = E + 4
				l = *(*int32)(unsafe.Add(a, uint32(F)))
				if uint32(l) < uint32(g) {
					G = l
				} else {
					G = g
				}
				*(*int32)(unsafe.Add(a, uint32(F))) = l - G
				H = E + 632
				n = *(*int32)(unsafe.Add(a, uint32(H)))
				if uint32(n) < uint32(g) {
					I = n
				} else {
					I = g
				}
				*(*int32)(unsafe.Add(a, uint32(H))) = n - I
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return 2
}
func Fn4782(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, D, E, d, F, G, H, I, J, K, L, N int32
	var l, n, O, P, Q, R, S, o, T, U, e, f, V, W, X, Y int32
	var Z, aa, ab, g, ac, p, ad, ae, c, af, ag, q, ah, h, ai, r int32
	var aj, ak, al, s, t, am, i, j, k, an, ao, ap, aq, ar, as, u int32
	var at, au, av, v, aw, w, ax, ay, az, aA, aB, aC, x, aD, aE, aF int32
	var aG, aH int32
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
d:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto e
	}
	l = 0
f:
	if base.B2i32(F == 0)|base.B2i32(l == 0) != 0 {
		goto g
	}
	w = d
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	goto d
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + x
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = d
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + x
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
	l = N
	goto f
g:
	n = 0
	O = m.G1
	if O == 2 {
		goto k
	}
	e = d
	f = n
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	g = n
n:
	ac = m.G1
	p = 0
	if base.B2i32(ac == p)|base.B2i32(g == p) != 0 {
		goto o
	}
	c = e
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	h = f
r:
	ai = m.G1
	if h != 0 {
		goto s
	}
	r = 1
t:
	if r != 0 {
		goto u
	}
	t = c
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aw = m.G1
	if aw == 1 {
		goto j
	}
	w = v
	goto h
k:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = T
	f = U
	goto l
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	v = 0
	goto b
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto n
o:
	m.StepsLeft = b - 1
	ad = Fn4332(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		i = e
		j = f
		k = 0
		goto a
	}
	c = ad
	goto p
q:
	m.StepsLeft = b - 1
	ag = Fn4117(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	ah = m.G1
	if ah == q {
		i = c
		j = f
		k = q
		goto a
	}
	h = ag
	goto r
s:
	r = ai
	goto t
u:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	s = c
y:
	t = s
	goto v
x:
	m.StepsLeft = b - 1
	ak = Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		i = c
		j = h
		k = 2
		goto a
	}
	s = ak
	goto y
w:
	v = t
	goto b
i:
	m.StepsLeft = b
	return w
}
func Fn4785(m *base.Module, l0 int32) {
	c := m.M
	var a, d, e, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if a == 0 {
	} else {
		if a == 0 {
			b = a
		} else {
			if a&3 != 0 {
				b = a
			} else {
				d = *(*int32)(unsafe.Add(c, uint32(a)))
				if d&31 != 30 {
					b = a
				} else {
					e = *(*int32)(unsafe.Add(c, uint32(a+8)))
					b = e
				}
			}
		}
		if a == b {
		} else {
			*(*int32)(unsafe.Add(c, uint32(l0+8))) = b
		}
	}
	return
}
func Fn4786(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, d, q, r, s, t, u, v int32
	var w, x, e, f, y, z, A, B, C, D, g, E, F, G, H, I int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	d = 0
	q = m.G1
	r = m.G1
	if r == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(q == d)|base.B2i32(e == 0) != 0 {
		goto f
	}
	f = d
g:
	if f != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + g
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + g
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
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
	f = p | c
	goto g
h:
	m.StepsLeft = b - 1
	Fn1466(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn4790(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, f int32
	var z, A, d, B, g, C, D, E, F, G, H, I, e, J, K, L int32
	var N, O, P, Q, R, h, S, T, U, V, W, X, i, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, an int32
	k = m.G1
	if k == 2 {
		goto c
	}
	c = l0
d:
	s = m.G1
	if s == 2 {
		goto e
	}
	f = 0
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	d = c
h:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto d
j:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + j
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + j
	m.StepsLeft = b
	return
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto f
g:
	if c == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	d = A
	goto h
i:
	C = m.G1
	if C == 2 {
		goto k
	}
	e = d
l:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto m
	}
	h = 0
n:
	if base.B2i32(J == 0)|base.B2i32(h == 0) != 0 {
		goto o
	}
a:
	ad = m.G1
	if ad == 1 {
		goto j
	}
	goto b
k:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto l
p:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(V))) = X + i
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + i
	goto a
m:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = R
	goto n
o:
	m.StepsLeft = b - 1
	Fn1471(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto p
	}
	goto a
	goto a
}
func Fn4801(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, d, k, f, c, l, n, y, z, o, p, e, q, g, r int32
	var s, h, t, i, u, v, A, w int32
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = j
	k = l0 + 28
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		c = f
		l = d + 12
		n = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			y = *(*int32)(unsafe.Add(a, uint32(c)))
			if y == 0 {
				i = c
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(c+12)))
				*(*int32)(unsafe.Add(a, uint32(l))) = z
				if c == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, _consts[0]))
					if o != 0 {
						p = *(*int32)(unsafe.Add(a, uint32(o+552)))
						m.StepsLeft = b - 1
						e = Fn6057(m, c)
						a = m.M
						b = m.StepsLeft
						m.StepsLeft = b - 1
						Fn6053(m, c)
						a = m.M
						b = m.StepsLeft
						if e == 0 {
						} else {
							q = p + 4
							g = *(*int32)(unsafe.Add(a, uint32(q)))
							if uint32(g) < uint32(e) {
								r = g
							} else {
								r = e
							}
							*(*int32)(unsafe.Add(a, uint32(q))) = g - r
							s = p + 632
							h = *(*int32)(unsafe.Add(a, uint32(s)))
							if uint32(h) < uint32(e) {
								t = h
							} else {
								t = e
							}
							*(*int32)(unsafe.Add(a, uint32(s))) = h - t
						}
					} else {
						m.StepsLeft = b - 1
						Fn6053(m, c)
						a = m.M
						b = m.StepsLeft
					}
				}
				i = n
			}
			u = i + 12
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			if v != 0 {
				c = v
				l = u
				n = i
				continue
			}
			break
			break
		}
		A = *(*int32)(unsafe.Add(a, uint32(d)+12))
		w = A
	} else {
		w = j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn4855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1))) = l2
		a = 0
	}
	return a
}
func Fn4873(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	if l0 == 0 {
		a = l0
	} else {
		if l0&3 != 0 {
			a = l0
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c&31 != 28 {
				a = l0
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
				a = d
			}
		}
	}
	return a
}
func Fn4886(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, d, s, t, u, v, w, x, y, z int32
	var e, A, B, C, D, E, F, G, c, H, I, J, K, L, N, O int32
	var f, P, Q, R, g, h, S, T, U, V, W, X, Y, i, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao int32
	_ = S
	k = m.G1
	if k == 2 {
		goto b
	}
	d = l0
c:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(s == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = r
	goto c
h:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + j
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + j
	m.StepsLeft = b
	return
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	e = z
	goto e
f:
	A = m.G1
	if A == 2 {
		goto i
	}
	c = d
j:
	H = m.G1
	if H == 2 {
		goto k
	}
	f = 0
l:
	P = m.G1
	if P == 0 {
		goto m
	}
n:
	R = m.G1
	g = 0
	if base.B2i32(R == g)|base.B2i32(f == g) != 0 {
		goto o
	}
a:
	ae = m.G1
	if ae == 1 {
		goto h
	}
	goto g
i:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	c = G
	goto j
p:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + i
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + i
	goto a
k:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto l
m:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if Q == 0 {
		goto a
	}
	goto n
o:
	h = 0
	m.StepsLeft = b - 1
	S = Fn3959(m, c, 946, h)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto p
	}
	goto a
	goto a
}
func Fn4887(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	m.StepsLeft = a - 1
	Fn1451(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn1451(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1451(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4888(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[39])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	return int32(int64(c) + int64(int32(12)<<(uint(b)%32)))
}
func Fn4889(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, d, x, y, z, A, B, C, D, E int32
	var h, F, G, H, I, J, K, L, c, N, O, P, Q, R, S, T int32
	var e, U, V, W, i, j, X, Y, f, Z, aa, g, ab, k, ac, ad int32
	var l, n, ae, af, ag, ah, ai, o, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, p, au, av, aw, ax, ay int32
	q = m.G1
	if q == 2 {
		goto c
	}
	d = l0
d:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto e
	}
	h = 0
f:
	if base.B2i32(x == 0)|base.B2i32(h == 0) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
i:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + p
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + p
	m.StepsLeft = b
	return
e:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	h = E
	goto f
g:
	F = m.G1
	if F == 2 {
		goto j
	}
	c = d
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	e = 0
m:
	U = m.G1
	if U == 0 {
		goto n
	}
o:
	W = m.G1
	i = 0
	if base.B2i32(W == i)|base.B2i32(e == i) != 0 {
		goto p
	}
	f = c
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	g = f
s:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	ad = m.G1
	if ad == 0 {
		goto v
	}
a:
	ao = m.G1
	if ao == 1 {
		goto i
	}
	goto h
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	c = L
	goto k
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + o
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + o
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto m
n:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if V == 0 {
		goto a
	}
	goto o
p:
	j = 0
	m.StepsLeft = b - 1
	X = Fn3957(m, c, 955, 956, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		l = c
		n = j
		goto b
	}
	f = X
	goto q
r:
	if f == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	g = aa
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16818357, 0)
	a = m.M
	b = m.StepsLeft
	k = 1
	ac = m.G1
	if ac == k {
		l = g
		n = k
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4890(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, e, j, k, l, n, o, d, p, g, q, r, h, s int32
	f = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i != f {
		c = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			j = 4
			k = c + j
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(e+j))) = l
			*(*int32)(unsafe.Add(a, uint32(l))) = e
			*(*int32)(unsafe.Add(a, uint32(k))) = c
			*(*int32)(unsafe.Add(a, uint32(c))) = c
			if e != f {
				c = e
				continue
			}
			break
			break
		}
	} else {
	}
	if l0 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		if n != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(n+552)))
			m.StepsLeft = b - 1
			d = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if d == 0 {
			} else {
				p = o + 4
				g = *(*int32)(unsafe.Add(a, uint32(p)))
				if uint32(g) < uint32(d) {
					q = g
				} else {
					q = d
				}
				*(*int32)(unsafe.Add(a, uint32(p))) = g - q
				r = o + 632
				h = *(*int32)(unsafe.Add(a, uint32(r)))
				if uint32(h) < uint32(d) {
					s = h
				} else {
					s = d
				}
				*(*int32)(unsafe.Add(a, uint32(r))) = h - s
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn4892(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, k, d, l, n, e, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int32)(unsafe.Add(a, uint32(f+g))) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	if l0 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		if i != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(i+552)))
			m.StepsLeft = b - 1
			c = Fn6057(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
			} else {
				k = j + 4
				d = *(*int32)(unsafe.Add(a, uint32(k)))
				if uint32(d) < uint32(c) {
					l = d
				} else {
					l = c
				}
				*(*int32)(unsafe.Add(a, uint32(k))) = d - l
				n = j + 632
				e = *(*int32)(unsafe.Add(a, uint32(n)))
				if uint32(e) < uint32(c) {
					o = e
				} else {
					o = c
				}
				*(*int32)(unsafe.Add(a, uint32(n))) = e - o
			}
		} else {
			m.StepsLeft = b - 1
			Fn6053(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn4893(m *base.Module, l0 int32) {
	a := m.M
	var j, b, o, p, f, k, c, q, r, g, l, d, s, t, h, n int32
	var e, u, v, i int32
	j = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
		f = b
	} else {
		if b&3 != 0 {
			f = b
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)))
			if o&31 != 30 {
				f = b
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(b+8)))
				f = p
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	k = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		g = c
	} else {
		if c&3 != 0 {
			g = c
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if q&31 != 30 {
				g = c
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c+8)))
				g = r
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	l = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		h = d
	} else {
		if d&3 != 0 {
			h = d
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			if s&31 != 30 {
				h = d
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(d+8)))
				h = t
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	n = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		i = e
	} else {
		if e&3 != 0 {
			i = e
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(e)))
			if u&31 != 30 {
				i = e
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(e+8)))
				i = v
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	return
}
func Fn4894(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = l0
	return
}
func Fn4895(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn4896(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, e, h, d, i, f, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g&2 == 0 {
		e = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(e-4)))
			d = h & -4
			i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
			if i&2 == 0 {
				e = d
				continue
			}
			break
			break
		}
		f = d
	} else {
		f = c
	}
	j = *(*int32)(unsafe.Add(b, uint32(f-4)))
	m.StepsLeft = a
	return j
}
func Fn4923(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 2816
	return
}
func Fn4953(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 2
}
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, d, e, g, f int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = *(*int32)(unsafe.Add(c, uint32(a)))
			if d == 0 {
			} else {
				if a == 0 {
				} else {
					if a&3 != 0 {
					} else {
						if d&585759 != 573466 {
						} else {
							e = a + 4
							g = *(*int32)(unsafe.Add(c, uint32(e)))
							if g == 0 {
							} else {
								*(*int32)(unsafe.Add(c, uint32(e))) = 0
							}
						}
					}
				}
			}
			f = a + l2
			if l1 != f {
				a = f
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn4963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
	m.StepsLeft = b
	return
d:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto e
f:
	m.StepsLeft = b - 1
	Fn4964(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn4965(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, E, F, G, H, I, J, K, L, t, g, N, O, P, Q, R int32
	var h, S, T, U, V, k, l, u, v, W, X, Y, Z, aa, ab, ac int32
	var n, ad, ae, d, af, o, w, ag, i, e, b, p, ah, x, ai, aj int32
	var ak, y, al, z, q, r, am, an, A, ao, ap, B, C, D, aq, ar int32
	var as, at, au, av, j, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var f int64
	_ = an
	s = 0
	E = m.G1
	F = m.G1
	if F == 2 {
		goto c
	}
	t = s
d:
	if base.B2i32(E == s)|base.B2i32(t == 0) != 0 {
		goto e
	}
f:
	m.StepsLeft = c
	return
g:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = L
	goto d
e:
	g = 0
	N = m.G1
	if N == 2 {
		goto h
	}
	k = 2835
	l = g
	u = g
	v = g
i:
	W = m.G1
	if W == 2 {
		goto j
	}
	n = g
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	i = k
	e = l
	b = u
	p = v
m:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(n == x) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	q = i
	r = e
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
a:
	az = m.G1
	if az == 1 {
		goto g
	}
	goto f
h:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = S
	l = T
	u = U
	v = V
	goto i
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	goto a
j:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto k
l:
	ae = m.G0
	d = ae + -64
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(af+552)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	w = o + 12
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	i = ag
	e = w
	b = d
	p = o
	goto m
n:
	m.StepsLeft = c - 1
	Fn1511(m, p)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		B = i
		C = e
		D = 0
		goto b
	}
	goto o
p:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	y = 16
	al = ak | y
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(al)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(i&y == 0))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	z = b + 4
	q = z
	r = z
	goto q
r:
	m.StepsLeft = c - 1
	an = Fn1161(m, 953, q, 954, r)
	a = m.M
	c = m.StepsLeft
	A = 1
	ao = m.G1
	if ao == A {
		B = q
		C = r
		D = A
		goto b
	}
	goto s
t:
	m.G0 = b - -64
	goto a
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, q, b, r, h, s, t, u, v, w, i, x, j, y, z int32
	var A, f, B, c, C, k, D, E, F, G, H, l, I, n, J, K int32
	var L, d, o, p int32
	if l3 == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(q+552)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r & 31
	if 30 < uint32(h) {
		goto e
	}
	if int32(1)<<(uint(h)%32)&1610612737 == 0 {
		goto e
	}
	f = 1
c:
	if f != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(B+552)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	k = C & 31
	if 30 < uint32(k) {
		goto f
	}
	if int32(1)<<(uint(k)%32)&1610612737 == 0 {
		goto f
	}
	d = 1
d:
	if d != 0 {
		goto i
	}
	o = e
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if d != 0 {
		goto k
	}
	p = 1
l:
	return p
g:
	return 1
e:
	s = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+296)))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if w == 0 {
		f = 0
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	if x&1 != 0 {
		j = g & 65535
		y = base.I32_div_u_s(j, int32(640))
		z = *(*int32)(unsafe.Add(a, uint32(i+y<<2+456)))
		A = base.I32_div_u_s(j, int32(20))
		f = int32(uint32(z^-1)>>(uint(A)%32)) & 1
		goto c
	}
	f = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 2
f:
	D = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+224)))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+296)))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+368)))
	if H == 0 {
		d = 0
		goto d
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	if I&1 != 0 {
		n = e & 65535
		J = base.I32_div_u_s(n, int32(640))
		K = *(*int32)(unsafe.Add(a, uint32(l+J<<2+456)))
		L = base.I32_div_u_s(n, int32(20))
		d = int32(uint32(K^-1)>>(uint(L)%32)) & 1
		goto d
	}
	d = 0
	goto d
i:
	o = 0
	goto j
k:
	p = 2
	goto l
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, i, e, j, k, l, n, o, f, p, g, q, r, s int32
	var d, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return 0
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(h+552)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i & 31
	if 30 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&1610612737 == 0 {
		goto c
	}
	d = 1
b:
	if d != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	return 1
c:
	j = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+224)))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+296)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+368)))
	if o == 0 {
		d = 0
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if p&1 != 0 {
		g = b & 65535
		q = base.I32_div_u_s(g, int32(640))
		r = *(*int32)(unsafe.Add(a, uint32(f+q<<2+456)))
		s = base.I32_div_u_s(g, int32(20))
		d = int32(uint32(r^-1)>>(uint(s)%32)) & 1
		goto b
	}
	d = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return 2
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, A, B, C, l, c, D, E, F, G, H int32
	var f, I, J, K, n, o, p, L, N, O, P, Q, R, S, g, T int32
	var U, q, V, W, d, e, h, X, r, Y, Z, i, aa, ab, s, ac int32
	var ad, t, u, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	k = 0
	v = m.G1
	w = m.G1
	if w == 2 {
		goto b
	}
	l = k
c:
	if base.B2i32(v == k)|base.B2i32(l == 0) != 0 {
		goto d
	}
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	m.StepsLeft = b
	return 0
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto c
d:
	c = 0
	D = m.G1
	if D == 2 {
		goto h
	}
	n = c
	o = c
	p = c
i:
	L = m.G1
	if L == 2 {
		goto j
	}
	g = c
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	d = n
	e = o
	h = p
m:
	X = m.G1
	r = 0
	if base.B2i32(X == r)|base.B2i32(g == r) != 0 {
		goto n
	}
	i = d
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
u:
	an = m.G1
	if an == 1 {
		goto g
	}
	goto e
h:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = I
	o = J
	p = K
	goto i
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	goto u
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
	goto k
l:
	U = m.G0
	q = U - 16
	m.G0 = q
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	W = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn4332(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		t = d
		u = 0
		goto a
	}
	i = Y
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto q
r:
	m.StepsLeft = b - 1
	Fn1016(m, h, 16841908, e)
	a = m.M
	b = m.StepsLeft
	s = 1
	ac = m.G1
	if ac == s {
		t = i
		u = s
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, A, B, C, l, c, D, E, F, G, H int32
	var f, I, J, K, n, o, p, L, N, O, P, Q, R, S, g, T int32
	var U, q, V, W, d, e, h, X, r, Y, Z, i, aa, ab, s, ac int32
	var ad, t, u, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	k = 0
	v = m.G1
	w = m.G1
	if w == 2 {
		goto b
	}
	l = k
c:
	if base.B2i32(v == k)|base.B2i32(l == 0) != 0 {
		goto d
	}
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	m.StepsLeft = b
	return 0
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto c
d:
	c = 0
	D = m.G1
	if D == 2 {
		goto h
	}
	n = c
	o = c
	p = c
i:
	L = m.G1
	if L == 2 {
		goto j
	}
	g = c
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	d = n
	e = o
	h = p
m:
	X = m.G1
	r = 0
	if base.B2i32(X == r)|base.B2i32(g == r) != 0 {
		goto n
	}
	i = d
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
u:
	an = m.G1
	if an == 1 {
		goto g
	}
	goto e
h:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = I
	o = J
	p = K
	goto i
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	goto u
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
	goto k
l:
	U = m.G0
	q = U - 16
	m.G0 = q
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	W = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn4332(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		t = d
		u = 0
		goto a
	}
	i = Y
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto q
r:
	m.StepsLeft = b - 1
	Fn1016(m, h, 16841908, e)
	a = m.M
	b = m.StepsLeft
	s = 1
	ac = m.G1
	if ac == s {
		t = i
		u = s
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, d, b, h, i, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	g = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	d = f + g<<2
	if uint32(l1) < uint32(d) {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b+16)))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if i&128 == 0 {
		goto d
	}
	e = b + 28
	if uint32(e) < uint32(d) {
		b = e
		goto c
	}
	goto b
d:
	m.StepsLeft = a
	return b
}
func Fn4990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, c, e, n, o, f, p, d, g, q, r, h, s, t, i, u int32
	var v, j, w, x, C, k, l, y, z, D, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	e = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 12
	o = *(*int32)(unsafe.Add(a, uint32(e+n)))
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p <= f {
		k = f
		goto b
	}
	if 170 < uint32(l1) {
		goto e
	}
	d = l1
f:
	g = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = 1
	r = p - q
	h = d & r
	s = *(*int32)(unsafe.Add(a, uint32(g+h<<3)))
	if d != int32(uint32(s)>>(uint(q)%32)) {
		goto g
	}
	x = h
h:
	C = *(*int32)(unsafe.Add(a, uint32(g+x<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = C
	k = 1
b:
	if k != 0 {
		goto i
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if y != 0 {
		e = y
		goto d
	}
a:
	A = 0
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
k:
	z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if z == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if D&15 != 7 {
		A = l
		goto j
	}
	goto a
e:
	d = int32(uint32(l1) >> 4)
	goto f
g:
	t = h
	i = 1
	u = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u&1 == 0 {
		k = f
		goto b
	}
	v = 1
	j = (t + i) & r
	w = *(*int32)(unsafe.Add(a, uint32(g+j<<3)))
	if d != int32(uint32(w)>>(uint(v)%32)) {
		t = j
		i = i + v
		u = w
		goto l
	}
	x = j
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn5033(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+204)))
	return c
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		*(*int32)(unsafe.Add(b, uint32(l1))) = 6
		a = 0
	}
	return a
}
func Fn5104(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = l0
	return
}
func Fn5105(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 17868144
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = c + 1
	return
}
func Fn5106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, j, A, B, o, p, c, C, D, q, r, s, E, F, e, f int32
	var k, G, H, t, u, I, l, J, v, K, g, w, L, N, d, x int32
	var O, y, P, h, z, Q, R, i int32
	n = 0
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(j+4)))
	o = A + B<<2
	p = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if uint32(p) < uint32(o) {
		goto d
	}
e:
	if l0 == 0 {
		i = n
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return i
f:
	if l0 != 0 {
		goto g
	}
h:
	w = 8
	L = *(*int32)(unsafe.Add(a, uint32(c+w)))
	N = *(*int32)(unsafe.Add(a, uint32(L+w)))
	d = *(*int32)(unsafe.Add(a, uint32(N+52)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	if x&31 == 5 {
		h = d
		goto i
	}
c:
	if x&8192 != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+16)))
	y = O
k:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	h = P
i:
	if h == 2 {
		i = n
		goto a
	}
	z = h + 12
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if Q&32 == 0 {
		i = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	i = R
	goto a
d:
	c = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D&128 == 0 {
		goto f
	}
	q = c + 28
	if uint32(q) < uint32(o) {
		c = q
		goto l
	}
	goto e
g:
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F&128 != 0 {
		g = s
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e == 0 {
		g = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if k != t {
		goto n
	}
	u = 0
o:
	m.StepsLeft = b - 1
	I = Fn2453(m, e, u)
	a = m.M
	b = m.StepsLeft
	l = I
p:
	if l != 0 {
		g = l
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = J
q:
	K = *(*int32)(unsafe.Add(a, uint32(v - -64)))
	g = K
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto h
m:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == 0 {
		v = f
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = H
	goto p
n:
	u = (k-t)>>2 - 1
	goto o
j:
	y = d + 8
	goto k
}
func Fn5108(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e&2 != 0 {
		d = 0
	} else {
		c = 4
		f = *(*int32)(unsafe.Add(a, uint32(b-c)))
		g = *(*int32)(unsafe.Add(a, uint32(f&-4+c)))
		d = g
	}
	return d
}
func Fn5121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, i, j, k, l, n, o, f, p, q, d, r, g, s, e, t int32
	var h int32
	c = l1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&2147418113 == 1717960705 {
		goto d
	}
	f = c + 28
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(f) < uint32(p+q<<2) {
		c = f
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r&2 == 0 {
		goto f
	}
	h = d
g:
	m.StepsLeft = b
	return h
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j != 0 {
		goto e
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	m.StepsLeft = b
	return o
f:
	g = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g-4)))
	e = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t&2 == 0 {
		g = e
		goto h
	}
	h = e
	goto g
}
func Fn5126(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, h, y, z, l, n, c, A, B, o, p, C, D, e, f, i int32
	var E, F, q, r, G, j, H, s, I, g, t, J, K, d, u, L int32
	var v, N, w, x int32
	k = 2
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	l = y + z<<(uint(k)%32)
	n = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(n) < uint32(l) {
		goto d
	}
e:
	if l0 == 0 {
		x = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return 2
b:
	m.StepsLeft = b
	return x
f:
	if l0 != 0 {
		goto g
	}
h:
	t = 8
	J = *(*int32)(unsafe.Add(a, uint32(c+t)))
	K = *(*int32)(unsafe.Add(a, uint32(J+t)))
	d = *(*int32)(unsafe.Add(a, uint32(K+52)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	if u&31 == 5 {
		w = d
		goto i
	}
c:
	if u&8192 != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = L
k:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N
i:
	x = w
	goto b
d:
	c = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B&128 == 0 {
		goto f
	}
	o = c + 28
	if uint32(o) < uint32(l) {
		c = o
		goto l
	}
	goto e
g:
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D&128 != 0 {
		g = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e == 0 {
		g = p
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if i != q {
		goto n
	}
	r = 0
o:
	m.StepsLeft = b - 1
	G = Fn2453(m, e, r)
	a = m.M
	b = m.StepsLeft
	j = G
p:
	if j != 0 {
		g = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = H
q:
	I = *(*int32)(unsafe.Add(a, uint32(s - -64)))
	g = I
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto h
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		s = f
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = F
	goto p
n:
	r = (i-q)>>2 - 1
	goto o
j:
	v = d + 8
	goto k
}
func Fn5146(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, b, d, h, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c+4)))
		b = g<<2 + 156
	} else {
		b = 156
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		e = h<<3 + 16 + b
	} else {
		e = b
	}
	return e
}
func Fn5147(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, G, H, f, I, g, h, l, J, n, o, j, K, p, i int32
	var q, r, s, t, d, e, u, L, N, v, O, P, w, Q, R, x int32
	var y, S, z, T, A, U, V, W, B, C, X, Y, D, Z, aa, E int32
	var F, ab, ac int32
	k = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		f = c
	} else {
		if c&3 != 0 {
			f = c
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(c)))
			if G&31 != 30 {
				f = c
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(c+8)))
				f = H
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if I == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if h == 0 {
		} else {
			l = 4
			J = *(*int32)(unsafe.Add(a, uint32(g+l)))
			n = 2
			o = h + J<<(uint(n)%32)
			j = *(*int32)(unsafe.Add(a, uint32(g+8)))
			K = *(*int32)(unsafe.Add(a, uint32(j+l)))
			p = (K - h) >> (uint(n) % 32)
			if 0 < p {
				i = h
				q = p
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					r = *(*int32)(unsafe.Add(a, uint32(i)))
					m.StepsLeft = b - 1
					s = Fn1485(m, r)
					a = m.M
					b = m.StepsLeft
					if r != s {
						*(*int32)(unsafe.Add(a, uint32(i))) = s
					} else {
					}
					t = q - 1
					if t != 0 {
						i = i + 4
						q = t
						continue
					}
					break
					break
				}
			} else {
			}
			if j == o {
			} else {
				d = j
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					e = *(*int32)(unsafe.Add(a, uint32(d+16)))
					u = d + 12
					L = *(*int32)(unsafe.Add(a, uint32(u)))
					m.StepsLeft = b - 1
					N = Fn1485(m, L)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(u))) = N
					v = d + 8
					O = *(*int32)(unsafe.Add(a, uint32(v)))
					m.StepsLeft = b - 1
					P = Fn1485(m, O)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(v))) = P
					w = d + 20
					Q = *(*int32)(unsafe.Add(a, uint32(w)))
					m.StepsLeft = b - 1
					R = Fn1485(m, Q)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(w))) = R
					x = *(*int32)(unsafe.Add(a, uint32(e)))
					if x&2 != 0 {
					} else {
						y = 4
						S = *(*int32)(unsafe.Add(a, uint32(e-y)))
						z = S & -4
						T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
						if T&y != 0 {
							A = z + 4
							U = *(*int32)(unsafe.Add(a, uint32(A)))
							m.StepsLeft = b - 1
							V = Fn1485(m, U)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, uint32(A))) = V
							W = *(*int32)(unsafe.Add(a, uint32(e)))
							B = W
						} else {
							B = x
						}
						if B&4 == 0 {
						} else {
							C = e + 4
							X = *(*int32)(unsafe.Add(a, uint32(C)))
							m.StepsLeft = b - 1
							Y = Fn1485(m, X)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, uint32(C))) = Y
							D = e - 8
							Z = *(*int32)(unsafe.Add(a, uint32(D)))
							m.StepsLeft = b - 1
							aa = Fn1485(m, Z)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, uint32(D))) = aa
						}
					}
					E = d + 28
					if E != o {
						d = E
						continue
					}
					break
					break
				}
			}
		}
		F = g + 44
		ab = *(*int32)(unsafe.Add(a, uint32(F)))
		m.StepsLeft = b - 1
		ac = Fn1485(m, ab)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(F))) = ac
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn5148(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn5152(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[67])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn5153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn5160(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, d, x, y, z, A, B, C, D, E int32
	var e, f, F, G, H, I, J, K, L, g, N, O, P, Q, R, S int32
	var T, h, U, V, c, W, i, j, X, Y, k, Z, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, n, ak, o, al, am, an, ao, ap, aq int32
	var p, ar, as, at, au, av int32
	q = m.G1
	if q == 2 {
		goto b
	}
	d = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(x == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	o = d
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + p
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
	e = E
	goto e
f:
	f = 0
	F = m.G1
	if F == 2 {
		goto j
	}
	g = f
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	h = f
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	c = g
o:
	W = m.G1
	i = 0
	if base.B2i32(W == i)|base.B2i32(h == i) != 0 {
		goto p
	}
	k = c
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	o = n
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto k
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = j
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + l
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + l
	n = 0
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto m
n:
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	c = V
	goto o
p:
	j = 0
	m.StepsLeft = b - 1
	X = Fn2943(m, c, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto s
	}
	k = X
	goto q
r:
	n = k
	goto a
h:
	m.StepsLeft = b
	return o
}
func Fn5167(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, d, A, B, C, D, E, F, G, H int32
	var i, j, I, J, K, L, N, e, O, P, Q, c, f, k, R, S int32
	var T, U, V, W, X, l, Y, Z, g, aa, n, o, ab, ac, p, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, al, am, q, an, r, ao, ap, aq int32
	var ar, as, at, s, au, av, aw, ax, ay int32
	t = m.G1
	if t == 2 {
		goto b
	}
	d = l0
c:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(A == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
	r = d
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = z
	goto c
i:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + s
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + s
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto e
f:
	j = 0
	I = m.G1
	if I == 2 {
		goto j
	}
	c = 16820408
	f = 4
	k = j
k:
	R = m.G1
	if R == 2 {
		goto l
	}
	l = j
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
	g = k
o:
	aa = m.G1
	n = 0
	if base.B2i32(aa == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	p = c
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	an = m.G1
	if an == 1 {
		goto i
	}
	r = q
	goto g
j:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = O
	f = P
	k = Q
	goto k
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	q = 0
	goto a
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Z
	goto o
p:
	o = 0
	m.StepsLeft = b - 1
	ab = Fn4007(m, g, c, f, o)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto s
	}
	p = ab
	goto q
r:
	q = p
	goto a
h:
	m.StepsLeft = b
	return r
}
func Fn5168(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(f+28)))
		if e == d {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = g
		}
	}
	return b + 196
}
func Fn5169(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[23]))
		e = *(*int32)(unsafe.Add(a, uint32(f+28)))
		if e == d {
			b = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = g
		}
	}
	return b + 200
}
func Fn5170(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+564)))
	return c
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, b, l, n, e, f, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	c = 8
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	j = *(*int32)(unsafe.Add(a, uint32(i+c)))
	d = 12
	k = *(*int32)(unsafe.Add(a, uint32(j+d)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+d)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if l&4064 != 0 {
		e = b + 8
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = n
	}
	f = 4
	g = l1 + f
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o - f
	p = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	return p
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if l0&255 != 14 {
		goto c
	}
b:
	b = 2
a:
	return b
c:
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l0&3 != 0 {
		b = a
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&31 != 20 {
		b = a
		goto a
	}
	goto b
	goto b
}
func Fn5298(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(l0)))
			if d&31 != 26 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0+16)))
				if e != 2 {
					a = b
				} else {
					if d&65536 != 0 {
						a = b
					} else {
						f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
						a = f
					}
				}
			}
		}
	}
	return a
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[39])))
		c = f<<2 + 32
	} else {
		c = 32
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(12)<<(uint(b)%32)))
	return 0
}
func Fn5302(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, e, j, k, f, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[0]))
		if g != 0 {
			h = *(*int32)(unsafe.Add(b, uint32(g+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, d)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				i = h + 4
				e = *(*int32)(unsafe.Add(b, uint32(i)))
				if uint32(e) < uint32(c) {
					j = e
				} else {
					j = c
				}
				*(*int32)(unsafe.Add(b, uint32(i))) = e - j
				k = h + 632
				f = *(*int32)(unsafe.Add(b, uint32(k)))
				if uint32(f) < uint32(c) {
					l = f
				} else {
					l = c
				}
				*(*int32)(unsafe.Add(b, uint32(k))) = f - l
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn5303(m *base.Module, l0 int32) int32 {
	return 4108
}
func Fn5305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, h, w, i, j, k, x, l, n, c, d, o, e, f, p int32
	var y, q, r, s, t, g int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	h = v + u
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = h + w
	j = int32(uint32(i*-862048943)>>15) | i*1520566272 ^ h
	k = int32(uint32(j*461845907)>>21) | j*967612416
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = k + x
	n = int32(uint32(l*-862048943)>>15) | l*1520566272 ^ k
	c = int32(uint32(n*461845907)>>21) | n*967612416
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		g = c
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if o <= 0 {
			g = c
		} else {
			e = d + 8
			f = c
			p = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				y = *(*int32)(unsafe.Add(a, uint32(e)))
				q = f + y
				r = int32(uint32(q*-862048943)>>15) | q*1520566272 ^ f
				s = int32(uint32(r*461845907)>>21) | r*967612416
				t = p - 1
				if t != 0 {
					e = e + 4
					f = s
					p = t
					continue
				}
				break
				break
			}
			g = s
		}
	}
	m.StepsLeft = b
	return g
}
func Fn5306(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, C, D, c, d, f, E, F, n, b, g, o, p, q, r, s int32
	var h, t, u, i, v, w, G, x, y, j, H, z, A, k, I, B int32
	var J, e int32
	var K, L, N int64
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D&128 != 0 {
		e = l
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		e = l
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f != n {
		goto c
	}
	b = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(g+88)))
	p = *(*int32)(unsafe.Add(a, uint32(g+96)))
	switch p {
	case 0:
		z = p
		goto e
	case 1:
		j = o
		goto f
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+100)))
	if b <= 53 {
		goto g
	}
	h = b - 54
	t = q + int32(uint32(h)>>9)*80
	u = t + 48
	i = int32(uint32(h)>>6) & 7
	if i != 0 {
		goto h
	}
	w = 0
i:
	N = *(*int64)(unsafe.Add(a, uint32(u+i<<3+16)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	x = base.I32_wrap_i64(base.I64_popcnt(N<<(uint(base.I64_extend_i32_u(h^-1))%64))) + (G + w)
j:
	y = 12
	j = o + x*y - y
f:
	if j == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	z = H
e:
	A = z
l:
	k = A
m:
	if k != 0 {
		e = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = I
n:
	J = *(*int32)(unsafe.Add(a, uint32(B - -64)))
	e = J
a:
	return e
b:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 0 {
		B = d
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	k = F
	goto m
c:
	b = (f-n)>>2 - 1
	goto d
g:
	r = 9
	s = base.I32_div_s(b, r)
	K = *(*int64)(unsafe.Add(a, uint32(q+s<<3)))
	x = base.I32_wrap_i64(int64(uint64(K)>>(uint(base.I64_extend_i32_u((b-s*r)*7))%64))) & 127
	goto j
h:
	L = *(*int64)(unsafe.Add(a, uint32(t+56)))
	v = 9
	w = base.I32_wrap_i64(int64(uint64(L)>>(uint(base.I64_extend_i32_u(i*v-v))%64))) & 511
	goto i
k:
	A = 0
	goto l
}
func Fn5307(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, d, c, e, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g&31 != 12 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(h-1) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d == 0 {
		goto a
	}
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 17213940 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if e != 0 {
		c = e
		goto b
	}
a:
	f = 0
d:
	m.StepsLeft = a
	return f
c:
	f = 1
	goto d
}
func Fn5311(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, d, c, e, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g&31 != 12 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if 2 < uint32(h-1) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d == 0 {
		goto a
	}
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 17213976 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if e != 0 {
		c = e
		goto b
	}
a:
	f = 0
d:
	m.StepsLeft = a
	return f
c:
	f = 1
	goto d
}
func Fn5319(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, aa, ab, l, ac, ad, ae, af, ag, ah, ai, aj int32
	var C, w, ak, al, am, an, ao, n, ap, aq, ar, as, e, c, d, D int32
	var at, au, av, aw, ax, ay, az, f, aA, E, F, g, aB, x, h, aC int32
	var G, H, aD, aE, i, aF, aG, j, k, aH, I, aI, J, aJ, o, aK int32
	var p, aL, K, aM, aN, y, aO, L, N, z, O, aP, P, Q, R, S int32
	var aQ, aR, A, aS, aT, aU, q, r, s, t, u, aV, aW, aX, aY, aZ int32
	var a0, v, a1, a2, a3, B, a4, T, a5, a6, a7, a8, a9, ba, U, bb int32
	var bc, bd, be, bf int32
	V = m.G1
	if V == 2 {
		goto d
	}
	l = l0
e:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto f
	}
	C = 0
g:
	if base.B2i32(ac == 0)|base.B2i32(C == 0) != 0 {
		goto h
	}
	T = l
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + U
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = l
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + U
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	C = aj
	goto g
h:
	w = 0
	ak = m.G1
	if ak == 2 {
		goto l
	}
	e = l
	c = 24
	d = 17213976
	D = w
m:
	at = m.G1
	if at == 2 {
		goto n
	}
	f = w
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	F = w
	g = D
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	h = g
s:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(f == G) != 0 {
		goto t
	}
	i = d
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	j = i
	k = h
c:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	o = j
x:
	aK = m.G1
	if aK != 0 {
		goto y
	}
	p = o + 16
z:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	y = c
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
D:
	L = p
	N = y
	z = o
	O = k
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	P = L
	Q = N
	R = z
	S = O
G:
	aQ = m.G1
	if aQ == 0 {
		goto H
	}
	A = P
I:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 3) != 0 {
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
b:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	T = B
	goto i
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = ap
	c = aq
	d = ar
	D = as
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	B = 0
	goto b
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	f = az
	goto o
p:
	E = *(*int32)(unsafe.Add(a, uint32(d+32)))
	F = base.B2i32(E&2 == 0)
	g = E
	goto q
r:
	if F != 0 {
		j = d
		k = g
		goto c
	}
	if g&1 == 0 {
		P = e
		Q = c
		R = d
		S = g
		goto G
	}
	x = c + 16
	if 320 < uint32(x) {
		j = d
		k = x
		goto c
	}
	h = x
	goto s
t:
	H = 0
	m.StepsLeft = b - 1
	aD = Fn1446(m, e, 2, H, d, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = e
		r = c
		s = d
		t = h
		u = H
		goto a
	}
	i = aD
	goto u
v:
	aG = base.B2i32(c == 0)
	if c == 0 {
		L = aG
		N = c
		z = i
		O = h
		goto E
	}
	base.MemoryFill(m, i+16, int32(0), c)
	B = i
	goto b
w:
	I = 0
	m.StepsLeft = b - 1
	aI = Fn1446(m, e, I, I, j, 20)
	a = m.M
	b = m.StepsLeft
	J = 1
	aJ = m.G1
	if aJ == J {
		q = e
		r = c
		s = j
		t = k
		u = J
		goto a
	}
	o = aI
	goto x
y:
	p = e
	goto z
A:
	K = 1
	m.StepsLeft = b - 1
	aM = Fn1441(m, K, c)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == K {
		q = p
		r = c
		s = o
		t = k
		u = 2
		goto a
	}
	y = aM
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	goto D
F:
	B = z
	goto b
H:
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	A = aR
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		q = A
		r = Q
		s = R
		t = S
		u = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b
	return T
}
func Fn5320(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5314(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5334(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn1466(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn5335(m *base.Module, l0 int32) {
	c := m.M
	var d, a, e, f, b int32
	d = l0 + 4
	a = *(*int32)(unsafe.Add(c, uint32(d)))
	if a == 0 {
		b = a
	} else {
		if a&3 != 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(a)))
			if e&31 != 30 {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(c, uint32(a+8)))
				b = f
			}
		}
	}
	*(*int32)(unsafe.Add(c, uint32(d))) = b
	return
}
func Fn5337(m *base.Module, l0 int32) {
	g := m.StepsLeft
	a := m.M
	var l, f, n, o, c, s, t, h, b, u, v, i, p, q, d, w int32
	var x, j, r, e, y, z, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		f = l0 + 16
		n = l
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			o = f - 4
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			if c == 0 {
				h = c
			} else {
				if c&3 != 0 {
					h = c
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(c)))
					if s&31 != 30 {
						h = c
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(c+8)))
						h = t
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(o))) = h
			b = *(*int32)(unsafe.Add(a, uint32(f)))
			if b != 0 {
				if b == 0 {
					i = b
				} else {
					if b&3 != 0 {
						i = b
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(b)))
						if u&31 != 30 {
							i = b
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(b+8)))
							i = v
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(f))) = i
			} else {
			}
			p = n - 1
			if p != 0 {
				f = f + 12
				n = p
				continue
			}
			break
			break
		}
	} else {
	}
	q = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		j = d
	} else {
		if d&3 != 0 {
			j = d
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)))
			if w&31 != 30 {
				j = d
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(d+8)))
				j = x
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	r = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		k = e
	} else {
		if e&3 != 0 {
			k = e
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(e)))
			if y&31 != 30 {
				k = e
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(e+8)))
				k = z
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	m.StepsLeft = g
	return
}
func Fn5342(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d, f int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b = c + 36
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	} else {
	}
	return
}
func Fn5344(m *base.Module) {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = b + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	} else {
	}
	return
}
func Fn5345(m *base.Module) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[33]))
	if a == 0 {
	} else {
	}
	return
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, h, u, v, i, w, x, y, e, j, c, k, z, l, n, o int32
	var d, p, f, q, r, g, s int32
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(t+552)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	if u&8 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2&-65536)))
	i = l2 & 65535
	w = base.I32_div_u_s(i, int32(640))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<2+456)))
	y = base.I32_div_u_s(i, int32(20))
	if int32(uint32(x)>>(uint(y)%32))&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+1160)))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto a
	}
	c = e + 8
	k = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
a:
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return 0
d:
	l = k - 1
	if l == 0 {
		goto a
	}
	c = c + 4
	k = l
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(n+552)))
	m.StepsLeft = b - 1
	d = Fn6057(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	p = o + 4
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f) < uint32(d) {
		goto f
	}
	q = d
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = f - q
	r = o + 632
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(g) < uint32(d) {
		goto h
	}
	s = d
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = g - s
	goto b
f:
	q = f
	goto g
h:
	s = g
	goto i
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn6057(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
			if c == 0 {
			} else {
				h = g + 4
				d = *(*int32)(unsafe.Add(b, uint32(h)))
				if uint32(d) < uint32(c) {
					i = d
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = d - i
				j = g + 632
				e = *(*int32)(unsafe.Add(b, uint32(j)))
				if uint32(e) < uint32(c) {
					k = e
				} else {
					k = c
				}
				*(*int32)(unsafe.Add(b, uint32(j))) = e - k
			}
		} else {
			m.StepsLeft = a - 1
			Fn6053(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn5420(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[39])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<3
}
func Fn5423(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)))
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b != 10 {
		goto a
	}
	if a == 10 {
		return base.B2i32(l0 != l1)
	}
a:
	return base.B2i32(a != b)
}
func Fn5424(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 3
	return a<<(uint(b)%32) | int32(uint32(a)>>11) ^ int32(uint32(a)>>(uint(b)%32))
}
func Fn5428(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[39])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<2
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, d, l, h, n, o, i, p, c, t, u, f, q, v int32
	var w, g, r, s int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 10 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	s = 2
f:
	m.StepsLeft = b
	return s
d:
	k = *(*int32)(unsafe.Add(a, uint32(j+552)))
	m.StepsLeft = b - 1
	d = Fn6057(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto a
	}
	l = k + 4
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(h) < uint32(d) {
		goto g
	}
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = h - n
	o = k + 632
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(i) < uint32(d) {
		goto i
	}
	p = d
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = i - p
	goto a
g:
	n = h
	goto h
i:
	p = i
	goto j
e:
	if c == 0 {
		f = c
		goto b
	}
	if c&3 != 0 {
		f = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&31 != 30 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = u
b:
	if f != c {
		s = 4
		goto f
	}
	q = 0
	if l1 == q {
		g = l1
		goto c
	}
	if l1&3 != 0 {
		g = l1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v&31 != 30 {
		g = l1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = w
c:
	if g != l1 {
		goto k
	}
	r = q
l:
	m.StepsLeft = b
	return r
k:
	r = 4
	goto l
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, c, j, k, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		d = b
	} else {
		if b&3 != 0 {
			d = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g&31 != 30 {
				d = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+8)))
				d = h
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		e = c
	} else {
		if c&3 != 0 {
			e = c
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if j&31 != 30 {
				e = c
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(c+8)))
				e = k
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return 0
}
func Fn5438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(0 <= a)
}
func Fn5439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	return c & 1
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[69]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32((a-65)&255) < 26)
}
func Fn5442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e, f int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if 0 <= a {
		goto d
	}
	if l1 < 2 {
		goto a
	}
	if a != -114 {
		goto e
	}
b:
	c = 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	if uint32((d+c)&255) <= 161 {
		goto c
	}
	return 2
d:
	return 1
a:
	return 0
c:
	if l1 == 2 {
		goto a
	}
	if a != -113 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+1))))
	if uint32(e) < 161 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0+2))))
	if 94 <= uint32((f+95)&255) {
		goto a
	}
	return 3
e:
	if uint32((a+1)&255) < 162 {
		goto c
	}
	goto b
	goto b
}
func Fn5443(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = 0
	b = int32(*(*int8)(unsafe.Add(d, uint32(l0))))
	if a <= b {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[69]))))
		c = e & 1
	} else {
		c = a
	}
	return c
}
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, f, c, d int32
	a = 0
	b = int32(*(*int8)(unsafe.Add(e, uint32(l0))))
	if a <= b {
		f = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[69]))))
		c = 1
		d = int32(uint32(f)>>(uint(c)%32)) & c
	} else {
		d = a
	}
	return d
}
func Fn5445(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, e, c, f, d, b int32
	a = 0
	e = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	c = base.I32_extend8_s(e)
	if !(c < a) {
		return base.B2i32(uint32((c-65)&255) < 26)
	}
	if l1 < 2 {
		b = a
		goto a
	}
	if c != -114 {
		goto b
	}
c:
	f = 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(l0+f))))
	if uint32((d+f)&255) < 162 {
		b = a
		goto a
	}
	switch e - 163 {
	case 0:
		goto d
	default:
		b = a
	case 3:
		goto e
	case 4:
		goto f
	}
a:
	return b
b:
	if uint32((c+1)&255) < 162 {
		b = a
		goto a
	}
	goto c
f:
	b = base.B2i32(d < -62)
	goto a
e:
	if -71 <= d {
		b = a
		goto a
	}
	return 1
d:
	if 26 <= uint32((d+63)&255) {
		b = a
		goto a
	}
	return 1
}
func Fn5446(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 1
	a = int32(*(*int8)(unsafe.Add(e, uint32(l0))))
	if 0 <= a {
		b = c
		goto a
	}
	if uint32((a+95)&255) < 63 {
		b = c
		goto a
	}
	if l1 < 2 {
		goto b
	}
	if base.B2i32(a != -128)&base.B2i32(uint32(a) < 4294967200) == 0 {
		goto d
	}
c:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0+1))))
	if d == 127 {
		goto b
	}
	if 66 < uint32((d+3)&255) {
		b = 2
		goto a
	}
b:
	b = 0
a:
	return b
d:
	if 28 < uint32((a+32)&255) {
		goto b
	}
	goto c
	goto c
}
func Fn5447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if 0 <= a {
		goto b
	}
	if uint32((a+95)&255) < 63 {
		goto b
	}
	if l1 < 2 {
		goto a
	}
	if base.B2i32(a != -128)&base.B2i32(uint32(a) < 4294967200) == 0 {
		goto c
	}
d:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+1))))
	if c == 127 {
		goto a
	}
	if uint32((c+3)&255) <= 66 {
		goto a
	}
	return 2
b:
	if a < 0 {
		goto e
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))))
	return d & 1
a:
	return 0
c:
	if 28 < uint32((a+32)&255) {
		goto a
	}
	goto d
e:
	return 1
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, e, d int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if 0 <= a {
		goto b
	}
	if uint32((a+95)&255) < 63 {
		goto b
	}
	if l1 < 2 {
		goto a
	}
	if base.B2i32(a != -128)&base.B2i32(uint32(a) < 4294967200) == 0 {
		goto c
	}
d:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+1))))
	if c == 127 {
		goto a
	}
	if uint32((c+3)&255) <= 66 {
		goto a
	}
	return 2
b:
	if a < 0 {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))))
	d = 1
	return int32(uint32(e)>>(uint(d)%32)) & d
a:
	return 0
c:
	if 28 < uint32((a+32)&255) {
		goto a
	}
	goto d
e:
	return 1
}
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*int8)(unsafe.Add(e, uint32(l0))))
	if 0 <= b {
		a = 1
		goto a
	}
	if l1 < 2 {
		goto b
	}
	if uint32((b+1)&255) < 162 {
		goto b
	}
	c = 2
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0+1))))
	if 192 < uint32((d-127)&255) {
		a = c
		goto a
	}
	if 161 < uint32((d+1)&255) {
		a = c
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn5451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, b, f, g, l, c, n, o, p, q, r, d, h, i, j int32
	var s, t int32
	k = m.G0
	e = k - 16
	m.G0 = e
	b = e + 12
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto f
	}
	if l1 < 2 {
		goto d
	}
	if 29 < uint32((g+62)&255) {
		goto d
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if -65 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	return t
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto b
d:
	if 6 <= l1 {
		goto g
	}
	if l1 < 3 {
		goto c
	}
	switch f - 224 {
	case 0:
		goto e
	default:
	case 13:
		goto h
	}
i:
	if 14 < uint32((g+31)&255) {
		goto c
	}
j:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if 0 <= h {
		goto c
	}
	j = h
k:
	if 191 < uint32(j&255) {
		goto c
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if !(-65 < s) {
		*(*int32)(unsafe.Add(a, uint32(b))) = 3
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto b
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if uint32(i) <= 159 {
		goto c
	}
	j = i
	goto k
a:
	if d&224 != 160 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	goto b
g:
	switch f - 224 {
	case 0:
		goto e
	default:
		goto i
	case 13:
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if c&240 != 160 {
		d = c
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -65 < n {
		d = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if o != 237 {
		d = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if p&240 != 176 {
		d = c
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0+5))))
	if -65 < q {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	d = r
	goto a
}
func Fn5456(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, c, d, e, a int32
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if uint32(b) < 129 {
		a = 1
		goto a
	}
	if l1 < 2 {
		goto b
	}
	if b == 255 {
		goto b
	}
	c = 2
	d = 1
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l0+d))))
	if 129 < uint32((e+d)&255) {
		a = c
		goto a
	}
	if 229 < uint32((e&-33-91)&255) {
		a = c
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn5458(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d int32
	a = int32(*(*int8)(unsafe.Add(c, uint32(l0))))
	if 0 <= a {
		goto b
	}
	if l1 < 2 {
		goto a
	}
	if uint32((a+1)&255) < 162 {
		goto a
	}
	b = 1
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if uint32((d+b)&255) <= 161 {
		goto a
	}
	return 2
b:
	return 1
a:
	return 0
}
func Fn5459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= b {
		goto c
	}
	if l1 < 2 {
		goto b
	}
	if uint32((b+1)&255) < 162 {
		goto b
	}
	c = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((d+c)&255) < 162 {
		goto a
	}
	return 2
c:
	return 1
a:
	return 0
b:
	if l1 < 4 {
		goto a
	}
	if b != -114 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if 15 < uint32((e+95)&255) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if uint32((f+1)&255) < 162 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if uint32((g+1)&255) <= 161 {
		goto a
	}
	return 4
}
func Fn5462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))))
	return c & 1
}
func Fn5463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[70]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))))
	return c & 1
}
func Fn5466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[71]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))))
	return c & 1
}
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[72]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))))
	return c & 1
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[73]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
	return c & 1
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[74]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	return c & 1
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[75]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))))
	return c & 1
}
func Fn5480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[76]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))))
	return c & 1
}
func Fn5483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[77]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))))
	return c & 1
}
func Fn5485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	return c & 1
}
func Fn5488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	return c & 1
}
func Fn5490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[80]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	return c & 1
}
func Fn5493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	return c & 1
}
func Fn5496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	return c & 1
}
func Fn5499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[83]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))))
	return c & 1
}
func Fn5502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[84]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	return c & 1
}
func Fn5505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[85]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	return c & 1
}
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[86]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))))
	return c & 1
}
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[87]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	return c & 1
}
func Fn5514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))))
	return c & 1
}
func Fn5517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	return c & 1
}
func Fn5520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[90]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn5521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	return int32(uint32(c&4) >> 2)
}
func Fn5524(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if d != 0 {
		c = l0 + 8
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		m.StepsLeft = a - 1
		Fn6053(m, e)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5527(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 - 1) & 65535
	if uint32(a) <= 150 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[91])))
		b = c
	} else {
		b = 16938476
	}
	return b
}
func Fn5528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2291
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	return
}
func Fn5529(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var h, x, e, y, f, z, l, g, A, i, c, n, o, p, q, j int32
	var r, s, t, k, u, v, B, d, w int32
	h = l0 + 8
	if l1&3 == 0 {
		c = l1
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if x == 0 {
		goto c
	}
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if y == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	l = 3
	g = l1 + l
	if g&l == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
a:
	n = c - 5
	o = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto d
	}
	t = q
	k = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B != 0 {
		t = v
		k = k + u
		goto e
	}
	d = v
b:
	w = d - l1
f:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(h))) = l1
	m.StepsLeft = a
	return
c:
	w = 0
	goto f
}
func Fn5530(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var h, x, e, y, f, z, l, g, A, i, c, n, o, p, q, j int32
	var r, s, t, k, u, v, B, d, w int32
	h = l0 + 24
	if l1&3 == 0 {
		c = l1
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if x == 0 {
		goto c
	}
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if y == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if z == 0 {
		d = f
		goto b
	}
	l = 3
	g = l1 + l
	if g&l == 0 {
		c = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 0 {
		d = g
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
a:
	n = c - 5
	o = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto d
	}
	t = q
	k = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B != 0 {
		t = v
		k = k + u
		goto e
	}
	d = v
b:
	w = d - l1
f:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(h))) = l1
	m.StepsLeft = a
	return
c:
	w = 0
	goto f
}
func Fn5531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l1
	return
}
func Fn5532(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l1 != 0 {
		a = 1
	} else {
		a = -1
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+49))) = uint8(a)
	return
}
func Fn5533(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn5534(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn5535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g, h, b, c, j int32
	var i int64
	*(*int32)(unsafe.Add(d, uint32(l0+36))) = l1
	e = 12
	f = 0
	if l1 == f {
		b = f
	} else {
		i = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(e)
		g = base.I32_wrap_i64(i)
		if uint32(l1|e) < 65536 {
			b = g
		} else {
			if base.I32_wrap_i64(int64(uint64(i)>>32)) != 0 {
				h = -1
			} else {
				h = g
			}
			b = h
		}
	}
	m.StepsLeft = a - 1
	c = Fn6052(m, b)
	d = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(d, uint32(c-4))))
		if j&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	*(*int32)(unsafe.Add(d, uint32(l0+40))) = c
	m.StepsLeft = a
	return base.B2i32(c != 0)
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g, h, b, c, k, i int32
	var j int64
	*(*int32)(unsafe.Add(d, uint32(l0))) = l1
	e = 12
	f = 0
	if l1 == f {
		b = f
	} else {
		j = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(e)
		g = base.I32_wrap_i64(j)
		if uint32(l1|e) < 65536 {
			b = g
		} else {
			if base.I32_wrap_i64(int64(uint64(j)>>32)) != 0 {
				h = -1
			} else {
				h = g
			}
			b = h
		}
	}
	m.StepsLeft = a - 1
	c = Fn6052(m, b)
	d = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c-4))))
		if k&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	i = 0
	*(*uint8)(unsafe.Add(d, uint32(l0+8))) = uint8(i)
	*(*int32)(unsafe.Add(d, uint32(l0+4))) = c
	m.StepsLeft = a
	return base.B2i32(c != i)
}
func Fn5537(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn5538(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, p, f, q, d, r, c, s, g, e, h, t, i, u int32
	var v, j, w, x, k, y, z int32
	l = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if l == 2 {
		n = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		m.StepsLeft = a - 1
		Fn6053(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	if o == 2 {
		p = *(*int32)(unsafe.Add(b, uint32(l0+24)))
		m.StepsLeft = a - 1
		Fn6053(m, p)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = l0 + 36
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	if q != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			r = *(*int32)(unsafe.Add(b, uint32(l0+40)))
			c = r + d*12
			s = *(*int32)(unsafe.Add(b, uint32(c)))
			if s != 0 {
				g = 0
				e = g
				h = g
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					t = *(*int32)(unsafe.Add(b, uint32(c+4)))
					i = t + e
					u = *(*int32)(unsafe.Add(b, uint32(i+8)))
					if u == 2 {
						v = *(*int32)(unsafe.Add(b, uint32(i)))
						m.StepsLeft = a - 1
						Fn6053(m, v)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					j = h + 1
					w = *(*int32)(unsafe.Add(b, uint32(c)))
					if uint32(j) < uint32(w) {
						e = e + 12
						h = j
						continue
					}
					break
					break
				}
			} else {
			}
			x = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn6053(m, x)
			b = m.M
			a = m.StepsLeft
			k = d + 1
			y = *(*int32)(unsafe.Add(b, uint32(f)))
			if uint32(k) < uint32(y) {
				d = k
				continue
			}
			break
			break
		}
	} else {
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0+40)))
	m.StepsLeft = a - 1
	Fn6053(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5542(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = l1
	m.StepsLeft = a - 1
	c = Fn6052(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = c
	m.StepsLeft = a
	return
}
func Fn5543(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4398046511104
	m.StepsLeft = a - 1
	c = Fn6052(m, 1024)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = c
	m.StepsLeft = a
	return base.B2i32(c != 0)
}
func Fn5544(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, o, i, d, j, e, k, l, p, g, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = h + l1
	f = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	if f == 0 {
		goto c
	}
	d = f
d:
	if uint32(d) < uint32(c) {
		goto e
	}
	k = d
f:
	l = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	g = Fn6055(m, p, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l))) = g
	if g == 0 {
		goto a
	}
	n = g
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, n+h, int32(0), l1)
a:
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	n = o
	goto g
c:
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = i
	d = i
	goto d
e:
	j = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j << 1
	if uint32(e) < uint32(c) {
		j = e
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = e
	k = e
	goto f
}
func Fn5546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, o, i, d, j, e, k, l, p, g, n int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = h + l2
	f = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if uint32(c) <= uint32(f) {
		goto b
	}
	if f == 0 {
		goto c
	}
	d = f
d:
	if uint32(d) < uint32(c) {
		goto e
	}
	k = d
f:
	l = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	g = Fn6055(m, p, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l))) = g
	if g == 0 {
		goto a
	}
	n = g
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, n+h, l1, l2)
a:
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	n = o
	goto g
c:
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = i
	d = i
	goto d
e:
	j = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j << 1
	if uint32(e) < uint32(c) {
		j = e
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = e
	k = e
	goto f
}
func Fn5547(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, c, f, p, i, d, j, e, k, l, q, g, n int32
	o = l1
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = h + 1
	f = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if uint32(c) <= uint32(f) {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	k = d
e:
	l = l0 + 8
	q = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	g = Fn6055(m, q, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l))) = g
	if g == 0 {
		goto f
	}
	n = g
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*uint8)(unsafe.Add(b, uint32(n+h))) = uint8(o)
f:
	m.StepsLeft = a
	return
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	n = p
	goto g
b:
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = i
	d = i
	goto c
d:
	j = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j << 1
	if uint32(e) < uint32(c) {
		j = e
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = e
	k = e
	goto e
}
func Fn5552(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var y, c, f, S, z, j, A, B, k, T, C, l, D, E, n, U int32
	var t, o, F, G, p, V, H, I, a, b, g, W, q, u, X, J int32
	var K, L, N, v, w, r, h, i, s, O, Y, P, Q, x, R int32
	y = 0
	c = *(*int32)(unsafe.Add(e, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(e, uint32(l0)))
	if c&3 == y {
		goto c
	}
	if f == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if S == l1&255 {
		goto f
	}
	z = 1
	j = f - z
	A = 0
	B = base.B2i32(j != A)
	k = c + z
	if k&3 == A {
		a = k
		b = j
		g = B
		goto a
	}
	if j == 0 {
		a = k
		b = j
		g = B
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if T == l1&255 {
		h = k
		i = j
		goto b
	}
	C = 2
	l = f - C
	D = 0
	E = base.B2i32(l != D)
	n = c + C
	if n&3 == D {
		a = n
		b = l
		g = E
		goto a
	}
	if l == 0 {
		a = n
		b = l
		g = E
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if U == l1&255 {
		h = n
		i = l
		goto b
	}
	t = 3
	o = f - t
	F = 0
	G = base.B2i32(o != F)
	p = c + t
	if p&t == F {
		a = p
		b = o
		g = G
		goto a
	}
	if o == 0 {
		a = p
		b = o
		g = G
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(e, uint32(p))))
	if V == l1&255 {
		h = p
		i = o
		goto b
	}
	H = 4
	I = f - H
	a = c + H
	b = I
	g = base.B2i32(I != 0)
a:
	if g == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if W == l1&255 {
		w = a
		r = b
		goto e
	}
	if uint32(b) < 4 {
		w = a
		r = b
		goto e
	}
	q = a
	u = b
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	X = *(*int32)(unsafe.Add(e, uint32(q)))
	J = X ^ l1&255*16843009
	K = -2139062144
	if (16843008-J|J)&K != K {
		h = q
		i = u
		goto b
	}
	L = 4
	N = q + L
	v = u - L
	if 3 < uint32(v) {
		q = N
		u = v
		goto g
	}
	w = N
	r = v
e:
	if r == 0 {
		goto d
	}
	h = w
	i = r
b:
	s = h
	O = i
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = int32(*(*uint8)(unsafe.Add(e, uint32(s))))
	if l1&255 == Y {
		goto i
	}
	P = 1
	Q = O - P
	if Q != 0 {
		s = s + P
		O = Q
		goto h
	}
d:
	x = 0
j:
	if x != 0 {
		goto k
	}
	R = -1
l:
	m.StepsLeft = d
	return R
c:
	a = c
	b = f
	g = base.B2i32(f != y)
	goto a
f:
	h = c
	i = f
	goto b
i:
	x = s
	goto j
k:
	R = x - c
	goto l
}
func Fn5553(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	Fn6053(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[92]))))
	if h&2 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn5555(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[92]))))
	return a & 1
}
func Fn5556(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[92]))))
	return int32(uint32(a&2) >> 1)
}
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[93]))))
	if n&8 == 0 {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn5558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, f, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	if uint32((f-58)&255) < 246 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[93]))))
	if n&32 == 0 {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn5560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[93]))))
	if h&64 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn5561(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn5562(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn5563(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[93]))))
	return int32(uint32(a&64) >> 6)
}
func Fn5564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, l, d, i, n, e, o, j, f, k int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(g) < uint32(c) {
		goto a
	}
	if c != 0 {
		goto b
	}
	d = 8
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	i = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	e = Fn6055(m, n, d<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = e
	f = o
e:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + k
	*(*int32)(unsafe.Add(a, uint32(j+f<<2))) = l1
	m.StepsLeft = b
	return k
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = l
	f = g
	goto e
b:
	d = c << 1
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn5565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, g, b, c, f, h int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	if e == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	b = g
	c = e - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(d, uint32(b)))
	h = base.B2i32(f == l1)
	if f == l1 {
		goto c
	}
	if c != 0 {
		b = b + 4
		c = c - 1
		goto b
	}
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
}
func Fn5566(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn6053(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5577(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn6053(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn5585(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if e == 2 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		d = Fn6052(m, c)
		b = m.M
		a = m.StepsLeft
		if d == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(l0))) = d
			*(*int32)(unsafe.Add(b, uint32(l0+8))) = 2
			if c == 0 {
			} else {
				base.MemoryCopy(m, d, f, c)
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn5586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, n, o, d, e, i, p, q, j, f, k, l int32
	g = 4
	c = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	h = *(*int32)(unsafe.Add(b, uint32(l1+g)))
	if uint32(c) < uint32(h) {
		goto b
	}
	if uint32(h) < uint32(c) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != 0 {
		goto d
	}
a:
	l = 0
e:
	m.StepsLeft = a
	return l
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return 1
d:
	d = n
	e = o
	i = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = p - q
	if j != 0 {
		l = j
		goto e
	}
	f = 1
	k = i - f
	if k != 0 {
		d = d + f
		e = e + f
		i = k
		goto f
	}
	goto a
	goto a
}
func Fn5587(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 2 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn6053(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var d, e, g, b, c, h, i, j, f, k, l int32
	if l2 == 0 {
		goto b
	}
	d = l0
	e = l1
	g = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	if b == 0 {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if c == 0 {
		l = b
		goto a
	}
	if uint32((b-65)&255) < 26 {
		goto e
	}
	h = b
f:
	if uint32((c-65)&255) < 26 {
		goto g
	}
	i = c
h:
	j = h - i
	if j != 0 {
		l = j
		goto a
	}
	f = 1
	k = g - f
	if k != 0 {
		d = d + f
		e = e + f
		g = k
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return l
d:
	m.StepsLeft = a
	return 0
e:
	h = b | 32
	goto f
g:
	i = c | 32
	goto h
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return
}
func Fn5593(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if d != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = *(*int32)(unsafe.Add(b, uint32(c)))
			f = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
			if f == 1 {
				g = *(*int32)(unsafe.Add(b, uint32(c+16)))
				m.StepsLeft = a - 1
				Fn6053(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn6053(m, c)
			b = m.M
			a = m.StepsLeft
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b int32
	var c, d float64
	a = 16
	c = *(*float64)(unsafe.Add(e, uint32(l1+a)))
	d = *(*float64)(unsafe.Add(e, uint32(l2+a)))
	if base.F64_lt(c, d) != 0 {
		b = -1
	} else {
		b = base.F64_gt(c, d)
	}
	return b
}
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, l, n, o, c, g, h, i, j, k int32
	e = 40
	k = 44
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+k)))
	if uint32(d) < uint32(f) {
		c = -1
	} else {
		if uint32(f) < uint32(d) {
			c = 1
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l1+e)))
			n = *(*int32)(unsafe.Add(a, uint32(l2+e)))
			m.StepsLeft = b - 1
			o = Fn5854(m, l, n, d)
			a = m.M
			b = m.StepsLeft
			c = o
		}
	}
	if c != 0 {
		j = c
	} else {
		g = 2
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1+g))))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(l2+g))))
		j = base.B2i32(uint32(i) < uint32(h)) - base.B2i32(uint32(h) < uint32(i))
	}
	m.StepsLeft = b
	return j
}
func Fn5621(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, f, d, j, g, h int32
	var e int64
	i = l1
	m.StepsLeft = c - 1
	b = Fn6052(m, 32)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		f = l0 + 276
		d = *(*int32)(unsafe.Add(a, uint32(f)))
		if d != 0 {
			j = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
			g = j
		} else {
			g = 0
		}
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(f))) = b
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn5624(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, g, h, i, e, j int32
	d = l0 + 276
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c+12)))
		m.StepsLeft = b - 1
		Fn6053(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if i != 0 {
		e = c + 24
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b - 1
		Fn6053(m, j)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	} else {
	}
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5625(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, e, f, g, i int32
	d = l0 + 176
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		m.StepsLeft = b
		return
	}
	e = c - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if uint32(c) <= 3 {
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = l0 + e*36 + 32
		m.StepsLeft = b
		return
	}
	f = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn6053(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b
	return
}
func Fn5642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, c int32
	b = 0
	if l1 == b {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if f&904 != 0 {
			c = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0+208)))
			g = *(*int32)(unsafe.Add(a, uint32(l0+184)))
			if uint32(d) < uint32(g) {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				e = h
			} else {
				e = b
			}
			i = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[92]))))
			c = i&1 ^ 1
		}
	}
	return c
}
func Fn5698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, j, x, k, e, f, y, h, c, l, z, i, n, o int32
	var p, q, r, A, g, s, B, t, C, D, u, E, F int32
	d = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w != 0 {
		goto c
	}
	j = 8
	x = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = x
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k + 1
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < uint32(f) {
		goto d
	}
	if f != 0 {
		goto e
	}
	h = 4
f:
	if uint32(h) < uint32(f) {
		goto a
	}
	c = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(e) {
		goto h
	}
	l = l0 + 24
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	i = Fn6055(m, z, c<<2)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = n
	p = i
	q = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(p+o<<2))) = l1
a:
	r = 12
	A = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	*(*int32)(unsafe.Add(a, uint32(l0+r))) = A
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if g == 6 {
		goto b
	}
	if g == 65 {
		goto b
	}
	if g == 122 {
		goto b
	}
	s = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	if B&s != 0 {
		goto j
	}
b:
	t = l0 + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	D = C & 65533
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(D)
j:
	if g == 139 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	o = k
	p = y
	q = e
	goto i
e:
	h = f << 1
	goto f
h:
	if 0 <= c {
		c = c << 1
		goto g
	}
	goto a
k:
	u = l0 + 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	F = E | 4
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(F)
	goto l
}
func Fn5707(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, f, c, j, g, h, d int32
	var i int64
	b = 0
	f = *(*int32)(unsafe.Add(e, uint32(l0+280)))
	if f == b {
		d = b
		goto a
	}
	c = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(e, uint32(c)))
	g = j - 12
	if 38 <= uint32(g) {
		goto b
	}
	i = base.I64_extend_i32_u(g)
	if base.I32_wrap_i64(int64(base.Ui64(int64(257949696511))>>(uint(i)%64)))&1 == 0 {
		goto b
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(496)) >> (uint(i) % 64)))
a:
	m.StepsLeft = a
	return d & 1
c:
	d = b
	goto a
b:
	h = *(*int32)(unsafe.Add(e, uint32(c+4)))
	if h != 0 {
		c = h
		goto d
	}
	goto c
	goto c
}
func Fn5739(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, e, k, c, f, g, l, n, h, i, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	e = *(*int32)(unsafe.Add(b, uint32(d+16)))
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	k = *(*int32)(unsafe.Add(b, uint32(d+24)))
	c = k
	f = e<<2 - 4
	g = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == l {
		goto d
	}
	i = 4
	j = g - 1
	if j != 0 {
		c = c + i
		f = f - i
		g = j
		goto c
	}
	goto b
d:
	if g == 1 {
		goto e
	}
	if f != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(b, uint32(d+16)))
	h = n - 1
h:
	*(*int32)(unsafe.Add(b, uint32(d+16))) = h
	m.StepsLeft = a
	return
e:
	h = e - 1
	goto h
f:
	base.MemoryCopy(m, c, c+4, f)
	goto g
}
func Fn5766(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, i, v, j, w, k, e, f, x, g, c, l, y, h, n int32
	var o, p, q, z, r, s, t, A int32
	d = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto b
	}
c:
	j = 12
	w = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = w
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k + 1
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < uint32(f) {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = 4
f:
	if uint32(g) < uint32(f) {
		goto a
	}
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(e) {
		goto h
	}
	l = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	h = Fn6055(m, y, c<<2)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = n
	p = h
	q = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(p+o<<2))) = l1
a:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if z == 139 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	i = 8
	v = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = v
	goto c
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	o = k
	p = x
	q = e
	goto i
e:
	g = f << 1
	goto f
h:
	if 0 <= c {
		c = c << 1
		goto g
	}
	goto a
j:
	r = l0 + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	t = 32
	A = s | (s&t + t)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(A)
	goto k
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, t, l, d, n, e, f, g, o, p, q, h, u, c, i, j int32
	var v, r, s int32
	_ = u
	if 255 < uint32(l0) {
		goto a
	}
	if !(14 < uint32(l1)) {
		k = 1
		t = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[95]))))
		m.StepsLeft = a
		return int32(uint32(t)>>(uint(l1)%32)) & k
	}
a:
	if uint32(l1) <= 644 {
		goto b
	}
	s = -6
c:
	m.StepsLeft = a
	return s
b:
	l = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[94])))
	d = 0
	n = l + 4
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	r = d
g:
	s = r
	goto c
d:
	f = e
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = f + g
	p = 1
	q = int32(uint32(o) >> (uint(p) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(n+(o<<2|4))))
	u = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto i
	}
	c = g
j:
	if uint32(h) < uint32(l0) {
		goto k
	}
	i = q
l:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto h
	}
	j = c
	goto e
i:
	c = q + p
	goto j
k:
	i = f
	goto l
f:
	v = *(*int32)(unsafe.Add(b, uint32(n+j<<3)))
	r = base.B2i32(uint32(v) <= uint32(l0))
	goto g
}
func Fn5845(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if uint32(l0) < 128 {
		return 1
	}
	if uint32(l0) < 2048 {
		return 2
	}
	if uint32(l0) < 65536 {
		return 3
	}
	if uint32(l0) < 1114112 {
		return 4
	}
	if 4294967293 < uint32(l0) {
		a = 1
	} else {
		a = -401
	}
	return a
}
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 644 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, e, d int32
	if uint32(l0) < uint32(l1) {
		goto a
	}
	d = l1
b:
	m.StepsLeft = a
	return d
a:
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b - 1
	if uint32(b) <= uint32(l0) {
		goto d
	}
	e = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	if e < -64 {
		b = c
		goto c
	}
d:
	d = c + 1
	goto b
}
func Fn5851(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, p, h, q, r, i, s, j, k, t, u, v, b int32
	var c, l, n, o int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e == 10 {
		goto a
	}
	i = 1
	if d&255 == i {
		goto b
	}
	b = 0
	c = e
c:
	if c == 13 {
		n = b
		o = i
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b+l3))) = uint8(c)
	l = b + 1
e:
	n = l
	o = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	return n
a:
	f = 1
	g = l0 + f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d&255 != 0 {
		goto f
	}
	h = f
g:
	q = p | h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	r = 10
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(r)
	l = 1
	goto e
f:
	h = 2
	goto g
b:
	s = 10
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(s)
	j = 1
	k = l0 + j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = t | 4
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = j
	c = v
	goto c
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 1 {
		f = 10
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
		b = 1
		c = l0 + b
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		h = g | 4
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
		d = b
	} else {
		d = 0
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return d
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, e, j, k, f, d, g, h int32
	if l2 != 0 {
		goto b
	}
a:
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	b = l0
	c = l1
	e = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	k = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	f = j - k
	if f != 0 {
		h = f
		goto c
	}
	d = 1
	g = e - d
	if g != 0 {
		b = b + d
		c = c + d
		e = g
		goto d
	}
	goto a
	goto a
}
func Fn5857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l0 + 6164
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn5858(m *base.Module) {
	a := m.M
	var e, f, b, c, g, h, i, j, k, l, n, o, d, p, q int32
	e = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if e == 0 {
		f = 17875676
		*(*int32)(unsafe.Add(a, _consts[98])) = f
		b = 17869524
		*(*int32)(unsafe.Add(a, _consts[99])) = 17869532
		c = 1
		*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(c)
		*(*int32)(unsafe.Add(a, _consts[100])) = b
		*(*int32)(unsafe.Add(a, _consts[101])) = b
		m.G1 = c
		m.G2 = b
		g = m.G2
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		i = m.G2
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		if uint32(j) < uint32(h) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			return
		}
	} else {
		m.G1 = 0
		k = m.G2
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		n = m.G2
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		if uint32(o) < uint32(l) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			d = 0
			*(*int32)(unsafe.Add(a, _consts[100])) = d
			*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(d)
			p = *(*int32)(unsafe.Add(a, _consts[99]))
			q = *(*int32)(unsafe.Add(a, _consts[98]))
			*(*int32)(unsafe.Add(a, _consts[31])) = q
			*(*int32)(unsafe.Add(a, _consts[32])) = p
			return
		}
	}
}
func Fn5862(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 17881848
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	return c
}
func Fn5863(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[102])) = 16856623
	return 0
}
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if l1 != c {
		*(*int32)(unsafe.Add(b, _consts[29])) = 28
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	Fn6053(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn5866(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, a, d int32
	if l0&65535 != 0 {
		goto b
	}
	b = 48
	c = l0 + 65536
	if uint32(c) < uint32(l0) {
		a = b
		goto a
	}
	if uint32(base.MemorySize(m)<<16) < uint32(c) {
		a = b
		goto a
	}
	if l1 == 3 {
		d = 0
		goto c
	}
	a = 58
a:
	*(*int32)(unsafe.Add(e, _consts[29])) = a
	d = -1
c:
	return d
b:
	a = 28
	goto a
}
func Fn5868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[29])) = 28
		return 2330
	}
	switch l0 - 9 {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[29])) = 28
		return 2330
	default:
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = l1
		return c
	}
}
func Fn5872(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, n, b, D, f, E, g, F, o, h, G, i, d, p, q, r int32
	var s, j, t, u, v, k, w, x, H, e, y, z, A, B, C, I int32
	l = 17807856
	if 4294967232 <= uint32(l0-65) {
		goto d
	}
	C = l
e:
	I = *(*int32)(unsafe.Add(c, _consts[104]))
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, _consts[104])) = 17882212
c:
	m.StepsLeft = a
	return C
d:
	n = l0
	b = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if D == 0 {
		goto g
	}
	f = b + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if E == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if F == 0 {
		e = g
		goto b
	}
	o = 3
	h = b + o
	if h&o == 0 {
		d = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if G == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	p = d - 5
	q = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(c, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto h
	}
	v = s
	k = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if H != 0 {
		v = x
		k = k + w
		goto i
	}
	e = x
b:
	y = e - b
j:
	z = 1
	A = y + b + z
	B = n - z
	if B != 0 {
		n = B
		b = A
		goto f
	}
	C = A
	goto e
g:
	y = 0
	goto j
	goto c
}
func Fn5887(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn5904(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[105])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn5922(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, d, p, q, r, s int32
	var t, u int32
	e = m.G1
	if e == 2 {
		goto b
	}
	c = 0
c:
	l = m.G1
	if l == 0 {
		goto d
	}
e:
	o = m.G1
	d = 0
	if base.B2i32(o == d)|base.B2i32(c == d) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 4
	m.StepsLeft = b
	return
b:
	f = m.G2
	g = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h - 4
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = k
	goto c
d:
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	if n != -1 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn5923(m)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aj, q, h, ak, i, al, j, am, C, k, an, r, e, D, E int32
	var F, G, s, H, I, J, t, K, L, ao, g, N, ap, O, P, Q int32
	var u, R, S, T, v, U, w, V, x, W, X, d, f, l, Y, Z int32
	var aa, y, ab, ac, z, n, ad, A, o, p, B, ae, af, ag, ah, ai int32
	c = *(*int32)(unsafe.Add(b, _consts[107]))
	if l0 == 0 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if al == 0 {
		g = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if am == 0 {
		g = j
		goto c
	}
	C = 3
	k = c + C
	if k&C == 0 {
		e = k
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if an == 0 {
		g = k
		goto c
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto c
	}
	e = r
b:
	D = e - 5
	E = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	s = E + F
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = s
		goto i
	}
	J = G
	t = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ao != 0 {
		J = L
		t = t + K
		goto j
	}
	g = L
c:
	N = g - c
k:
	if uint32(l1) < uint32(N+1) {
		goto l
	}
	if (c^l0)&3 != 0 {
		goto m
	}
	if c&3 == 0 {
		d = c
		f = l0
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(O)
	if O == 0 {
		goto a
	}
	P = 1
	Q = l0 + P
	u = c + P
	if u&3 == 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(R)
	if R == 0 {
		goto a
	}
	S = 2
	T = l0 + S
	v = c + S
	if v&3 == 0 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(U)
	if U == 0 {
		goto a
	}
	w = 3
	V = l0 + w
	x = c + w
	if x&w == 0 {
		goto p
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(W)
	if W == 0 {
		goto a
	}
	X = 4
	d = c + X
	f = l0 + X
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	Y = -2139062144
	if (16843008-l|l)&Y != Y {
		A = d
		o = l
		p = f
		goto e
	}
	Z = d
	aa = l
	y = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(y))) = aa
	ab = 4
	ac = y + ab
	z = Z + ab
	n = *(*int32)(unsafe.Add(b, uint32(z)))
	ad = -2139062144
	if (16843008-n|n)&ad == ad {
		Z = z
		aa = n
		y = ac
		goto q
	}
	A = z
	o = n
	p = ac
e:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto a
	}
	B = A + 1
	ae = p
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(ah)
	if ah != 0 {
		B = B + af
		ae = ag
		goto r
	}
a:
	ai = l0
s:
	m.StepsLeft = a
	return ai
g:
	m.StepsLeft = a - 1
	aj = Fn6046(m, c)
	b = m.M
	a = m.StepsLeft
	q = aj + 1
	m.StepsLeft = a - 1
	h = Fn6052(m, q)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto f
	}
	if q == 0 {
		goto f
	}
	base.MemoryCopy(m, h, c, q)
f:
	if h != 0 {
		ai = h
		goto s
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = 48
	m.StepsLeft = a
	return 0
h:
	N = 0
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[29])) = 68
	m.StepsLeft = a
	return 0
m:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	A = c
	o = ap
	p = l0
	goto e
n:
	d = u
	f = Q
	goto d
o:
	d = v
	f = T
	goto d
p:
	d = x
	f = V
	goto d
}
func Fn5934(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 52
	return -1
}
func Fn5940(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[104])) = 17882212
	}
	if uint32(l0) <= 76 {
		b = l0
	} else {
		b = 0
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[108]))))
	return d + 17809408
}
func Fn5943(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	} else {
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 17811126
	} else {
	}
	return
}
func Fn5947(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, ac, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, d, I, ad, e, n, J, ae, f, o, K, af int32
	var g, L, b, N, p, O, P, Q, q, R, h, S, ag, r, T, U int32
	var V, W, X, i, ah, Y, Z, ai, aa, s, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(t-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	ab = 0
d:
	m.StepsLeft = c
	return ab
b:
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D != 0 {
		goto e
	}
f:
	if E != 0 {
		goto g
	}
h:
	if F != 0 {
		goto i
	}
j:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + ac
	G = -1
	if uint64(u-67908586878892801) < 18310926899920143615 {
		s = G
		goto a
	}
	v = u - 951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	y = 63
	k = j>>(uint(y)%64) + x
	z = 146097
	A = base.I64_div_s(k, z)
	l = k - A*z
	H = base.I32_wrap_i64(l)
	if l < 0 {
		goto k
	}
	d = H
l:
	I = 36524
	ad = base.I32_div_u_s(d, I)
	if uint32(d-146096) < uint32(I) {
		goto m
	}
	e = ad
n:
	n = e*-36524 + d
	J = 1461
	ae = base.I32_div_s(n, J)
	if uint32(n-36525) < uint32(J) {
		goto o
	}
	f = ae
p:
	o = f*-1461 + n
	K = 365
	af = base.I32_div_s(o, K)
	if uint32(o-1460) < uint32(K) {
		goto q
	}
	g = af
r:
	L = 31
	B = base.I64_rem_s(k+3, int64(7))
	b = g*-365 + o
	N = 0
	if L <= b {
		goto s
	}
	h = N
	S = b
t:
	ag = base.B2i32(9 < uint32(h))
	C = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ag)
	if uint64(C-2147483548) < 18446744069414584320 {
		s = G
		goto a
	}
	r = 0
	T = 306
	if b < T {
		goto u
	}
	U = b - T
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	V = base.I32_wrap_i64(B)
	if B < 0 {
		goto w
	}
	W = V
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + 1
	X = base.I32_wrap_i64(j)
	if j < 0 {
		goto y
	}
	i = X
z:
	ah = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(C) + 100
	Y = 60
	Z = base.I32_div_u_s(i, Y)
	ai = base.I32_rem_u_s(Z, Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	if 9 < uint32(h) {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - Z*60
	s = 0
a:
	if 0 <= s {
		ab = l1
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = 17811126
	goto j
k:
	d = H + 146097
	goto l
m:
	e = 3
	goto n
o:
	f = 24
	goto p
q:
	g = 3
	goto r
s:
	p = N
	O = b
	P = L
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = p + 1
	q = O - P
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[109]))))
	if R <= q {
		p = Q
		O = q
		P = R
		goto C
	}
	h = Q
	S = q
	goto t
u:
	U = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
	goto v
w:
	W = V + 7
	goto x
y:
	i = X + 86400
	goto z
A:
	aa = -10
	goto B
}
func Fn5949(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[29])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[110]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn5965(m *base.Module) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, _consts[104]))
	if b != 0 {
		d = b
	} else {
		c = 17882212
		*(*int32)(unsafe.Add(a, _consts[104])) = c
		d = c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		e = 16889551
	} else {
		e = 16875424
	}
	return e
}
func Fn5968(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn5970(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn5972(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, B, C, D, o, p, q, E, F, d, h, G, H, I, J, K float64
	var i, r, j, s, e, t, u, v, w, x, c, y float64
	var k, l, L, n int64
	var f, z, A int32
	g = base.F64_add(l0, float64(-1416.0996898839683))
	k = base.I64_reinterpret_f64(g)
	f = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if uint32(f-969) < 63 {
		goto c
	}
	if uint32(f) < 969 {
		goto d
	}
	if uint32(f) < 1033 {
		z = 0
		goto b
	}
	if k == -4503599627370496 {
		goto e
	}
	if f == 2047 {
		goto f
	}
	if k < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn5977(m, 0)
	a = m.M
	b = m.StepsLeft
	c = C
a:
	y = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, y), y)
b:
	D = *(*float64)(unsafe.Add(a, _consts[111]))
	o = *(*float64)(unsafe.Add(a, _consts[112]))
	p = base.F64_add(base.F64_mul(g, D), o)
	q = base.F64_sub(p, o)
	E = *(*float64)(unsafe.Add(a, _consts[113]))
	F = *(*float64)(unsafe.Add(a, _consts[114]))
	d = base.F64_add(base.F64_mul(q, E), base.F64_add(base.F64_mul(q, F), g))
	h = base.F64_mul(d, d)
	G = *(*float64)(unsafe.Add(a, _consts[115]))
	H = *(*float64)(unsafe.Add(a, _consts[116]))
	I = *(*float64)(unsafe.Add(a, _consts[117]))
	J = *(*float64)(unsafe.Add(a, _consts[118]))
	l = base.I64_reinterpret_f64(p)
	A = base.I32_wrap_i64(l) << 4 & 2032
	K = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(d, G), H)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(d, I), J)), base.F64_add(K, d)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	n = L + l<<45
	if z == 0 {
		goto h
	}
	x = base.F64_reinterpret_i64(n)
	c = base.F64_add(base.F64_mul(x, i), x)
	goto a
c:
	z = f
	goto b
d:
	c = float64(1)
	goto a
e:
	c = float64(0)
	goto a
f:
	c = base.F64_add(g, float64(1))
	goto a
g:
	m.StepsLeft = b - 1
	B = Fn5976(m, 0)
	a = m.M
	b = m.StepsLeft
	c = B
	goto a
h:
	if l&2147483648 == 0 {
		goto i
	}
	j = base.F64_reinterpret_i64(n + 4602678819172646912)
	s = base.F64_mul(j, i)
	e = base.F64_add(s, j)
	if base.F64_lt(e, float64(1)) != 0 {
		goto j
	}
	v = e
k:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
l:
	c = w
	goto a
i:
	r = base.F64_reinterpret_i64(n - 4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, i), r), float64(5.486124068793689e+303))
	goto l
j:
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(j, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
	goto k
}
func Fn5973(m *base.Module, l0 float64) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var a, C, n, o, D, b, q, E, f, F, G, H, i, I, J, r float64
	var K, L, N, s, e, O, P, af, ag, ah, Q, R, S, ai, aj, j float64
	var t, ak, al, am, an, ao, u, T, v, U, k, V, W, X, Y, Z float64
	var g, ap, aa, ab float64
	var w, x, y, z, aq, A int64
	var p, ac, B, h, l, ad, ae int32
	a = base.F64_abs(l0)
	w = base.I64_reinterpret_f64(a)
	if uint64(w) <= 4604418530035630079 {
		goto g
	}
	if uint64(w) <= 4649454526309335039 {
		goto h
	}
	m.StepsLeft = d - 1
	ap = Fn5978(m, base.F64_add(a, float64(-1416.0996898839683)))
	c = m.M
	d = m.StepsLeft
	aa = float64(2.247116418577895e+307)
	ab = base.F64_mul(base.F64_mul(ap, aa), aa)
i:
	m.StepsLeft = d
	return ab
g:
	if uint64(w) < 4490088828488384512 {
		ab = float64(1)
		goto i
	}
	x = base.I64_reinterpret_f64(a)
	p = base.I32_wrap_i64(int64(uint64(x)>>32)) & 2147483647
	if 1078159482 <= uint32(p) {
		goto j
	}
	if uint32(p) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(p) {
		goto c
	}
	if 0 <= x {
		goto l
	}
	n = float64(-1.9082149292705877e-10)
	B = -1
	o = base.F64_add(a, float64(0.6931471803691238))
d:
	D = base.F64_sub(o, n)
	b = D
	q = base.F64_sub(base.F64_sub(o, D), n)
	h = B
m:
	E = base.F64_mul(b, float64(0.5))
	f = base.F64_mul(b, E)
	F = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	G = base.F64_sub(float64(3), base.F64_mul(F, E))
	H = base.F64_mul(f, base.F64_div(base.F64_sub(F, G), base.F64_sub(float64(6), base.F64_mul(b, G))))
	if h == 0 {
		goto n
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(H, q)), q), f)
	switch h + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	J = base.F64_reinterpret_i64(base.I64_extend_i32_u(h+1023) << 52)
	if 57 <= uint32(h) {
		goto q
	}
	L = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-h) << 52)
	if uint32(h) <= 19 {
		goto r
	}
	N = base.F64_add(base.F64_sub(b, base.F64_add(i, L)), float64(1))
s:
	s = base.F64_mul(N, J)
e:
	e = s
a:
	O = float64(1)
	P = base.F64_add(e, O)
	m.StepsLeft = d
	return base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(P, P)), O)
k:
	if uint32(p) < 1016070144 {
		s = a
		goto e
	}
	b = a
	q = float64(0)
	h = 0
	goto m
c:
	ac = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	C = base.F64_convert_i32_s(ac)
	n = base.F64_mul(C, float64(1.9082149292705877e-10))
	B = ac
	o = base.F64_add(a, base.F64_mul(C, float64(-0.6931471803691238)))
	goto d
j:
	if base.F64_ne(a, a) != 0 {
		s = a
		goto e
	}
	if x < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto c
	}
	e = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	e = float64(-1)
	goto a
l:
	n = float64(1.9082149292705877e-10)
	B = 1
	o = base.F64_add(a, float64(-0.6931471803691238))
	goto d
n:
	e = base.F64_sub(b, base.F64_sub(base.F64_mul(b, H), f))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	I = base.F64_sub(b, i)
	e = base.F64_add(base.F64_add(I, I), float64(1))
	goto a
o:
	e = base.F64_add(base.F64_mul(base.F64_sub(b, i), float64(0.5)), float64(-0.5))
	goto a
u:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	r = base.F64_add(base.F64_sub(b, i), float64(1))
	if h == 1024 {
		goto v
	}
	K = base.F64_mul(r, J)
w:
	e = base.F64_add(K, float64(-1))
	goto a
v:
	K = base.F64_mul(base.F64_add(r, r), float64(8.98846567431158e+307))
	goto w
r:
	N = base.F64_add(base.F64_sub(float64(1), L), base.F64_sub(b, i))
	goto s
h:
	y = base.I64_reinterpret_f64(a)
	l = base.I32_wrap_i64(int64(uint64(y)>>52)) & 2047
	if uint32(l-969) < 63 {
		goto x
	}
	if uint32(l) < 969 {
		goto y
	}
	if uint32(l) < 1033 {
		ad = 0
		goto f
	}
	if y == -4503599627370496 {
		goto z
	}
	if l == 2047 {
		goto A
	}
	if y < 0 {
		goto B
	}
	m.StepsLeft = d - 1
	ag = Fn5977(m, 0)
	c = m.M
	d = m.StepsLeft
	g = ag
b:
	m.StepsLeft = d
	return base.F64_mul(base.F64_add(g, base.F64_div(float64(1), g)), float64(0.5))
f:
	ah = *(*float64)(unsafe.Add(c, _consts[111]))
	Q = *(*float64)(unsafe.Add(c, _consts[112]))
	R = base.F64_add(base.F64_mul(a, ah), Q)
	S = base.F64_sub(R, Q)
	ai = *(*float64)(unsafe.Add(c, _consts[113]))
	aj = *(*float64)(unsafe.Add(c, _consts[114]))
	j = base.F64_add(base.F64_mul(S, ai), base.F64_add(base.F64_mul(S, aj), a))
	t = base.F64_mul(j, j)
	ak = *(*float64)(unsafe.Add(c, _consts[115]))
	al = *(*float64)(unsafe.Add(c, _consts[116]))
	am = *(*float64)(unsafe.Add(c, _consts[117]))
	an = *(*float64)(unsafe.Add(c, _consts[118]))
	z = base.I64_reinterpret_f64(R)
	ae = base.I32_wrap_i64(z) << 4 & 2032
	ao = *(*float64)(unsafe.Add(c, uint32(ae)+uint32(_consts[119])))
	u = base.F64_add(base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(j, ak), al)), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(j, am), an)), base.F64_add(ao, j)))
	aq = *(*int64)(unsafe.Add(c, uint32(ae)+uint32(_consts[120])))
	A = aq + z<<45
	if ad == 0 {
		goto C
	}
	Z = base.F64_reinterpret_i64(A)
	g = base.F64_add(base.F64_mul(Z, u), Z)
	goto b
x:
	ad = l
	goto f
y:
	g = float64(1)
	goto b
z:
	g = float64(0)
	goto b
A:
	g = base.F64_add(a, float64(1))
	goto b
B:
	m.StepsLeft = d - 1
	af = Fn5976(m, 0)
	c = m.M
	d = m.StepsLeft
	g = af
	goto b
C:
	if z&2147483648 == 0 {
		goto D
	}
	v = base.F64_reinterpret_i64(A + 4602678819172646912)
	U = base.F64_mul(v, u)
	k = base.F64_add(U, v)
	if base.F64_lt(k, float64(1)) != 0 {
		goto E
	}
	X = k
F:
	Y = base.F64_mul(X, float64(2.2250738585072014e-308))
G:
	g = Y
	goto b
D:
	T = base.F64_reinterpret_i64(A - 4544132024016830464)
	Y = base.F64_mul(base.F64_add(base.F64_mul(T, u), T), float64(5.486124068793689e+303))
	goto G
E:
	V = float64(1)
	W = base.F64_add(k, V)
	X = base.F64_add(base.F64_add(W, base.F64_add(base.F64_add(U, base.F64_sub(v, k)), base.F64_add(k, base.F64_sub(V, W)))), float64(-1))
	goto F
}
func Fn5975(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn5976(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn5977(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn5982(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h int64
	var i, d, j, e, n, o int32
	var c, p, k, f, l float64
	g = base.I64_reinterpret_f64(l0)
	i = 2047
	d = base.I32_wrap_i64(int64(uint64(g)>>52)) & i
	if d != i {
		goto b
	}
	l = l0
c:
	m.StepsLeft = b
	return l
b:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d - 1022
		l = base.F64_reinterpret_i64(g&-9218868437227405313 | 4602678819172646912)
		goto c
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto d
	}
	c = base.F64_mul(l0, float64(1.8446744073709552e+19))
	h = base.I64_reinterpret_f64(c)
	j = 2047
	e = base.I32_wrap_i64(int64(uint64(h)>>52)) & j
	if e != j {
		goto e
	}
	k = c
f:
	f = k
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + -64
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return l0
e:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e - 1022
		k = base.F64_reinterpret_i64(h&-9218868437227405313 | 4602678819172646912)
		goto f
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		p = Fn5982(m, base.F64_mul(c, float64(1.8446744073709552e+19)), l1)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = n + -64
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = c
	goto a
}
func Fn5985(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn5991(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn5993(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn5994(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if uint32(e) <= 1074 {
		goto b
	}
	h = l0
c:
	return h
b:
	if uint32(e) <= 1021 {
		goto d
	}
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) != 0 {
		goto e
	}
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto a
	}
	c = base.F64_add(f, float64(1))
a:
	if d < 0 {
		goto f
	}
	g = c
g:
	h = g
	goto c
d:
	return base.F64_mul(l0, float64(0))
e:
	c = base.F64_add(base.F64_add(a, b), float64(-1))
	goto a
f:
	g = base.F64_neg(c)
	goto g
}
func Fn5998(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	var h, a, s, i, j, t, c, l, u, d, v, w, x, g, y, z float64
	var n, A, B, C, o, b, G, D, E float64
	var p, q int64
	var k, F, r, e int32
	h = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	p = base.I64_reinterpret_f64(a)
	if uint64(p) <= 4649454526309335039 {
		goto e
	}
	m.StepsLeft = f - 1
	G = Fn5978(m, base.F64_add(a, float64(-1416.0996898839683)))
	f = m.StepsLeft
	D = float64(2.247116418577895e+307)
	E = base.F64_mul(base.F64_add(h, h), base.F64_mul(base.F64_mul(G, D), D))
f:
	m.StepsLeft = f
	return E
e:
	q = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if 1078159482 <= uint32(k) {
		goto g
	}
	if uint32(k) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(k) {
		goto b
	}
	if 0 <= q {
		goto i
	}
	i = float64(-1.9082149292705877e-10)
	r = -1
	j = base.F64_add(a, float64(0.6931471803691238))
c:
	t = base.F64_sub(j, i)
	c = t
	l = base.F64_sub(base.F64_sub(j, t), i)
	e = r
j:
	u = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, u)
	v = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	w = base.F64_sub(float64(3), base.F64_mul(v, u))
	x = base.F64_mul(d, base.F64_div(base.F64_sub(v, w), base.F64_sub(float64(6), base.F64_mul(c, w))))
	if e == 0 {
		goto k
	}
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(x, l)), l), d)
	switch e + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	z = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if 57 <= uint32(e) {
		goto n
	}
	B = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if uint32(e) <= 19 {
		goto o
	}
	C = base.F64_add(base.F64_sub(c, base.F64_add(g, B)), float64(1))
p:
	o = base.F64_mul(C, z)
d:
	b = o
a:
	if uint64(p) <= 4607182418800017407 {
		goto q
	}
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
h:
	if uint32(k) < 1016070144 {
		o = a
		goto d
	}
	c = a
	l = float64(0)
	e = 0
	goto j
b:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	s = base.F64_convert_i32_s(F)
	i = base.F64_mul(s, float64(1.9082149292705877e-10))
	r = F
	j = base.F64_add(a, base.F64_mul(s, float64(-0.6931471803691238)))
	goto c
g:
	if base.F64_ne(a, a) != 0 {
		o = a
		goto d
	}
	if q < 0 {
		goto r
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto b
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
r:
	b = float64(-1)
	goto a
i:
	i = float64(1.9082149292705877e-10)
	r = 1
	j = base.F64_add(a, float64(-0.6931471803691238))
	goto c
k:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, x), d))
	goto a
m:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto s
	}
	y = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(y, y), float64(1))
	goto a
l:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
s:
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	n = base.F64_add(base.F64_sub(c, g), float64(1))
	if e == 1024 {
		goto t
	}
	A = base.F64_mul(n, z)
u:
	b = base.F64_add(A, float64(-1))
	goto a
t:
	A = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto u
o:
	C = base.F64_add(base.F64_sub(float64(1), B), base.F64_sub(c, g))
	goto p
q:
	if uint64(p) < 4490088828488384512 {
		E = l0
		goto f
	}
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
}
func Fn6006(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - 1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
	return 0
}
func Fn6009(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if a < 0 {
		*(*int32)(unsafe.Add(c, _consts[29])) = 8
		b = -1
	} else {
		b = a
	}
	return b
}
func Fn6010(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, p, g, h, i, q, j, d, k, l, r, n, e, f, o int32
	_ = p
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	p = base.B2i32(b == 114)
	if b == 114 {
		g = 67108864
	} else {
		g = 268435456
	}
	h = 43
	m.StepsLeft = a - 1
	i = Fn6040(m, l0, h)
	c = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if q == h {
		j = i
	} else {
		j = 0
	}
	if j != 0 {
		d = 335544320
	} else {
		d = g
	}
	k = 120
	m.StepsLeft = a - 1
	l = Fn6040(m, l0, k)
	c = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r == k {
		n = l
	} else {
		n = 0
	}
	if n != 0 {
		e = d | 16384
	} else {
		e = d
	}
	if b == 114 {
		f = e
	} else {
		f = e | 4096
	}
	if b == 119 {
		o = f | 32768
	} else {
		o = f
	}
	m.StepsLeft = a
	return o | base.B2i32(b == 97)
}
func Fn6021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l1 == 2 {
		goto b
	}
	if 1 < uint32(l1) {
		c = b
		goto c
	}
	if l1 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
c:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn6035(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	c = b - 1
	d = c + l0
	e = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if e != l1&255 {
		b = c
		goto a
	}
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn6038(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn6039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, D, e, r, f, s, t, g, u, d, j, v, k, w, x int32
	var y, l, n, z, o, A, i, B, c, h, E, C int32
	p = l1 & 255
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn6046(m, l0)
	b = m.M
	a = m.StepsLeft
	h = D + l0
c:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == l1&255 {
		goto f
	}
	C = 0
g:
	m.StepsLeft = a
	return C
a:
	h = c
	goto c
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	v = -2139062144
	if (16843008-j|j)&v != v {
		o = d
		goto d
	}
	k = d
	w = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w ^ p*16843009
	y = -2139062144
	if (16843008-x|x)&y != y {
		o = k
		goto d
	}
	l = k + 4
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	z = -2139062144
	if (16843008-n|n)&z == z {
		k = l
		w = n
		goto h
	}
	o = l
d:
	A = o - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = A + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B == 0 {
		c = i
		goto a
	}
	if B != l1&255 {
		A = i
		goto i
	}
	c = i
	goto a
j:
	e = l0 + 1
	if e&3 == 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r == 0 {
		c = e
		goto a
	}
	if r == l1&255 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		c = f
		goto a
	}
	if s == l1&255 {
		c = f
		goto a
	}
	t = 3
	g = l0 + t
	if g&t == 0 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u == 0 {
		c = g
		goto a
	}
	if u == l1&255 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
e:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto n
	}
	if q != l1&255 {
		goto j
	}
	h = l0
	goto c
n:
	h = l0
	goto c
k:
	d = e
	goto b
l:
	d = f
	goto b
m:
	d = g
	goto b
f:
	C = h
	goto g
}
func Fn6041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if g != b {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if j == c {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d
}
func Fn6044(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, n, g, B, h, c, o, p, q, r, i, s int32
	var t, u, j, v, w, C, d, x, k, l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 0 {
		goto d
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if z == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		d = f
		goto b
	}
	n = 3
	g = l0 + n
	if g&n == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
a:
	o = c - 5
	p = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	i = p + q
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = i
		goto e
	}
	u = r
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if C != 0 {
		u = w
		j = j + v
		goto f
	}
	d = w
b:
	x = d - l0
g:
	k = x + 1
	m.StepsLeft = a - 1
	l = Fn6052(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l, l0, k)
c:
	m.StepsLeft = a
	return l
d:
	x = 0
	goto g
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var j, k, g, a, h, c, l, i, n, o, d, e, p, q, r int32
	if l2 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto c
	}
	k = 1
	g = l0 + k
	a = l1
	h = l2 - k
	c = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if c != l {
		d = a
		e = c
		goto a
	}
	if l == 0 {
		d = a
		e = c
		goto a
	}
	if h == 0 {
		d = a
		e = c
		goto a
	}
	i = 1
	n = a + i
	o = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if o != 0 {
		g = g + i
		a = n
		h = h - i
		c = o
		goto d
	}
	d = n
	e = 0
a:
	p = d
	q = e
e:
	r = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	m.StepsLeft = b
	return q - r
b:
	m.StepsLeft = b
	return 0
c:
	p = l1
	q = 0
	goto e
}
func Fn6048(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var w, Q, x, h, y, z, i, R, A, j, B, C, k, S, r, l int32
	var D, E, n, T, F, G, a, b, d, U, o, s, V, H, I, J int32
	var K, t, u, p, f, g, q, L, W, N, O, v, P int32
	w = 0
	if l0&3 == w {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if Q == 0 {
		goto f
	}
	x = 1
	h = l1 - x
	y = 0
	z = base.B2i32(h != y)
	i = l0 + x
	if i&3 == y {
		a = i
		b = h
		d = z
		goto a
	}
	if h == 0 {
		a = i
		b = h
		d = z
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	if R == 0 {
		f = i
		g = h
		goto b
	}
	A = 2
	j = l1 - A
	B = 0
	C = base.B2i32(j != B)
	k = l0 + A
	if k&3 == B {
		a = k
		b = j
		d = C
		goto a
	}
	if j == 0 {
		a = k
		b = j
		d = C
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if S == 0 {
		f = k
		g = j
		goto b
	}
	r = 3
	l = l1 - r
	D = 0
	E = base.B2i32(l != D)
	n = l0 + r
	if n&r == D {
		a = n
		b = l
		d = E
		goto a
	}
	if l == 0 {
		a = n
		b = l
		d = E
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if T == 0 {
		f = n
		g = l
		goto b
	}
	F = 4
	G = l1 - F
	a = l0 + F
	b = G
	d = base.B2i32(G != 0)
a:
	if d == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if U == 0 {
		u = a
		p = b
		goto e
	}
	if uint32(b) < 4 {
		u = a
		p = b
		goto e
	}
	o = a
	s = b
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(e, uint32(o)))
	H = V ^ 0
	I = -2139062144
	if (16843008-H|H)&I != I {
		f = o
		g = s
		goto b
	}
	J = 4
	K = o + J
	t = s - J
	if 3 < uint32(t) {
		o = K
		s = t
		goto g
	}
	u = K
	p = t
e:
	if p == 0 {
		goto d
	}
	f = u
	g = p
b:
	q = f
	L = g
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = int32(*(*uint8)(unsafe.Add(e, uint32(q))))
	if 0 == W {
		goto i
	}
	N = 1
	O = L - N
	if O != 0 {
		q = q + N
		L = O
		goto h
	}
d:
	v = 0
j:
	if v != 0 {
		goto k
	}
	P = l1
l:
	m.StepsLeft = c
	return P
c:
	a = l0
	b = l1
	d = base.B2i32(l1 != w)
	goto a
f:
	f = l0
	g = l1
	goto b
i:
	v = q
	goto j
k:
	P = v - l0
	goto l
}
func Fn6049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, e, B, f, C, l, g, D, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, E, d, w, k, x, y, F, z int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		d = f
		goto b
	}
	l = 3
	g = l0 + l
	if g&l == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
a:
	n = c - 5
	o = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto d
	}
	t = q
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != 0 {
		t = v
		j = j + u
		goto e
	}
	d = v
b:
	w = d - l0
f:
	k = w + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto h
	}
	x = k - 1
	y = x + l0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if F != l1&255 {
		k = x
		goto g
	}
	z = y
i:
	m.StepsLeft = a
	return z
c:
	w = 0
	goto f
h:
	z = 0
	goto i
}
func Fn6051(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		goto b
	}
	a = 16
	b = int32(uint32(l0) >> (uint(a) % 32))
	if l0-b<<(uint(a)%32) != 0 {
		goto a
	}
	if l0 < 0 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c == -1 {
		goto c
	}
	return c << 16
b:
	return base.MemorySize(m) << 16
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(d, _consts[29])) = 48
	return -1
}
func Fn6054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 0
	if l0 == d {
		b = d
	} else {
		g = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(g)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn6052(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn6057(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if l0 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(e, uint32(l0-4)))
	b = a & 3
	if b == 1 {
		goto a
	}
	c = -8
	if b != 0 {
		goto b
	}
	d = c
c:
	return a&c + d
a:
	return 0
b:
	d = -4
	goto c
}
func Fn6064(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 == 0 {
		n = 0
		o = 0
	} else {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn6065(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, g, c int32
	var d, h, i, e, f, n, o, j, k int64
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 == 0 {
		j = 0
		k = 0
	} else {
		d = base.I64_extend_i32_u(l1)
		h = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 != 0 {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		} else {
			if c == 0 {
				e = d
				f = h
			} else {
				i = base.I64_extend_i32_u(c)
				e = d << (uint(i) % 64)
				f = h<<(uint(i)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		n = *(*int64)(unsafe.Add(b, uint32(a)+8))
		o = *(*int64)(unsafe.Add(b, uint32(a)))
		j = n ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
		k = o
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	m.G0 = a + 16
	return
}
func Fn6067(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn6058(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn6068(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn6069(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn6070(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}
func Fn6071(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 1
	m.G2 = l0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn6073(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 2
	m.G2 = l0
	b = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn6074(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}
