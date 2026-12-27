package p103

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p93"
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
	b = Fn7300(m, l0)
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
	Fn7301(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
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
					d = Fn7305(m, c)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn7301(m, c)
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
					Fn7301(m, c)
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
			e = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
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
				c = Fn7305(m, e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, e)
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
				Fn7301(m, e)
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
				d = Fn7305(m, l0)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, l0)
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
				Fn7301(m, l0)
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
			c = Fn7305(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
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
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 1
	if uint32(l0) <= uint32(b) {
		c = b
	} else {
		c = l0
	}
	m.StepsLeft = a - 1
	d = Fn7300(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn161(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn7301(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn162(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	d = Fn7293(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn7300(m, b)
	a = m.StepsLeft
	if c == 0 {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, c, l0, b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, h, f, l, n, c, o, i, g, p, q, r, j int32
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = (k - e) << (uint(d) % 32)
	if uint32(h) <= uint32(d) {
		f = d
	} else {
		f = h
	}
	if e != 0 {
		m.StepsLeft = b - 1
		l = Fn7303(m, e, f)
		a = m.M
		b = m.StepsLeft
		c = l
	} else {
		m.StepsLeft = b - 1
		n = Fn7300(m, f)
		a = m.M
		b = m.StepsLeft
		c = n
	}
	if c == 0 {
		m.StepsLeft = b
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = o - i
	if g != 0 {
		base.MemoryFill(m, c+g, int32(0), g)
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + (p - i)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + (q-r)<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b
	return j
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, d, i, e, j, f, n, o, c, p, q, k, r, s, g int32
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l - d
	if 1073741822 < i {
		g = h
	} else {
		e = 1
		j = i << (uint(e) % 32)
		if uint32(j) <= uint32(e) {
			f = e
		} else {
			f = j
		}
		if d != 0 {
			m.StepsLeft = b - 1
			n = Fn7303(m, d, f)
			a = m.M
			b = m.StepsLeft
			c = n
		} else {
			m.StepsLeft = b - 1
			o = Fn7300(m, f)
			a = m.M
			b = m.StepsLeft
			c = o
		}
		if c == 0 {
			g = h
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			q = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + (p - q)
			k = 1
			r = *(*int32)(unsafe.Add(a, uint32(l2)))
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l2))) = c + (r-s)<<(uint(k)%32)
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			g = k
		}
	}
	m.StepsLeft = b
	return g
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, g, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c == d {
		f = 0
	} else {
		e = d - c
		if uint32(l2) < uint32(e) {
			a = l2
		} else {
			a = e
		}
		if a != 0 {
			base.MemoryCopy(m, l1, c, a)
		} else {
		}
		g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = g + a
		f = a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	return 1
}
func Fn296(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn340(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b&128 != 0 {
		a = 36
	} else {
		a = 24
	}
	return a
}
func Fn410(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn472(m *base.Module, l0 int32) int32 {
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
		c = 18598476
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
	b = 18599684
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	return e
e:
	b = 18598396
	goto f
}
func Fn499(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	if l0 != 0 {
		if l0 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, _consts[0]))
			if f != 0 {
				g = *(*int32)(unsafe.Add(b, uint32(f+552)))
				m.StepsLeft = a - 1
				c = Fn7305(m, l0)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn7301(m, l0)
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
				Fn7301(m, l0)
				b = m.M
				a = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn500(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a<<2 + 20
}
func Fn512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, e, b, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = k - d
	if e != 0 {
		goto a
	}
	b = d<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+b)))
	g = *(*int32)(unsafe.Add(c, uint32(l1+b)))
	if f != g {
		goto c
	}
	i = 4
	if 24 < b+i {
		b = b - i
		goto b
	}
	j = 0
d:
	m.StepsLeft = a
	return j
a:
	j = e
	goto d
c:
	if uint32(f) < uint32(g) {
		goto e
	}
	h = 1
f:
	m.StepsLeft = a
	return h
e:
	h = -1
	goto f
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn564(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn565(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn567(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16887052, 17139960)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn570(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if uint32(l0) < 128 {
		return 1
	}
	if 16777215 < uint32(l0) {
		return -401
	}
	a = 8421504
	if l0&a == a {
		return 3
	}
	if l0&16744576 == 32896 {
		b = 2
	} else {
		b = -400
	}
	return b
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, w, n, o, p, q, d, r, e, f, g, s, t, u, h, x int32
	var c, i, j, y, v, k int32
	_ = x
	if uint32(l1) <= 14 {
		goto b
	}
	p = l1 - 15
	if 5 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(p<<2)+uint32(_consts[4])))
	d = 0
	r = q + 4
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	v = d
g:
	k = v
a:
	m.StepsLeft = a
	return k
b:
	if uint32(l0) <= 127 {
		goto h
	}
	n = 0
	if 16777215 < uint32(l0) {
		k = n
		goto a
	}
	if base.B2i32(l1 != 12)&base.B2i32(l1&13 != 5) != 0 {
		k = n
		goto a
	}
	o = 8421504
	if l0&o == o {
		goto i
	}
	m.StepsLeft = a
	return base.B2i32(l0&16744576 == 32896)
h:
	l = 1
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(l)%32))+uint32(_consts[3]))))
	m.StepsLeft = a
	return int32(uint32(w)>>(uint(l1)%32)) & l
i:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return -6
d:
	f = e
	g = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = f + g
	t = 1
	u = int32(uint32(s) >> (uint(t) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(r+(s<<2|4))))
	x = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto k
	}
	c = g
l:
	if uint32(h) < uint32(l0) {
		goto m
	}
	i = u
n:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto j
	}
	j = c
	goto e
k:
	c = u + t
	goto l
m:
	i = f
	goto n
f:
	y = *(*int32)(unsafe.Add(b, uint32(r+j<<3)))
	v = base.B2i32(uint32(y) <= uint32(l0))
	goto g
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn581(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16908871, 17143684)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	d = g
	e = 1
	goto b
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[6]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn587(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return 1
}
func Fn607(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn721(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, c, i, e, j, k, f, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[0]))
		if g != 0 {
			h = *(*int32)(unsafe.Add(b, uint32(g+552)))
			m.StepsLeft = a - 1
			c = Fn7305(m, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, d)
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
			Fn7301(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn817(m *base.Module, l0 int32, l1 int32) {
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
func Fn827(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, e, f, b, p, q, g, h, l, c, n, o, d int32
	j = *(*int32)(unsafe.Add(i, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(i, uint32(l0)+44))
	if uint32(k) <= uint32(j) {
		d = 1
		goto a
	}
	e = 0
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(i, uint32(f))))
	p = base.B2i32(b == 10)
	q = base.B2i32(b == 35)
	g = p | q
	if b == 10 {
		d = g
		goto a
	}
	if b == 35 {
		d = g
		goto a
	}
	h = b - 9
	if uint32(h&255) < 5 {
		goto c
	}
	l = g
d:
	if b == 32 {
		goto e
	}
	c = l
f:
	if 23 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&8388637 == 0 {
		goto h
	}
	n = 1
	o = f + n
	if o != k {
		e = c
		f = o
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	l = e
	goto d
e:
	c = e
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn830(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = c + 12
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if T == u {
		e = S
		n = R
		f = u
		goto e
	}
	w = S
	k = R
	x = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 2 <= uint32(l) {
		goto v
	}
	if l != 1 {
		e = w
		n = k
		f = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	m.StepsLeft = b - 1
	av = Fn3483(m, t, au)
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
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V <= 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aw
	W = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if t == ax {
		goto x
	}
	X = W - 1
	if X != 0 {
		z = z + 4
		W = X
		goto w
	}
k:
	Y = 0
	if uint32(f) < 2 {
		g = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z <= 0 {
		g = Y
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	aa = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o+ay)))
	if az == t {
		goto z
	}
	ab = aa - 1
	if ab != 0 {
		o = o + 4
		aa = ab
		goto y
	}
	p = 0
	goto f
v:
	U = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k != 0 {
		goto A
	}
	y = 0
B:
	if l != 0 {
		w = U
		k = y
		x = l
		goto u
	}
	e = U
	n = y
	f = u
	goto e
A:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	y = at
	goto B
x:
	p = 1
	goto f
c:
	p = g
	goto f
z:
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
C:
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
D:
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
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if d == aE {
		goto F
	}
	ae = ad - 1
	if ae != 0 {
		E = E + 4
		ad = ae
		goto E
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < af {
		goto G
	}
H:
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
		goto D
	}
	ai = F
	goto q
F:
	N = 1
	goto j
G:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ag = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	if aG == d {
		goto C
	}
	ah = ag - 1
	if ah != 0 {
		r = r + 4
		ag = ah
		goto I
	}
	goto H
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
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, d, j, e int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)+28))
		c = f
	} else {
		c = l0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)+28))
		e = j
	} else {
		e = l1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	return l0
}
func Fn866(m *base.Module, l0 int32) int32 {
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
func Fn877(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a != 0)
}
func Fn878(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, b, g, h, d, i int32
	if l1 == -1 {
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+208)))
		f = e & 65527
		*(*uint16)(unsafe.Add(a, uint32(l0)+208)) = uint16(f)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		b = c - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if uint32(b) <= uint32(g) {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if h != 10 {
			} else {
				d = c - 2
				i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				if i != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
				}
			}
		}
	}
	return
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
func Fn903(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 36 {
	case 0, 5, 6, 7, 10, 26, 27, 57, 58, 88, 89:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn907(m *base.Module, l0 int32) int32 {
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
func Fn943(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, f, g, d, h, i, j, o, e, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+80))
	f = n + 236
	g = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if g != 0 {
		d = g
		h = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if j != 0 {
				o = *(*int32)(unsafe.Add(b, uint32(j)+8))
				e = o<<2 + i
			} else {
				e = i
			}
			k = *(*int32)(unsafe.Add(b, uint32(d)+12))
			if k != 0 {
				d = k
				h = e
				continue
			}
			break
			break
		}
		l = e
	} else {
		l = f
	}
	m.StepsLeft = a
	return l
}
func Fn956(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3285377520
	return 1
}
func Fn960(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	base.MemoryFill(m, l0+32, int32(0), int32(72))
	return 1
}
func Fn964(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn968(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, x, l, y, n, o, p, z int64
	var g, q, r, c, h, f, s, i, t, u, v, j, w, e int32
	if l2 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	g = int32(uint32(base.I32_wrap_i64(d))>>3) & 127
	if g != 0 {
		goto c
	}
	h = l1
	f = l2
d:
	if 128 <= uint32(f) {
		goto e
	}
	w = h
	e = f
f:
	if e == 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
h:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	o = n + base.I64_extend_i32_u(e<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = o
	if uint64(o) < uint64(n) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = z + 1
	goto a
i:
	if l2 != 0 {
		goto j
	}
k:
	p = d + base.I64_extend_i32_u(l2<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = p
	if uint64(d) <= uint64(p) {
		goto a
	}
	goto b
c:
	q = l0 + 80
	r = q + g
	c = 128 - g
	if uint32(l2) < uint32(c) {
		goto i
	}
	if c != 0 {
		goto l
	}
m:
	k = d + base.I64_extend_i32_u(c<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k
	if uint64(k) < uint64(d) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn965(m, l0, q)
	a = m.M
	b = m.StepsLeft
	h = l1 + c
	f = l2 - c
	goto d
l:
	base.MemoryCopy(m, r, l1, c)
	goto m
n:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = x + 1
	goto o
e:
	s = l0 + 80
	i = h
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, s, i, int32(128))
	m.StepsLeft = b - 1
	Fn965(m, l0, s)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l + 1024
	if 18446744073709550592 <= uint64(l) {
		goto q
	}
r:
	u = 128
	v = i + u
	j = t - u
	if 127 < uint32(j) {
		i = v
		t = j
		goto p
	}
	w = v
	e = j
	goto f
q:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = y + 1
	goto r
g:
	base.MemoryCopy(m, l0+80, w, e)
	goto h
j:
	base.MemoryCopy(m, r, l1, l2)
	goto k
}
func Fn972(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16884164, 17225748)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[28])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[27]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn975(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[28])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[29]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = l0
	if a&65280 != 0 {
		d = int32(uint32(a) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(d)
		b = l1 + 1
	} else {
		b = l1
	}
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(a)
	return b - l1 + 1
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[3]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[30])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))))
	return base.B2i32(c == 0)
}
func Fn1048(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, d, k, l, e, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f - g
	if f <= g {
		if l0 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[0]))
			if h != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(h+552)))
				m.StepsLeft = b - 1
				c = Fn7305(m, l0)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, l0)
				a = m.M
				b = m.StepsLeft
				if c == 0 {
				} else {
					j = i + 4
					d = *(*int32)(unsafe.Add(a, uint32(j)))
					if uint32(d) < uint32(c) {
						k = d
					} else {
						k = c
					}
					*(*int32)(unsafe.Add(a, uint32(j))) = d - k
					l = i + 632
					e = *(*int32)(unsafe.Add(a, uint32(l)))
					if uint32(e) < uint32(c) {
						n = e
					} else {
						n = c
					}
					*(*int32)(unsafe.Add(a, uint32(l))) = e - n
				}
			} else {
				m.StepsLeft = b - 1
				Fn7301(m, l0)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1049(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1107(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, q, g, h, c, i, e, j, k, f, l int32
	var n int64
	d = l0 + 16
	if d != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 0 < o {
			p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			m.StepsLeft = b - 1
			Fn7301(m, p)
			a = m.M
			b = m.StepsLeft
			q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			m.StepsLeft = b - 1
			Fn7301(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		n = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(d))) = n
	} else {
	}
	if l0 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[0]))
		if g != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(g+552)))
			m.StepsLeft = b - 1
			c = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
			if c == 0 {
			} else {
				i = h + 4
				e = *(*int32)(unsafe.Add(a, uint32(i)))
				if uint32(e) < uint32(c) {
					j = e
				} else {
					j = c
				}
				*(*int32)(unsafe.Add(a, uint32(i))) = e - j
				k = h + 632
				f = *(*int32)(unsafe.Add(a, uint32(k)))
				if uint32(f) < uint32(c) {
					l = f
				} else {
					l = c
				}
				*(*int32)(unsafe.Add(a, uint32(k))) = f - l
			}
		} else {
			m.StepsLeft = b - 1
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn1108(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + 16
	if a == 0 {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a)))
		b = c<<3 + 16
	}
	return b + 24
}
func Fn1112(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c == 0 {
		return 1
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((d-33)&255) < 94 {
		a = 64
	} else {
		a = 7
	}
	return a
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		return 0
	}
	c = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(c)
	d = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	return 3
}
func Fn1117(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b != 0 {
		a = 3
	} else {
		a = 0
	}
	return a
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	return 2
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d int32
	b = 146
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(d)
	return 3
}
func Fn1125(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, an, ao, t, ap, G, c, aq, ar, as, at, au int32
	var d, av, aw, ax, ay, az, aA, e, u, H, I, J, v, aB, aC, aD int32
	var aE, aF, aG, aH, w, aI, aJ, K, aK, aL, f, n, o, aM, L, aN int32
	var aO, x, aP, N, aQ, y, z, aR, aS, p, aT, O, aU, aV, P, aW int32
	var Q, R, S, T, aX, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7 int32
	var h, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, bi, j, A, U int32
	var V, W, B, bj, bk, bl, bm, bn, bo, bp, C, bq, br, X, bs, bt int32
	var k, q, r, bu, Y, bv, bw, D, bx, Z, by, E, F, bz, bA, s int32
	var bB, aa, bC, bD, ab, bE, ac, ad, ae, af, bF, bG, bH, bI, bJ, bK int32
	var l, bL, bM, bN, ag, bO, ah, bP, bQ, bR, bS, bT int32
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = 0
g:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(t == G) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ah
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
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
	t = ao
	goto g
h:
	c = 0
	aq = m.G1
	if aq == 2 {
		goto l
	}
	e = 17231232
	u = c
	H = c
	I = c
	J = c
	v = c
m:
	aB = m.G1
	if aB == 2 {
		goto n
	}
	w = c
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	f = H
	n = I
	o = J
q:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(w == L) != 0 {
		goto r
	}
	x = u
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	y = x
	z = v
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	p = e
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	P = p
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
b:
	a6 = m.G1
	if a6 == 1 {
		ah = 0
		goto a
	}
	goto i
l:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = av
	u = aA
	H = aw
	I = ay
	J = ax
	v = az
	goto m
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = T
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 24
	goto b
n:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto o
p:
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	f = K
	n = aL
	o = aK
	goto q
r:
	m.StepsLeft = b - 1
	aN = Fn5918(m, n, o)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		Q = e
		R = u
		S = v
		T = 0
		goto c
	}
	x = aN
	goto s
t:
	N = x + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	y = N
	z = base.B2i32(aQ == 0)
	goto u
v:
	if z != 0 {
		P = e
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
	p = aS
	goto w
x:
	m.StepsLeft = b - 1
	Fn2311(m, p, 16869235, f)
	a = m.M
	b = m.StepsLeft
	O = 1
	aU = m.G1
	if aU == O {
		Q = p
		R = y
		S = z
		T = O
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	m.G0 = f + 16
	goto b
j:
	h = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	j = 17231324
	A = h
	U = h
	V = h
	W = h
	B = h
D:
	bj = m.G1
	if bj == 2 {
		goto E
	}
	C = h
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	k = U
	q = V
	r = W
H:
	bu = m.G1
	Y = 0
	if base.B2i32(bu == Y)|base.B2i32(C == Y) != 0 {
		goto I
	}
	D = A
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	E = D
	F = B
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	s = j
N:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(C == 1) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	ab = s
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
d:
	ag = 1
	bO = m.G1
	if bO == ag {
		ah = ag
		goto a
	}
	goto k
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = bd
	A = bi
	U = be
	V = bg
	W = bf
	B = bh
	goto D
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = af
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	goto d
E:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	C = bp
	goto F
G:
	br = m.G0
	X = br - 16
	m.G0 = X
	bs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	k = X
	q = bt
	r = bs
	goto H
I:
	m.StepsLeft = b - 1
	bv = Fn5918(m, q, r)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ac = j
		ad = A
		ae = B
		af = 0
		goto e
	}
	D = bv
	goto J
K:
	Z = D + 12
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	E = Z
	F = base.B2i32(by == 0)
	goto L
M:
	if F != 0 {
		ab = j
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	s = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, s, 16869235, k)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bC = m.G1
	if bC == aa {
		ac = s
		ad = E
		ae = F
		af = aa
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	m.G0 = k + 16
	goto d
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, c, d, e, i, f, j int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 142 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(g)
		return 1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b & 1
	d = h + c*-94
	if 129 < d {
		e = 254
	} else {
		e = 253
	}
	i = e + d
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(i)
	if uint32(b) < 223 {
		f = 48
	} else {
		f = 112
	}
	j = int32(uint32(b+c)>>1) + f
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	return 2
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, d, b, n, e, f, g, h, o, i, j int32
	_ = n
	if l2 == 1 {
		k = 142
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = l
	} else {
		c = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		if 0 <= c {
			d = 97
		} else {
			d = 96
		}
		b = d + c&255
		n = base.B2i32(254 < uint32(b))
		if 254 < uint32(b) {
			e = -96
		} else {
			e = -97
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		g = f << 1
		if 223 < uint32(f) {
			h = g ^ 128
		} else {
			h = g
		}
		o = e + h
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
		if 254 < uint32(b) {
			i = b + 162
		} else {
			i = b
		}
		j = i
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(j)
	return 2
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, h, E, o, p, F, G, H, I, J, K, q, L, N, O int32
	var d, r, P, s, t, Q, R, i, u, j, S, T, U, V, W, X int32
	var Y, e, c, k, Z, v, w, aa, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, f, y, aj, z, A, ak, al, l, B, n, am, an, ao, ap, aq int32
	var ar, as, g, C int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch D - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		C = 0
	}
e:
	return C
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c == 0 {
		goto f
	}
	if 7 < uint32(c) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = Z
h:
	w = 2
	aa = int32(uint32(v)>>6)&3 | c<<(uint(w)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ac = ab&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ac)
	g = w
a:
	C = g
	goto e
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 0 {
		goto i
	}
	if 7 < uint32(b) {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = E
k:
	p = 2
	F = int32(uint32(o)>>6)&3 | b<<(uint(p)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = G&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(H)
	e = p
b:
	return e
j:
	if b&248 != 216 {
		goto l
	}
	d = 2
	r = 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	s = 6
	t = b<<(uint(d)%32)&r | int32(uint32(P)>>(uint(s)%32)) + 1
	Q = int32(uint32(t)>>(uint(d)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	i = 4
	u = 48
	j = 128
	S = int32(uint32(R)>>(uint(d)%32))&15 | t<<(uint(i)%32)&u | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	W = T<<(uint(i)%32)&u | U<<(uint(d)%32)&r | int32(uint32(V)>>(uint(s)%32)) | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	Y = X&63 | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(Y)
	e = i
	goto b
i:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if h < 0 {
		o = h
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h)
	e = 1
	goto b
l:
	I = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = 128
	L = J<<2&60 | int32(uint32(K)>>6) | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	O = N&63 | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(O)
	e = 3
	goto b
g:
	if c&248 != 216 {
		goto m
	}
	f = 2
	y = 12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	z = 6
	A = c<<(uint(f)%32)&y | int32(uint32(aj)>>(uint(z)%32)) + 1
	ak = int32(uint32(A)>>(uint(f)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = 4
	B = 48
	n = 128
	am = int32(uint32(al)>>(uint(f)%32))&15 | A<<(uint(l)%32)&B | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aq = an<<(uint(l)%32)&B | ao<<(uint(f)%32)&y | int32(uint32(ap)>>(uint(z)%32)) | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	as = ar&63 | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(as)
	g = l
	goto a
f:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if k < 0 {
		v = k
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	g = 1
	goto a
m:
	ad = int32(uint32(c)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = 128
	ag = ae<<2&60 | int32(uint32(af)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ah&63 | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	g = 3
	goto a
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, C, D, b, c, n, E, F, t, G, H, I, u, J, K, L int32
	var N, o, d, O, p, v, P, Q, R, w, S, T, U, V, W, e int32
	var f, g, h, q, X, Y, x, Z, aa, ab, y, ac, ad, ae, af, r int32
	var i, ag, s, z, ah, ai, aj, A, ak, al, am, an, ao, j, k, l int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		C = 65534
		*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
		b = l3 + 2
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		n = base.I32_extend8_s(c)
		if 0 <= n {
			E = 0
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			e = F
			f = 2
			g = 1
		} else {
			if c&224 == 192 {
				t = 2
				G = int32(uint32(n)>>(uint(t)%32)) & 7
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				e = H&63 | I<<6
				f = t
				g = 1
			} else {
				if c&240 == 224 {
					u = 2
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					K = int32(uint32(J)>>(uint(u)%32)) ^ 32 | n<<4
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					e = L ^ -128 | N<<6
					f = u
					g = 1
				} else {
					o = 4
					d = 2
					O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					p = 3
					v = c<<(uint(d)%32)&28 | int32(uint32(O)>>(uint(o)%32))&p - 1
					P = int32(uint32(v)>>(uint(d)%32)) | 216
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					w = 6
					S = int32(uint32(Q)>>(uint(o)%32)) + 248 | (R<<(uint(d)%32)&60 | v<<(uint(w)%32))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
					T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					U = int32(uint32(T)>>(uint(d)%32))&p | 220
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(U)
					V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
					W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					e = V&127 | W<<(uint(w)%32)
					f = o
					g = p
				}
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(e)
		return f + 2
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = base.I32_extend8_s(h)
	if 0 <= q {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = Y
		k = 2
		l = 1
	} else {
		if h&224 == 192 {
			x = 2
			Z = int32(uint32(q)>>(uint(x)%32)) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Z)
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			j = aa&63 | ab<<6
			k = x
			l = 1
		} else {
			if h&240 == 224 {
				y = 2
				ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				ad = int32(uint32(ac)>>(uint(y)%32)) ^ 32 | q<<4
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				j = ae ^ -128 | af<<6
				k = y
				l = 1
			} else {
				r = 4
				i = 2
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				s = 3
				z = h<<(uint(i)%32)&28 | int32(uint32(ag)>>(uint(r)%32))&s - 1
				ah = int32(uint32(z)>>(uint(i)%32)) | 216
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
				ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				A = 6
				ak = int32(uint32(ai)>>(uint(r)%32)) + 248 | (aj<<(uint(i)%32)&60 | z<<(uint(A)%32))
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ak)
				al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				am = int32(uint32(al)>>(uint(i)%32))&s | 220
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(am)
				an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				j = an&127 | ao<<(uint(A)%32)
				k = r
				l = s
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l+l3))) = uint8(j)
	return k
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, l, b, f, y, n, o, z, A, B, C, D, E, p, F, G int32
	var H, q, I, J, g, K, h, L, N, O, P, Q, R, c, r, d int32
	var i, S, s, t, T, U, V, W, X, Y, u, Z, aa, ab, v, ac int32
	var ad, j, ae, k, af, ag, ah, ai, aj, ak, e, w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch x - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		w = 0
	}
e:
	return w
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if r == 0 {
		goto f
	}
	v = 2
	ac = int32(uint32(r)>>(uint(v)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	j = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = 128
	af = ad<<(uint(j)%32)&48 | int32(uint32(ae)>>(uint(j)%32)) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ag<<(uint(v)%32)&60 | int32(uint32(ah)>>6) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = aj&63 | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(ak)
	e = j
a:
	w = e
	goto e
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if l == 0 {
		goto g
	}
	q = 2
	I = int32(uint32(l)>>(uint(q)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	g = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	h = 128
	L = J<<(uint(g)%32)&48 | int32(uint32(K)>>(uint(g)%32)) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	P = N<<(uint(q)%32)&60 | int32(uint32(O)>>6) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	R = Q&63 | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(R)
	c = g
b:
	return c
g:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b == 0 {
		goto h
	}
	if 7 < uint32(b) {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = y
j:
	o = 2
	z = int32(uint32(n)>>6)&3 | b<<(uint(o)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	B = A&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(B)
	c = o
	goto b
i:
	C = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	p = 128
	F = D<<2&60 | int32(uint32(E)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	H = G&63 | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(H)
	c = 3
	goto b
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if f < 0 {
		n = f
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f)
	c = 1
	goto b
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d == 0 {
		goto k
	}
	if 7 < uint32(d) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = S
m:
	t = 2
	T = int32(uint32(s)>>6)&3 | d<<(uint(t)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = U&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(V)
	e = t
	goto a
l:
	W = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = 128
	Z = X<<2&60 | int32(uint32(Y)>>6) | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ab = aa&63 | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ab)
	e = 3
	goto a
k:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if i < 0 {
		s = i
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(i)
	e = 1
	goto a
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, e, b, f, d, g, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, i, A, B, C, D, E, F, c int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = -131072
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		e = 8
		b = l3 + 4
	} else {
		e = 4
		b = l3
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(d)
	if f <= g {
		l = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(l)
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		c = n
	} else {
		if d&224 == 192 {
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			q = int32(uint32(p)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(q)
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			c = r&63 | s<<6
		} else {
			if d&240 == 224 {
				t = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(t)
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				w = int32(uint32(u)>>2) ^ 32 | v<<4
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				c = x ^ -128 | y<<6
			} else {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				h = 4
				i = 2
				A = int32(uint32(z)>>(uint(h)%32))&3 | g<<(uint(i)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				D = int32(uint32(B)>>(uint(i)%32))&15 | C<<(uint(h)%32)
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				c = E&63 | F<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c)
	return e
}
func Fn1146(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16898330, 17820840)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&248 != 216 {
		goto c
	}
	if b&220 != 216 {
		goto a
	}
	switch l0 ^ -1 + l1 {
	case 0:
		e = -4
		goto b
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g&252 != 220 {
		goto a
	}
	return 4
c:
	c = 2
	if l1-l0 < c {
		goto f
	}
	d = c
g:
	return d
f:
	d = -2
	goto g
b:
	return e
a:
	e = -1
	goto b
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if f&252 != 220 {
		goto a
	}
	return -2
d:
	return -3
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1150(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, b, d, e, g int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(c, uint32(l1)+3)) = uint8(a)
		f = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(c, uint32(l1)+2)) = uint8(f)
		b = int32(uint32(a)>>10) + 55232
		d = 4
	} else {
		b = a
		d = 2
	}
	e = 8
	g = b<<(uint(e)%32) | int32(uint32(b&65280)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(c, uint32(l1))) = uint16(g)
	return d
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var b, a, c, f, d, e int32
	if uint32(l0) < uint32(l1) {
		b = 1
		a = l1 - base.B2i32((l1-l0)&-2147483647 == b)
		if uint32(l0+b) < uint32(a) {
			c = -2
		} else {
			c = 0
		}
		f = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
		if f&252 == 220 {
			d = c
		} else {
			d = 0
		}
		e = a + d
	} else {
		e = l1
	}
	return e
}
func Fn1155(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16894074, 17820916)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, a, c, f, d int32
	b = 2
	a = l1 - l0
	if a < b {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+1)))
	if c&248 == 216 {
		goto b
	}
	d = b
c:
	return d
a:
	return -2
b:
	if c&220 != 216 {
		goto d
	}
	if uint32(a) <= 3 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+3)))
	if f&252 == 220 {
		return 4
	}
d:
	d = -1
	goto c
e:
	return a - 5
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(a)
		e = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(b, uint32(l1)+3)) = uint8(e)
		c = 4
		d = int32(uint32(a)>>10) + 55232
	} else {
		c = 2
		d = a
	}
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(d)
	return c
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var b, a, c, f, d, e int32
	if uint32(l0) < uint32(l1) {
		b = 1
		a = l1 - base.B2i32((l1-l0)&-2147483647 == b)
		if uint32(l0+b) < uint32(a) {
			c = -2
		} else {
			c = 0
		}
		f = int32(*(*uint8)(unsafe.Add(g, uint32(a)+1)))
		if f&252 == 220 {
			d = c
		} else {
			d = 0
		}
		e = a + d
	} else {
		e = l1
	}
	return e
}
func Fn1162(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16898347, 17820992)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, i, j, e, f, k, g, h, a int32
	c = -1
	if uint32(l1) < uint32(l0) {
		a = c
		goto a
	}
	d = l1 - l0
	if d <= 3 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = i<<8 | j<<16
	if 4351 < uint32(e) {
		a = c
		goto a
	}
	f = 4
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if k&248 == 216 {
		goto c
	}
	g = f
d:
	if e != 0 {
		goto e
	}
	h = g
f:
	a = h
a:
	return a
b:
	return d - 5
c:
	g = -1
	goto d
e:
	h = f
	goto f
}
func Fn1164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1166(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 16711935
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1170(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16894091, 17821068)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, i, j, e, f, k, g, h, a int32
	c = -1
	if uint32(l1) < uint32(l0) {
		a = c
		goto a
	}
	d = l1 - l0
	if d <= 3 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	e = i<<8 | j<<16
	if 4351 < uint32(e) {
		a = c
		goto a
	}
	f = 4
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if k&248 == 216 {
		goto c
	}
	g = f
d:
	if e != 0 {
		goto e
	}
	h = g
f:
	a = h
a:
	return a
b:
	return d - 5
c:
	g = -1
	goto d
e:
	h = f
	goto f
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1176(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16908222, 17821144)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[33]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1182(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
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
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn1952(m, 16890617, 17822272)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[35])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[34]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn1185(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[35])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[36]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[3]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[37])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))))
	return base.B2i32(c == 0)
}
func Fn1203(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn7300(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7301(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1318(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -65
	return 2
}
func Fn1320(m *base.Module, l0 int32, l1 int32) {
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
			c = Fn7305(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l1)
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
			Fn7301(m, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn1360(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	return
}
func Fn1380(m *base.Module, l0 int32, l1 int32) {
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
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l2
	return l0
}
func Fn1410(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1476(m *base.Module, l0 int32) int32 {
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
func Fn1533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1645(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn1649(m *base.Module, l0 int32) int32 {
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
func Fn1650(m *base.Module, l0 int32) int32 {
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
func Fn1656(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn1658(m *base.Module, l0 int32) {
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
				d = Fn7305(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, c)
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
				Fn7301(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1659(m *base.Module, l0 int32) {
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
				d = Fn7305(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, c)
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
				Fn7301(m, c)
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
func Fn1660(m *base.Module, l0 int32) {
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
				d = Fn7305(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, c)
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
				Fn7301(m, c)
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
func Fn1675(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f, g, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, uint32(l0 - -64)))
	if d == a {
		b = a
	} else {
		if d&3 != 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(d)))
			if e&31 != 2 {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
				g = *(*int32)(unsafe.Add(c, uint32(f - -64)))
				b = base.B2i32(g != l0)
			}
		}
	}
	return b
}
func Fn1748(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn1749(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn1787(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn1816(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[42]))))
	return int32(uint32(a)>>3) & 1
}
func Fn1824(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = 0
	m.StepsLeft = b - 1
	Fn1829(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	i = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn2673(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	Fn2673(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2673(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	m.StepsLeft = b - 1
	Fn2673(m, p)
	a = m.M
	b = m.StepsLeft
	g = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2673(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto b
f:
	m.StepsLeft = b - 1
	Fn2673(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[46])) = d
	if d != 0 {
		l = f
		goto k
	}
	goto a
	goto a
}
func Fn1856(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn1862(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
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
						C = Fn2707(m, B)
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
						at = Fn2707(m, as)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(E))) = at
						F = h + 8
						au = *(*int32)(unsafe.Add(a, uint32(F)))
						m.StepsLeft = b - 1
						av = Fn2707(m, au)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(F))) = av
						G = h + 20
						aw = *(*int32)(unsafe.Add(a, uint32(G)))
						m.StepsLeft = b - 1
						ax = Fn2707(m, aw)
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
								aB = Fn2707(m, aA)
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
								aE = Fn2707(m, aD)
								a = m.M
								b = m.StepsLeft
								*(*int32)(unsafe.Add(a, uint32(N))) = aE
								O = j - 8
								aF = *(*int32)(unsafe.Add(a, uint32(O)))
								m.StepsLeft = b - 1
								aG = Fn2707(m, aF)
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
			aI = Fn2707(m, aH)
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
				Y = Fn2707(m, X)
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
				aQ = Fn2707(m, aP)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(aa))) = aQ
				ab = i + 8
				aR = *(*int32)(unsafe.Add(a, uint32(ab)))
				m.StepsLeft = b - 1
				aS = Fn2707(m, aR)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(ab))) = aS
				ac = i + 20
				aT = *(*int32)(unsafe.Add(a, uint32(ac)))
				m.StepsLeft = b - 1
				aU = Fn2707(m, aT)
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
						aY = Fn2707(m, aX)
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
						a1 = Fn2707(m, a0)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(ai))) = a1
						aj = k - 8
						a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
						m.StepsLeft = b - 1
						a3 = Fn2707(m, a2)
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
	a5 = Fn2707(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	m.StepsLeft = b
	return
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			c = Fn7305(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn1940(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn1941(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn1961(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn1967(m *base.Module, l0 int32) int32 {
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
	if f != 17837164 {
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
func Fn1973(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[50]))
	if b == l0 {
		return 16925449
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn1986(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if l0 <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[51]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn1995(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if b != 0 {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[53]))
		if e < 0 {
			d = b
		} else {
			f = e & 16777215
			g = *(*int32)(unsafe.Add(a, _consts[54]))
			if f < g {
				h = *(*int32)(unsafe.Add(a, uint32(f*12)+uint32(_consts[55])))
				c = h
			} else {
				c = 0
			}
			*(*int32)(unsafe.Add(a, _consts[52])) = c
			d = c
		}
	}
	return d
}
func Fn1997(m *base.Module, l0 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[56]))
	f = W
	g = e
	goto n
o:
	m.StepsLeft = b - 1
	Fn2311(m, f, 16941210, g)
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
func Fn2009(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn2159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2272(m *base.Module, l0 int32) {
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
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2305(m *base.Module, l0 int32) {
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
func Fn2306(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn2307(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn2316(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[57]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn2334(m *base.Module, l0 int32) int32 {
	var a, b int32
	if uint32(l0) <= 28 {
		if int32(1)<<(uint(l0)%32)&58785793 != 0 {
			a = 0
		} else {
			a = l0*10 + 17837744
		}
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn2337(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn2424(m *base.Module, l0 int32) {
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
func Fn2451(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, i, e, j, d, k, f, l int32
	g = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn2452(m *base.Module) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	return int32(uint32(e)>>10) & 1
}
func Fn2453(m *base.Module) {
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
	E = *(*int32)(unsafe.Add(a, _consts[47]))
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
	c = 16826544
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
	ac = Fn6376(m, c, g, h)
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
	Fn2434(m, j)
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
func Fn2458(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var l, q, r, f, s, g, h, t, u, i, v, n, d, e, w, j int32
	var x, o, b, k, y, z, p int32
	l = 0
	q = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn2459(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var l, q, r, f, s, g, h, t, u, i, v, n, d, e, w, j int32
	var x, o, b, k, y, p int32
	l = 0
	q = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn2460(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var f, t, g, h, u, i, j, v, w, k, x, o, d, e, y, l int32
	var z, p, c, n, A, q, r, B, C, s int32
	f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn2465(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+60)))
	return c
}
func Fn2497(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = l0
	return
}
func Fn2513(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn2633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 52
	return -1
}
func Fn2635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	return -1
}
func Fn2640(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 52
	return -1
}
func Fn2641(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	return -1
}
func Fn2643(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
	return -1
}
func Fn2658(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	return c
}
func Fn2670(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0) < 321)
}
func Fn2673(m *base.Module, l0 int32) {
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
	Fn7301(m, l0)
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
	Fn7301(m, l0)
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
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7301(m, l0)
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
	Fn7301(m, l0)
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
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + c*12 + 16
	return 0
}
func Fn2686(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(c, _consts[59])) = b
	m.G0 = a + 16
	return b
}
func Fn2687(m *base.Module, l0 int32) int32 {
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
func Fn2692(m *base.Module, l0 int32) {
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
	Fn2693(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn2700(m *base.Module, l0 int32, l1 int32) {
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
	Fn2693(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn2707(m *base.Module, l0 int32) int32 {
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
func Fn2722(m *base.Module, l0 int32) {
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
		J = *(*int32)(unsafe.Add(a, _consts[60]))
		if J == p {
			m.StepsLeft = c - 1
			Fn6586(m, d+8)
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
		ac = *(*int32)(unsafe.Add(a, _consts[60]))
		if ac != 0 {
		} else {
			m.StepsLeft = c - 1
			Fn6588(m, d+12)
			a = m.M
			c = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return
}
func Fn2726(m *base.Module) int32 {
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
	c = Fn7300(m, d)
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
func Fn2727(m *base.Module, l0 int32) {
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
	Fn7301(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn2735(m *base.Module, l0 int32) int32 {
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
	Fn7301(m, h)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	m.StepsLeft = a - 1
	Fn7301(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn7301(m, j)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	Fn7301(m, k)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn7301(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2745(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		if b&3 != 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if e&31 != 30 {
			} else {
				d = 8
				f = *(*int32)(unsafe.Add(a, uint32(b+d)))
				*(*int32)(unsafe.Add(a, uint32(l0+d))) = f
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		if c&3 != 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if g&31 != 30 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c+8)))
				*(*int32)(unsafe.Add(a, uint32(l0+12))) = h
			}
		}
	}
	return 0
}
func Fn2753(m *base.Module) int32 {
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
func Fn2754(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = *(*int32)(unsafe.Add(a, uint32(c+536)))
	return d
}
func Fn2756(m *base.Module, l0 int32) int32 {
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
func Fn2757(m *base.Module, l0 int32) int32 {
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
func Fn2758(m *base.Module) int32 {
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
func Fn2759(m *base.Module) int32 {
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
func Fn2771(m *base.Module, l0 int32) int32 {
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
	c = Fn7300(m, b)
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
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = *(*int32)(unsafe.Add(a, uint32(c+600)))
	return d
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2783(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2788(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	return d << 27 >> 31 & 6
}
func Fn2797(m *base.Module, l0 int32) int32 {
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
func Fn2798(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(c+552)))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+472))) = 1
	return 2
}
func Fn2800(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(d+552)))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+484))) = c
	*(*int32)(unsafe.Add(a, uint32(b+472))) = c
	return 2
}
func Fn2801(m *base.Module, l0 int32) int32 {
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
	Fn7301(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn2808(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2826(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	return b + (c + (d + (e + f)))
}
func Fn2827(m *base.Module, l0 int32) int32 {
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
	Fn2656(m)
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
func Fn2835(m *base.Module, l0 float64) int32 {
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
	t = *(*int64)(unsafe.Add(b, _consts[61]))
	p = a + 16
	u = *(*int64)(unsafe.Add(b, _consts[62]))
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
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2890(m *base.Module, l0 int32) int32 {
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
func Fn2892(m *base.Module, l0 int32) int32 {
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
func Fn2902(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if d&128 != 0 {
		e = *(*int32)(unsafe.Add(c, uint32(l0+20)))
		if e == 17839008 {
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
func Fn2926(m *base.Module, l0 int32) int32 {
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
func Fn2961(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn3081(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn3085(m *base.Module, l0 int32) {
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
				c = Fn7305(m, d)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, d)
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
				Fn7301(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3090(m *base.Module, l0 int32, l1 int32) int32 {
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
			c = Fn7305(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn3164(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3179(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 18595064
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	b = 16
	f = *(*int32)(unsafe.Add(a, uint32(e+b)))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = c
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	h = *(*int32)(unsafe.Add(a, uint32(g+b)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	return
}
func Fn3187(m *base.Module) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	return e
}
func Fn3215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, c, q, r, s, t, j, u, v, f, w, k, x, g, y int32
	var z, l, e, A, n, o, h, B, C, i int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn3216(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn6197(m, n, l, w, i)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto q
	}
	goto a
	goto a
}
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		e = 18595072
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[47]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 18595072
		} else {
			d = c + 184
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn3272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		e = 18595076
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[47]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 18595076
		} else {
			d = c + 188
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn3274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		e = 18595080
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[47]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 18595080
		} else {
			d = c + 192
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn3277(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3280(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 16
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = *(*int32)(unsafe.Add(b, uint32(c+a)))
	return d
}
func Fn3303(m *base.Module, l0 int32) int32 {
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
func Fn3310(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	return e
}
func Fn3387(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn3391(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		return 16
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c + 16
}
func Fn3464(m *base.Module, l0 int32) int32 {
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
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3491(m *base.Module, l0 int32) {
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
		Fn2673(m, d)
		b = m.M
		a = m.StepsLeft
		e = *(*int32)(unsafe.Add(b, uint32(c+28)))
		m.StepsLeft = a - 1
		Fn2673(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2673(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3538(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn3595(m *base.Module, l0 int32) {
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
		Fn2673(m, f)
		b = m.M
		a = m.StepsLeft
		g = *(*int32)(unsafe.Add(b, uint32(c+28)))
		m.StepsLeft = a - 1
		Fn2673(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2673(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(e))) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d+16)))
		m.StepsLeft = a - 1
		Fn2673(m, h)
		b = m.M
		a = m.StepsLeft
		i = *(*int32)(unsafe.Add(b, uint32(d+28)))
		m.StepsLeft = a - 1
		Fn2673(m, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn2673(m, d)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3596(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, j, k, f, c, d, g, l, n, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		j = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if j != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[64])))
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
			n = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[64])))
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
func Fn3657(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[65])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn3669(m *base.Module, l0 int32) int32 {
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
func Fn3670(m *base.Module, l0 int32) int32 {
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
func Fn3671(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b+56)))
	return c
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 3694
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
func Fn3684(m *base.Module) {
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
	k = 2406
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
	Fn2733(m, p)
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
	an = Fn2457(m, 1836, q, 1837, r)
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
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 3694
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
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
					c = Fn7305(m, l1)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn7301(m, l1)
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
					Fn7301(m, l1)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn3735(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = l0
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(d+152))) = uint8(b)
	return
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1+208)))
	return a
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+224)))
	return c
}
func Fn3761(m *base.Module, l0 int32) {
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
		Fn2673(m, o)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(c+28)))
		m.StepsLeft = b - 1
		Fn2673(m, p)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2673(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = l0 + 12
		g = *(*int32)(unsafe.Add(a, uint32(i)))
		q = *(*int32)(unsafe.Add(a, uint32(g+16)))
		m.StepsLeft = b - 1
		Fn2673(m, q)
		a = m.M
		b = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(g+28)))
		m.StepsLeft = b - 1
		Fn2673(m, r)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2673(m, g)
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
			Fn2673(m, s)
			a = m.M
			b = m.StepsLeft
			t = *(*int32)(unsafe.Add(a, uint32(d+28)))
			m.StepsLeft = b - 1
			Fn2673(m, t)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn2673(m, d)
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
			Fn2673(m, u)
			a = m.M
			b = m.StepsLeft
			v = *(*int32)(unsafe.Add(a, uint32(e+28)))
			m.StepsLeft = b - 1
			Fn2673(m, v)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn2673(m, e)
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
			Fn2673(m, w)
			a = m.M
			b = m.StepsLeft
			x = *(*int32)(unsafe.Add(a, uint32(f+28)))
			m.StepsLeft = b - 1
			Fn2673(m, x)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn2673(m, f)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(n))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn3763(m *base.Module, l0 int32) {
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
			c = Fn7305(m, d)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, d)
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
			Fn7301(m, d)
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
		Fn2673(m, z)
		a = m.M
		b = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(e+28)))
		m.StepsLeft = b - 1
		Fn2673(m, A)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2673(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = l0 + 24
		i = *(*int32)(unsafe.Add(a, uint32(t)))
		B = *(*int32)(unsafe.Add(a, uint32(i+16)))
		m.StepsLeft = b - 1
		Fn2673(m, B)
		a = m.M
		b = m.StepsLeft
		C = *(*int32)(unsafe.Add(a, uint32(i+28)))
		m.StepsLeft = b - 1
		Fn2673(m, C)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2673(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = 28
		v = l0 + u
		j = *(*int32)(unsafe.Add(a, uint32(v)))
		D = *(*int32)(unsafe.Add(a, uint32(j+16)))
		m.StepsLeft = b - 1
		Fn2673(m, D)
		a = m.M
		b = m.StepsLeft
		E = *(*int32)(unsafe.Add(a, uint32(j+u)))
		m.StepsLeft = b - 1
		Fn2673(m, E)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn2673(m, j)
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
			Fn2673(m, F)
			a = m.M
			b = m.StepsLeft
			G = *(*int32)(unsafe.Add(a, uint32(f+28)))
			m.StepsLeft = b - 1
			Fn2673(m, G)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn2673(m, f)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(x))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn3765(m *base.Module, l0 int32) int32 {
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
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[66])))
		return d
	}
	return l0&1 | 20
}
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			c = Fn7305(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l1)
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
			Fn7301(m, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn3770(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[64])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	return int32(int64(c)+int64(int32(12)<<(uint(b)%32))) + f<<4
}
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3788(m *base.Module, l0 int32) {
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
		Fn5180(m, e)
		a = m.M
		b = m.StepsLeft
		c = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		f = l0 + 12
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		m.StepsLeft = b - 1
		Fn5180(m, n)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
		*(*int32)(unsafe.Add(a, uint32(f))) = c
		g = l0 + 16
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if h != 0 {
			m.StepsLeft = b - 1
			Fn5180(m, h)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
		} else {
		}
		i = l0 + 20
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		if j != 0 {
			m.StepsLeft = b - 1
			Fn5180(m, j)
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
			Fn5180(m, l)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(k))) = 0
		}
	}
	m.StepsLeft = b
	return
}
func Fn3789(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, w, x, l, c, d, n, y, z, o, e, f, p, A, B int32
	var q, g, h, r, C, D, s, i, j, t, E, F, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		w = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if w != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[64])))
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
			z = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[64])))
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
			B = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[64])))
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
			D = *(*int32)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[64])))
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
			F = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[64])))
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
func Fn3795(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, s, t, j, c, d, k, u, v, l, e, f, n, w, x int32
	var o, g, h, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		s = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if s != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[64])))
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
			v = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[64])))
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
			x = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[64])))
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
			z = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[64])))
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
func Fn3846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 << 8 & 32512
	return
}
func Fn3852(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, j, e, k int32
	m.StepsLeft = a - 1
	Fn3853(m, l0)
	b = m.M
	a = m.StepsLeft
	if l0 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[0]))
		if f != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(f+552)))
			m.StepsLeft = a - 1
			c = Fn7305(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn3854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&-32513 | l1<<8&32512
	return
}
func Fn3867(m *base.Module, l0 int32) int32 {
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
func Fn3878(m *base.Module, l0 float64, l1 float64) int32 {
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
func Fn3883(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3885(m *base.Module, l0 int32) int32 {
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
func Fn3886(m *base.Module, l0 int32) int32 {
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
func Fn3909(m *base.Module, l0 int32) int32 {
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
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn3987(m *base.Module, l0 int32) int32 {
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
	i = Fn4643(m, b+h, h)
	d = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	c = 1
	m.StepsLeft = a
	return (int32(uint32(i)>>(uint(c)%32))&1073741824|i&1073741823)<<(uint(c)%32) | c
}
func Fn3993(m *base.Module, l0 int32) int32 {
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
func Fn4005(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4011(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4019(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4020(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4021(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4022(m *base.Module, l0 int32) int32 {
	return l0<<2 + 8
}
func Fn4023(m *base.Module, l0 int32) int32 {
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
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4029(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4031(m *base.Module, l0 int32) int32 {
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
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn4052(m *base.Module, l0 int32) int32 {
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
func Fn4053(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[67]))
	return a
}
func Fn4054(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[68]))
	return a
}
func Fn4055(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[69]))
	return a
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4115(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn4133(m *base.Module, l0 int32) int32 {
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
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn4137(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4161(m *base.Module, l0 int32) {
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
				c = Fn7305(m, e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, e)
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
				Fn7301(m, e)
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
				d = Fn7305(m, l0)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, l0)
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
				Fn7301(m, l0)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4252(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, e, f, b, p, q, g, h, l, c, n, o, d int32
	j = *(*int32)(unsafe.Add(i, uint32(l0+40)))
	k = *(*int32)(unsafe.Add(i, uint32(l0+44)))
	if uint32(k) <= uint32(j) {
		d = 1
		goto a
	}
	e = 0
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(i, uint32(f))))
	p = base.B2i32(b == 10)
	q = base.B2i32(b == 35)
	g = p | q
	if b == 10 {
		d = g
		goto a
	}
	if b == 35 {
		d = g
		goto a
	}
	h = b - 9
	if uint32(h&255) < 5 {
		goto c
	}
	l = g
d:
	if b == 32 {
		goto e
	}
	c = l
f:
	if 23 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&8388637 == 0 {
		goto h
	}
	n = 1
	o = f + n
	if o != k {
		e = c
		f = o
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	l = e
	goto d
e:
	c = e
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn4256(m *base.Module, l0 int32, l1 int32) {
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
	av = Fn3483(m, t, au)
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
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = d - c
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = e - c
	return l1
}
func Fn4314(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	return a
}
func Fn4315(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+208)))
	return int32(uint32(a)>>4) & 1
}
func Fn4316(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c int32
	a = l0 + 208
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c&-33 | l1<<5&32
	return
}
func Fn4319(m *base.Module, l0 int32, l1 int32) {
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
func Fn4327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4352(m *base.Module, l0 int32) int32 {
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
	if c == 17928832 {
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
func Fn4353(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 16
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c+a))))
	return d << 30 >> 31 & 6
}
func Fn4376(m *base.Module, l0 int32) int32 {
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
	if c == 17928904 {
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
func Fn4445(m *base.Module, l0 int32) int32 {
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
func Fn4451(m *base.Module, l0 int32) int32 {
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
func Fn4456(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 2
	return
}
func Fn4458(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = -1
	return 0
}
func Fn4462(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = 1
	return
}
func Fn4471(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn4482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+36)))
	return d
}
func Fn4498(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+36)))
	return d
}
func Fn4526(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, b, f, a, d, g, h int32
	e = *(*int32)(unsafe.Add(c, _consts[71]))
	if e < 0 {
		goto b
	}
	g = e
c:
	h = 1
	return g<<(uint(h)%32) | h
b:
	b = int32(*(*int16)(unsafe.Add(c, _consts[72])))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, _consts[58])) = 28
	a = -1
a:
	if a < 0 {
		goto e
	}
	d = a
f:
	*(*int32)(unsafe.Add(c, _consts[71])) = d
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
func Fn4531(m *base.Module, l0 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	W = Fn2458(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn5572(m, d)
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
	Fn2311(m, h, 16850975, e)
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
func Fn4532(m *base.Module, l0 int32) int32 {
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
	ak = Fn2404(m, c, h)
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
	Fn2434(m, j)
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
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aT = Fn2458(m)
	a = m.M
	b = m.StepsLeft
	e = aT
	f = D
	n = aS
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn5572(m, e)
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
	Fn2311(m, n, 16850975, f)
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
func Fn4537(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn4547(m *base.Module) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	b = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	return base.B2i32(d == f)
}
func Fn4559(m *base.Module) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		e = 18595076
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[47]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 18595076
		} else {
			d = c + 188
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn4560(m *base.Module) int32 {
	a := m.M
	var f, g, b, c, h, i, d, e, j int32
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		e = 18595080
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[47]))
		b = *(*int32)(unsafe.Add(a, uint32(g+28)))
		c = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = *(*int32)(unsafe.Add(a, uint32(b+16)))
		i = *(*int32)(unsafe.Add(a, uint32(h+20)))
		if c == i {
			d = 18595080
		} else {
			d = c + 192
		}
		e = d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	return j
}
func Fn4565(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 256
	return 0
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 10
}
func Fn4582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 2
}
func Fn4585(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, _consts[60]))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn4597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b+156)))
	return c
}
func Fn4598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b+152)))
	return c
}
func Fn4601(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4618(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return (b+c)<<4 + 208
}
func Fn4624(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0+96))) = a
	return a
}
func Fn4625(m *base.Module, l0 int32) {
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
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7301(m, l1)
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
func Fn4630(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[64])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<1 + 24
}
func Fn4642(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[74]))
	return a + l0
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4672(m *base.Module, l0 int32) int32 {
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
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4674(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn4697(m *base.Module, l0 int32) int32 {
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
func Fn4707(m *base.Module, l0 int32) int32 {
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
func Fn4777(m *base.Module, l0 int32) int32 {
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
func Fn4778(m *base.Module, l0 int32) int32 {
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
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[75]))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[75]))))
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
func Fn4802(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			a = *(*int32)(unsafe.Add(b, uint32(l0)))
			if a&31 == 27 {
			} else {
				*(*int32)(unsafe.Add(b, uint32(l0))) = a | 16384
			}
		}
	}
	return
}
func Fn4803(m *base.Module, l0 int32) {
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
func Fn4838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, q, d, r, s, t, u, j, v, w, g, x, k, y, h, z int32
	var A, l, f, B, n, o, i, C, D, c, p int32
	e = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn4844(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2322(m, e, 16843130, f)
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
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2322(m, e, 16869031, f)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto e
	}
	goto a
	goto a
}
func Fn4861(m *base.Module, l0 int32) int32 {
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
func Fn4906(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn7300(m, l1)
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
func Fn4910(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn4912(m *base.Module, l0 int32) int32 {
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
	l = Fn4912(m, y)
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
func Fn4921(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7303(m, o, d)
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
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7303(m, n, d)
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
func Fn4937(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7303(m, n, d)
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
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7303(m, l, d)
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
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn4964(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[3]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, j, e, k, l, f, s, n, o, t, u, g, v, p int32
	var w, x, h, c, y, z, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l2
	q = 0
e:
	m.StepsLeft = b
	return q
c:
	d = 4
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto f
	}
	if d <= i {
		h = 0
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	f = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 16
	m.StepsLeft = b - 1
	o = Fn7303(m, s, n)
	a = m.M
	b = m.StepsLeft
	if o == l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	g = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	p = Fn7303(m, v, n)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = p
i:
	h = 0
b:
	c = h
a:
	if c < 0 {
		q = c
		goto e
	}
	goto d
f:
	j = 16
	m.StepsLeft = b - 1
	e = Fn7300(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	if e == 0 {
		h = -5
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn7300(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = k
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		goto i
	}
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
	c = -5
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn7301(m, t)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	m.StepsLeft = b - 1
	Fn7301(m, u)
	a = m.M
	b = m.StepsLeft
	c = -5
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	m.StepsLeft = b - 1
	Fn7301(m, w)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn7301(m, x)
	a = m.M
	b = m.StepsLeft
	c = -5
	goto a
}
func Fn4980(m *base.Module, l0 int32) {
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
			Fn7301(m, e)
			b = m.M
			a = m.StepsLeft
			f = *(*int32)(unsafe.Add(b, uint32(l0+12)))
			m.StepsLeft = a - 1
			Fn7301(m, f)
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
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn7301(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn7301(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7301(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7301(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn4997(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5002(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn7301(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7301(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5003(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn7300(m, 44)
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
func Fn5004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g int32
	m.StepsLeft = a - 1
	b = Fn7300(m, 44)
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
func Fn5005(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn7300(m, 44)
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
func Fn5006(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn7300(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int32)(unsafe.Add(c, uint32(a+8))) = l0
		*(*int64)(unsafe.Add(c, uint32(a+12))) = 0
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn5008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, e, A, g, f, i, r, s, t, u, B, h, C, v int32
	var D, E, k, w, F, j, x, G, H, l, d, y, I, n, J, z int32
	var o, K, L, N, O, P int32
	m.StepsLeft = b - 1
	c = Fn7300(m, 44)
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
	Fn5001(m, J)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7301(m, d)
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
	E = Fn7300(m, v)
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
	h = Fn7300(m, i+17)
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
	D = Fn7303(m, g, v)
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
	Fn7301(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5001(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	O = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn7301(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5001(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5001(m, L)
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
	Fn7301(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, o)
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
	Fn7301(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l1
	return
}
func Fn5022(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a int32
	m.StepsLeft = c - 1
	a = Fn7300(m, 44)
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
func Fn5025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn7300(m, 44)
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
func Fn5049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, g, b, h int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, g, e, h, b, f int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		g = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, e, i, b, f, j, g int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[47]))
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
		j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[77])))
		g = j
	} else {
		g = 2
	}
	return g
}
func Fn5052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, g, b, h int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5055(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+532)))
	return c
}
func Fn5102(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	a = 1
	return b<<(uint(a)%32) | a
}
func Fn5108(m *base.Module, l0 int32) int32 {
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
func Fn5109(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn3853(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2673(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5110(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+136)))
	return d
}
func Fn5113(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+136))) = a
	return a
}
func Fn5114(m *base.Module) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5122(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.I32_div_s(l0-c, int32(24))
	return d & 65535
}
func Fn5123(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c + l0*24
}
func Fn5124(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+18))))
	return c + d*24
}
func Fn5126(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, i, d, e, f, g int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0+18))))
	if c == 65535 {
		m.StepsLeft = a
		return 1
	}
	h = *(*int32)(unsafe.Add(b, _consts[78]))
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
func Fn5128(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	return base.B2i32(a == 2)
}
func Fn5141(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[79])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn5179(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, d, e, h int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == b {
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[64])))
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
func Fn5180(m *base.Module, l0 int32) {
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
			c = Fn7305(m, f)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, f)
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
			Fn7301(m, f)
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
			d = Fn7305(m, g)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, g)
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
			Fn7301(m, g)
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
			e = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn5181(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[64])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	return int32(int64(c) + int64(int32(12)<<(uint(b)%32)))
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5202(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = l0 + l1
	b = int32(uint32(a*-862048943)>>15) | a*1520566272 ^ l0
	return int32(uint32(b*461845907)>>21) | b*967612416
}
func Fn5203(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 16
	b = (int32(uint32(l0)>>(uint(a)%32)) ^ l0) * -2048144789
	c = (int32(uint32(b)>>13) ^ b) * -1028477387
	return int32(uint32(c)>>(uint(a)%32)) ^ c
}
func Fn5204(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn5205(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn5208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5209(m *base.Module, l0 int32) int32 {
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
func Fn5210(m *base.Module, l0 int32) int32 {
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
func Fn5381(m *base.Module, l0 int32) int32 {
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
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	a = 1
	return b<<(uint(a)%32) | a
}
func Fn5521(m *base.Module, l0 int32) {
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
					d = Fn7305(m, c)
					b = m.M
					a = m.StepsLeft
					m.StepsLeft = a - 1
					Fn7301(m, c)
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
					Fn7301(m, c)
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
func Fn5544(m *base.Module, l0 int32) int32 {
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
func Fn5568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5593(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(170 < uint32(l0))
}
func Fn5594(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(170 < uint32(l0))
}
func Fn5596(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(170 < uint32(l0))
}
func Fn5597(m *base.Module, l0 int32) int32 {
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
func Fn5598(m *base.Module, l0 int32) int32 {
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
func Fn5610(m *base.Module, l0 int32) {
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
			c = Fn7305(m, e)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, e)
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
			Fn7301(m, e)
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
			d = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn5611(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn5629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	return 2
}
func Fn5648(m *base.Module, l0 int32) int32 {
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
func Fn5666(m *base.Module) int32 {
	d := m.M
	var a, c, e, b int32
	a = 0
	c = *(*int32)(unsafe.Add(d, _consts[80]))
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
func Fn5669(m *base.Module, l0 int32) int32 {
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
func Fn5670(m *base.Module, l0 int32) int32 {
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
func Fn5672(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	return d
}
func Fn5685(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+540)))
	return c
}
func Fn5693(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	if b != 0 {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[47]))
		e = *(*int32)(unsafe.Add(a, uint32(d+28)))
		f = *(*int32)(unsafe.Add(a, uint32(e+12)))
		c = f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+144)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	return h
}
func Fn5694(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	return d
}
func Fn5698(m *base.Module, l0 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	if G != 0 {
		p = G
		q = k
		r = l
		goto d
	}
	o = 0
	at = *(*int32)(unsafe.Add(a, _consts[47]))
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
	av = Fn4314(m, p)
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
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	I = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	J = I + 24
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81]))) = 0
	e = J
	h = K + 88
	c = I
	goto r
s:
	m.StepsLeft = b - 1
	az = Fn7107(m, h)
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
	Fn5658(m, aC+80)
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
	y = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aL = Fn5620(m, B, 0)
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
func Fn5700(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+172))))
	return e << 30 >> 31 & 6
}
func Fn5701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5702(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+172))))
	return e << 29 >> 31 & 6
}
func Fn5703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	b = 28
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+172))))
	return f << (uint(b) % 32) >> 31 & 6
}
func Fn5705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn5747(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 14 >> 31 & 6
}
func Fn5774(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+548)))
	return c
}
func Fn5783(m *base.Module, l0 int32) int32 {
	return 20
}
func Fn5784(m *base.Module, l0 int32) {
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
func Fn5785(m *base.Module, l0 int32) int32 {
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
func Fn5787(m *base.Module, l0 int32) int32 {
	return 40
}
func Fn5788(m *base.Module, l0 int32) {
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
	Fn2691(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5790(m *base.Module, l0 int32) int32 {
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
func Fn5796(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[82])) = a
	*(*uint8)(unsafe.Add(b, _consts[83])) = uint8(a)
	return
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			c = Fn7305(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l1)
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
			Fn7301(m, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn5983(m *base.Module, l0 int32) {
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
	Fn5925(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5984(m *base.Module, l0 int32) int32 {
	return 104
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(g, uint32(n)+uint32(_consts[84]))))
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
func Fn6004(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6005(m *base.Module, l0 int32) int32 {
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
func Fn6025(m *base.Module, l0 int32, l1 int32) int32 {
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
						e = Fn7305(m, d)
						a = m.M
						b = m.StepsLeft
						m.StepsLeft = b - 1
						Fn7301(m, d)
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
						Fn7301(m, d)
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
				f = Fn7305(m, c)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn7301(m, c)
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
				Fn7301(m, c)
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
			g = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return 2
}
func Fn6031(m *base.Module, l0 int32) {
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
func Fn6032(m *base.Module, l0 int32) {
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
	Fn2688(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn6034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn6047(m *base.Module, l0 int32) int32 {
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
						e = Fn7305(m, c)
						a = m.M
						b = m.StepsLeft
						m.StepsLeft = b - 1
						Fn7301(m, c)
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
						Fn7301(m, c)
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
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6119(m *base.Module, l0 int32) int32 {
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
func Fn6132(m *base.Module, l0 int32) {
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
	S = Fn5197(m, c, 1829, h)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto p
	}
	goto a
	goto a
}
func Fn6133(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	m.StepsLeft = a - 1
	Fn2673(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn2673(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2673(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6134(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[64])))
		c = e<<2 + 32
	} else {
		c = 32
	}
	return int32(int64(c) + int64(int32(12)<<(uint(b)%32)))
}
func Fn6135(m *base.Module, l0 int32) {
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
	X = Fn5195(m, c, 1838, 1839, j)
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
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	g = aa
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16823784, 0)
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
func Fn6136(m *base.Module, l0 int32) {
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
			d = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn6138(m *base.Module, l0 int32) {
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
			c = Fn7305(m, l0)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn6139(m *base.Module, l0 int32) {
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
func Fn6140(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[86])) = l0
	return
}
func Fn6141(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn6142(m *base.Module, l0 int32) int32 {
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
func Fn6169(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 3694
	return
}
func Fn6199(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 2
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6211(m *base.Module) {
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
	k = 3713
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
	Fn2733(m, p)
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
	an = Fn2457(m, 1836, q, 1837, r)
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
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	W = Fn2458(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn5572(m, d)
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
	Fn2311(m, h, 16850975, e)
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
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	W = Fn2458(m)
	a = m.M
	b = m.StepsLeft
	d = W
	e = q
	h = V
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn5572(m, d)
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
	Fn2311(m, h, 16850975, e)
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
func Fn6224(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6236(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6278(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+204)))
	return c
}
func Fn6345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6349(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	return
}
func Fn6350(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 18602704
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = c + 1
	return
}
func Fn6353(m *base.Module, l0 int32) int32 {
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
func Fn6371(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, h, y, z, l, n, c, A, B, o, p, C, D, e, f, i int32
	var E, F, q, r, G, j, H, s, I, g, t, J, K, d, u, L int32
	var v, N, w, x int32
	k = 2
	h = *(*int32)(unsafe.Add(a, _consts[47]))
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
	G = Fn3674(m, e, r)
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
func Fn6391(m *base.Module, l0 int32) int32 {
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
func Fn6392(m *base.Module, l0 int32) {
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
					s = Fn2707(m, r)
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
					N = Fn2707(m, L)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(u))) = N
					v = d + 8
					O = *(*int32)(unsafe.Add(a, uint32(v)))
					m.StepsLeft = b - 1
					P = Fn2707(m, O)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(v))) = P
					w = d + 20
					Q = *(*int32)(unsafe.Add(a, uint32(w)))
					m.StepsLeft = b - 1
					R = Fn2707(m, Q)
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
							V = Fn2707(m, U)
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
							Y = Fn2707(m, X)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, uint32(C))) = Y
							D = e - 8
							Z = *(*int32)(unsafe.Add(a, uint32(D)))
							m.StepsLeft = b - 1
							aa = Fn2707(m, Z)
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
		ac = Fn2707(m, ab)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(F))) = ac
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6393(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn6397(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[88])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn6398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn6413(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn6414(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c != 0 {
		b = c
	} else {
		d = 0
		f = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6543(m *base.Module, l0 int32) int32 {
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
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[64])))
		c = f<<2 + 32
	} else {
		c = 32
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(12)<<(uint(b)%32)))
	return 0
}
func Fn6547(m *base.Module, l0 int32) {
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
			c = Fn7305(m, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, d)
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
			Fn7301(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn6548(m *base.Module, l0 int32) int32 {
	return 4108
}
func Fn6550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, h, w, i, j, k, x, l, n, c, d, o, e, f, p int32
	var y, q, r, s, t, g int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, _consts[74]))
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
func Fn6552(m *base.Module, l0 int32) int32 {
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
	if c == 17941972 {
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
func Fn6581(m *base.Module, l0 int32) {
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
func Fn6583(m *base.Module, l0 int32) {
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
func Fn6588(m *base.Module, l0 int32) {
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
func Fn6590(m *base.Module) {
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
func Fn6591(m *base.Module) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[60]))
	if a == 0 {
	} else {
	}
	return
}
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7301(m, l0)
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
	d = Fn7305(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, l0)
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
func Fn6665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			c = Fn7305(m, l0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn7301(m, l0)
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
			Fn7301(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn6666(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[64])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<3
}
func Fn6669(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6670(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 3
	return a<<(uint(b)%32) | int32(uint32(a)>>11) ^ int32(uint32(a)>>(uint(b)%32))
}
func Fn6674(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[64])))
		d = f<<2 + 32
	} else {
		d = 32
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	return int32(int64(d)+int64(int32(12)<<(uint(c)%32))) + g<<2
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7301(m, e)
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
	d = Fn7305(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, e)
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
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(0 <= a)
}
func Fn6685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))))
	return c & 1
}
func Fn6686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32((a-65)&255) < 26)
}
func Fn6688(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6689(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = 0
	b = int32(*(*int8)(unsafe.Add(d, uint32(l0))))
	if a <= b {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[89]))))
		c = e & 1
	} else {
		c = a
	}
	return c
}
func Fn6690(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, f, c, d int32
	a = 0
	b = int32(*(*int8)(unsafe.Add(e, uint32(l0))))
	if a <= b {
		f = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[89]))))
		c = 1
		d = int32(uint32(f)>>(uint(c)%32)) & c
	} else {
		d = a
	}
	return d
}
func Fn6691(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6692(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6693(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))))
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
func Fn6694(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))))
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
func Fn6696(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6702(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6704(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	return c & 1
}
func Fn6709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[90]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))))
	return c & 1
}
func Fn6712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[91]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))))
	return c & 1
}
func Fn6715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[92]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))))
	return c & 1
}
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[93]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	return c & 1
}
func Fn6721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[94]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	return c & 1
}
func Fn6724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[95]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))))
	return c & 1
}
func Fn6726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[96]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))))
	return c & 1
}
func Fn6729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[97]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))))
	return c & 1
}
func Fn6731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[98]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))))
	return c & 1
}
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[99]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))))
	return c & 1
}
func Fn6736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[100]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))))
	return c & 1
}
func Fn6739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[101]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	return c & 1
}
func Fn6742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[102]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	return c & 1
}
func Fn6745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[103]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))))
	return c & 1
}
func Fn6748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[104]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))))
	return c & 1
}
func Fn6751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[105]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	return c & 1
}
func Fn6754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[106]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	return c & 1
}
func Fn6757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[107]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	return c & 1
}
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[108]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))))
	return c & 1
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[109]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))))
	return c & 1
}
func Fn6766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[110]))))
	a = 1
	return int32(uint32(d)>>(uint(a)%32)) & a
}
func Fn6767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))))
	return int32(uint32(c&4) >> 2)
}
func Fn6770(m *base.Module, l0 int32) {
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
		Fn7301(m, e)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(c))) = 0
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6773(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 - 1) & 65535
	if uint32(a) <= 150 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[111])))
		b = c
	} else {
		b = 16957783
	}
	return b
}
func Fn6774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3179
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	return
}
func Fn6775(m *base.Module, l0 int32, l1 int32) {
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
func Fn6776(m *base.Module, l0 int32, l1 int32) {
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
func Fn6778(m *base.Module, l0 int32, l1 int32) {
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
func Fn6779(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn6780(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn6781(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn7300(m, b)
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
func Fn6782(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn7300(m, b)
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
func Fn6783(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn6784(m *base.Module, l0 int32) {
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
		Fn7301(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	if o == 2 {
		p = *(*int32)(unsafe.Add(b, uint32(l0+24)))
		m.StepsLeft = a - 1
		Fn7301(m, p)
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
						Fn7301(m, v)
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
			Fn7301(m, x)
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
	Fn7301(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6788(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = l1
	m.StepsLeft = a - 1
	c = Fn7300(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = c
	m.StepsLeft = a
	return
}
func Fn6789(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4398046511104
	m.StepsLeft = a - 1
	c = Fn7300(m, 1024)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = c
	m.StepsLeft = a
	return base.B2i32(c != 0)
}
func Fn6790(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn7303(m, p, k)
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
func Fn6793(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn7303(m, q, k)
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
func Fn6798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6799(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	Fn7301(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[112]))))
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
func Fn6801(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[112]))))
	return a & 1
}
func Fn6802(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[112]))))
	return int32(uint32(a&2) >> 1)
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[113]))))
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
func Fn6804(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[113]))))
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
func Fn6806(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[113]))))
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
func Fn6807(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn6808(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn6810(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn7303(m, n, d<<2)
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
func Fn6812(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn7301(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6823(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if b != 0 {
		m.StepsLeft = a - 1
		Fn7301(m, b)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn6831(m *base.Module, l0 int32) {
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
		d = Fn7300(m, c)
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
func Fn6832(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6833(m *base.Module, l0 int32) {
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
		Fn7301(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6835(m *base.Module, l0 int32, l1 int32) {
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
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			o = Fn7101(m, l, n, d)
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
func Fn6856(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b - 1
		Fn7301(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		m.StepsLeft = b - 1
		Fn7301(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		m.StepsLeft = b - 1
		Fn7301(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		m.StepsLeft = b - 1
		Fn7301(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		m.StepsLeft = b - 1
		Fn7301(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		m.StepsLeft = b - 1
		Fn7301(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6867(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, f, d, j, g, h int32
	var e int64
	i = l1
	m.StepsLeft = c - 1
	b = Fn7300(m, 32)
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
func Fn6870(m *base.Module, l0 int32) {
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
		Fn7301(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if i != 0 {
		e = c + 24
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b - 1
		Fn7301(m, j)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	} else {
	}
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn6871(m *base.Module, l0 int32) {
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
	Fn7301(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b
	return
}
func Fn6888(m *base.Module, l0 int32, l1 int32) int32 {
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
			i = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[112]))))
			c = i&1 ^ 1
		}
	}
	return c
}
func Fn6891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+208)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+184)))
	if uint32(e) <= uint32(d) {
		b = c
	} else {
		if l1 == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			if f&48 == 0 {
				b = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
				b = h&1 ^ 1
			}
		}
	}
	return b
}
func Fn6896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = l0 + 352
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return
}
func Fn6985(m *base.Module, l0 int32, l1 int32) {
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
func Fn7012(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn7303(m, y, c<<2)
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
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		t = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[115]))))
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
	l = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[114])))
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
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 <= 644 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[114])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn7093(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 644 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[114])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7098(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7102(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	return -1
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[116]))) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l0 + 65556
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn7105(m *base.Module) {
	a := m.M
	var e, f, b, c, g, h, i, j, k, l, n, o, d, p, q int32
	e = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if e == 0 {
		f = 18735164
		*(*int32)(unsafe.Add(a, _consts[118])) = f
		b = 18604084
		*(*int32)(unsafe.Add(a, _consts[119])) = 18604092
		c = 1
		*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(c)
		*(*int32)(unsafe.Add(a, _consts[120])) = b
		*(*int32)(unsafe.Add(a, _consts[121])) = b
		m.G1 = c
		m.G2 = b
		g = dynamicOffset(m.G2)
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
			*(*int32)(unsafe.Add(a, _consts[120])) = d
			*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(d)
			p = *(*int32)(unsafe.Add(a, _consts[119]))
			q = *(*int32)(unsafe.Add(a, _consts[118]))
			*(*int32)(unsafe.Add(a, _consts[122])) = q
			*(*int32)(unsafe.Add(a, _consts[123])) = p
			return
		}
	}
}
func Fn7106(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, f, n, o, p, q, r, g, s, t, u, v, w, x, y int32
	var h, z, A, B, C, D, E, F, i, G, H, b, d, I, j, J int32
	var K, L, N, O, P, Q, R, k, S, T, U, V, W int32
	_ = J
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	if l == 2 {
		goto a
	}
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	h = g
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	i = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	d = h
g:
	I = m.G1
	j = 0
	if base.B2i32(I == j)|base.B2i32(i == j) != 0 {
		goto h
	}
i:
	L = m.G1
	if L == 0 {
		goto j
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = 18735184
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = e
	*(*int32)(unsafe.Add(a, _consts[121])) = e
	*(*int32)(unsafe.Add(a, _consts[126])) = l0
	*(*int32)(unsafe.Add(a, _consts[127])) = 18759768
	*(*int32)(unsafe.Add(a, _consts[128])) = 18735192
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = 3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	m.G1 = f
	m.G2 = n
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(uint32(r) < uint32(p)) {
		m.StepsLeft = c
		return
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
	h = y
	goto c
l:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + k
	goto k
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	i = F
	goto e
f:
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 117
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16818326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16875697
	*(*int32)(unsafe.Add(a, uint32(b))) = 16899276
	d = b
	goto g
h:
	m.StepsLeft = c - 1
	J = Fn7259(m, 18572104, 16955816, d)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto l
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7109(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 18759768
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	return c
}
func Fn7110(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[130])) = 16867146
	return 0
}
func Fn7112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if l1 != c {
		*(*int32)(unsafe.Add(b, _consts[58])) = 28
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	Fn7301(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7113(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(e, _consts[58])) = a
	d = -1
c:
	return d
b:
	a = 28
	goto a
}
func Fn7115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[58])) = 28
		return 3208
	}
	switch l0 - 9 {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[58])) = 28
		return 3208
	default:
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = l1
		return c
	}
}
func Fn7119(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, n, b, D, f, E, g, F, o, h, G, i, d, p, q, r int32
	var s, j, t, u, v, k, w, x, H, e, y, z, A, B, C, I int32
	l = 18535888
	if 4294967232 <= uint32(l0-65) {
		goto d
	}
	C = l
e:
	I = *(*int32)(unsafe.Add(c, _consts[132]))
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, _consts[132])) = 18760132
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
func Fn7134(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn7151(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[133])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn7171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aj, q, h, ak, i, al, j, am, C, k, an, r, e, D, E int32
	var F, G, s, H, I, J, t, K, L, ao, g, N, ap, O, P, Q int32
	var u, R, S, T, v, U, w, V, x, W, X, d, f, l, Y, Z int32
	var aa, y, ab, ac, z, n, ad, A, o, p, B, ae, af, ag, ah, ai int32
	c = *(*int32)(unsafe.Add(b, _consts[134]))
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
	aj = Fn7293(m, c)
	b = m.M
	a = m.StepsLeft
	q = aj + 1
	m.StepsLeft = a - 1
	h = Fn7300(m, q)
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
	*(*int32)(unsafe.Add(b, _consts[58])) = 48
	m.StepsLeft = a
	return 0
h:
	N = 0
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[58])) = 68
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
func Fn7181(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = 52
	return -1
}
func Fn7187(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, _consts[132]))
	if c != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[132])) = 18760132
	}
	if uint32(l0) <= 76 {
		b = l0
	} else {
		b = 0
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[135]))))
	return d + 18537440
}
func Fn7190(m *base.Module, l0 int32, l1 int64) {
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
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(l3))) = 18539158
	} else {
	}
	return
}
func Fn7194(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[58])) = 61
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 18539158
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[136]))))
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
func Fn7196(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[58])) = 28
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
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[137]))))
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
func Fn7212(m *base.Module) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, _consts[132]))
	if b != 0 {
		d = b
	} else {
		c = 18760132
		*(*int32)(unsafe.Add(a, _consts[132])) = c
		d = c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		e = 16906637
	} else {
		e = 16890713
	}
	return e
}
func Fn7215(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn7219(m *base.Module, l0 float64) float64 {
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
	C = Fn7224(m, 0)
	a = m.M
	b = m.StepsLeft
	c = C
a:
	y = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, y), y)
b:
	D = *(*float64)(unsafe.Add(a, _consts[138]))
	o = *(*float64)(unsafe.Add(a, _consts[139]))
	p = base.F64_add(base.F64_mul(g, D), o)
	q = base.F64_sub(p, o)
	E = *(*float64)(unsafe.Add(a, _consts[140]))
	F = *(*float64)(unsafe.Add(a, _consts[141]))
	d = base.F64_add(base.F64_mul(q, E), base.F64_add(base.F64_mul(q, F), g))
	h = base.F64_mul(d, d)
	G = *(*float64)(unsafe.Add(a, _consts[142]))
	H = *(*float64)(unsafe.Add(a, _consts[143]))
	I = *(*float64)(unsafe.Add(a, _consts[144]))
	J = *(*float64)(unsafe.Add(a, _consts[145]))
	l = base.I64_reinterpret_f64(p)
	A = base.I32_wrap_i64(l) << 4 & 2032
	K = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(d, G), H)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(d, I), J)), base.F64_add(K, d)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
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
	B = Fn7223(m, 0)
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
func Fn7220(m *base.Module, l0 float64) float64 {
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
	ap = Fn7225(m, base.F64_add(a, float64(-1416.0996898839683)))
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
	ag = Fn7224(m, 0)
	c = m.M
	d = m.StepsLeft
	g = ag
b:
	m.StepsLeft = d
	return base.F64_mul(base.F64_add(g, base.F64_div(float64(1), g)), float64(0.5))
f:
	ah = *(*float64)(unsafe.Add(c, _consts[138]))
	Q = *(*float64)(unsafe.Add(c, _consts[139]))
	R = base.F64_add(base.F64_mul(a, ah), Q)
	S = base.F64_sub(R, Q)
	ai = *(*float64)(unsafe.Add(c, _consts[140]))
	aj = *(*float64)(unsafe.Add(c, _consts[141]))
	j = base.F64_add(base.F64_mul(S, ai), base.F64_add(base.F64_mul(S, aj), a))
	t = base.F64_mul(j, j)
	ak = *(*float64)(unsafe.Add(c, _consts[142]))
	al = *(*float64)(unsafe.Add(c, _consts[143]))
	am = *(*float64)(unsafe.Add(c, _consts[144]))
	an = *(*float64)(unsafe.Add(c, _consts[145]))
	z = base.I64_reinterpret_f64(R)
	ae = base.I32_wrap_i64(z) << 4 & 2032
	ao = *(*float64)(unsafe.Add(c, uint32(ae)+uint32(_consts[146])))
	u = base.F64_add(base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(j, ak), al)), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(j, am), an)), base.F64_add(ao, j)))
	aq = *(*int64)(unsafe.Add(c, uint32(ae)+uint32(_consts[147])))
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
	af = Fn7223(m, 0)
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
func Fn7222(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn7223(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn7224(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn7232(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn7238(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn7240(m *base.Module, l0 int64) int32 {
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
func Fn7245(m *base.Module, l0 float64) float64 {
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
	G = Fn7225(m, base.F64_add(a, float64(-1416.0996898839683)))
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
func Fn7256(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if a < 0 {
		*(*int32)(unsafe.Add(c, _consts[58])) = 8
		b = -1
	} else {
		b = a
	}
	return b
}
func Fn7257(m *base.Module, l0 int32) int32 {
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
	i = Fn7287(m, l0, h)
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
	l = Fn7287(m, l0, k)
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
func Fn7268(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7282(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7285(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn7286(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn7293(m, l0)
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
func Fn7288(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7291(m *base.Module, l0 int32) int32 {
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
	l = Fn7300(m, k)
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
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var l, n, h, b, i, a, e, o, p, j, q, r, s, f, c, t int32
	var k, u int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if l != 0 {
		goto c
	}
	s = l1
d:
	f = s
	c = 0
a:
	if uint32(c-65) < 26 {
		goto e
	}
	t = c
f:
	k = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(k-65) < 26 {
		goto g
	}
	u = k
h:
	m.StepsLeft = d
	return t - u
b:
	m.StepsLeft = d
	return 0
c:
	n = 1
	h = l0 + n
	b = l1
	i = l2 - n
	a = l
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if e == 0 {
		f = b
		c = a
		goto a
	}
	if i == 0 {
		f = b
		c = a
		goto a
	}
	if a != e {
		goto j
	}
k:
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		a = r
		goto i
	}
	s = q
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	o = a
m:
	if uint32(e-65) < 26 {
		goto n
	}
	p = e
o:
	if o != p {
		f = b
		c = a
		goto a
	}
	goto k
l:
	o = a | 32
	goto m
n:
	p = e | 32
	goto o
e:
	t = c | 32
	goto f
g:
	u = k | 32
	goto h
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7296(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7297(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7299(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(d, _consts[58])) = 48
	return -1
}
func Fn7302(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn7300(m, b)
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
func Fn7305(m *base.Module, l0 int32) int32 {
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
func Fn7309(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn7312(m *base.Module, l0 int32, l1 int32) {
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
func Fn7313(m *base.Module, l0 int32, l1 int32) {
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
func Fn7315(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
	Fn7306(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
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
func Fn7316(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn7317(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn7318(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
func Fn7319(m *base.Module, l0 int32) {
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
func Fn7320(m *base.Module) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 0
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
func Fn7322(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
