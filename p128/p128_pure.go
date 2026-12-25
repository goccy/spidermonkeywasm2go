//go:build !arm64 && !amd64

package p128

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p127"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, c, n, o, f, g, p, i, d, h int32
	var j, e, q, k, r int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(n) {
		h = 0
		goto a
	}
	f = c + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(e) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(f))) = q | base.I64_extend_i32_u(i&127)<<(uint(e)%64)
	if i < 0 {
		e = e + 7
		goto c
	}
	d = 1
d:
	if d == 0 {
		h = d
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	r = int64(uint64(k) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(k) & 7
	h = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	d = 0
	goto d
}
func Fn31(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	var f int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	f = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(c)<<32
b:
	m.StepsLeft = a
	return f
a:
	if c == 0 {
		f = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 0
}
func Fn35(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, g, h, i, o, j, k, p, q, l, r int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		e = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if n+10 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
			m.StepsLeft = b - 1
			h = Fn1064(m, e, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			e = h
			continue
			break
		}
	} else {
		i = 128
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		m.StepsLeft = b - 1
		o = Fn1061(m, i)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = o
	}
	c = l1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		j = base.I32_wrap_i64(c)
		if 128 <= uint64(c) {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			q = j | 128
			*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(q)
			c = int64(uint64(c) >> 7)
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l+r))) = uint8(j)
	m.StepsLeft = b
	return
}
func Fn37(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, d, o, g, h, c, i, p, j, k, l, e, q, r int32
	var s int64
	_ = o
	n = m.G0
	f = 16
	d = n - f
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	o = Fn33(m, l1, d+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.I32_wrap_i64(s)
	if uint32(g) < uint32(h+c) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
		i = 8637602
		m.StepsLeft = b - 1
		p = Fn1018(m, i)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn609(m, l0, i, p)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	if uint32(c) < 2147483639 {
		if uint32(c) <= 10 {
			*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(c)
			e = l0
		} else {
			j = 2147483640
			k = c & j
			m.StepsLeft = b - 1
			l = Fn909(m, k+8)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k - j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = l
			e = l
		}
		if c != 0 {
			base.MemoryCopy(m, e, h, c)
		} else {
		}
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(q)
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = r + c
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn38(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c int32
	var g int64
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if d < 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	m.StepsLeft = b
	return
}
func Fn45(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, g, p, h, i, j, k, q, r, l, s, t, d, u, n int32
	var v, c, w, x, y int32
	var e int64
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if f < 0 {
		g = o
	} else {
		g = f
	}
	if g != 0 {
		m.StepsLeft = b - 1
		Fn35(m, l0, base.I64_extend_i32_u(int32(2))|base.I64_extend_i32_u(int32(1))<<3)
		a = m.M
		b = m.StepsLeft
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		if h < 0 {
			i = p
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		Fn79(m, l0, 10)
		a = m.M
		b = m.StepsLeft
		e = base.I64_extend_i32_u(i)
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = base.I32_wrap_i64(e)
			if 128 <= uint64(e) {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				r = j | 128
				*(*uint8)(unsafe.Add(a, uint32(k+q))) = uint8(r)
				e = int64(uint64(e) >> 7)
				continue
			}
			break
			break
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(j)
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
		u = base.B2i32(d < 0)
		if d < 0 {
			n = t
		} else {
			n = l1
		}
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if d < 0 {
			c = v
		} else {
			c = d
		}
		m.StepsLeft = b - 1
		Fn79(m, l0, c)
		a = m.M
		b = m.StepsLeft
		if c != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, w+x, n, c)
		} else {
		}
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn79(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, j, g, h, i, c, k int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if j+l1 <= f {
				break
			}
			g = f << 1
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
			m.StepsLeft = a - 1
			h = Fn1064(m, e, g)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0))) = h
			e = h
			continue
			break
		}
	} else {
		i = 128
		if l1 <= i {
			c = i
		} else {
			c = l1
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
		m.StepsLeft = a - 1
		k = Fn1061(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
	}
	m.StepsLeft = a
	return
}
func Fn80(m *base.Module, l0 int32, l1 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, b, j, f, k, l, g, e, c, n, o, p, q int32
	var r, h int64
	i = m.G0
	b = i - 16
	m.G0 = b
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l1) | -498216206336
		f = 8
		k = 0
		l = m.G0
		g = 16
		e = l - g
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + f
		m.StepsLeft = d - 1
		c = Fn10869(m, 24)
		a = m.M
		d = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(c))) = c
		n = *(*int32)(unsafe.Add(a, uint32(e+12)))
		r = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
		o = *(*int32)(unsafe.Add(a, uint32(e+f)))
		m.StepsLeft = d - 1
		Fn3711(m, o, 13, c)
		a = m.M
		d = m.StepsLeft
		m.G0 = e + g
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		h = base.I64_extend_i32_u(c)
	} else {
		h = 0
	}
	m.G0 = b + 16
	m.StepsLeft = d
	return h
}
func Fn81(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, e, b, j, k, l, n, f, g, h int32
	var o int64
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	e = 24
	m.StepsLeft = c - 1
	b = Fn1061(m, e)
	a = m.M
	c = m.StepsLeft
	if b|0 == 0 {
		m.StepsLeft = c - 1
		Fn10870(m, e)
		a = m.M
		c = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(b))) = b
		k = *(*int32)(unsafe.Add(a, uint32(d+12)))
		o = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		l = *(*int32)(unsafe.Add(a, uint32(d+8)))
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if n != b {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l)+112))
			g = f + 156
			*(*int32)(unsafe.Add(a, uint32(b))) = f + 3936
			h = *(*int32)(unsafe.Add(a, uint32(g)+3784))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(h))) = b
			*(*int32)(unsafe.Add(a, uint32(g)+3784)) = b
			m.G0 = d + 16
			m.StepsLeft = c
			return base.I64_extend_i32_u(b)
		}
	}
}
func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, Q, R, l, S, r, T, c, d, U, w, x, V, W, X, y int32
	var Y, n, Z, s, aa, e, f, ab, z, A, ac, ad, ae, af, o, ag int32
	var t, ah, K, ai, L, B, C, k, aj, ak, al, am, an, ao, ap, N int32
	var O, aq, ar, P, D, as, p, at, u, au, g, h, av, E, F, aw int32
	var ax, ay, G, az, q, aA, v, aB, i, j, aC, H, I, aD, aE, aF int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, Z, ah, aj, ak, al, am, an, ao, ap, aq, ar, at, aA
	J = 8628041
	m.StepsLeft = b - 1
	Q = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, J, Q)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	S = base.B2i32(l < 0)
	if l < 0 {
		goto g
	}
	r = 10
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l < 0 {
		goto i
	}
	c = l
j:
	m.StepsLeft = b - 1
	d = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if uint32(r-c) < uint32(d) {
		goto k
	}
	if d != 0 {
		goto l
	}
b:
	y = 8627970
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	Z = base.B2i32(n < 0)
	if n < 0 {
		goto m
	}
	s = 10
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < 0 {
		goto o
	}
	e = n
p:
	m.StepsLeft = b - 1
	f = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	if uint32(s-e) < uint32(f) {
		goto q
	}
	if f != 0 {
		goto r
	}
c:
	af = m.G0
	o = af - 16
	m.G0 = o
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	ah = base.B2i32(t < 0)
	if t < 0 {
		goto s
	}
	K = t
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 0 {
		goto u
	}
	L = l2
v:
	B = L
	C = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto x
	}
	m.G0 = o + 16
	D = 8628041
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	at = base.B2i32(p < 0)
	if p < 0 {
		goto y
	}
	u = 10
z:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < 0 {
		goto A
	}
	g = p
B:
	m.StepsLeft = b - 1
	h = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	if uint32(u-g) < uint32(h) {
		goto C
	}
	if h != 0 {
		goto D
	}
d:
	if l3 != 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	r = R&2147483647 - 1
	goto h
i:
	c = T
	goto j
k:
	m.StepsLeft = b - 1
	Fn613(m, l0, r, d+c-r, c, c, d, l1)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l < 0 {
		goto G
	}
	w = l0
H:
	if d != 0 {
		goto I
	}
J:
	x = d + c
	V = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if V < 0 {
		goto K
	}
	W = x & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(W)
L:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(x+w))) = uint8(X)
	goto b
G:
	w = U
	goto H
I:
	base.MemoryCopy(m, w+c, l1, d)
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto L
m:
	s = Y&2147483647 - 1
	goto n
o:
	e = aa
	goto p
q:
	m.StepsLeft = b - 1
	Fn613(m, l0, s, f+e-s, e, e, f, y)
	a = m.M
	b = m.StepsLeft
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n < 0 {
		goto M
	}
	z = l0
N:
	if f != 0 {
		goto O
	}
P:
	A = f + e
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if ac < 0 {
		goto Q
	}
	ad = A & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ad)
R:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(ae)
	goto c
M:
	z = ab
	goto N
O:
	base.MemoryCopy(m, z+e, y, f)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto R
s:
	K = ag
	goto t
u:
	L = ai
	goto v
x:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch k - 8 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto e
	case 4:
		goto V
	case 5:
		goto W
	default:
	}
	if k != 92 {
		goto X
	}
	m.StepsLeft = b - 1
	ak = Fn612(m, l0, 8539786)
	a = m.M
	b = m.StepsLeft
a:
	P = 1
	B = B + P
	C = C - P
	goto w
e:
	if uint32(k) <= 31 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn615(m, l0, base.I32_extend8_s(k))
	a = m.M
	b = m.StepsLeft
	goto a
V:
	m.StepsLeft = b - 1
	ap = Fn612(m, l0, 8498136)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	m.StepsLeft = b - 1
	ao = Fn612(m, l0, 8535695)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	m.StepsLeft = b - 1
	an = Fn612(m, l0, 8430647)
	a = m.M
	b = m.StepsLeft
	goto a
W:
	m.StepsLeft = b - 1
	am = Fn612(m, l0, 8465210)
	a = m.M
	b = m.StepsLeft
	goto a
U:
	m.StepsLeft = b - 1
	al = Fn612(m, l0, 8477507)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	if k != 34 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn612(m, l0, 8627929)
	a = m.M
	b = m.StepsLeft
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	N = 8
	O = o + N
	m.StepsLeft = b - 1
	aq = Fn991(m, O, N, 8401501, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn612(m, l0, O)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	u = as&2147483647 - 1
	goto z
A:
	g = au
	goto B
C:
	m.StepsLeft = b - 1
	Fn613(m, l0, u, h+g-u, g, g, h, D)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < 0 {
		goto Z
	}
	E = l0
aa:
	if h != 0 {
		goto ab
	}
ac:
	F = h + g
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if aw < 0 {
		goto ad
	}
	ax = F & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ax)
ae:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(F+E))) = uint8(ay)
	goto d
Z:
	E = av
	goto aa
ab:
	base.MemoryCopy(m, E+g, D, h)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto ae
E:
	G = 8582551
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	aA = base.B2i32(q < 0)
	if q < 0 {
		goto af
	}
	v = 10
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < 0 {
		goto ah
	}
	i = q
ai:
	m.StepsLeft = b - 1
	j = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	if uint32(v-i) < uint32(j) {
		goto aj
	}
	if j != 0 {
		goto ak
	}
f:
	goto F
af:
	v = az&2147483647 - 1
	goto ag
ah:
	i = aB
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn613(m, l0, v, j+i-v, i, i, j, G)
	a = m.M
	b = m.StepsLeft
	goto f
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q < 0 {
		goto al
	}
	H = l0
am:
	if j != 0 {
		goto an
	}
ao:
	I = j + i
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if aD < 0 {
		goto ap
	}
	aE = I & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aE)
aq:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(I+H))) = uint8(aF)
	goto f
al:
	H = aC
	goto am
an:
	base.MemoryCopy(m, H+i, G, j)
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto aq
}
func Fn88(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e, i, h int32
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	if l1 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return l0
a:
	if l1 < 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	c = Fn1061(m, l1)
	b = m.M
	a = m.StepsLeft
	if c|base.B2i32(l1 == f) == f {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1 + c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = l1
	e = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g + l1
	goto b
c:
	m.StepsLeft = a - 1
	Fn155(m, 8453963)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn10870(m, l1)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(i)
	h = 1
	d = d - h
	e = e + h
	goto e
}
func Fn93(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, e, f, h, i int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = c + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn95(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, k, r, y, c, z, g, A, i, B, s, C, t, l, n, f int32
	var D, E, F, G, H, I, J, u, v, K, L, w, N, O, o, P int32
	var h, Q, j, R, d, e, S, p, q, T, U, V int32
	_, _, _, _, _, _, _, _, _, _, _ = B, D, E, F, G, H, I, J, K, L, Q
	x = m.G0
	k = x - 16
	m.G0 = k
	r = 8627935
	m.StepsLeft = a - 1
	y = Fn1018(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn609(m, l0, r, y)
	b = m.M
	a = m.StepsLeft
	c = k + 4
	m.StepsLeft = a - 1
	Fn84(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.G0
	g = z - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = int32(*(*int8)(unsafe.Add(b, uint32(c)+11)))
	B = base.B2i32(i < 0)
	if i < 0 {
		goto d
	}
	s = i
e:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if i < 0 {
		goto f
	}
	t = c
g:
	l = t
	n = s
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n != 0 {
		goto i
	}
	m.G0 = g + 16
	N = int32(*(*int8)(unsafe.Add(b, uint32(c)+11)))
	if N < 0 {
		goto j
	}
k:
	o = 8393828
	P = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	Q = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	j = 10
m:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h < 0 {
		goto n
	}
	d = h
o:
	m.StepsLeft = a - 1
	e = Fn1018(m, o)
	b = m.M
	a = m.StepsLeft
	if uint32(j-d) < uint32(e) {
		goto p
	}
	if e != 0 {
		goto q
	}
b:
	m.G0 = k + 16
	m.StepsLeft = a
	return
d:
	s = A
	goto e
f:
	t = C
	goto g
i:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	switch f - 8 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto c
	case 4:
		goto u
	case 5:
		goto v
	default:
	}
	if f != 92 {
		goto w
	}
	m.StepsLeft = a - 1
	E = Fn612(m, l0, 8539786)
	b = m.M
	a = m.StepsLeft
a:
	w = 1
	l = l + w
	n = n - w
	goto h
c:
	if uint32(f) <= 31 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn615(m, l0, base.I32_extend8_s(f))
	b = m.M
	a = m.StepsLeft
	goto a
u:
	m.StepsLeft = a - 1
	J = Fn612(m, l0, 8498136)
	b = m.M
	a = m.StepsLeft
	goto a
r:
	m.StepsLeft = a - 1
	I = Fn612(m, l0, 8535695)
	b = m.M
	a = m.StepsLeft
	goto a
s:
	m.StepsLeft = a - 1
	H = Fn612(m, l0, 8430647)
	b = m.M
	a = m.StepsLeft
	goto a
v:
	m.StepsLeft = a - 1
	G = Fn612(m, l0, 8465210)
	b = m.M
	a = m.StepsLeft
	goto a
t:
	m.StepsLeft = a - 1
	F = Fn612(m, l0, 8477507)
	b = m.M
	a = m.StepsLeft
	goto a
w:
	if f != 34 {
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn612(m, l0, 8627929)
	b = m.M
	a = m.StepsLeft
	goto a
x:
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	u = 8
	v = g + u
	m.StepsLeft = a - 1
	K = Fn991(m, v, u, 8401501, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn612(m, l0, v)
	b = m.M
	a = m.StepsLeft
	goto a
j:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1062(m, O)
	b = m.M
	a = m.StepsLeft
	goto k
l:
	j = P&2147483647 - 1
	goto m
n:
	d = R
	goto o
p:
	m.StepsLeft = a - 1
	Fn613(m, l0, j, e+d-j, d, d, e, o)
	b = m.M
	a = m.StepsLeft
	goto b
q:
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h < 0 {
		goto y
	}
	p = l0
z:
	if e != 0 {
		goto A
	}
B:
	q = e + d
	T = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
	if T < 0 {
		goto C
	}
	U = q & 127
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(U)
D:
	V = 0
	*(*uint8)(unsafe.Add(b, uint32(q+p))) = uint8(V)
	goto b
y:
	p = S
	goto z
A:
	base.MemoryCopy(m, p+d, o, e)
	goto B
C:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = q
	goto D
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, f, C, c, h, r, s, i, D, d, j, t, u, E, k int32
	var F, v, G, l, H, w, x, I, e, n, J, o, y, p, K, q int32
	var z, L, A, N int32
	B = m.G0
	g = 16
	f = B - g
	m.G0 = f
	C = m.G0
	c = C - g
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r&g == 0 {
		goto a
	}
	d = h
	j = r
b:
	t = d + 8
	u = j & 64
	if j&1024 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != 0 {
		goto d
	}
	l = G
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + H<<1
	w = c + 12
	m.StepsLeft = b - 1
	Fn6418(m, w, l1, c+4)
	a = m.M
	b = m.StepsLeft
	x = w
f:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	e = I
g:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	if e == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	L = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l0, e, L)
	a = m.M
	b = m.StepsLeft
i:
	A = f + 12
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return
a:
	s = 0
	m.StepsLeft = b - 1
	i = Fn5955(m, h, l1)
	a = m.M
	b = m.StepsLeft
	if i == s {
		e = s
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	d = i
	j = D
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u != 0 {
		goto j
	}
	k = E
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + F
	v = c + 12
	m.StepsLeft = b - 1
	Fn6424(m, v, l1, c+4)
	a = m.M
	b = m.StepsLeft
	x = v
	goto f
j:
	k = t
	goto k
d:
	l = t
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	n = l1 + 1104
	J = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if n == J {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	p = l1 + 1128
	K = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if p == K {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = o + 3936
	y = *(*int32)(unsafe.Add(a, uint32(o)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+3940)) = n
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = q + 3816
	z = *(*int32)(unsafe.Add(a, uint32(q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+3820)) = p
	goto o
}
func Fn119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 4 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = f << 2
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, int32(4), g, c)
	return
}
func Fn130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, l, g, n, o, p, h, q, r, s, t, i, j, u int32
	var v, w, k, x, y, c int32
	_ = r
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
	if f == 0 {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		c = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if l != 0 {
		c = e
		goto a
	}
	g = 0
	n = base.AtomicLoad32_8u(m, d, int32(88))
	if n != 0 {
		c = g
		goto a
	}
	o = base.AtomicLoad32_8u(m, f, int32(16))
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p != 0 {
		goto c
	}
	q = 0
	r = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(l0)+1260)), base.Ui32(int32(8))))
	s = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276)), uint32(s))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	m.StepsLeft = b - 1
	i = Fn1044(m, t)
	a = m.M
	b = m.StepsLeft
	if i == q {
		goto d
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(x+40))) = i
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	m.StepsLeft = b
	return h
e:
	c = 1
	goto a
f:
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(y+40))) = k
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1268))
	if base.B2i32(j == 2)|base.B2i32(uint32(j-4) < 4294967293) == 0 {
		goto h
	}
b:
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[1]))))
	m.StepsLeft = b - 1
	k = Fn1046(m, w)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7353(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1268)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1264))
	m.StepsLeft = b - 1
	v = Fn1033(m, u)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn142(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, l, d, f, n, o, g, p, h, q, r, i, s int32
	_ = r
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn1041(m, c+12, 0, 17, l0)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		m.StepsLeft = a - 1
		Fn6650(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(c)+12))
		l = m.G0
		d = l - 16
		m.G0 = d
		f = 2
		n = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(e)+28)), base.Ui32(f), base.Ui32(int32(3))))
		if n != f {
			o = 1
			g = d + 12
			p = m.G1
			h = p + 52
			if g != 0 {
				q = int32(*(*uint8)(unsafe.Add(b, uint32(h)+36)))
				*(*int32)(unsafe.Add(b, uint32(g))) = q
			} else {
			}
			*(*uint8)(unsafe.Add(b, uint32(h)+36)) = uint8(o)
			m.StepsLeft = a - 1
			r = Fn1043(m, e)
			b = m.M
			a = m.StepsLeft
			i = *(*int32)(unsafe.Add(b, uint32(d)+12))
			if uint32(i) <= 2 {
				s = m.G1
				*(*uint8)(unsafe.Add(b, uint32(s+52)+36)) = uint8(i)
			} else {
			}
		} else {
		}
		m.G0 = d + 16
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, b, d, g, h, i, j int32
	var k, l int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f - c
	d = e - b
	if b != 0 {
		base.MemoryCopy(m, d, c, b)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = l
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return
}
func Fn163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, h, g, p, q, r, s, t, u, v, c, i int32
	var w, j, k, l int32
	if 536870911 < uint32(l1) {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn1061(m, l1<<3)
	b = m.M
	a = m.StepsLeft
	d = n
e:
	if d != 0 {
		goto f
	}
	if 536870911 < uint32(l1) {
		goto g
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e&1 != 0 {
		goto h
	}
	w = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+73)) = uint8(w)
	j = 0
i:
	k = j
j:
	l = k
k:
	m.StepsLeft = a
	return l
d:
	d = 0
	goto e
f:
	l = d
	goto k
g:
	k = 0
	goto j
h:
	f = e & -2
	o = *(*int32)(unsafe.Add(b, uint32(f)+112))
	h = 0
	g = l1 << 3
	p = m.G1
	q = *(*int32)(unsafe.Add(b, uint32(p+172)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+112))
	s = *(*int32)(unsafe.Add(b, uint32(r)+968))
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3511(m, o+832)
	b = m.M
	a = m.StepsLeft
	switch h {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j = i
	goto i
c:
	goto o
a:
	i = 0
	goto c
b:
	if c != 0 {
		i = c
		goto c
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6684(m, f)
	b = m.M
	a = m.StepsLeft
	goto a
l:
	m.StepsLeft = a - 1
	v = Fn1061(m, g)
	b = m.M
	a = m.StepsLeft
	c = v
	goto b
n:
	m.StepsLeft = a - 1
	u = Fn1064(m, h, g)
	b = m.M
	a = m.StepsLeft
	c = u
	goto b
m:
	m.StepsLeft = a - 1
	t = Fn1063(m, g, 1)
	b = m.M
	a = m.StepsLeft
	c = t
	goto b
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, j, k, f, e, d, b, l, n, h int32
	var o, i, p int64
	g = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = j << 3
	e = k
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if f == 0 {
			break
		}
		d = m.G0
		b = d + -64
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8413418
		o = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
		l = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
		m.StepsLeft = c - 1
		Fn3522(m, d+-40, d+-16, d+-52)
		a = m.M
		c = m.StepsLeft
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if n == 0 {
		} else {
			i = *(*int64)(unsafe.Add(a, uint32(b)+24))
			p = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if i == p {
			} else {
				*(*int64)(unsafe.Add(a, uint32(e))) = i
			}
		}
		m.G0 = b - -64
		h = 8
		f = f - h
		e = e + h
		continue
		break
	}
	m.StepsLeft = c
	return
}
func Fn172(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	return
}
func Fn173(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	return
}
func Fn177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, e, f int32
	if 1073741824 <= uint32(l1) {
		m.StepsLeft = a - 1
		Fn155(m, 8453963)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = g - h
		d = c >> 1
		if uint32(l1) < uint32(d) {
			e = d
		} else {
			e = l1
		}
		if 2147483644 <= uint32(c) {
			f = 1073741823
		} else {
			f = e
		}
		m.StepsLeft = a
		return f
	}
}
func Fn185(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, j, e int32
	_ = j
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = g
	d = f << 2
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d == 0 {
			break
		}
		h = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(h)+12))
		m.StepsLeft = a - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8413418)
		b = m.M
		a = m.StepsLeft
		e = 4
		c = c + e
		d = d - e
		continue
		break
	}
	m.StepsLeft = a
	return
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	b := m.M
	var h, j, i, c, a, d, k, l, n, f, g int32
	var o, p int64
	h = l1 + 4
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if j == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	c = h
	d = j
	i = c
	a = d
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+16))
	if uint64(o) < uint64(p) {
		goto d
	}
	if o == p {
		f = a
		g = i
		goto a
	}
	l = a + 4
	n = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if n != 0 {
		c = l
		d = n
		i = c
		a = d
		goto b
	}
	f = a
	g = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return
c:
	f = h
	g = h
	goto a
d:
	k = *(*int32)(unsafe.Add(b, uint32(a)))
	if k != 0 {
		c = a
		d = k
		i = c
		a = d
		goto b
	}
	f = a
	g = a
	goto a
}
func Fn192(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, c, e, f, i, b int32
	var g, j, k int64
	h = m.G0
	c = h - 32
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = d - 1
	e = m.Wasi_snapshot_preview1.Random_get(m, c+8, int32(16))
	a = m.M
	d = m.StepsLeft
	if e != 0 {
		*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(e)
		f = 30
		i = m.G0
		b = i - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 25335740
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25335724
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + f
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+8) | 158913789952
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b) | 163208757248
		m.StepsLeft = d - 1
		Fn197(m, 8389312, b+16, 25335772)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = c + 32
		m.StepsLeft = d
		return
	}
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, c, e, f, g, h, i int32
	d = 0
	if l3 < d {
		g = 1
		h = d
		i = 4
	} else {
		if l1 != 0 {
			m.StepsLeft = a - 1
			j = Fn1064(m, l2, l3)
			b = m.M
			a = m.StepsLeft
			c = j
		} else {
			m.StepsLeft = a - 1
			k = Fn1061(m, l3)
			b = m.M
			a = m.StepsLeft
			c = k
		}
		if c == 0 {
			e = 1
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
			f = e
		} else {
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
			f = 0
		}
		g = f
		h = l3
		i = 8
	}
	*(*int32)(unsafe.Add(b, uint32(i+l0))) = h
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a
	return
}
func Fn198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, g, s, h, i, d, j, t, u, f, k, l, n, o int32
	var p, v, q, w, x int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = c + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 8
	i = g << 1
	if uint32(i) <= uint32(h) {
		d = h
	} else {
		d = i
	}
	j = 0
	if d < j {
		n = 1
		o = j
		p = 4
	} else {
		if g != 0 {
			m.StepsLeft = b - 1
			t = Fn1064(m, s, d)
			a = m.M
			b = m.StepsLeft
			f = t
		} else {
			m.StepsLeft = b - 1
			u = Fn1061(m, d)
			a = m.M
			b = m.StepsLeft
			f = u
		}
		if f == 0 {
			k = 1
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
			l = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
			l = 0
		}
		n = l
		o = d
		p = 8
	}
	*(*int32)(unsafe.Add(a, uint32(p+e))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v == 1 {
		q = *(*int32)(unsafe.Add(a, uint32(c)+8))
		w = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if q != 0 {
			m.StepsLeft = b - 1
			Fn193(m, q, w)
			a = m.M
			b = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = b - 1
			Fn195(m)
			a = m.M
			b = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
}
func Fn199(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, i, b, j, h, t, c, k, u, g, l, v, d, f, n, o int32
	var w, x, p, y, z, A, q, B, C int32
	var r, D int64
	s = m.G0
	i = 32
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	j = 12
	r = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+j) | r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+8) | r
	h = 16
	t = m.G0
	c = t - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8623441
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 22689012
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + j
	u = m.G0
	g = u - h
	m.G0 = g
	l = c + 20
	D = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	v = m.G0
	d = v - h
	m.G0 = d
	f = g + 4
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o&k != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(o) >> 1)
		*(*int32)(unsafe.Add(a, uint32(d))) = w
		x = *(*int32)(unsafe.Add(a, uint32(f)+4))
		p = *(*int32)(unsafe.Add(a, uint32(f)+8))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335236, x, y, z)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		A = *(*int32)(unsafe.Add(a, uint32(f)+4))
		q = *(*int32)(unsafe.Add(a, uint32(f)+8))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335264, A, B, C)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, i, b, h, r, c, j, s, g, k, t, d, f, l, n, u int32
	var v, o, w, x, y, p, z, A int32
	var B int64
	q = m.G0
	i = 32
	b = q - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b) | 163208757248
	h = 16
	r = m.G0
	c = r - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8389312
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	s = m.G0
	g = s - h
	m.G0 = g
	k = c + 20
	B = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = B
	t = m.G0
	d = t - h
	m.G0 = d
	f = g + 4
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&j != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(n) >> 1)
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		v = *(*int32)(unsafe.Add(a, uint32(f)+4))
		o = *(*int32)(unsafe.Add(a, uint32(f)+8))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335236, v, w, x)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		y = *(*int32)(unsafe.Add(a, uint32(f)+4))
		p = *(*int32)(unsafe.Add(a, uint32(f)+8))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335264, y, z, A)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, e, f, i, b int32
	var j, g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(d) {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = 3
		f = h + l1<<(uint(e)%32)
		j = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(j)))>>(uint(e)%32))
		m.StepsLeft = c
		return f
	}
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+8) | g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+12) | g
	m.StepsLeft = c - 1
	Fn197(m, 8389145, b+16, 21518956)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, i, b, j, h, t, c, k, u, g, l, v, d, f, n, o int32
	var w, x, p, y, z, A, q, B, C int32
	var r, D int64
	s = m.G0
	i = 32
	b = s - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b+8) | r
	j = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b+j) | r
	h = 16
	t = m.G0
	c = t - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8389145
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + j
	u = m.G0
	g = u - h
	m.G0 = g
	l = c + 20
	D = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	v = m.G0
	d = v - h
	m.G0 = d
	f = g + 4
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o&k != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(o) >> 1)
		*(*int32)(unsafe.Add(a, uint32(d))) = w
		x = *(*int32)(unsafe.Add(a, uint32(f)+4))
		p = *(*int32)(unsafe.Add(a, uint32(f)+8))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335236, x, y, z)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		A = *(*int32)(unsafe.Add(a, uint32(f)+4))
		q = *(*int32)(unsafe.Add(a, uint32(f)+8))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
		m.StepsLeft = e - 1
		Fn535(m, d, 25335264, A, B, C)
		a = m.M
		e = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn266(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, B, C, D, c, e, E, k, F, l, n, f, o, p, g, G int32
	var q, h, r, s, t, u, H, v, i, w, x, j, I, J, y, b int32
	var z, K int32
	if uint32(l1) <= 4095 {
		goto c
	}
	c = l0 + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l1) < uint32(k) {
		goto d
	}
	b = e - 2
a:
	if uint32(b) < uint32(e) {
		goto e
	}
	z = c
f:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = d
	return K
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>5)&134217726))))
	D = *(*int32)(unsafe.Add(a, uint32(A+(C+l1&63)<<2)))
	m.StepsLeft = d
	return D
b:
	b = y + l1&15
	goto a
g:
	m.StepsLeft = d - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if F != 0 {
		goto h
	}
	l = 1020
i:
	n = l + int32(uint32(l1)>>14)
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) <= uint32(n) {
		b = e - 1
		goto a
	}
	o = 1
	p = e - o
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<(uint(o)%32)))))
	q = G + int32(uint32(l1)>>9)&31
	if uint32(f) <= uint32(q) {
		b = p
		goto a
	}
	h = int32(uint32(l1) >> 4)
	r = h & 31
	s = int32(*(*int16)(unsafe.Add(a, uint32(g+q<<1))))
	t = s & 65535
	if 0 <= s {
		goto j
	}
	v = e - 1
	i = t&32767 + (h&24 | int32(uint32(r)>>3))
	if uint32(f) <= uint32(i) {
		b = v
		goto a
	}
	w = h & 7
	x = w + i + 1
	if uint32(f) <= uint32(x) {
		b = v
		goto a
	}
	j = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+x<<(uint(j)%32)))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+i<<(uint(j)%32)))))
	y = I | J<<(uint(w<<(uint(j)%32)+2)%32)&196608
	goto b
h:
	if uint32(k) < 4097 {
		goto g
	}
	l = 64
	goto i
j:
	u = t + r
	if uint32(f) <= uint32(u) {
		b = p
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+u<<1))))
	y = H
	goto b
e:
	z = E + b<<2
	goto f
}
func Fn282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if f == 1 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 1
		m.StepsLeft = a - 1
		g = Fn288(m, l1, 25338982, 4, c+12, 48)
		b = m.M
		a = m.StepsLeft
		d = g
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		j = *(*int32)(unsafe.Add(b, uint32(i)+12))
		m.StepsLeft = a - 1
		k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 25338978, 4)
		b = m.M
		a = m.StepsLeft
		d = k
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 21521898, 4)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		m.StepsLeft = a
		return 1
	}
a:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(base.B2i32(l1 == 10))
	i = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return j
}
func Fn306(m *base.Module) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, h, e, q, b, i, r, g, j, s, c, f, k, l, t, u int32
	var n, v, w, x, o, y, z int32
	var A int64
	p = m.G0
	h = 16
	e = p - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(e))) = 25335952
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(e) | 163208757248
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8389316
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25336032
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	r = m.G0
	g = r - h
	m.G0 = g
	j = b + 20
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = A
	s = m.G0
	c = s - h
	m.G0 = c
	f = g + 4
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&i != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l) >> 1)
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		u = *(*int32)(unsafe.Add(a, uint32(f)+4))
		n = *(*int32)(unsafe.Add(a, uint32(f)+8))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335236, u, v, w)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		x = *(*int32)(unsafe.Add(a, uint32(f)+4))
		o = *(*int32)(unsafe.Add(a, uint32(f)+8))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
		m.StepsLeft = d - 1
		Fn535(m, c, 25335264, x, y, z)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn311(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return base.B2i32(0 <= base.I32_extend8_s(b|(c|(d|(e|(f|(g|(h|(i|(j|(k|(l|(n|(o|(p|(q|r))))))))))))))))
}
func Fn354(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, t, j, u, k, v, g, w, x, b, l, y, n, f, o int32
	var z, d, e, p, q, A, B, r, C, D, E, s, F, G int32
	var H int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i != t {
		goto a
	}
	j = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	k = int32(1) << (uint(i) % 32)
	if k&63669 != 0 {
		g = j
		goto b
	}
	if k&1610 != 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u != v {
		goto a
	}
	g = 13
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	m.StepsLeft = c
	return w
a:
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21525133
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21525204
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	y = m.G0
	n = 16
	f = y - n
	m.G0 = f
	o = b + 20
	H = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = H
	z = m.G0
	d = z - n
	m.G0 = d
	e = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q&l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	m.StepsLeft = c - 1
	Fn535(m, d, 25335264, E, F, G)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 13
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(q) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	m.StepsLeft = c - 1
	Fn535(m, d, 25335236, B, C, D)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn385(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, i, j, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 0 {
		b = 1
	} else {
		c = 0
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
		if d == c {
			b = c
		} else {
			e = (d - 1) & 255
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			h = *(*int32)(unsafe.Add(a, uint32(f)+16))
			if uint32(h) <= uint32(e) {
				b = c
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)+12))
				j = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
				b = base.B2i32(j != 0)
			}
		}
	}
	return b
}
func Fn392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, d, a, g, h, i, e, j int32
	f = m.G0
	d = 32
	a = f - d
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = base.I32_ctz(e)
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(a+12) | 257698037760
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(a+8) | 261993005056
	m.StepsLeft = c - 1
	j = Fn201(m, h, g, 8623491, a+16)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return j
}
func Fn397(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, I, s, t, u, v, J, w, K, g, n, c, e, h int32
	var i, j, x, o, f, y, z, A, B, C, D, E, k, F, l, L int32
	var N, p, G, H, O int32
	_ = I
	q = 4
	r = l0 + q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = base.B2i32(6 < uint32(d))
	if 6 < uint32(d) {
		goto g
	}
	s = 48
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if 6 < uint32(d) {
		goto i
	}
	u = 6
j:
	if t != u {
		goto k
	}
	K = m.G0
	g = K - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 6 < uint32(c) {
		goto l
	}
	e = c
m:
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto n
	}
	h = 0
o:
	if h == -1 {
		goto e
	}
	i = h + 1
	if uint32(i) < uint32(e) {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 6
	if uint32(c) <= uint32(x) {
		goto q
	}
	o = c
r:
	if 6 <= uint32(h) {
		goto s
	}
	if 7 <= uint32(c) {
		goto t
	}
c:
	m.G0 = g + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = r
	G = L
	H = N
u:
	*(*int64)(unsafe.Add(a, uint32(H+G<<3))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	m.StepsLeft = b
	return
g:
	s = q
	goto h
i:
	u = d
	goto j
k:
	if 6 < uint32(d) {
		goto v
	}
	v = l0 + 48
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 6 < uint32(d) {
		goto x
	}
	w = l0
y:
	p = v
	G = t
	H = w
	goto u
v:
	v = r
	goto w
x:
	w = J
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto c
f:
	F = c << 3
	if F == 0 {
		l = k
		goto a
	}
	base.MemoryCopy(m, k, l0, F)
	l = k
	goto a
t:
	D = n << 3
	if D != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	E = o << 3
	if base.B2i32(536870911 < uint32(c))|base.B2i32(2147483641 <= uint32(E)) == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, g+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = n
	goto m
n:
	h = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto o
q:
	o = x
	goto r
s:
	if c == i {
		goto c
	}
	if 536870910 < uint32(h) {
		goto d
	}
	f = i << 3
	if 2147483640 < uint32(f) {
		goto d
	}
	if uint32(c) < 7 {
		goto C
	}
	if 536870911 < uint32(c) {
		goto d
	}
	if uint32(o<<3) < 2147483641 {
		goto D
	}
d:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn193(m, 8, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	C = Fn10868(m, 8, 0)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		k = C
		goto f
	}
	goto b
D:
	if f == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	B = Fn1064(m, j, f)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto b
	}
	l = B
	goto a
C:
	if f == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	k = y
	goto f
F:
	z = 0
	m.StepsLeft = b - 1
	A = Fn10868(m, 8, z)
	a = m.M
	b = m.StepsLeft
	if A == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	l = A
	goto a
z:
	base.MemoryCopy(m, l0, j, D)
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn400(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, e, f, d, g, k, h, i int32
	_ = j
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	j = base.B2i32(10 < uint32(c))
	if 10 < uint32(c) {
		e = 4
	} else {
		e = 80
	}
	f = l0 + e
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(l1) < uint32(d) {
		*(*int32)(unsafe.Add(b, uint32(f))) = d - 1
		g = (d + (l1 ^ -1)) << 3
		if g != 0 {
			k = *(*int32)(unsafe.Add(b, uint32(l0)))
			if 10 < uint32(c) {
				h = k
			} else {
				h = l0
			}
			i = l1<<3 + h
			base.MemoryCopy(m, i, i+8, g)
		} else {
		}
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn197(m, 25311940, 59, 25311972)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn402(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, q, r, e, f, C, s, t, u, v, D, w, E, h, i, c int32
	var g, j, d, n, x, k, y, l, o, F, G, p, z, A, H int32
	_ = C
	B = l1
	q = 4
	r = l0 + q
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto e
	}
	s = e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if uint32(e) < uint32(f) {
		goto g
	}
	u = 8
h:
	if t != u {
		goto i
	}
	E = m.G0
	h = E - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 8 < uint32(c) {
		goto j
	}
	g = c
k:
	if g == -1 {
		goto c
	}
	if g != 0 {
		goto l
	}
	j = 0
m:
	if j == -1 {
		goto c
	}
	d = j + 1
	if uint32(d) < uint32(g) {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 8
	if uint32(c) <= uint32(x) {
		goto o
	}
	k = c
p:
	if 8 <= uint32(j) {
		goto q
	}
	if 9 <= uint32(c) {
		goto r
	}
a:
	m.G0 = h + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = r
	z = F
	A = G
s:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(B)
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
	m.StepsLeft = b
	return
e:
	s = q
	goto f
g:
	u = f
	goto h
i:
	if uint32(e) < uint32(f) {
		goto t
	}
	v = l0 + 8
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < uint32(f) {
		goto v
	}
	w = l0
w:
	p = v
	z = t
	A = w
	goto s
t:
	v = r
	goto u
v:
	w = D
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
x:
	if c == 0 {
		o = l
		goto b
	}
	base.MemoryCopy(m, l, l0, c)
	o = l
	goto b
r:
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if 0 <= k {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, h+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = i
	goto k
l:
	j = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(g)) % 32))
	goto m
o:
	k = x
	goto p
q:
	if c == d {
		goto a
	}
	if d < 0 {
		goto d
	}
	if 9 <= uint32(c) {
		goto B
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto x
	}
C:
	m.StepsLeft = b - 1
	Fn193(m, 1, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if k < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, n, d)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto C
	}
	o = y
	goto b
y:
	base.MemoryCopy(m, l0, n, i)
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn472(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, h, f, i, j, s, k, c, l, d, y, n, t, z, A int32
	var g, o, u, p, q, r, B, v, C, D int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(s) <= uint32(h) {
		goto d
	}
	k = s
e:
	c = 4
	l = 1
	w = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.B2i32(int64(uint64(w)>>32) == 0) == 0 {
		goto f
	}
	d = base.I32_wrap_i64(w)
	if 2147483644 < uint32(d) {
		goto g
	}
	if i != 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	if uint32(c) <= uint32(d) {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn10868(m, c, d)
	a = m.M
	b = m.StepsLeft
	g = A
b:
	if g != 0 {
		o = g
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	u = l
l:
	p = d
	q = 8
	r = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 1 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	k = h
	goto e
f:
	p = 0
	q = c
	r = l
	goto c
g:
	p = 0
	q = c
	r = l
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	u = 0
	goto l
h:
	if uint32(c) <= uint32(d) {
		goto n
	}
	m.StepsLeft = b - 1
	n = Fn10868(m, 4, 3)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto k
	}
	t = i * c
	if t != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	o = n
	goto a
n:
	m.StepsLeft = b - 1
	y = Fn1064(m, j, d)
	a = m.M
	b = m.StepsLeft
	g = y
	goto b
o:
	base.MemoryCopy(m, n, j, t)
	goto p
i:
	o = c
	goto a
j:
	m.StepsLeft = b - 1
	z = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	g = z
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn193(m, v, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var g, h, f, b, i, j, c, e int32
	if uint32(l2) <= uint32(l3) {
		m.StepsLeft = a - 1
		g = Fn1064(m, l0, l3)
		d = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return g
	}
	h = m.G0
	f = 16
	b = h - f
	m.G0 = b
	m.StepsLeft = a - 1
	i = Fn1066(m, b+12, l2, l3)
	d = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(d, uint32(b)+12))
	m.G0 = b + f
	if i != 0 {
		c = 0
	} else {
		c = j
	}
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	if uint32(l3) < uint32(l1) {
		e = l3
	} else {
		e = l1
	}
	if e != 0 {
		base.MemoryCopy(m, c, l0, e)
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, d, g, f, a int32
	c = 1114112
	e = l1 & 65535
	if 56319 < uint32(e) {
		a = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == g {
			a = c
		} else {
			f = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
			if f&64512 != 56320 {
				a = c
			} else {
				*(*int32)(unsafe.Add(b, uint32(l0))) = d + 2
				a = e<<10 + f - 56613888
			}
		}
	}
	return a
}
func Fn504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, i, j, k, l, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g == 1 {
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 1
		m.StepsLeft = a - 1
		h = Fn288(m, l1, 25338982, 4, c+12, 66)
		b = m.M
		a = m.StepsLeft
		e = h
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(l1)))
		j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(b, uint32(j)+12))
		m.StepsLeft = a - 1
		l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, 25338978, 4)
		b = m.M
		a = m.StepsLeft
		e = l
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return e
}
func Fn528(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, i, j, c, v, k, l, n, o, w, p, x, d, y, q, e int32
	var f, g, z, A, B, h, r, s, t, C int32
	_ = v
	u = l1
	i = 4
	j = l0 + i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = base.B2i32(32 < uint32(c))
	if 32 < uint32(c) {
		goto b
	}
	k = 64
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	if 32 < uint32(c) {
		goto d
	}
	n = 32
e:
	if l != n {
		goto f
	}
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 32 < uint32(q) {
		goto g
	}
	e = q
h:
	if e == -1 {
		goto a
	}
	if e != 0 {
		goto i
	}
	f = 0
j:
	if f == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn523(m, d+8, l0, f+1)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != -2147483647 {
		goto k
	}
	m.G0 = d + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = j
	r = A
	s = B
l:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(s+r<<(uint(t)%32)))) = uint16(u)
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + t
	m.StepsLeft = b
	return
b:
	k = i
	goto c
d:
	n = c
	goto e
f:
	if 32 < uint32(c) {
		goto m
	}
	o = l0 - -64
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 32 < uint32(c) {
		goto o
	}
	p = l0
p:
	h = o
	r = l
	s = p
	goto l
m:
	o = j
	goto n
o:
	p = w
	goto p
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn193(m, g, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = y
	goto h
i:
	f = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto j
k:
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn537(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, b, i, j, d, f, k int32
	var l, g int64
	h = m.G0
	e = 32
	b = h - e
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	g = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(d+12) | g
	f = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(d+f) | g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(b) | 163208757248
	m.StepsLeft = c - 1
	k = Fn201(m, j, i, 8389097, b+f)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + e
	m.StepsLeft = c
	return k
}
func Fn539(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	if l0&255 == 3 {
		c = *(*int32)(unsafe.Add(b, uint32(l1)))
		d = *(*int32)(unsafe.Add(b, uint32(l1+4)))
		e = *(*int32)(unsafe.Add(b, uint32(d)))
		if e != 0 {
			m.StepsLeft = a - 1
			m.T0[e].(func(*base.Module, int32))(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(d)+4))
		if f != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, l1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn546(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, f, h int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g == 3 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = *(*int32)(unsafe.Add(b, uint32(c+4)))
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		if f != 0 {
			m.StepsLeft = a - 1
			m.T0[f].(func(*base.Module, int32))(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		h = *(*int32)(unsafe.Add(b, uint32(e)+4))
		if h != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn554(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		m.StepsLeft = a - 1
		c = Fn1061(m, 8)
		b = m.M
		a = m.StepsLeft
		if c == 0 {
			m.StepsLeft = a - 1
			Fn193(m, 4, 8)
			b = m.M
			a = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
			*(*int32)(unsafe.Add(b, uint32(c))) = d
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25335860
			*(*int32)(unsafe.Add(b, uint32(l0))) = c
			m.StepsLeft = a
			return
		}
	} else {
		m.StepsLeft = a - 1
		Fn10872(m)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c, o, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != -2147483648 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = *(*int32)(unsafe.Add(a, uint32(h)+12))
		m.StepsLeft = b - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, f, g)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	q = Fn201(m, k, l, o, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return q
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, c, f, j, k, p, l, g, h, q, r, s, t, u int32
	var e, v, i int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n-d) < uint32(l2) {
		goto b
	}
	if l2 == 0 {
		i = d
		goto a
	}
	e = d
c:
	if l2 == 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+e, l1, l2)
	i = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 + i
	m.StepsLeft = b
	return 0
b:
	o = m.G0
	c = o - 16
	m.G0 = c
	f = d + l2
	if uint32(f) < uint32(l2) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k << 1
	if uint32(l) < uint32(f) {
		goto e
	}
	g = l
f:
	if uint32(g) <= 8 {
		goto g
	}
	h = g
h:
	m.StepsLeft = b - 1
	Fn196(m, c+4, k, p, h)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u
	goto c
d:
	j = 0
	m.StepsLeft = b - 1
	Fn191(m, j, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = f
	goto f
g:
	h = 8
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn191(m, r, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn568(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn1061(m, 8)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		m.StepsLeft = a - 1
		Fn193(m, 4, 8)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(c))) = e
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25335860
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		m.StepsLeft = a
		return
	}
}
func Fn576(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(0-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	} else {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3)) % 64))
		b = 0
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn579(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l3))%64))
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn580(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	k := m.M
	var c, d, e, f, a, g, h, i, b, j int64
	c = 4294967295
	d = l3 & c
	e = l1 & c
	f = d * e
	a = 32
	g = int64(uint64(l3) >> (uint(a) % 64))
	h = e * g
	i = int64(uint64(l1) >> (uint(a) % 64))
	b = h + d*i
	j = f + b<<(uint(a)%64)
	*(*int64)(unsafe.Add(k, uint32(l0))) = j
	*(*int64)(unsafe.Add(k, uint32(l0)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(f))) + (g*i + (base.I64_extend_i32_u(base.B2i32(uint64(b) < uint64(h)))<<(uint(a)%64) | int64(uint64(b)>>(uint(a)%64)))) + (l1*l4 + l2*l3)
	return
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var U, j, V, u, W, v, c, d, k, X, E, l, w, n, Y, F int32
	var o, x, p, Z, y, q, z, r, aa, G, H, e, f, i, I, ab int32
	var s, A, ac, J, K, L, N, B, O, C, g, h, t, P, ad, Q int32
	var R, D, S, T int32
	_ = V
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	V = base.B2i32(j < 0)
	if j < 0 {
		goto d
	}
	u = j
e:
	if uint32(l2) <= uint32(u) {
		goto f
	}
	T = -1
g:
	m.StepsLeft = b
	return T
d:
	u = U
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 0 {
		goto h
	}
	v = l0
i:
	c = v + l2
	d = u - l2
	k = 0
	if base.B2i32(c&3 == k)|base.B2i32(d == k) == k {
		goto j
	}
	e = c
	f = d
	i = base.B2i32(d != k)
b:
	if i == 0 {
		goto c
	}
	I = l1 & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(I == ab)|base.B2i32(uint32(f) < 4) == 0 {
		goto k
	}
	O = e
	C = f
l:
	if C == 0 {
		goto c
	}
	g = O
	h = C
a:
	t = g
	P = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l1&255 == ad {
		goto n
	}
	Q = 1
	R = P - Q
	if R != 0 {
		t = t + Q
		P = R
		goto m
	}
c:
	D = 0
o:
	if D != 0 {
		goto p
	}
	S = -1
q:
	T = S
	goto g
h:
	v = W
	goto i
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == l1&255 {
		goto r
	}
	E = 1
	l = d - E
	w = 0
	n = c + E
	if base.B2i32(n&3 == w)|base.B2i32(l == w) != 0 {
		e = n
		f = l
		i = base.B2i32(l != w)
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y == l1&255 {
		g = n
		h = l
		goto a
	}
	F = 2
	o = d - F
	x = 0
	p = c + F
	if base.B2i32(p&3 == x)|base.B2i32(o == x) != 0 {
		e = p
		f = o
		i = base.B2i32(o != x)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z == l1&255 {
		g = p
		h = o
		goto a
	}
	y = 3
	q = d - y
	z = 0
	r = c + y
	if base.B2i32(r&y == z)|base.B2i32(q == z) != 0 {
		e = r
		f = q
		i = base.B2i32(q != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aa == l1&255 {
		g = r
		h = q
		goto a
	}
	G = 4
	H = d - G
	e = c + G
	f = H
	i = base.B2i32(H != 0)
	goto b
r:
	g = c
	h = d
	goto a
k:
	s = e
	A = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	J = ac ^ I*16843009
	K = -2139062144
	if (16843008-J|J)&K != K {
		g = s
		h = A
		goto a
	}
	L = 4
	N = s + L
	B = A - L
	if 3 < uint32(B) {
		s = N
		A = B
		goto s
	}
	O = N
	C = B
	goto l
n:
	D = t
	goto o
p:
	S = D - v
	goto q
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g, h int32
	b = l2
	if uint32(b) < 2147483639 {
		if uint32(b) <= 10 {
			*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
			g = l0
		} else {
			d = 2147483640
			e = b & d
			m.StepsLeft = a - 1
			f = Fn909(m, e+8)
			c = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e - d
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(c, uint32(l0))) = f
			g = f
		}
		h = b + 1
		if h != 0 {
			base.MemoryCopy(m, g, l1, h)
		} else {
		}
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn155(m, 8493326)
	c = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn633(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, e, c, j, f, k, l int32
	_ = l
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = l1 | base.B2i32(g == 0)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h&d != 0 {
		i = m.G0
		e = 16
		c = i - e
		m.G0 = c
		*(*int32)(unsafe.Add(b, uint32(c))) = 8464649
		j = m.G0
		f = j - e
		m.G0 = f
		*(*int32)(unsafe.Add(b, uint32(f)+12)) = c
		k = *(*int32)(unsafe.Add(b, _consts[2]))
		m.StepsLeft = a - 1
		l = Fn1052(m, k, 8627506, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn10872(m)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return
	}
}
func Fn634(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, e, j int32
	var c int64
	_, _ = i, j
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 25769807874
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(l1 == d)
	f = base.AtomicLoad32_8u(m, int32(25946912), d)
	if f&1 != 0 {
	} else {
		m.StepsLeft = b - 1
		g = Fn894(m, 25946912)
		a = m.M
		b = m.StepsLeft
		if g == 0 {
		} else {
			m.StepsLeft = b - 1
			h = Fn801(m)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			i = Fn805(m, 25946908, h)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn895(m, 25946912)
			a = m.M
			b = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = e
	if e != 25946744 {
		j = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(int32(1))))
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn668(m *base.Module, l0 int32) {
	return
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, f, e, l, n int32
	d = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if g != d {
		l = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		m.StepsLeft = a - 1
		n = Fn985(m, l1, 1, l2, l)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return n
	}
	if l2 <= 0 {
		e = d
		goto a
	}
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+52))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, h)
	b = m.M
	a = m.StepsLeft
	if k == -1 {
		e = c
		goto a
	}
	f = c + 1
	if l2 != f {
		c = f
		goto b
	}
	e = l2
a:
	m.StepsLeft = a
	return e
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, k, l, g, f, n, o int32
	c = 0
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if h != c {
		n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		m.StepsLeft = a - 1
		o = Fn985(m, l1, 4, l2, n)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return o
	}
	if l2 <= 0 {
		f = c
		goto a
	}
	d = l1
	e = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+52))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, i)
	b = m.M
	a = m.StepsLeft
	if l == -1 {
		f = e
		goto a
	}
	g = e + 1
	if l2 != g {
		d = d + 4
		e = g
		goto b
	}
	f = l2
a:
	m.StepsLeft = a
	return f
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, e, f, g, h, i, j, d int32
	if l3 != l4 {
		goto b
	}
	j = l1
c:
	d = base.B2i32(j != l2)
a:
	m.StepsLeft = a
	return d
b:
	b = l1
	c = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = -1
	if b == l2 {
		d = e
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(k, uint32(b))))
	g = int32(*(*int8)(unsafe.Add(k, uint32(c))))
	if f < g {
		d = e
		goto a
	}
	if g < f {
		goto e
	}
	h = 1
	i = c + h
	if i != l4 {
		b = b + h
		c = i
		goto d
	}
	j = l1 + (l4 - l3)
	goto c
e:
	m.StepsLeft = a
	return 1
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var b, c, e, f, g, h, i, j, k, d int32
	if l3 != l4 {
		goto b
	}
	k = l1
c:
	d = base.B2i32(k != l2)
a:
	m.StepsLeft = a
	return d
b:
	b = l1
	c = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = -1
	if b == l2 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(l, uint32(b)))
	g = *(*int32)(unsafe.Add(l, uint32(c)))
	if f < g {
		d = e
		goto a
	}
	if g < f {
		goto e
	}
	h = 4
	i = b + h
	j = c + h
	if j != l4 {
		b = i
		c = j
		goto d
	}
	k = i
	goto c
e:
	m.StepsLeft = a
	return 1
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, d, b, k, e, f, g, h, i, j int32
	c = 0
	if l1 != l2 {
		d = c
		b = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			k = *(*int32)(unsafe.Add(l, uint32(b)))
			e = 4
			f = k + d<<(uint(e)%32)
			g = f & -268435456
			h = int32(uint32(g)>>24) | g ^ f
			i = b + e
			if i != l2 {
				d = h
				b = i
				continue
			}
			break
			break
		}
		j = h
	} else {
		j = c
	}
	m.StepsLeft = a
	return j
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, e, g, h int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = e&-16459 | 8
	m.StepsLeft = a - 1
	g = Fn703(m, l1, l2, l3, l4, c+12)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = e
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l5))) = h
	m.G0 = c + d
	m.StepsLeft = a
	return g
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, e, g, h int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = e&-16459 | 8
	m.StepsLeft = a - 1
	g = Fn722(m, l1, l2, l3, l4, c+12)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = e
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l5))) = h
	m.G0 = c + d
	m.StepsLeft = a
	return g
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, f, g, h, d, o, p, b, i, j, q, r, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	n = m.G1
	f = n + 52
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if l1 != 0 {
		if l1 == -1 {
			h = 25948868
		} else {
			h = l1
		}
		*(*int32)(unsafe.Add(a, uint32(f)+92)) = h
	} else {
	}
	if g == 25948868 {
		d = -1
	} else {
		d = g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = m.G0
	b = p - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 29
	base.MemoryFill(m, b, i, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 467
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 132
	m.StepsLeft = c - 1
	q = Fn1052(m, b, l2, o)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 144
	if d != 0 {
		r = m.G1
		if d != 0 {
			if d == -1 {
				k = 25948868
			} else {
				k = d
			}
			*(*int32)(unsafe.Add(a, uint32(r+52)+92)) = k
		} else {
		}
	} else {
	}
	m.G0 = e + 16
	m.StepsLeft = c
	return q
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var f, c, b, d, g int32
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	*(*int64)(unsafe.Add(e, uint32(b)+8)) = 5991258982297782309
	d = b + c
	m.StepsLeft = a - 1
	g = Fn758(m, l0, l1, l2, l3, l4, l5, b+8, d)
	e = m.M
	a = m.StepsLeft
	m.G0 = d
	m.StepsLeft = a
	return g
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0+8)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	d = int32(*(*int8)(unsafe.Add(b, uint32(c)+11)))
	j = base.B2i32(d < 0)
	if d < 0 {
		e = i
	} else {
		e = c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d < 0 {
		f = k
	} else {
		f = d
	}
	m.StepsLeft = a - 1
	l = Fn758(m, l0, l1, l2, l3, l4, l5, e, e+f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, e, g int32
	var h, i, j, k int64
	f = m.G0
	d = 32
	b = f - d
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	e = b + d
	m.StepsLeft = c - 1
	g = Fn767(m, l0, l1, l2, l3, l4, l5, b, e)
	a = m.M
	c = m.StepsLeft
	m.G0 = e
	m.StepsLeft = c
	return g
}
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, e, k, f, l int32
	_ = j
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0+8)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	d = int32(*(*int8)(unsafe.Add(b, uint32(c)+11)))
	j = base.B2i32(d < 0)
	if d < 0 {
		e = i
	} else {
		e = c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d < 0 {
		f = k
	} else {
		f = d
	}
	m.StepsLeft = a - 1
	l = Fn767(m, l0, l1, l2, l3, l4, l5, e, e+f<<2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l
}
func Fn804(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, e, q, d, r, s, f, k, t, u, g, h, v, w, l int32
	var x, i, y, z, n, A, c, B, C, D, E, F, G, j, H int32
	_, _, _ = u, y, H
	o = base.AtomicLoad32_8u(m, int32(25946912), int32(0))
	if o&1 != 0 {
		goto a
	}
	p = 25946912
	e = 0
	q = m.G0
	d = q - 32
	m.G0 = d
	r = base.AtomicLoad32_8u(m, p, e)
	if r == e {
		goto b
	}
	l = e
c:
	m.G0 = d + 32
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn801(m)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, _consts[3])) = i
	if i != 25946744 {
		goto d
	}
e:
	z = 25946912
	n = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	B = 1
	base.AtomicStore32_8(m, z, n, B)
	m.StepsLeft = a - 1
	C = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if C == n {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[3]))
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	if j != 25946744 {
		goto g
	}
h:
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	s = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto j
	}
	f = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if f&2 != 0 {
		goto k
	}
	h = f
l:
	if h != 1 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	w = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto i
	}
	l = base.B2i32(h != 1)
	goto c
k:
	k = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = k | 4
	*(*uint8)(unsafe.Add(b, _consts[8])) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if g&2 != 0 {
		k = g
		goto o
	}
	h = g
	goto l
m:
	v = 2
	*(*uint8)(unsafe.Add(b, _consts[8])) = uint8(v)
	goto n
d:
	y = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint32(i)+4)), base.Ui32(int32(1))))
	goto e
p:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	E = 1
	*(*uint8)(unsafe.Add(b, _consts[8])) = uint8(E)
	m.StepsLeft = a - 1
	F = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto q
	}
	if D&4 != 0 {
		goto r
	}
s:
	m.G0 = c + 48
	goto a
r:
	m.StepsLeft = a - 1
	G = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if G != 0 {
		goto p
	}
	goto s
g:
	H = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(b, uint32(j)+4)), base.Ui32(int32(1))))
	goto h
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, f, j, g, h, d, i int32
	if l1 != l2 {
		b = l1
		c = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(e, uint32(b)))
			if uint32(f) <= 127 {
				j = *(*int32)(unsafe.Add(e, uint32(f<<2)+uint32(_consts[9])))
				g = j
			} else {
				g = 0
			}
			*(*int32)(unsafe.Add(e, uint32(c))) = g
			h = 4
			d = b + h
			if d != l2 {
				b = d
				c = c + h
				continue
			}
			break
			break
		}
		i = d
	} else {
		i = l1
	}
	m.StepsLeft = a
	return i
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, e, g, c, d int32
	if l2 == l3 {
		d = l2
		goto a
	}
	b = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(f, uint32(b)))
	if uint32(e) <= 127 {
		goto d
	}
b:
	c = b + 4
	if c != l3 {
		b = c
		goto c
	}
	d = c
a:
	m.StepsLeft = a
	return d
d:
	g = *(*int32)(unsafe.Add(f, uint32(e<<2)+uint32(_consts[9])))
	if g&l1 != 0 {
		d = b
		goto a
	}
	goto b
	goto b
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var a, e, g, d, c int32
	if l2 == l3 {
		c = l2
		goto a
	}
	a = l2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(f, uint32(a)))
	if 127 < uint32(e) {
		c = a
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(e<<2)+uint32(_consts[9])))
	if g&l1 == 0 {
		c = a
		goto a
	}
	d = a + 4
	if d != l3 {
		a = d
		goto b
	}
	c = d
a:
	m.StepsLeft = b
	return c
}
func Fn838(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, p, f, g, h, b, q, i, d, r, j, k, l, c, s, t int32
	var u, n, v, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.G1
	f = p + 52
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if e != 0 {
		if e == -1 {
			h = 25948868
		} else {
			h = e
		}
		*(*int32)(unsafe.Add(a, uint32(f)+92)) = h
	} else {
	}
	if g == 25948868 {
		b = -1
	} else {
		b = g
	}
	if b != 0 {
		q = m.G1
		if b != 0 {
			if b == -1 {
				i = 25948868
			} else {
				i = b
			}
			*(*int32)(unsafe.Add(a, uint32(q+52)+92)) = i
		} else {
		}
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		return 1
	}
	r = m.G1
	j = r + 52
	k = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if d != 0 {
		if d == -1 {
			l = 25948868
		} else {
			l = d
		}
		*(*int32)(unsafe.Add(a, uint32(j)+92)) = l
	} else {
	}
	if k == 25948868 {
		c = -1
	} else {
		c = k
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s+52)+92))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		n = 4
	} else {
		n = 1
	}
	if c != 0 {
		v = m.G1
		if c != 0 {
			if c == -1 {
				o = 25948868
			} else {
				o = c
			}
			*(*int32)(unsafe.Add(a, uint32(v+52)+92)) = o
		} else {
		}
	} else {
	}
	return base.B2i32(n == 1)
}
func Fn858(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int32
	var d, e int64
	m.StepsLeft = b - 1
	c = Fn909(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -9223372011084972028
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	d = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	e = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b
	return
}
func Fn860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d int32
	var e, f int64
	m.StepsLeft = b - 1
	c = Fn909(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -9223372011084972027
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	e = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	f = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b
	return
}
func Fn870(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*int8)(unsafe.Add(b, _consts[15])))
	if c < 0 {
		d = *(*int32)(unsafe.Add(b, _consts[16]))
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = int32(*(*int8)(unsafe.Add(b, _consts[17])))
	if e < 0 {
		f = *(*int32)(unsafe.Add(b, _consts[18]))
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn872(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*int8)(unsafe.Add(b, _consts[19])))
	if c < 0 {
		d = *(*int32)(unsafe.Add(b, _consts[20]))
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = int32(*(*int8)(unsafe.Add(b, _consts[21])))
	if e < 0 {
		f = *(*int32)(unsafe.Add(b, _consts[22]))
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn881(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, f, x, d, y, z, g, k, A, B, h, i, C, D, l int32
	var n, E, o, p, q, r, e, F, G, s, j, t, H, u, I, c int32
	var J, K, L, N, O, P int32
	_, _ = B, F
	v = base.AtomicLoad32_8u(m, int32(25947100), int32(0))
	if v&1 != 0 {
		goto a
	}
	w = 25947100
	f = 0
	x = m.G0
	d = x - 32
	m.G0 = d
	y = base.AtomicLoad32_8u(m, w, f)
	if y == f {
		goto c
	}
	l = f
d:
	m.G0 = d + 32
	if l == 0 {
		goto a
	}
	n = 8541544
	m.StepsLeft = a - 1
	E = Fn1018(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn609(m, 25947088, n, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1029(m, 25948584)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, _consts[24]))
	if o == 0 {
		goto e
	}
	q = o
f:
	r = *(*int32)(unsafe.Add(b, _consts[25]))
	if r == 32 {
		goto g
	}
	s = q
	j = r
h:
	*(*int32)(unsafe.Add(b, _consts[25])) = j + 1
	t = s + j<<2
	*(*int32)(unsafe.Add(b, uint32(t+132))) = 0
	*(*int32)(unsafe.Add(b, uint32(t+4))) = 199
i:
	m.StepsLeft = a - 1
	Fn1030(m, 25948584)
	b = m.M
	a = m.StepsLeft
	H = 25947100
	u = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	J = 1
	base.AtomicStore32_8(m, H, u, J)
	m.StepsLeft = a - 1
	K = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if K == u {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 25947088
k:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	z = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	if g&2 != 0 {
		goto m
	}
	i = g
n:
	if i != 1 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	D = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto k
	}
	l = base.B2i32(i != 1)
	goto d
m:
	k = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = k | 4
	*(*uint8)(unsafe.Add(b, _consts[23])) = uint8(A)
	m.StepsLeft = a - 1
	B = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	if h&2 != 0 {
		k = h
		goto q
	}
	i = h
	goto n
o:
	C = 2
	*(*uint8)(unsafe.Add(b, _consts[23])) = uint8(C)
	goto p
e:
	p = 25948596
	*(*int32)(unsafe.Add(b, _consts[24])) = p
	q = p
	goto f
g:
	m.StepsLeft = a - 1
	e = Fn1063(m, 260, 1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto i
	}
	F = 25948588
	G = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*int32)(unsafe.Add(b, uint32(e))) = G
	*(*int32)(unsafe.Add(b, _consts[24])) = e
	s = e
	j = 0
	goto h
r:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	N = 1
	*(*uint8)(unsafe.Add(b, _consts[23])) = uint8(N)
	m.StepsLeft = a - 1
	O = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		goto s
	}
	if L&4 != 0 {
		goto t
	}
b:
	m.G0 = c + 48
	goto a
t:
	m.StepsLeft = a - 1
	P = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if P != 0 {
		goto r
	}
	goto b
	goto b
}
func Fn885(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, f, x, d, y, z, g, k, A, B, h, i, C, D, l int32
	var n, E, o, p, q, r, e, F, G, s, j, t, H, u, I, c int32
	var J, K, L, N, O, P int32
	_, _ = B, F
	v = base.AtomicLoad32_8u(m, int32(25947132), int32(0))
	if v&1 != 0 {
		goto a
	}
	w = 25947132
	f = 0
	x = m.G0
	d = x - 32
	m.G0 = d
	y = base.AtomicLoad32_8u(m, w, f)
	if y == f {
		goto c
	}
	l = f
d:
	m.G0 = d + 32
	if l == 0 {
		goto a
	}
	n = 8467761
	m.StepsLeft = a - 1
	E = Fn1018(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn609(m, 25947120, n, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1029(m, 25948584)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, _consts[24]))
	if o == 0 {
		goto e
	}
	q = o
f:
	r = *(*int32)(unsafe.Add(b, _consts[25]))
	if r == 32 {
		goto g
	}
	s = q
	j = r
h:
	*(*int32)(unsafe.Add(b, _consts[25])) = j + 1
	t = s + j<<2
	*(*int32)(unsafe.Add(b, uint32(t+132))) = 0
	*(*int32)(unsafe.Add(b, uint32(t+4))) = 201
i:
	m.StepsLeft = a - 1
	Fn1030(m, 25948584)
	b = m.M
	a = m.StepsLeft
	H = 25947132
	u = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	J = 1
	base.AtomicStore32_8(m, H, u, J)
	m.StepsLeft = a - 1
	K = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if K == u {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 25947120
k:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a - 1
	z = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if g&2 != 0 {
		goto m
	}
	i = g
n:
	if i != 1 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	D = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if D != 0 {
		goto k
	}
	l = base.B2i32(i != 1)
	goto d
m:
	k = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = k | 4
	*(*uint8)(unsafe.Add(b, _consts[26])) = uint8(A)
	m.StepsLeft = a - 1
	B = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if h&2 != 0 {
		k = h
		goto q
	}
	i = h
	goto n
o:
	C = 2
	*(*uint8)(unsafe.Add(b, _consts[26])) = uint8(C)
	goto p
e:
	p = 25948596
	*(*int32)(unsafe.Add(b, _consts[24])) = p
	q = p
	goto f
g:
	m.StepsLeft = a - 1
	e = Fn1063(m, 260, 1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto i
	}
	F = 25948588
	G = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*int32)(unsafe.Add(b, uint32(e))) = G
	*(*int32)(unsafe.Add(b, _consts[24])) = e
	s = e
	j = 0
	goto h
r:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	N = 1
	*(*uint8)(unsafe.Add(b, _consts[26])) = uint8(N)
	m.StepsLeft = a - 1
	O = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		goto s
	}
	if L&4 != 0 {
		goto t
	}
b:
	m.G0 = c + 48
	goto a
t:
	m.StepsLeft = a - 1
	P = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if P != 0 {
		goto r
	}
	goto b
	goto b
}
func Fn889(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, f, q, d, r, s, g, j, t, u, h, i, v, w int32
	var k, x, y, l, z, c, A, B, C, D, E, F, G, e int32
	_ = u
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25344088
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if o&1 != 0 {
		goto a
	}
	p = 25946740
	f = 0
	q = m.G0
	d = q - 32
	m.G0 = d
	r = base.AtomicLoad32_8u(m, p, f)
	if r == f {
		goto b
	}
	k = f
c:
	m.G0 = d + 32
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[27])) = x
	y = 25946740
	l = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	A = 1
	base.AtomicStore32_8(m, y, l, A)
	m.StepsLeft = a - 1
	B = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if B == l {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = *(*int32)(unsafe.Add(b, _consts[27]))
	if G != n {
		goto e
	}
f:
	m.StepsLeft = a
	return l0
g:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	s = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if g&2 != 0 {
		goto i
	}
	i = g
j:
	if i != 1 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	w = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto g
	}
	k = base.B2i32(i != 1)
	goto c
i:
	j = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = j | 4
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if h&2 != 0 {
		j = h
		goto m
	}
	i = h
	goto j
k:
	v = 2
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(v)
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	D = 1
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(D)
	m.StepsLeft = a - 1
	E = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto o
	}
	if C&4 != 0 {
		goto p
	}
q:
	m.G0 = c + 48
	goto a
p:
	m.StepsLeft = a - 1
	F = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto n
	}
	goto q
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if base.B2i32(e != 0)&base.B2i32(e != 25352632)&base.B2i32(e != 25352656)&base.B2i32(e != 25950056)&base.B2i32(e != 25950080) != 0 {
		goto r
	}
s:
	goto f
r:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto s
}
func Fn890(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, f, q, d, r, s, g, j, t, u, h, i, v, w int32
	var k, x, y, l, z, c, A, B, C, D, E, F, G, e int32
	_ = u
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if o&1 != 0 {
		goto a
	}
	p = 25946740
	f = 0
	q = m.G0
	d = q - 32
	m.G0 = d
	r = base.AtomicLoad32_8u(m, p, f)
	if r == f {
		goto b
	}
	k = f
c:
	m.G0 = d + 32
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[27])) = x
	y = 25946740
	l = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	A = 1
	base.AtomicStore32_8(m, y, l, A)
	m.StepsLeft = a - 1
	B = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if B == l {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = *(*int32)(unsafe.Add(b, _consts[27]))
	if G != n {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	s = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if g&2 != 0 {
		goto i
	}
	i = g
j:
	if i != 1 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	w = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto g
	}
	k = base.B2i32(i != 1)
	goto c
i:
	j = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = j | 4
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if h&2 != 0 {
		j = h
		goto m
	}
	i = h
	goto j
k:
	v = 2
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(v)
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	D = 1
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(D)
	m.StepsLeft = a - 1
	E = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto o
	}
	if C&4 != 0 {
		goto p
	}
q:
	m.G0 = c + 48
	goto a
p:
	m.StepsLeft = a - 1
	F = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto n
	}
	goto q
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if base.B2i32(e != 0)&base.B2i32(e != 25352632)&base.B2i32(e != 25352656)&base.B2i32(e != 25950056)&base.B2i32(e != 25950080) != 0 {
		goto r
	}
s:
	goto f
r:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto s
}
func Fn891(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, f, q, d, r, s, g, j, t, u, h, i, v, w int32
	var k, x, y, l, z, c, A, B, C, D, E, F, G, e int32
	_ = u
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if o&1 != 0 {
		goto a
	}
	p = 25946740
	f = 0
	q = m.G0
	d = q - 32
	m.G0 = d
	r = base.AtomicLoad32_8u(m, p, f)
	if r == f {
		goto b
	}
	k = f
c:
	m.G0 = d + 32
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn952(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[27])) = x
	y = 25946740
	l = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	A = 1
	base.AtomicStore32_8(m, y, l, A)
	m.StepsLeft = a - 1
	B = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if B == l {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399959, c+32)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = *(*int32)(unsafe.Add(b, _consts[27]))
	if G != n {
		goto e
	}
f:
	m.StepsLeft = a
	return l0
g:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399932, d)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 8505995
	m.StepsLeft = a - 1
	Fn897(m, 8399959, d+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	s = Fn1044(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if g&2 != 0 {
		goto i
	}
	i = g
j:
	if i != 1 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	w = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto g
	}
	k = base.B2i32(i != 1)
	goto c
i:
	j = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = j | 4
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn1040(m, 25948500, 25948476)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if h&2 != 0 {
		j = h
		goto m
	}
	i = h
	goto j
k:
	v = 2
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(v)
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8408540, c)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8505338
	m.StepsLeft = a - 1
	Fn897(m, 8399932, c+16)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	D = 1
	*(*uint8)(unsafe.Add(b, _consts[28])) = uint8(D)
	m.StepsLeft = a - 1
	E = Fn1046(m, 25948476)
	b = m.M
	a = m.StepsLeft
	if E != 0 {
		goto o
	}
	if C&4 != 0 {
		goto p
	}
q:
	m.G0 = c + 48
	goto a
p:
	m.StepsLeft = a - 1
	F = Fn1033(m, 25948500)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto n
	}
	goto q
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if base.B2i32(e != 0)&base.B2i32(e != 25352632)&base.B2i32(e != 25352656)&base.B2i32(e != 25950056)&base.B2i32(e != 25950080) != 0 {
		goto r
	}
s:
	goto f
r:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto s
}
func Fn892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	var d, f, b, c, g, h, e int32
	if uint32(l0) < uint32(l1) {
		e = 1
		goto a
	}
	d = l1 * l1
	f = d * d
	b = l0
	c = 4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	if uint32(b) < uint32(d*l1) {
		goto d
	}
	if uint32(b) < uint32(f) {
		e = c
		goto a
	}
	g = c + 4
	h = base.I32_div_u_s(b, f)
	if uint32(l1) <= uint32(h) {
		b = h
		c = g
		goto b
	}
	e = g - 3
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return c - 2
d:
	m.StepsLeft = a
	return c - 1
}
func Fn897(m *base.Module, l0 int32, l1 int32) {
	var n uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, c, p, q, j, d, r, s, k, t, e, u, v, w, x int32
	var l, y, f, z, A, g, h, B, C, D int32
	_, _, _, _, _, _ = p, q, v, x, A, D
	o = m.G0
	i = o - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	p = Fn985(m, 8628985, 11, 1, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	m.StepsLeft = b - 1
	q = Fn1052(m, c, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = 10
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 <= d {
		goto e
	}
f:
	k = 10
	t = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k == t {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == u {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
b:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if w != 0 {
		goto g
	}
h:
	l = 10
	y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l == y {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(j)
i:
	g = c + 68
j:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 0
	C = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(h), base.Ui32(B)))
	if h != C {
		goto j
	}
	if h&1073741824 != 0 {
		goto k
	}
l:
	goto b
e:
	if d == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r+52)+20))
	if s != d&1073741823 {
		goto c
	}
	goto f
a:
	m.StepsLeft = b - 1
	v = Fn975(m, c, k)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	m.StepsLeft = b - 1
	x = Fn1027(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	A = Fn975(m, c, l)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	D = base.AtomicNotify(m, g, int32(0), int32(1))
	goto l
}
func Fn910(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f int32
	b = 1
	if uint32(l0) <= uint32(b) {
		goto b
	}
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn1061(m, c)
	a = m.StepsLeft
	if d != 0 {
		goto c
	}
	e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(m.M, _consts[29]))))
	if e != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = a
	return f
b:
	c = b
	goto a
d:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module))(m)
	a = m.StepsLeft
	goto a
c:
	f = d
	goto e
}
func Fn913(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i int32
	var d, e, f int64
	_ = h
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 != 0 {
		*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
		m.StepsLeft = a - 1
		h = Fn918(m, 0, 1000, b+8)
		c = m.M
		a = m.StepsLeft
		d = *(*int64)(unsafe.Add(c, uint32(b)+8))
		e = 1000000000
		f = base.I64_div_u_s(d, e)
		*(*int64)(unsafe.Add(c, uint32(l0))) = f
		i = base.I32_div_u_s(base.I32_wrap_i64(d-f*e), int32(1000))
		*(*int64)(unsafe.Add(c, uint32(l0)+8)) = base.I64_extend_i32_u(i)
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, e, f int32
	var g, h, i, n int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn918(m, k, 1, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		l = m.G1
		*(*int32)(unsafe.Add(a, uint32(l+40))) = d
		f = -1
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(l1))) = i
		n = g - i*h
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(n)
		f = e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn915(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g int32
	var d, h, e int64
	_ = g
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = 0
	d = 1000000000
	m.StepsLeft = a - 1
	g = Fn918(m, 0, d, b+8)
	c = m.M
	a = m.StepsLeft
	h = *(*int64)(unsafe.Add(c, uint32(b)+8))
	e = base.I64_div_u_s(h, d)
	if l0 != 0 {
		*(*int64)(unsafe.Add(c, uint32(l0))) = e
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, d, h, e, i, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l0
	m.StepsLeft = b - 1
	d = Fn921(m, 2, a+8, 1, a+4)
	c = m.M
	b = m.StepsLeft
	if d != 0 {
		h = m.G1
		if d == 76 {
			e = 8
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, uint32(h+40))) = e
		f = -1
	} else {
		i = *(*int32)(unsafe.Add(c, uint32(a)+4))
		f = i
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn933(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b int32
	var c, e, f, g int64
	d = m.G0
	b = d - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	return 0
}
func Fn938(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, ac, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, I, d, J, ad, e, n, K, ae, f, o, L int32
	var af, g, N, b, O, P, p, Q, q, R, S, h, ag, r, T, U int32
	var V, W, X, i, ah, Y, Z, ai, aa, s, aj, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(t-67908586878892801) {
		goto b
	}
c:
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aj+40))) = 61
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
	G = 0
	H = -1
	if uint64(u-67908586878892801) < 18310926899920143615 {
		s = H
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
	I = base.I32_wrap_i64(l)
	if l < 0 {
		goto k
	}
	d = I
l:
	J = 36524
	ad = base.I32_div_u_s(d, J)
	if uint32(d-146096) < uint32(J) {
		goto m
	}
	e = ad
n:
	n = e*-36524 + d
	K = 1461
	ae = base.I32_div_s(n, K)
	if uint32(n-36525) < uint32(K) {
		goto o
	}
	f = ae
p:
	o = f*-1461 + n
	L = 365
	af = base.I32_div_s(o, L)
	if uint32(o-1460) < uint32(L) {
		goto q
	}
	g = af
r:
	N = 31
	b = g*-365 + o
	if N <= b {
		goto s
	}
	S = b
	h = G
t:
	ag = base.B2i32(9 < uint32(h))
	B = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ag)
	if uint64(B-2147483548) < 18446744069414584320 {
		s = H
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
	C = base.I64_rem_s(k+3, int64(7))
	V = base.I32_wrap_i64(C)
	if C < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 25351654
	goto j
k:
	d = I + 146097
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
	O = b
	P = N
	p = G
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = p + 1
	q = O - P
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))))
	if R <= q {
		O = q
		P = R
		p = Q
		goto C
	}
	S = q
	h = Q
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
func Fn966(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, b, e, f, i, j, d, k, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	m.StepsLeft = a - 1
	e = Fn919(m, l0, b+8)
	c = m.M
	a = m.StepsLeft
	if e != 0 {
		d = e
		goto a
	}
	f = 59
	i = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
	if i != 2 {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(b)+16)))
	if j&36 != 0 {
		d = f
		goto a
	}
	g = 1
b:
	m.G0 = b + 32
	m.StepsLeft = a
	return g
a:
	k = m.G1
	*(*int32)(unsafe.Add(c, uint32(k+40))) = d
	g = 0
	goto b
}
func Fn967(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, b, i, d, j, e int32
	var k, f int64
	g = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	h = m.G0
	b = h - 16
	m.G0 = b
	m.StepsLeft = a - 1
	i = m.Wasi_snapshot_preview1.Fd_seek(m, g, l1, l2&255, b+8)
	c = m.M
	a = m.StepsLeft
	d = i & 65535
	if d != 0 {
		j = m.G1
		if d == 76 {
			e = 70
		} else {
			e = d
		}
		*(*int32)(unsafe.Add(c, uint32(j+40))) = e
		f = -1
	} else {
		k = *(*int64)(unsafe.Add(c, uint32(b)+8))
		f = k
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, e, h, f, i, j, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	e = -1
	if l2 < 0 {
		h = m.G1
		*(*int32)(unsafe.Add(c, uint32(h+40))) = 28
		d = e
	} else {
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		f = Fn921(m, l0, l1, l2, b+12)
		c = m.M
		a = m.StepsLeft
		if f != 0 {
			i = m.G1
			*(*int32)(unsafe.Add(c, uint32(i+40))) = f
			d = e
		} else {
			j = *(*int32)(unsafe.Add(c, uint32(b)+12))
			d = j
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn983(m *base.Module, l0 int32) {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, d, h, x, i, j, k, c, l, y, n, z, o int32
	var p, q, r, A, B, C, D, s, E, f, g, F, G, H int32
	_ = H
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if u < 0 {
		goto b
	}
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v+52)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == w&-1073741825 {
		goto c
	}
	d = l0 + 68
	h = 0
	x = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(h), base.Ui32(e)))
	if x == h {
		goto a
	}
	i = 0
	j = e | 1073741824
	k = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(i), base.Ui32(j)))
	if k == i {
		goto a
	}
	c = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c&1073741824 == 0 {
		goto e
	}
	n = c
f:
	m.StepsLeft = b - 1
	Fn1032(m, d, 0, n)
	a = m.M
	b = m.StepsLeft
g:
	z = 0
	o = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(z), base.Ui32(j)))
	if o != 0 {
		c = o
		goto d
	}
a:
	p = 1
h:
	q = p
i:
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if A == r {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E == 0 {
		goto l
	}
m:
	if base.B2i32(q == r) == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	q = 0
	goto i
c:
	p = 0
	goto h
e:
	l = c | 1073741824
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(c), base.Ui32(l)))
	if c != y {
		goto g
	}
	n = l
	goto f
j:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B+52)+92))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		goto p
	}
	s = 25352632
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = s
	goto k
p:
	s = 25352656
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	goto m
n:
	f = l0 + 68
r:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 0
	G = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(g), base.Ui32(F)))
	if g != G {
		goto r
	}
	if g&1073741824 != 0 {
		goto s
	}
t:
	goto o
s:
	H = base.AtomicNotify(m, f, int32(0), int32(1))
	goto t
}
func Fn986(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, e, h, f, i, j, k, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	e = -1
	m.StepsLeft = a - 1
	h = Fn980(m, l0)
	c = m.M
	a = m.StepsLeft
	if h != 0 {
		d = e
	} else {
		f = 1
		i = *(*int32)(unsafe.Add(c, uint32(l0)+28))
		m.StepsLeft = a - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, f)
		c = m.M
		a = m.StepsLeft
		if j != f {
			d = e
		} else {
			k = int32(*(*uint8)(unsafe.Add(c, uint32(b)+15)))
			d = k
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var k, a, c, S, D, l, v, n, T, E, o, w, p, U, x, q int32
	var y, r, V, F, G, e, f, i, H, W, s, z, X, I, J, K int32
	var L, A, N, B, g, h, t, O, Y, P, Q, C, u, j, R int32
	k = 0
	a = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	c = l2 + 256
	if base.B2i32(a&3 == k)|base.B2i32(c == k) == k {
		goto d
	}
	e = a
	f = c
	i = base.B2i32(c != k)
b:
	if i == 0 {
		goto c
	}
	H = 0
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(H == W)|base.B2i32(uint32(f) < 4) == H {
		goto e
	}
	N = e
	B = f
f:
	if B == 0 {
		goto c
	}
	g = N
	h = B
a:
	t = g
	O = h
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if 0 == Y {
		goto h
	}
	P = 1
	Q = O - P
	if Q != 0 {
		t = t + P
		O = Q
		goto g
	}
c:
	C = 0
i:
	if C != 0 {
		goto j
	}
	u = c
k:
	if uint32(u) < uint32(l2) {
		goto l
	}
	j = l2
m:
	if j != 0 {
		goto n
	}
o:
	R = a + u
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = j + a
	m.StepsLeft = d
	return j
d:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if S == 0 {
		goto p
	}
	D = 1
	l = c - D
	v = 0
	n = a + D
	if base.B2i32(n&3 == v)|base.B2i32(l == v) != 0 {
		e = n
		f = l
		i = base.B2i32(l != v)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T == 0 {
		g = n
		h = l
		goto a
	}
	E = 2
	o = c - E
	w = 0
	p = a + E
	if base.B2i32(p&3 == w)|base.B2i32(o == w) != 0 {
		e = p
		f = o
		i = base.B2i32(o != w)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if U == 0 {
		g = p
		h = o
		goto a
	}
	x = 3
	q = c - x
	y = 0
	r = a + x
	if base.B2i32(r&x == y)|base.B2i32(q == y) != 0 {
		e = r
		f = q
		i = base.B2i32(q != y)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V == 0 {
		g = r
		h = q
		goto a
	}
	F = 4
	G = c - F
	e = a + F
	f = G
	i = base.B2i32(G != 0)
	goto b
p:
	g = a
	h = c
	goto a
e:
	s = e
	z = f
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	X = *(*int32)(unsafe.Add(b, uint32(s)))
	I = X ^ 0
	J = -2139062144
	if (16843008-I|I)&J != J {
		g = s
		h = z
		goto a
	}
	K = 4
	L = s + K
	A = z - K
	if 3 < uint32(A) {
		s = L
		z = A
		goto q
	}
	N = L
	B = A
	goto f
h:
	C = t
	goto i
j:
	u = C - a
	goto k
l:
	j = u
	goto m
n:
	base.MemoryCopy(m, l1, a, j)
	goto o
}
func Fn1005(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(l1 == 0)|base.B2i32(base.I64_extend_i32_s(c-b) <= l1) != 0 {
		d = c
	} else {
		d = b + base.I32_wrap_i64(l1)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	return
}
func Fn1008(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h int64
	var i, a, j, e, f, g, k, l, n int32
	d = 0
	i = m.G0
	a = i - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = -1
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	e = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(j - e)
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(f-e) <= d) != 0 {
		g = f
	} else {
		g = e + base.I32_wrap_i64(d)
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = g
	m.StepsLeft = c - 1
	h = Fn1007(m, a, 10, 1, 4294967295)
	b = m.M
	c = m.StepsLeft
	if l1 != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(a)+104))
		l = *(*int32)(unsafe.Add(b, uint32(a)+4))
		n = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = k + (l0 + (l - n))
	} else {
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return base.I32_wrap_i64(h)
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, d, g, h, i, e, j, f int32
	b = 0
	if l2 == b {
		f = b
		goto a
	}
	c = l0
	d = l1
	g = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	if h == i {
		goto c
	}
	f = h - i
a:
	m.StepsLeft = a
	return f
c:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto b
	}
	f = b
	goto a
}
func Fn1015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, j, k, e, f, g, b, l, h, i int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if base.B2i32(d == 0)|base.B2i32(d != j) != 0 {
		h = d
		i = j
		goto a
	}
	k = 1
	e = l0 + k
	f = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if b == 0 {
		h = b
		i = g
		goto a
	}
	l = 1
	if b == g {
		e = e + l
		f = f + l
		goto b
	}
	h = b
	i = g
a:
	m.StepsLeft = a
	return h - i
}
func Fn1022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var h, b, c, d, e, i, f int32
	m.StepsLeft = a - 1
	h = Fn1018(m, l0)
	g = m.M
	a = m.StepsLeft
	b = h + 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = 0
	if b == c {
		f = c
		goto b
	}
	d = b - 1
	e = d + l0
	i = int32(*(*uint8)(unsafe.Add(g, uint32(e))))
	if i != l1&255 {
		b = d
		goto a
	}
	f = e
b:
	m.StepsLeft = a
	return f
}
func Fn1030(m *base.Module, l0 int32) {
	var d uint32
	a := m.StepsLeft
	c := m.M
	var e, b, f, g int32
	_ = g
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if 0 <= e {
	} else {
		for {
			d++
			if d&16383 == 0 {
				base.SpinRelax()
			}
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(c, uint32(l0)))
			f = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(c, uint32(l0))), base.Ui32(b), base.Ui32(b+2147483647)))
			if b != f {
				continue
			}
			break
			break
		}
		if b == -2147483647 {
		} else {
			g = base.AtomicNotify(m, l0, int32(0), int32(1))
		}
	}
	m.StepsLeft = a
	return
}
func Fn1038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, d, q, e, r, f, g, h, i, c, j, k, l, n int32
	var s int32
	o = m.G0
	b = o - 32
	m.G0 = b
	p = 1
	d = b + 12
	q = m.G1
	e = q + 52
	if d != 0 {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r
	} else {
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(p)
	if l0&3 != 0 {
		c = -28
	} else {
		f = 0
		g = base.AtomicWait32(m, l0, f, l1, int64(-1))
		if g == 2 {
			h = -73
		} else {
			h = f
		}
		if g == 1 {
			i = -6
		} else {
			i = h
		}
		c = i
	}
	j = 0 - c
	if c&-17 == -27 {
		k = j
	} else {
		k = 0
	}
	if c != -73 {
		l = k
	} else {
		l = j
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(n) <= 2 {
		s = m.G1
		*(*uint8)(unsafe.Add(a, uint32(s+52)+36)) = uint8(n)
	} else {
	}
	m.G0 = b + 32
	return l
}
func Fn1048(m *base.Module) int32 {
	var d uint32
	a := m.StepsLeft
	e := m.M
	var b, f, c int32
b:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = *(*int32)(unsafe.Add(e, _consts[31]))
	switch b&2147483647 - 2147483646 {
	case 0:
		c = 6
		goto a
	case 1:
		goto c
	default:
	}
	f = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(e, _consts[31])), base.Ui32(b), base.Ui32(b+1)))
	if f != b {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return c
c:
	c = 10
	goto a
}
func Fn1049(m *base.Module) {
	var i uint32
	b := m.StepsLeft
	f := m.M
	var j, k, a, g, c, h, d, l, e, n int32
	_, _ = k, n
	for {
		i++
		if i&8191 == 0 {
			base.SpinRelax()
		}
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		j = *(*int32)(unsafe.Add(f, _consts[32]))
		k = 25949408
		a = *(*int32)(unsafe.Add(f, _consts[31]))
		g = 1
		c = a & 2147483647
		if c != g {
			h = a - g
		} else {
			h = 0
		}
		if c != 2147483647 {
			d = h
		} else {
			d = 0
		}
		l = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(f, _consts[31])), base.Ui32(a), base.Ui32(d)))
		if l != a {
			continue
		}
		break
		break
	}
	e = 0
	if base.B2i32(j == e)&base.B2i32(e <= a)|d == e {
		n = base.AtomicNotify(m, int32(25949408), int32(0), c)
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1059(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var i, a, j, d, f, g, h, k, l, n int32
	var e int64
	var o float64
	i = m.G0
	a = i - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = -1
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	d = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(j - d)
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(f-d) <= e) != 0 {
		g = f
	} else {
		g = d + base.I32_wrap_i64(e)
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = g
	h = 1
	m.StepsLeft = c - 1
	o = Fn1057(m, a, h, h)
	b = m.M
	c = m.StepsLeft
	if l1 != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(a)+104))
		l = *(*int32)(unsafe.Add(b, uint32(a)+4))
		n = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = k + (l0 + (l - n))
	} else {
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return o
}
func Fn1060(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if l0 == 0 {
		m.StepsLeft = a
		return base.MemorySize(m) << 16
	}
	c = 16
	d = int32(uint32(l0) >> (uint(c) % 32))
	e = 0
	if l0-d<<(uint(c)%32)|base.B2i32(l0 < e) == e {
		f = base.MemoryGrow(m, d)
		b = m.M
		if f == -1 {
			g = m.G1
			*(*int32)(unsafe.Add(b, uint32(g+40))) = 48
			m.StepsLeft = a
			return -1
		}
		m.StepsLeft = a
		return f << 16
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	return l0
}
func Fn1077(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, f, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)+4))
		e = f
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)+792))
		*(*int32)(unsafe.Add(a, uint32(c)+792)) = g - 1
	} else {
	}
	return
}
func Fn1117(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if b == e {
		if l0 != b {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1125(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, e, n, o, p, f, g, h, i, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		d = b
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = l&15 - 1
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		if n&8 != 0 {
			o = int32(*(*uint16)(unsafe.Add(a, uint32(c+e<<1)+36)))
			f = o
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c+e<<2)+44))
			f = p
		}
		g = int32(uint32(f) >> 8)
		if g == 16777215 {
			d = b
		} else {
			h = g + 1
			if uint32(b) < uint32(h) {
				i = h
			} else {
				i = b
			}
			d = i
		}
	}
	return d
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, p, q, J, r, s, h, e, K, L, i, N int32
	var O, P, t, u, Q, j, R, S, T, v, g, U, w, k, x, l int32
	var y, n, z, V, A, B, C, D, c, W, f, X, Y, Z, aa, ab int32
	var ac, ad, E, ae, af, ag, ah, ai, o, aj, ak int32
	_, _, _, _, _, _ = F, G, H, U, ae, aj
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 48
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	H = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+48)), base.Ui32(l1)))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	p = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(I) < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(q)+968))
	if J != 0 {
		goto a
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	s = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if s == -1 {
		goto d
	}
	h = s
e:
	if uint32(r) < uint32(h) {
		goto a
	}
	e = q + 832
	K = 5
	L = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(L+172)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+968))
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2349)) = uint16(t)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2348)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(e)+2351)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(e)+2340)) = base.I64_extend_i32_u(r) | base.I64_extend_i32_u(h)<<32
	if P == u {
		goto f
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2316)) = uint8(ag)
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if ah != 99 {
		goto a
	}
g:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+3196)), uint32(K))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	aj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(o)+1260)), base.Ui32(int32(2))))
	ak = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+1276)), uint32(ak))
	m.StepsLeft = b - 1
	Fn7353(m, o)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
d:
	h = p
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if j != i {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+112))
	S = *(*int32)(unsafe.Add(a, uint32(R)+968))
	if S&-2 == 2 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+112))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+3668)) = uint8(v)
	g = *(*int32)(unsafe.Add(a, uint32(j)+112))
	U = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+4020)), base.Ui32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+944))
	if w == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+940))
	x = w << 2
	l = x - 4
	y = 28
	if l&y != y {
		goto h
	}
	D = k
i:
	if uint32(l) < 28 {
		goto c
	}
	c = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+2316)) = uint8(f)
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(X)+2316)) = uint8(f)
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(Y)+2316)) = uint8(f)
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2316)) = uint8(f)
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(aa)+2316)) = uint8(f)
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(ab)+2316)) = uint8(f)
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(ac)+2316)) = uint8(f)
	ad = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+2316)) = uint8(f)
	E = c + 32
	if E != k+x {
		c = E
		goto j
	}
c:
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+4020)), base.Ui32(int32(1))))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+3196))))
	if af == 99 {
		goto g
	}
	goto a
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = k
	z = 0 - (int32(uint32(l)>>2)+1)&7
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+2316)) = uint8(A)
	B = n + 4
	C = z + A
	if C != 0 {
		n = B
		z = C
		goto k
	}
	D = B
	goto i
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	if l2 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if c == 0 {
		} else {
			if uint32(l2) < uint32(c) {
				b = l2
			} else {
				b = c
			}
			if b != 0 {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				base.MemoryCopy(m, d, l1, b)
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + b
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - b
		}
	}
	return 1
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i int32
	var c int64
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		d = *(*int32)(unsafe.Add(a, uint32(b)+72))
		e = *(*int32)(unsafe.Add(a, uint32(d+56)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+872))
		g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if f == h {
			i = *(*int32)(unsafe.Add(a, uint32(b)+1048))
			c = base.I64_extend_i32_u(base.B2i32(i == 0)) | -515396075520
		} else {
			c = -515396075520
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = c
		return 1
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d int32
	var e int64
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f-16))))
	if g&8 != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if e&-4294967296 == -515396075520 {
		goto a
	}
	c = base.I32_wrap_i64(e)
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+40))))
	if h&8 != 0 {
		d = 602
		goto b
	}
a:
	d = 605
b:
	m.StepsLeft = a - 1
	Fn11038(m, l0, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d int32
	var b, h, e, i int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(c-8)))
	if b&-4294967296 != -515396075520 {
		h = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)+16))))
		e = h
	} else {
		e = b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if base.I32_wrap_i64(e) != 0 {
		d = 1876
	} else {
		d = 544
	}
	i = int64(*(*uint32)(unsafe.Add(a, uint32(g+d))))
	*(*int64)(unsafe.Add(a, uint32(c-16))) = i | -489626271744
	return 1
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c int32
	var b, e, d int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(c-8)))
	if b&-4294967296 != -515396075520 {
		e = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)+16))))
		d = e
	} else {
		d = b
	}
	*(*int64)(unsafe.Add(a, uint32(c-16))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(d) != 0)) | -515396075520
	return 1
}
func Fn1379(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, h, a, i int32
	b = l0 - 1969
	c = base.I32_div_s(b, int32(4))
	d = l0 - 1601
	e = 400
	f = base.I32_div_s(d, e)
	g = l0 - 1901
	h = base.I32_div_s(g, int32(-100))
	a = 31
	i = base.I32_rem_s(g, int32(100))
	return c + (f + l0*365 + h) + (d-f*e)>>(uint(a)%32) + int32(uint32(i)>>(uint(a)%32)) + (b-c<<2)>>(uint(a)%32) - 719050
}
func Fn1580(m *base.Module, l0 int64) int32 {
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
func Fn1589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c int64
	var d int32
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l1+20))))
	if e<<32 != -498216206336 {
	} else {
		b = *(*int64)(unsafe.Add(a, uint32(l1+48)))
		c = *(*int64)(unsafe.Add(a, uint32(l1+56)))
		*(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)))) = c & 4294967295
		d = base.I32_wrap_i64(c)
		if d == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(d+48))) = b & 4294967295
		}
	}
	return
}
func Fn1605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, f, j int32
	var k int64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		e = d
	} else {
		e = 8637704
	}
	m.StepsLeft = b - 1
	f = Fn1604(m, h, l0, e, c+15)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		*(*int64)(unsafe.Add(a, uint32(j-16))) = k | -515396075520
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn1611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, f, j int32
	var k int64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		e = d
	} else {
		e = 8637704
	}
	m.StepsLeft = b - 1
	f = Fn1610(m, h, l0, e, c+15)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		*(*int64)(unsafe.Add(a, uint32(j-16))) = k | -515396075520
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn1619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, g, G, c, l, n, H, I, o, J, p, K, q, r int32
	var L, s, t, e, u, N, v, w, f, x, O, P, h, Q, i, y int32
	var j, R, k, z, S, A int32
	var B, C, D int64
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(F-8)))
	G = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
		c = d + 12
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		n = *(*int32)(unsafe.Add(a, uint32(l+32)))
		if n == 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l+24)))
			m.StepsLeft = b - 1
			Fn1918(m, H, n)
			a = m.M
			b = m.StepsLeft
			I = *(*int32)(unsafe.Add(a, uint32(c)))
			o = 32
			B = -541165879296
			*(*int64)(unsafe.Add(a, uint32(I+o))) = B
			J = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(J+48))) = B
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			K = *(*int32)(unsafe.Add(a, uint32(p+56)))
			q = o - K
			r = int32(4) << (uint(q) % 32)
			if r != 0 {
				L = *(*int32)(unsafe.Add(a, uint32(p+16)))
				base.MemoryFill(m, L, int32(0), r)
			} else {
			}
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			t = *(*int32)(unsafe.Add(a, uint32(s - -64)))
			if t == 0 {
				v = s + 16
			} else {
				e = t
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					C = -541165879296
					*(*int64)(unsafe.Add(a, uint32(e+40))) = C
					*(*int64)(unsafe.Add(a, uint32(e+32))) = C
					u = *(*int32)(unsafe.Add(a, uint32(e+56)))
					if u != 0 {
						e = u
						continue
					}
					break
					break
				}
				N = *(*int32)(unsafe.Add(a, uint32(c)))
				v = N + 16
			}
			w = *(*int32)(unsafe.Add(a, uint32(v)+56))
			if w != 0 {
				f = w
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					D = -541165879296
					*(*int64)(unsafe.Add(a, uint32(f+40))) = D
					*(*int64)(unsafe.Add(a, uint32(f+32))) = D
					x = *(*int32)(unsafe.Add(a, uint32(f+56)))
					if x != 0 {
						f = x
						continue
					}
					break
					break
				}
			} else {
			}
			if uint32(q) < 2 {
			} else {
				m.StepsLeft = b - 1
				O = Fn1629(m, c, l0, 31)
				a = m.M
				b = m.StepsLeft
				if O != 0 {
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
					if P < 2 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
						h = l0 + 1104
						Q = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
						if h == Q {
							*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
							i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
							*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = i + 3936
							y = *(*int32)(unsafe.Add(a, uint32(i)+3940))
							*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = y
							*(*int32)(unsafe.Add(a, uint32(y))) = h
							*(*int32)(unsafe.Add(a, uint32(i)+3940)) = h
						} else {
						}
						*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
						j = l0 + 1128
						R = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
						if j == R {
							*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
							k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
							*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
							z = *(*int32)(unsafe.Add(a, uint32(k)+3820))
							*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = z
							*(*int32)(unsafe.Add(a, uint32(z))) = j
							*(*int32)(unsafe.Add(a, uint32(k)+3820)) = j
						} else {
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
		m.StepsLeft = b - 1
		Fn1618(m, d+8, l0)
		a = m.M
		b = m.StepsLeft
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = 16
	*(*int64)(unsafe.Add(a, uint32(S-A))) = -523986010112
	m.G0 = d + A
	m.StepsLeft = b
	return 1
}
func Fn1622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, g, d, e, f, h int32
	b = *(*int32)(unsafe.Add(c, uint32(l1)))
	g = *(*int32)(unsafe.Add(c, uint32(b-8)))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if d != 0 {
		e = b
	} else {
		e = 8637704
	}
	if uint32(d) <= 1 {
		f = 8637704
	} else {
		f = b + 8
	}
	m.StepsLeft = a - 1
	h = Fn1621(m, g, l0, e, f, b-16)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
}
func Fn1645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, f, j int32
	var k int64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		e = d
	} else {
		e = 8637704
	}
	m.StepsLeft = b - 1
	f = Fn1644(m, h, l0, e, c+15)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		*(*int64)(unsafe.Add(a, uint32(j-16))) = k | -515396075520
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g int32
	var h int64
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int64)(unsafe.Add(b, uint32(f-8)))
	*(*uint32)(unsafe.Add(b, uint32(c)+12)) = uint32(h)
	m.StepsLeft = a - 1
	Fn1655(m, c+12, l0)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(g-d))) = -523986010112
	m.G0 = c + d
	m.StepsLeft = a
	return 1
}
func Fn1729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, c, v, i, f, w, x, R, S, T, y, U, V, W, X int32
	var z, o, Y, g, A, B, j, C, k, p, D, E, q, Z, F, G int32
	var H, I, l, r, s, aa, J, K, L, N, h, t, ab, ac, n, ad int32
	var d, u, ae int32
	var O, af, P, ag, ah int64
	Q = m.G0
	e = Q - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == v {
		goto h
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(v == i) != 0 {
		n = i
		goto b
	}
	f = 0
	w = c & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == f {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c-8)))
	y = T & 3
j:
	if y != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if V&16 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int64)(unsafe.Add(a, uint32(W-8)))
	if 1 < uint64(O) {
		P = O
		goto d
	}
	t = 0
e:
	if t == 0 {
		n = i
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn1423(m, ab, e+8)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(e)+8))
	n = base.B2i32(ag == ah)
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
k:
	ad = m.G0
	d = ad - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8524949
	u = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, u, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, ae, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = 1
	goto b
a:
	t = h
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	h = 1
	goto a
c:
	if x != 0 {
		goto l
	}
	z = w + 32
m:
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+1724))
	if Y == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)+1720))
	A = -2
	B = c * -480352335
	if uint32(B) <= 1 {
		goto o
	}
	j = B & A
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1712)))
	k = int32(uint32(j) >> (uint(C) % 32))
	p = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if p == 0 {
		h = f
		goto a
	}
	D = 32 - C
	if g != 0 {
		goto q
	}
	E = 0
r:
	q = g + E<<2
	if j == p&-2 {
		goto s
	}
t:
	F = -1
	G = int32(int64(F<<(uint(D)%32)) ^ int64(F))
	H = G & (k + 1)
	I = *(*int32)(unsafe.Add(a, uint32(g+H<<2)))
	if I == 0 {
		h = f
		goto a
	}
	l = H
	r = I
	s = 2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == r&-2 {
		goto v
	}
f:
	J = (l + s) & G
	K = *(*int32)(unsafe.Add(a, uint32(g+J<<2)))
	if K != 0 {
		l = J
		r = K
		s = s + 1
		goto u
	}
	h = f
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[34])))
	y = S
	goto j
l:
	X = *(*int32)(unsafe.Add(a, uint32(c-8)))
	z = X & -4
	goto m
n:
	t = 0
	goto e
o:
	j = A
	goto p
q:
	E = int32(1) << (uint(D) % 32)
	goto r
g:
	if uint32(N) < 2 {
		h = f
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(q+L<<4)+8))
	P = af
	goto d
s:
	Z = *(*int32)(unsafe.Add(a, uint32(q+k<<4)))
	if Z == c {
		L = k
		N = p
		goto g
	}
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(q+l<<4)))
	if aa == c {
		L = l
		N = r
		goto g
	}
	goto f
	goto f
}
func Fn1739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n int64
	var e, w, f, j, x, y, o, g, p, z, h, c, i, q, k, A int32
	var B, C, D, E, F, G, H, I, r, l, s, d, J, K, t, u int32
	var L, v, N, O, P int32
	_, _ = O, P
	n = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if n&-4294967296 == -523986010112 {
		goto b
	}
	e = base.I32_wrap_i64(n)
	if e == 0 {
		goto b
	}
	w = m.G0
	f = w - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		goto d
	}
e:
	m.G0 = f + 16
	u = l1 & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
d:
	x = m.G1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(1) << (uint(32-y) % 32)
	g = j
	p = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(z) < 2 {
		goto a
	}
	h = g + o<<2
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto a
	}
	i = c & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto i
	}
	d = q
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if J != 1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if K == h {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1413(m, d+128, f+12)
	a = m.M
	b = m.StepsLeft
a:
	t = p - 1
	if t != 0 {
		g = g + 4
		p = t
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if A == 0 {
		goto a
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		l = c
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if C == 1 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, G, c, I)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto a
	}
	l = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if s == 0 {
		goto a
	}
	d = s
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if E != F {
		l = c
		goto c
	}
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(u)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 5 {
		goto n
	}
o:
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(int32(32))))
	goto g
n:
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+56)), base.Ui32(int32(32))))
	goto o
}
func Fn1752(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, f, d, j, g, k, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25377480
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		d = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			j = Fn1732(m, d)
			b = m.M
			a = m.StepsLeft
			g = 28
			if uint32(j+g) < uint32(c+f*28) {
				d = d + g
				continue
			}
			break
			break
		}
		k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = k
	} else {
		e = c
	}
	if e != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn1753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, s, c, z, h, e, i, A, n, B, C, D, E, F int32
	var G, H, I, J, K, f, j, L, o, N, O, P, Q, R, S, T int32
	var U, V, W, d, k, t, p, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, u, q, v, g, ah, ai, w, aj, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25377460
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto e
	}
	r = l
f:
	if r != 24 {
		goto g
	}
h:
	m.StepsLeft = b
	return l0
e:
	c = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = m.G0
	h = z - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	i = e & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 1 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, I, e, K)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto c
	}
	j = f & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if N == 0 {
		goto c
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if P == 1 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, U, f, W)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	k = d & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto n
	}
	g = t
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if c == ai {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1413(m, g+128, h+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	w = c + 24
	if uint32(w) < uint32(l+s*24) {
		c = w
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = aj
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto b
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if R != T {
		goto c
	}
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if X == 0 {
		goto a
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		q = d
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Z == 1 {
		goto q
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, ae, d, ag)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		goto a
	}
	q = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if v == 0 {
		goto a
	}
	g = v
	goto o
q:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		q = d
		goto d
	}
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn1805(m *base.Module, l0 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e int32
	var g, h float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&2048 != 0 {
		m.StepsLeft = a
		return base.F64_convert_i32_u(int32(uint32(c) >> 16))
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c&64 != 0 {
		d = l0 + 8
	} else {
		d = f
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&1024 != 0 {
		m.StepsLeft = a - 1
		g = Fn1801(m, d, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return g
	}
	m.StepsLeft = a - 1
	h = Fn1803(m, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, j, d, c, k, f, i int32
	var l, n, g float64
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h&16 == 0 {
		goto b
	}
	d = l1
	c = h
c:
	if c&2048 != 0 {
		g = base.F64_convert_i32_u(int32(uint32(c) >> 16))
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if c&64 != 0 {
		goto d
	}
	f = k
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if c&1024 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn1803(m, f, i)
	b = m.M
	a = m.StepsLeft
	g = n
a:
	*(*float64)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	e = Fn5955(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(e)))
		d = e
		c = j
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	f = d + 8
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn1801(m, f, i)
	b = m.M
	a = m.StepsLeft
	g = l
	goto a
}
func Fn1927(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25375624
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if c != 0 {
		m.StepsLeft = a - 1
		f = Fn1723(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1941(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, s, c, z, h, e, i, A, n, B, C, D, E, F int32
	var G, H, I, J, K, f, j, L, o, N, O, P, Q, R, S, T int32
	var U, V, W, d, k, t, p, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, u, q, v, g, ah, ai, w, aj, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25377460
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto e
	}
	r = l
f:
	if r != 24 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
e:
	c = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = m.G0
	h = z - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	i = e & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 1 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, I, e, K)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto c
	}
	j = f & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+32))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if N == 0 {
		goto c
	}
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(O)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if P == 1 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, U, f, W)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	k = d & -1048576
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto n
	}
	g = t
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if c == ai {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1413(m, g+128, h+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	w = c + 24
	if uint32(w) < uint32(l+s*24) {
		c = w
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = aj
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto b
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if R != T {
		goto c
	}
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if X == 0 {
		goto a
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		q = d
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Z == 1 {
		goto q
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, ae, d, ag)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		goto a
	}
	q = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if v == 0 {
		goto a
	}
	g = v
	goto o
q:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ab != ad {
		q = d
		goto d
	}
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
g:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, h, i, j, k, l, n, o, p, f int32
	_, _, _ = i, l, p
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(l1)))
			h = *(*int32)(unsafe.Add(b, uint32(g)+12))
			m.StepsLeft = a - 1
			i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 8537729)
			b = m.M
			a = m.StepsLeft
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			k = *(*int32)(unsafe.Add(b, uint32(j)+24))
			m.StepsLeft = a - 1
			l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8538898)
			b = m.M
			a = m.StepsLeft
			n = *(*int32)(unsafe.Add(b, uint32(l1)))
			o = *(*int32)(unsafe.Add(b, uint32(n)+24))
			m.StepsLeft = a - 1
			p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8538947)
			b = m.M
			a = m.StepsLeft
			f = c + 24
			if f != e+d*24 {
				c = f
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
func Fn1943(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, f, d, j, g, k, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25377480
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		d = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			j = Fn1732(m, d)
			b = m.M
			a = m.StepsLeft
			g = 28
			if uint32(j+g) < uint32(c+f*28) {
				d = d + g
				continue
			}
			break
			break
		}
		k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		e = k
	} else {
		e = c
	}
	if e != 28 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1991(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, p, e int32
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l0) | -498216206336
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d != 0 {
		goto b
	}
a:
	m.StepsLeft = c - 1
	o = Fn7011(m, l1, l0, i, b+8)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = p
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		e = 0
		goto c
	}
	goto a
	goto a
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	_ = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[0])) = 8597507
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+72, 8478091)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn2124(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, c, z, A, B, e, C, f, k, l, n, D, o, E int32
	var F, G, H, g, h, p, q, r, I, s, J, K, L, N, i, j int32
	var t, u, v, O, w, P, Q, R int32
	var S, T int64
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	m.StepsLeft = b - 1
	Fn2614(m, y, d)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+36))
		if uint32(A) < 52428801 {
		} else {
			B = m.G0
			e = B - 16
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
			C = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if C != 0 {
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					k = 0
					*(*int32)(unsafe.Add(a, uint32(c))) = k
					l = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = k
					n = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c))) = l
					if n != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, n)
						a = m.M
						b = m.StepsLeft
						D = *(*int32)(unsafe.Add(a, uint32(c)))
						o = D
					} else {
						o = l
					}
					if o == 0 {
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
					} else {
					}
					E = *(*int32)(unsafe.Add(a, uint32(c)+36))
					F = *(*int32)(unsafe.Add(a, uint32(f)+8))
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = E + (f - F)
					*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
					m.StepsLeft = b - 1
					Fn2133(m, f)
					a = m.M
					b = m.StepsLeft
					G = *(*int32)(unsafe.Add(a, uint32(c)+4))
					if G != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			H = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if H != 0 {
				g = c + 8
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					h = *(*int32)(unsafe.Add(a, uint32(g)))
					p = 0
					*(*int32)(unsafe.Add(a, uint32(g))) = p
					q = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = p
					r = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = q
					if r != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, r)
						a = m.M
						b = m.StepsLeft
						I = *(*int32)(unsafe.Add(a, uint32(g)))
						s = I
					} else {
						s = q
					}
					if s == 0 {
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
					} else {
					}
					J = *(*int32)(unsafe.Add(a, uint32(c)+36))
					K = *(*int32)(unsafe.Add(a, uint32(h)+8))
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = J + (h - K)
					*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
					m.StepsLeft = b - 1
					Fn2133(m, h)
					a = m.M
					b = m.StepsLeft
					L = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if L != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			N = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if N != 0 {
				i = c + 16
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					j = *(*int32)(unsafe.Add(a, uint32(i)))
					t = 0
					*(*int32)(unsafe.Add(a, uint32(i))) = t
					u = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(j))) = t
					v = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(i))) = u
					if v != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, v)
						a = m.M
						b = m.StepsLeft
						O = *(*int32)(unsafe.Add(a, uint32(i)))
						w = O
					} else {
						w = u
					}
					if w == 0 {
						*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
					} else {
					}
					P = *(*int32)(unsafe.Add(a, uint32(c)+36))
					Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = P + (j - Q)
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
					m.StepsLeft = b - 1
					Fn2133(m, j)
					a = m.M
					b = m.StepsLeft
					R = *(*int32)(unsafe.Add(a, uint32(c)+20))
					if R != 0 {
						continue
					}
					break
					break
				}
			} else {
			}
			m.G0 = e + 16
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn2125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, d, l, n, o, p, q, e, r, f, g, s, t int32
	var h int32
	_, _, _, _, _, _ = n, o, p, q, r, s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25380828
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if uint32(k) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	d = 1
	l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(d)))
	if l != d {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	f = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto e
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t+40))) = f
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 4 {
		goto f
	}
g:
	m.StepsLeft = b
	return l0
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	if uint32(e) <= 2 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto d
i:
	m.StepsLeft = b - 1
	r = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto j
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(g) {
		goto k
	}
	m.StepsLeft = b - 1
	s = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
l:
	goto h
k:
	if uint32(g) < 11 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn2126(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, c, d, l, n, o, p, q, e, r, f, g, s, t int32
	var h int32
	_, _, _, _, _, _ = n, o, p, q, r, s
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25380828
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if uint32(k) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto a
	}
	d = 1
	l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(d)))
	if l != d {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5928(m, c+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn5928(m, c+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn5928(m, c+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5928(m, c+60)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	f = Fn932(m, c+20)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto e
	}
	t = m.G1
	*(*int32)(unsafe.Add(b, uint32(t+40))) = f
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h != 4 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	if uint32(e) <= 2 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	goto d
i:
	m.StepsLeft = a - 1
	r = Fn5928(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto j
e:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if 8 <= uint32(g) {
		goto k
	}
	m.StepsLeft = a - 1
	s = Fn5928(m, c+8)
	b = m.M
	a = m.StepsLeft
l:
	goto h
k:
	if uint32(g) < 11 {
		goto l
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = a - 1
	Fn1062(m, h)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, e, i, c, f, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 1 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	i = m.G0
	c = i - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8467171
	f = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, f, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, j, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	goto b
d:
	base.MemoryCopy(m, e, h, d)
	goto e
}
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, i, d, e, j, c, f, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 1 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	j = m.G0
	c = j - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8467171
	f = c + 32
	m.StepsLeft = b - 1
	Fn3720(m, f, 8452071, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, k, 8631474, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g << 1
	m.StepsLeft = b - 1
	e = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	goto c
d:
	base.MemoryCopy(m, e, i, d)
	goto e
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _, _ = f, j, o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, 8505056)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+12))
		m.StepsLeft = b - 1
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, 8499449)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		m.StepsLeft = b - 1
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, 8425557)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2233(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, e, f, g, k, h, i int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	m.StepsLeft = c - 1
	e = Fn9347(m, l1, b+8, b+12)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < f {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		if f == 7 {
			g = 2
		} else {
			g = 4
		}
		i = g
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		if e != 0 {
			h = e
		} else {
			h = 2
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		i = d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn2237(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, x, k, l, e, q, f, y, h, z, d, A, r, i, s int32
	var t, n, o, u, v, j, p, B, C, D, E, F, w, G int32
	_ = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if k < 0 {
		goto a
	}
	l = k
b:
	if uint32(l) < uint32(g) {
		goto c
	}
	if k < 0 {
		goto d
	}
	F = g & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(F)
	w = b
e:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(G)
	m.StepsLeft = c
	return
a:
	l = x
	goto b
c:
	e = g - l
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = c
	return
h:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	y = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	h = 10
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f < 0 {
		goto k
	}
	d = f
l:
	if uint32(e) <= uint32(h-d) {
		goto m
	}
	i = e + d
	if 2147483639 <= uint32(i) {
		goto h
	}
	s = h << 1
	if uint32(s) < uint32(i) {
		goto n
	}
	t = s
o:
	if 1073741811 < uint32(h) {
		goto p
	}
	n = t&2147483640 + 8
q:
	m.StepsLeft = c - 1
	o = Fn909(m, n)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto r
	}
s:
	if f < 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n | -2147483648
	j = i
	p = o
v:
	if e != 0 {
		goto w
	}
x:
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if B < 0 {
		goto y
	}
	C = j & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(C)
z:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(D)
	goto g
i:
	h = q&2147483647 - 1
	goto j
k:
	d = z
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < 0 {
		goto A
	}
	r = b
B:
	j = e + d
	p = r
	goto v
A:
	r = A
	goto B
n:
	t = i
	goto o
p:
	n = 2147483640
	goto q
r:
	if f < 0 {
		goto C
	}
	v = b
D:
	base.MemoryCopy(m, o, v, d)
	goto s
C:
	v = u
	goto D
t:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto u
w:
	base.MemoryFill(m, d+p, int32(0), e)
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	goto z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	w = E
	goto e
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, aw, L, N, o, p, ax, ay, O, q, r, P, Q, c, i, s int32
	var t, e, az, R, S, u, T, v, w, x, U, j, y, z, V, W int32
	var X, d, A, Y, Z, aa, ab, ac, B, C, ad, ae, f, af, D, E int32
	var F, aA, ag, ah, ai, aj, G, H, ak, al, k, I, am, an, g, l int32
	var ao, ap, h, aq, ar, as, at, au, n, av, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, J int32
	K = 0
	aw = *(*int32)(unsafe.Add(b, uint32(l2)))
	if K < aw {
		J = K
		goto c
	}
	L = 25861632
	N = 0
	o = *(*int32)(unsafe.Add(b, _consts[36]))
	if o == -1 {
		goto e
	}
	p = l0 + 100
	ax = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	ay = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if ay <= ax {
		goto f
	}
	ac = o
	B = N
	C = 25861636
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = L + B*384
	ae = 0
	f = ac
	af = 24
	D = C
	E = ae
	F = ae
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = base.B2i32(31 < f)
	ag = aA << 2
	ah = *(*int32)(unsafe.Add(b, uint32(ag+(ad+E<<5))))
	if ah == -1 {
		goto i
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+p))))
	if ai == 0 {
		goto j
	}
	G = 0
	H = ag + D
	ak = ai
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = base.I32_extend8_s(ak)
	if al < G {
		goto l
	}
	k = al
m:
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	am = base.B2i32(I == -1)
	if I == -1 {
		g = k
		l = am
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(I+p))))
	if an != 0 {
		G = k
		H = H + 4
		ak = an
		goto k
	}
	g = k
	l = am
a:
	if 31 < f {
		goto n
	}
	ao = f
o:
	ap = l & base.B2i32(F < g)
	if ap != 0 {
		goto p
	}
	h = af
q:
	if ap != 0 {
		goto r
	}
	aq = F
s:
	ar = E + 1
	as = *(*int32)(unsafe.Add(b, uint32(ad+ar<<5)))
	if as != -1 {
		f = as
		af = h
		D = D + 32
		E = ar
		F = aq
		goto h
	}
	at = B + 1
	au = *(*int32)(unsafe.Add(b, uint32(at*384)+uint32(_consts[36])))
	if au == -1 {
		n = h
		goto b
	}
	if h == 24 {
		ac = au
		B = at
		C = C + 384
		goto g
	}
	n = h
b:
	av = n
t:
	if av == 2 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)))
	aE = *(*int32)(unsafe.Add(b, uint32(aD)+232))
	m.StepsLeft = a - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if aF == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	aI = *(*int32)(unsafe.Add(b, uint32(aH)+140))
	m.StepsLeft = a - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	J = aJ
c:
	m.StepsLeft = a
	return J
e:
	av = 24
	goto t
f:
	O = o
	q = 25861636
	r = N
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = L + r*384
	Q = 0
	c = O
	i = 24
	s = q
	t = Q
	e = Q
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = base.B2i32(31 < c)
	R = az << 2
	S = *(*int32)(unsafe.Add(b, uint32(R+(P+t<<5))))
	if S == -1 {
		goto y
	}
	u = 0
	T = S
	v = R + s
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(T+p))))
	if w == 0 {
		d = i
		A = e
		goto d
	}
	if w < u {
		goto A
	}
	x = w
B:
	U = *(*int32)(unsafe.Add(b, uint32(v)))
	if U != -1 {
		u = x
		T = U
		v = v + 4
		goto z
	}
	j = x
C:
	if j <= e {
		d = i
		A = e
		goto d
	}
	y = c & 31
	if y == 5 {
		goto D
	}
	z = y
E:
	if 31 < c {
		goto F
	}
	V = c
G:
	if z != y {
		goto H
	}
	W = j
I:
	if 31 < c {
		goto J
	}
	X = j
K:
	d = V
	A = X
d:
	Y = t + 1
	Z = *(*int32)(unsafe.Add(b, uint32(P+Y<<5)))
	if Z != -1 {
		c = Z
		i = d
		s = s + 32
		t = Y
		e = A
		goto x
	}
	aa = r + 1
	ab = *(*int32)(unsafe.Add(b, uint32(aa*384)+uint32(_consts[36])))
	if ab == -1 {
		n = d
		goto b
	}
	if d == 24 {
		O = ab
		q = q + 384
		r = aa
		goto w
	}
	n = d
	goto b
y:
	j = 0
	goto C
A:
	x = u
	goto B
D:
	z = i
	goto E
F:
	V = z
	goto G
H:
	W = e
	goto I
J:
	X = W
	goto K
i:
	g = 0
	l = 1
	goto a
j:
	aj = 0
	g = aj
	l = aj
	goto a
l:
	k = G
	goto m
n:
	ao = f & 31
	goto o
p:
	h = ao
	goto q
r:
	aq = g
	goto s
u:
	aB = int32(*(*int8)(unsafe.Add(b, uint32(l0)+102)))
	if aB <= 0 {
		J = l1
		goto c
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a
	return aC
v:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a
	return aG
}
func Fn2247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < e {
		c = b
		goto a
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if f <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	c = b
a:
	return c
b:
	if d <= 0 {
		c = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	return g
}
func Fn2256(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25388240
	c = *(*int32)(unsafe.Add(b, uint32(l0)+232))
	*(*int32)(unsafe.Add(b, uint32(l0)+232)) = 0
	if c != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		d = 1
		g = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(f))), base.Ui32(d)))
		if g == d {
			h = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn349(m, h)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	e = Fn8959(m, l0)
	b = m.M
	a = m.StepsLeft
	if e != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2273(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, g, h, i int32
	var d, e float64
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	if base.F64_ne(l1, l1) != 0 {
		d = math.Float64frombits(uint64(0x7ff0000000000001))
	} else {
		d = l1
	}
	if base.F64_ne(l2, l2) != 0 {
		e = math.Float64frombits(uint64(0x7ff0000000000001))
	} else {
		e = l2
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn9906(m, g, d, e, h, b+12)
	c = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.G0 = b + 16
	m.StepsLeft = a
	return base.B2i32(i <= 0)
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i int32
	var c int64
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		d = *(*int32)(unsafe.Add(a, uint32(b)+72))
		e = *(*int32)(unsafe.Add(a, uint32(d+56)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+916))
		g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if f == h {
			i = *(*int32)(unsafe.Add(a, uint32(b)+1088))
			c = base.I64_extend_i32_u(base.B2i32(i == 0)) | -515396075520
		} else {
			c = -515396075520
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = c
		return 1
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, g, e, h, n, o, i, j, k, p, d, q int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+704))
	c = l3 - l
	g = c + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if uint32(g) < uint32(e) {
		goto a
	}
	j = f
	k = f
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.StepsLeft = b
	return
c:
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	q = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(e) <= uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	n = *(*int32)(unsafe.Add(a, uint32(h+c<<2)))
	if uint32(n) <= uint32(l2) {
		goto d
	}
	i = 0
e:
	j = i
	k = 1
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(h+g<<2)))
	i = base.B2i32(uint32(l2) < uint32(o))
	goto e
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f int32
	var c, g, e int64
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = *(*int64)(unsafe.Add(b, uint32(d-8)))
	if c&-4294967296 != -485331304448 {
		g = *(*int64)(unsafe.Add(b, uint32(base.I32_wrap_i64(c)+16)))
		e = g
	} else {
		e = c
	}
	m.StepsLeft = a - 1
	f = Fn6031(m, l0, base.I32_wrap_i64(e), d-16)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return f
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, e, f, k, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d&16384 != 0 {
		g = 1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+8))
		e = *(*int32)(unsafe.Add(a, uint32(c)+4))
		f = 31
		m.StepsLeft = b - 1
		k = Fn5878(m, l0, l2, d|16384, j, int32(uint32(e)>>6)&(e<<27>>(uint(f)%32))&f)
		a = m.M
		b = m.StepsLeft
		g = k
	}
	m.StepsLeft = b
	return g
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, e, j, k int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 0 {
		d = l0 + 12
		h = *(*int32)(unsafe.Add(b, uint32(l1)))
		i = *(*int32)(unsafe.Add(b, uint32(h)+48))
		m.StepsLeft = a - 1
		m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, d, 8461967)
		b = m.M
		a = m.StepsLeft
		e = *(*int32)(unsafe.Add(b, uint32(d)))
		j = *(*int32)(unsafe.Add(b, uint32(e)))
		k = *(*int32)(unsafe.Add(b, uint32(j)+12))
		m.StepsLeft = a - 1
		m.T0[k].(func(*base.Module, int32, int32))(m, e, l1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn2452(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g int64
	var c, h, d, i, j, e, l, n, o, f, k int32
	g = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if g&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(g)
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(b, uint32(c)+8))
			if h == 0 {
			} else {
				d = c + 16
				i = h
				j = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					e = *(*int32)(unsafe.Add(b, uint32(d)))
					if e != 0 {
						l = *(*int32)(unsafe.Add(b, uint32(e)))
						n = *(*int32)(unsafe.Add(b, uint32(l)+12))
						m.StepsLeft = a - 1
						m.T0[n].(func(*base.Module, int32, int32))(m, e, l0)
						b = m.M
						a = m.StepsLeft
						o = *(*int32)(unsafe.Add(b, uint32(c)+8))
						f = o
					} else {
						f = i
					}
					k = j + 1
					if uint32(k) < uint32(f) {
						d = d + 4
						i = f
						j = k
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn2474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g, d int32
	var e int64
	c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f + 8
	if uint32(b) <= 15 {
		d = c + b<<3 + 16
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		d = g + b<<3 - 128
	}
	e = *(*int64)(unsafe.Add(a, uint32(d)))
	return base.B2i32(e&-4294967296 != -523986010112) & base.B2i32(base.I32_wrap_i64(e) != 0)
}
func Fn2490(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, a, d, h, g, i, e, b int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	a = f & -4
	switch f & 3 {
	case 0:
		goto b
	default:
	case 3:
		b = 8
		goto a
	}
	g = 40
	i = int32(*(*uint8)(unsafe.Add(c, uint32(a)+32)))
	if i&1 != 0 {
		b = g
		goto a
	}
	e = g
c:
	*(*int64)(unsafe.Add(c, uint32(a+e))) = -523986010112
	b = e
a:
	return a + b
b:
	d = 16
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if h&d == 0 {
		e = d
		goto c
	}
	b = d
	goto a
}
func Fn2537(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f int64
	var c, g, h, d, i, j int32
	e = *(*int64)(unsafe.Add(b, uint32(l1+40)))
	if e&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(e)
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			h = *(*int32)(unsafe.Add(b, uint32(g)+16))
			m.StepsLeft = a - 1
			m.T0[h].(func(*base.Module, int32, int32, int32))(m, c, l0, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	f = *(*int64)(unsafe.Add(b, uint32(l1+48)))
	if f&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(f)
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(d)))
			j = *(*int32)(unsafe.Add(b, uint32(i)+16))
			m.StepsLeft = a - 1
			m.T0[j].(func(*base.Module, int32, int32, int32))(m, d, l0, l1)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn2613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d int64
	var e, b, f, c, g int32
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		f = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		g = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	} else {
	}
	return
}
func Fn2638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, c, p, q, h, r, i, s, t, u, v, w, e int32
	var x, y, z, A, B, f, C, j, g, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == -1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f = *(*int32)(unsafe.Add(a, uint32(B+h<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if C == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
a:
	base.MemoryFill(m, f, int32(0), int32(393))
	g = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	k = base.B2i32(g != 0)
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, o, 133, d, 2)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto g
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(s) < uint32(i) {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(u) < uint32(i) {
		goto j
	}
c:
	m.StepsLeft = b - 1
	e = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		base.MemoryFill(m, e, int32(0), int32(400))
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		y = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(x+y<<2))) = e
		z = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + 1
		g = e
		goto b
	}
d:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(A)
	g = 0
	goto b
h:
	m.StepsLeft = b - 1
	t = Fn2953(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto d
	}
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	w = Fn2953(m, c+140, i-v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn2643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, e, a, f, g int32
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(d)
	m.StepsLeft = b - 1
	f = Fn2743(m, l0, a+4, 285, a+12)
	c = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(g) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return f
	}
}
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, f, h, i int32
	c = l0 - 948
	e = *(*int32)(unsafe.Add(b, uint32(c)+756))
	if e != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+756)) = e - d
		g = *(*int32)(unsafe.Add(b, uint32(c)+752))
		f = (g + d) & 3
		*(*int32)(unsafe.Add(b, uint32(c)+752)) = f
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c+f<<5)+624)))
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a - 1
	i = Fn3324(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, g, e, h, n, o, i, j, k, p, d, q int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	c = l3 - l
	g = c + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < uint32(e) {
		goto a
	}
	j = f
	k = f
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.StepsLeft = b
	return
c:
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	q = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = q
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(e) <= uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h+c<<2)))
	if uint32(n) <= uint32(l2) {
		goto d
	}
	i = 0
e:
	j = i
	k = 1
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(h+g<<2)))
	i = base.B2i32(uint32(l2) < uint32(o))
	goto e
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, d, k, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+20)))
	if j == 1 {
		m.StepsLeft = a - 1
		Fn11114(m, l0, 280, 0, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	c = 0
	m.StepsLeft = a - 1
	d = Fn2653(m, l0, l1, base.I32_wrap_i64(int64(base.Ui64(int64(298368023752999990))>>(uint(base.I64_extend_i32_u(l2<<4+-64)&240)%64)))&1079, c, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		m.StepsLeft = a - 1
		k = Fn2654(m, l0, 1)
		b = m.M
		a = m.StepsLeft
		if k != 0 {
			e = d
		} else {
			e = 0
		}
		f = e
	} else {
		f = 0
	}
	m.StepsLeft = a
	return f
}
func Fn2674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, e, i, j, k, d, l, f int32
	b = l0 - 948
	g = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+752))
		e = 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+(h+e)&3<<5)+624)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
		m.StepsLeft = c
		return e
	}
	m.StepsLeft = c - 1
	j = Fn3324(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+756))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(b)+756)) = k + d
		l = *(*int32)(unsafe.Add(a, uint32(b)+752))
		*(*int32)(unsafe.Add(a, uint32(b)+752)) = (l - d) & 3
		f = d
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn2687(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = 28
	if uint32(a) <= uint32((l0-a)&255) {
		goto b
	}
a:
	return 1
c:
	return base.B2i32(uint32((l0-25)&255) < 3)
b:
	b = l0 - 72
	if base.B2i32(35 <= uint32(b&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(b))%64)))&1 == 0) != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, e, a, f, g int32
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(d)
	m.StepsLeft = b - 1
	f = Fn2739(m, l0, a+4, l2, a+12)
	c = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(g) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return f
	}
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	e = 1
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	m.StepsLeft = b - 1
	f = Fn2739(m, l0, a+4, l1, a+12)
	c = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(g) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return f
	}
}
func Fn2729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	e = 1
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	m.StepsLeft = b - 1
	Fn2771(m, l0, l1, a+4, l2, a+12)
	c = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(f) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return
	}
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, e, a int32
	d = l2
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*uint8)(unsafe.Add(c, uint32(a)+27)) = uint8(d)
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l4
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = 36
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 35
	m.StepsLeft = b - 1
	Fn11122(m, l0, a+28, a+27, l3, a+20, a+16, a+12, 1040)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, e, a, f int32
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l4
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l2
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(d)
	m.StepsLeft = b - 1
	Fn2771(m, l0, l1, a+4, l3, a+12)
	c = m.M
	b = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(f) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return
	}
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, f, h, i int32
	c = l0 - 936
	e = *(*int32)(unsafe.Add(b, uint32(c)+756))
	if e != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+756)) = e - d
		g = *(*int32)(unsafe.Add(b, uint32(c)+752))
		f = (g + d) & 3
		*(*int32)(unsafe.Add(b, uint32(c)+752)) = f
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c+f<<5)+624)))
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a - 1
	i = Fn3341(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn2786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, f, j, g, e int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+756)) = h + d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	*(*int32)(unsafe.Add(b, uint32(l0)+752)) = (i - d) & 3
	m.StepsLeft = a - 1
	f = Fn2780(m, l0, c, l1, d, c)
	b = m.M
	a = m.StepsLeft
	if f == c {
		e = c
	} else {
		m.StepsLeft = a - 1
		j = Fn2784(m, l0)
		b = m.M
		a = m.StepsLeft
		if j == 0 {
			e = c
		} else {
			if f == 32 {
				g = 3
			} else {
				g = 1
			}
			e = g
		}
	}
	m.StepsLeft = a
	return e
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, d, k, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+20)))
	if j == 1 {
		m.StepsLeft = a - 1
		Fn11114(m, l0, 280, 0, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	c = 0
	m.StepsLeft = a - 1
	d = Fn2783(m, l0, l1, base.I32_wrap_i64(int64(base.Ui64(int64(298368023752999990))>>(uint(base.I64_extend_i32_u(l2<<4+-64)&240)%64)))&1079, c, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		m.StepsLeft = a - 1
		k = Fn2784(m, l0)
		b = m.M
		a = m.StepsLeft
		if k != 0 {
			e = d
		} else {
			e = 0
		}
		f = e
	} else {
		f = 0
	}
	m.StepsLeft = a
	return f
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, e, i, j, k, d, l, f int32
	b = l0 - 936
	g = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+752))
		e = 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+(h+e)&3<<5)+624)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
		m.StepsLeft = c
		return e
	}
	m.StepsLeft = c - 1
	j = Fn3341(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+756))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(b)+756)) = k + d
		l = *(*int32)(unsafe.Add(a, uint32(b)+752))
		*(*int32)(unsafe.Add(a, uint32(b)+752)) = (l - d) & 3
		f = d
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, e, a int32
	d = l2
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*uint8)(unsafe.Add(c, uint32(a)+27)) = uint8(d)
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l4
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = 36
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 35
	m.StepsLeft = b - 1
	Fn11122(m, l0, a+28, a+27, l3, a+20, a+16, a+12, 1028)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + 32
	m.StepsLeft = b
	return
}
func Fn2829(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 19 {
	case 0:
		goto b
	default:
	case 11:
		a = 28
		goto a
	case 12:
		goto c
	case 13, 14, 15:
		goto d
	}
	return l0
a:
	return a
d:
	a = 1
	goto a
b:
	return 15
c:
	return 29
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, f, h, i int32
	c = l0 - 948
	e = *(*int32)(unsafe.Add(b, uint32(c)+756))
	if e != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+756)) = e - d
		g = *(*int32)(unsafe.Add(b, uint32(c)+752))
		f = (g + d) & 3
		*(*int32)(unsafe.Add(b, uint32(c)+752)) = f
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c+f<<5)+624)))
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a - 1
	i = Fn3351(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, d, k, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+20)))
	if j == 1 {
		m.StepsLeft = a - 1
		Fn11114(m, l0, 280, 0, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	c = 0
	m.StepsLeft = a - 1
	d = Fn2842(m, l0, l1, base.I32_wrap_i64(int64(base.Ui64(int64(298368023752999990))>>(uint(base.I64_extend_i32_u(l2<<4+-64)&240)%64)))&1079, c, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		m.StepsLeft = a - 1
		k = Fn2843(m, l0, 1)
		b = m.M
		a = m.StepsLeft
		if k != 0 {
			e = d
		} else {
			e = 0
		}
		f = e
	} else {
		f = 0
	}
	m.StepsLeft = a
	return f
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, e, i, j, k, d, l, f int32
	b = l0 - 948
	g = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+752))
		e = 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+(h+e)&3<<5)+624)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
		m.StepsLeft = c
		return e
	}
	m.StepsLeft = c - 1
	j = Fn3351(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+756))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(b)+756)) = k + d
		l = *(*int32)(unsafe.Add(a, uint32(b)+752))
		*(*int32)(unsafe.Add(a, uint32(b)+752)) = (l - d) & 3
		f = d
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, f, d, a int32
	e = l2
	f = m.G0
	d = 32
	a = f - d
	m.G0 = a
	*(*uint8)(unsafe.Add(c, uint32(a)+27)) = uint8(e)
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l4
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = 36
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 35
	m.StepsLeft = b - 1
	Fn2886(m, l0, a+28, a+27, l3, a+20, a+16, a+12)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, g, f, h, i int32
	c = l0 - 936
	e = *(*int32)(unsafe.Add(b, uint32(c)+756))
	if e != 0 {
		d = 1
		*(*int32)(unsafe.Add(b, uint32(c)+756)) = e - d
		g = *(*int32)(unsafe.Add(b, uint32(c)+752))
		f = (g + d) & 3
		*(*int32)(unsafe.Add(b, uint32(c)+752)) = f
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c+f<<5)+624)))
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
		m.StepsLeft = a
		return d
	}
	m.StepsLeft = a - 1
	i = Fn3359(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn2912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, f, j, g, e int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+756)) = h + d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+752))
	*(*int32)(unsafe.Add(b, uint32(l0)+752)) = (i - d) & 3
	m.StepsLeft = a - 1
	f = Fn2906(m, l0, c, l1, d, c)
	b = m.M
	a = m.StepsLeft
	if f == c {
		e = c
	} else {
		m.StepsLeft = a - 1
		j = Fn2910(m, l0)
		b = m.M
		a = m.StepsLeft
		if j == 0 {
			e = c
		} else {
			if f == 32 {
				g = 3
			} else {
				g = 1
			}
			e = g
		}
	}
	m.StepsLeft = a
	return e
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, d, k, e, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+20)))
	if j == 1 {
		m.StepsLeft = a - 1
		Fn11114(m, l0, 280, 0, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	c = 0
	m.StepsLeft = a - 1
	d = Fn2909(m, l0, l1, base.I32_wrap_i64(int64(base.Ui64(int64(298368023752999990))>>(uint(base.I64_extend_i32_u(l2<<4+-64)&240)%64)))&1079, c, c)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		m.StepsLeft = a - 1
		k = Fn2910(m, l0)
		b = m.M
		a = m.StepsLeft
		if k != 0 {
			e = d
		} else {
			e = 0
		}
		f = e
	} else {
		f = 0
	}
	m.StepsLeft = a
	return f
}
func Fn2929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, h, e, i, j, k, d, l, f int32
	b = l0 - 936
	g = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if g != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+752))
		e = 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+(h+e)&3<<5)+624)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
		m.StepsLeft = c
		return e
	}
	m.StepsLeft = c - 1
	j = Fn3359(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+756))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(b)+756)) = k + d
		l = *(*int32)(unsafe.Add(a, uint32(b)+752))
		*(*int32)(unsafe.Add(a, uint32(b)+752)) = (l - d) & 3
		f = d
	} else {
		f = 0
	}
	m.StepsLeft = c
	return f
}
func Fn3001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, y, z, p, q, k, f, r, g, d, s, A, B, C, h, t int32
	var u, l, D, n, v, e, w, E, F, G, i, x, H, I, J, c int32
	var K, L, j int32
	var N int64
	o = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if y == 0 {
		j = o
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if z&1 != 0 {
		j = o
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = k - q
	if base.B2i32(p < q) == base.B2i32(f < k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return j
a:
	if c == 0 {
		j = p
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = N
	j = 1
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(J)
	c = 0
	goto a
e:
	m.StepsLeft = b - 1
	Fn10874(m, e, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn10874(m, d, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = k
	if 16 <= f {
		goto g
	}
	v = f
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = e + 1
	if w < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e == E {
		goto i
	}
	i = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
	if uint32(i) <= uint32(e) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto k
	}
	H = v&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	c = 1
	goto a
g:
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = d + 1
	if s < 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == A {
		goto m
	}
	h = s
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h
	if uint32(h) <= uint32(d) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if t == 0 {
		goto o
	}
	u = 127
	if uint32(u) <= uint32(g) {
		goto p
	}
	l = g
q:
	D = l | 128
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(D)
	n = g - l
	if 15 < n {
		g = n
		goto l
	}
	v = n
	goto h
m:
	m.StepsLeft = b - 1
	B = Fn3002(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		h = C + 1
		goto n
	}
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	l = u
	goto q
i:
	m.StepsLeft = b - 1
	F = Fn3002(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		i = G + 1
		goto j
	}
	c = 0
	goto a
k:
	c = 0
	goto a
}
func Fn3003(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, y, z, A, B, C, D, p, q, k, f, r, g, d, s, E int32
	var F, G, h, t, u, l, H, n, v, e, w, I, J, K, i, x int32
	var L, N, O, c, j int32
	o = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if y == 0 {
		j = o
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if z&1 != 0 {
		j = o
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if A == B {
		goto e
	}
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = k - q
	if base.B2i32(p < q) == base.B2i32(f < k) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return j
c:
	j = 1
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if C == D {
		goto c
	}
	goto f
a:
	if c == 0 {
		j = p
		goto b
	}
	goto c
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+74)) = uint8(O)
	c = 0
	goto a
h:
	m.StepsLeft = b - 1
	Fn10874(m, e, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn10874(m, d, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = k
	if 16 <= f {
		goto j
	}
	v = f
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = e + 1
	if w < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e == I {
		goto l
	}
	i = w
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = i
	if uint32(i) <= uint32(e) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto n
	}
	L = v&15 | 80
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	c = 1
	goto a
j:
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = d + 1
	if s < 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == E {
		goto p
	}
	h = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h
	if uint32(h) <= uint32(d) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if t == 0 {
		goto r
	}
	u = 127
	if uint32(u) <= uint32(g) {
		goto s
	}
	l = g
t:
	H = l | 128
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(H)
	n = g - l
	if 15 < n {
		g = n
		goto o
	}
	v = n
	goto k
p:
	m.StepsLeft = b - 1
	F = Fn3002(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		h = G + 1
		goto q
	}
	c = 0
	goto a
r:
	c = 0
	goto a
s:
	l = u
	goto t
l:
	m.StepsLeft = b - 1
	J = Fn3002(m, r, 1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		i = K + 1
		goto m
	}
	c = 0
	goto a
n:
	c = 0
	goto a
}
func Fn3077(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25396552
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn3078(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25396552
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if d != 0 {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, e, g, h, b int32
	var i, j, k int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if f != 0 {
		goto a
	}
	b = c + 16
b:
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	return
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(g) <= uint32(d) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+88))
	b = h + d*36 + 4
	goto b
}
func Fn3083(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, j, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e&52224 == 0 {
		g = e
		goto a
	}
	return 0
a:
	return base.B2i32(g&8192 == 0)
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+88))
	f = *(*int32)(unsafe.Add(a, uint32(j+c*36)))
	if f&52224 == 0 {
		g = f
		goto a
	}
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(c) < uint32(i) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, h, D, c, E, F, g, l, G, H, I, J, K, n, L, N int32
	var O, P, o, p, Q, R, q, S, T, i, U, j, V, r, s, b int32
	var t, W, X, Y, Z, u, aa, ab, v, ac, ad, ae, af, e, w, ag int32
	var ah, ai, aj, ak, al, x, am, an, y, ao, ap, aq, z, A, B, f int32
	var C int32
	_ = L
	k = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h == k {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if D != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 213
	F = *(*int32)(unsafe.Add(a, uint32(h)+56))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = g + 5
	if l < 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(I-g) <= 4 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	L = 25498664
	N = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if N&1 != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = P + g
	*(*int32)(unsafe.Add(a, uint32(o)+1)) = F
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	p = int32(*(*int8)(unsafe.Add(a, _consts[38])))
	if 0 <= p {
		q = p
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+g)+1)))
	q = R + 2
k:
	S = int32(*(*int8)(unsafe.Add(a, _consts[39])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+184))
	i = S + (T - q)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = i
	U = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(U) < uint32(i) {
		goto l
	}
m:
	j = 1
c:
	if j == 0 {
		C = k
		goto n
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if V == 0 {
		goto o
	}
	r = 12
	s = l0 + r
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = b + r
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X != 0 {
		goto p
	}
	m.StepsLeft = d - 1
	Y = Fn2959(m, t, 1)
	a = m.M
	d = m.StepsLeft
	if Y == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = Z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = 234
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(v) <= uint32(ac) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ad == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	af = Fn2985(m, b, ae)
	a = m.M
	d = m.StepsLeft
	if af != 0 {
		goto e
	}
	f = 0
a:
	C = f
n:
	m.StepsLeft = d
	return C
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+74)) = uint8(H)
	j = 0
	goto c
g:
	m.StepsLeft = d - 1
	J = Fn2959(m, c+12, 5)
	a = m.M
	d = m.StepsLeft
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+20))
		n = K + 5
		goto h
	}
	j = 0
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = O + 1
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = i
	goto m
p:
	u = 1
	goto r
q:
	f = 0
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = e
	w = e + 6
	if w < 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aj-e) <= 5 {
		goto t
	}
	x = w
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = 152
	*(*uint8)(unsafe.Add(a, uint32(am+e))) = uint8(an)
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ao) < uint32(y) {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ap+e)+1)) = ai
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 255
	A = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if uint32(z) <= uint32(A) {
		goto x
	}
	B = A
y:
	*(*uint8)(unsafe.Add(a, uint32(aq+e)+5)) = uint8(B)
	f = 1
	goto a
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+74)) = uint8(ah)
	f = 0
	goto a
t:
	m.StepsLeft = d - 1
	ak = Fn2959(m, t, 6)
	a = m.M
	d = m.StepsLeft
	if ak != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(b)+20))
		x = al + 6
		goto u
	}
	f = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	goto w
x:
	B = z
	goto y
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, e int32
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if f == 1063 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if g&1 == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if h != 1047 {
		goto b
	}
a:
	d = 0
	m.StepsLeft = a - 1
	i = Fn3105(m, l0, l1+16)
	b = m.M
	a = m.StepsLeft
	if i == d {
		e = d
		goto c
	}
b:
	m.StepsLeft = a - 1
	j = Fn3105(m, l0, l1+20)
	b = m.M
	a = m.StepsLeft
	e = j
c:
	m.StepsLeft = a
	return e
}
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn3105(m, l1, l0+16)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn3105(m, l1, l0+20)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn3105(m, l1, l0+24)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 1
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn3133(m, l0, c)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn3133(m, l0, d)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn3133(m, l0, e)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 1
}
func Fn3136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, l, e, n, f, i, j, k int32
	g = l1 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if h != 0 {
		goto a
	}
	k = g
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = k
	m.StepsLeft = a
	return 1
a:
	c = h
	d = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn3133(m, l0, c)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == c {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	f = c
f:
	i = f + 12
	j = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j != 0 {
		c = j
		d = i
		goto c
	}
	k = i
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	f = e
	goto f
}
func Fn3140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, e, d, f, i int32
	_ = h
	g = m.G0
	a = g - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 30
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 25355336
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	m.StepsLeft = c - 1
	h = Fn10906(m, a+16, l1, l2)
	b = m.M
	c = m.StepsLeft
	e = 29
	d = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if uint32(e) <= uint32(d) {
		f = e
	} else {
		f = d
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+f))) = uint8(i)
	m.G0 = a + 32
	m.StepsLeft = c
	return d
}
func Fn3168(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if b != 1099 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
c:
	if b != 1047 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	if d&24 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if e == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3187(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, d, a, e, g, h, i int32
	f = m.G0
	d = 32
	a = f - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e + g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 25396988
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	m.StepsLeft = c - 1
	i = Fn3188(m, a+12, a+8, a+28)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return i
}
func Fn3271(m *base.Module, l0 int32) int32 {
	i := m.M
	var a, v, h, j, b, k, w, x, y, z, A, B, C, l, D, n int32
	var E, F, G, H, I, J, K, L, f, c, o, N, e, g, O, P int32
	var Q, p, R, d, q, S, r, T, U, V, W, X, s, Y, t, Z int32
	var aa, ab, u int32
	if 65536 <= uint32(l0) {
		goto f
	}
	if uint32(l0) <= 127 {
		goto g
	}
	t = 6
	Z = int32(*(*uint8)(unsafe.Add(i, uint32(int32(uint32(l0)>>(uint(t)%32)))+uint32(_consts[40]))))
	aa = int32(*(*uint8)(unsafe.Add(i, uint32(l0&63|Z<<(uint(t)%32))+uint32(_consts[41]))))
	ab = int32(*(*uint8)(unsafe.Add(i, uint32(aa*t)+uint32(_consts[42]))))
	u = int32(uint32(ab&2) >> 1)
c:
	return u & 1
f:
	if base.B2i32(uint32(l0-69891) < 36)|base.B2i32(uint32(l0-69840) < 25)|(base.B2i32(l0 == 69749)|base.B2i32(uint32(l0-69763) < 45))|(base.B2i32(uint32(l0-69745) < 2)|base.B2i32(uint32(l0-69635) < 53)|(base.B2i32(uint32(l0-69600) < 23)|base.B2i32(uint32(l0-69552) < 21)))|(base.B2i32(uint32(l0-69488) < 18)|base.B2i32(uint32(l0-69424) < 22)|(base.B2i32(l0 == 69415)|base.B2i32(uint32(l0-69376) < 29))|base.B2i32(uint32(l0-69314) < 6)) != 0 {
		goto a
	}
	a = l0 & -2
	v = 28
	if base.B2i32(a == 69296)|base.B2i32(uint32(l0-69248) < 42)|(base.B2i32(uint32(l0-68975) < 23)|base.B2i32(uint32(l0-68938) < uint32(v)))|(base.B2i32(uint32(l0-68864) < 36)|base.B2i32(uint32(l0&-65-68736) < 51)|(base.B2i32(uint32(l0-68608) < 73)|base.B2i32(uint32(l0-68480) < 18)))|(base.B2i32(uint32(l0-68448) < 19)|base.B2i32(uint32(l0-68416) < 22)|(base.B2i32(uint32(l0-68352) < 54)|base.B2i32(uint32(l0-68297) < uint32(v)))) != 0 {
		goto a
	}
	h = l0 & -8
	j = 29
	if base.B2i32(h == 68288)|base.B2i32(uint32(l0-68224) < uint32(j))|(base.B2i32(uint32(l0-68192) < uint32(j))|base.B2i32(uint32(l0-68121) < uint32(j)))|base.B2i32(uint32(l0-68117) < 3) != 0 {
		goto a
	}
	b = l0 & -4
	k = 26
	w = 22
	x = 19
	y = 23
	z = 2
	A = 6
	B = 52
	C = 7
	l = 15
	D = 11
	n = 36
	E = 30
	if base.B2i32(b == 68112)|base.B2i32(l0 == 68096)|(base.B2i32(a == 68030)|base.B2i32(uint32(l0-67968) < 56))|(base.B2i32(uint32(l0-67904) < uint32(k))|base.B2i32(uint32(l0-67872) < uint32(k))|(base.B2i32(a == 67828)|base.B2i32(uint32(l0-67840) < uint32(w))))|(base.B2i32(uint32(l0-67808) < uint32(x))|base.B2i32(uint32(l0-67712) < 31)|(base.B2i32(uint32(l0-67680) < uint32(y))|base.B2i32(uint32(l0-67647) < uint32(y)))|(base.B2i32(l0 == 67644)|base.B2i32(uint32(l0-67639) < uint32(z))|(base.B2i32(l0 == 67592)|base.B2i32(uint32(l0-67594) < 44))))|(base.B2i32(uint32(l0-67584) < uint32(A))|base.B2i32(uint32(l0-67506) < 9)|(base.B2i32(uint32(l0-67463) < 42)|base.B2i32(uint32(l0-67456) < uint32(A)))|(base.B2i32(h == 67424)|base.B2i32(uint32(l0-67392) < uint32(w))|(base.B2i32(uint32(l0-67072) < 311)|base.B2i32(uint32(l0-67008) < uint32(B))))|(base.B2i32(uint32(l0-67003) < uint32(z))|base.B2i32(uint32(l0-66995) < uint32(C))|(base.B2i32(uint32(l0-66979) < uint32(l))|base.B2i32(uint32(l0-66967) < uint32(D)))|(base.B2i32(a == 66964)|base.B2i32(uint32(l0-66956) < uint32(C))|(base.B2i32(uint32(l0-66940) < uint32(l))|base.B2i32(uint32(l0-66928) < uint32(D))))))|(base.B2i32(uint32(l0-66864) < uint32(B))|base.B2i32(uint32(l0-66816) < 40)|(base.B2i32(uint32(l0-66776) < uint32(n))|base.B2i32(uint32(l0-66736) < uint32(n)))|(base.B2i32(uint32(l0-66560) < 158)|base.B2i32(uint32(l0-66513) < 5)|(base.B2i32(h == 66504)|base.B2i32(uint32(l0-66464) < uint32(n))))|(base.B2i32(uint32(l0-66432) < uint32(E))|base.B2i32(uint32(l0-66384) < 38)|(base.B2i32(l0&-32 == 66304)|base.B2i32(uint32(l0-66349) < uint32(E)))|(base.B2i32(uint32(l0-66208) < 49)|base.B2i32(uint32(l0-66176) < 29)|(base.B2i32(uint32(l0-65856) < 53)|base.B2i32(uint32(l0-65664) < 123))))|(base.B2i32(uint32(l0-65616) < 14)|base.B2i32(uint32(l0-65599) < uint32(l))|(base.B2i32(a == 65596)|base.B2i32(uint32(l0-65576) < uint32(x)))|(base.B2i32(uint32(l0-65536) < 12)|base.B2i32(uint32(l0-65549) < uint32(k))))) != 0 {
		goto a
	}
	switch l0 - 69956 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(uint32(l0-70081) < 4)|base.B2i32(uint32(l0-70019) < 48)|(base.B2i32(l0 == 70006)|base.B2i32(uint32(l0-69968) < 35)) != 0 {
		goto a
	}
	switch l0 - 70106 {
	case 0, 2:
		goto b
	default:
	}
	F = 7
	G = 2
	if base.B2i32(a == 70450)|base.B2i32(uint32(l0-70453) < 5)|(base.B2i32(uint32(l0-70442) < uint32(F))|base.B2i32(uint32(l0-70419) < 22))|(base.B2i32(uint32(l0-70415) < uint32(G))|base.B2i32(uint32(l0-70405) < 8)|(base.B2i32(uint32(l0-70320) < 47)|base.B2i32(uint32(l0-70303) < 10)))|(base.B2i32(uint32(l0-70287) < 15)|base.B2i32(uint32(l0-70282) < 4)|(base.B2i32(l0 == 70280)|base.B2i32(uint32(l0-70272) < uint32(F)))|(base.B2i32(uint32(l0-70207) < uint32(G))|base.B2i32(uint32(l0-70144) < 18)|base.B2i32(uint32(l0-70163) < 25))) != 0 {
		goto a
	}
	H = l0 - 70461
	if base.B2i32(H == 0)|base.B2i32(H == 19) != 0 {
		goto b
	}
	if base.B2i32(uint32(l0-70493) < 5)|base.B2i32(uint32(l0-70528) < 10) != 0 {
		goto a
	}
	switch l0 - 70539 {
	case 0, 3:
		goto b
	default:
	}
	if uint32(l0-70544) < 38 {
		goto a
	}
	I = l0 - 70583
	J = 0
	K = 8
	L = 48
	if base.B2i32(base.B2i32(28 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&335544321 == J) == J)|base.B2i32(uint32(l0-71960) < 24)|(base.B2i32(uint32(l0-71957) < 2)|base.B2i32(uint32(l0-71948) < uint32(K)))|(base.B2i32(l0 == 71945)|base.B2i32(uint32(l0-71935) < uint32(K))|(base.B2i32(uint32(l0-71840) < 64)|base.B2i32(uint32(l0-71680) < 44)))|(base.B2i32(uint32(l0-71488) < 7)|base.B2i32(uint32(l0-71424) < 27)|(base.B2i32(l0 == 71352)|base.B2i32(uint32(l0-71296) < 43))|(base.B2i32(l0 == 71236)|base.B2i32(uint32(l0-71168) < uint32(L))|(base.B2i32(b == 71128)|base.B2i32(uint32(l0-71040) < 47))))|(base.B2i32(l0 == 70855)|base.B2i32(a == 70852)|(base.B2i32(uint32(l0-70784) < uint32(L))|base.B2i32(uint32(l0-70751) < 3))|(base.B2i32(uint32(l0-70656) < 53)|base.B2i32(uint32(l0-70727) < 4))) != 0 {
		goto a
	}
	switch l0 - 71999 {
	case 0, 2:
		goto b
	default:
	}
	if base.B2i32(h == 72096)|base.B2i32(uint32(l0-72106) < 39) != 0 {
		goto a
	}
	switch l0 - 72161 {
	case 0, 2:
		goto b
	case 1:
		goto d
	default:
	}
	if l0 != 72192 {
		goto d
	}
a:
	s = 1
e:
	u = s
	goto c
b:
	s = 1
	goto e
d:
	f = 2
	c = 7
	o = 5
	N = 3
	e = 31
	g = 30
	O = 28
	P = 44
	Q = 45
	p = 6
	R = 8
	d = 25
	q = 4
	S = 9
	r = 13
	T = 32
	U = 19
	if base.B2i32(l0 == 72250)|base.B2i32(uint32(l0-72203) < 40)|(base.B2i32(l0 == 72272)|base.B2i32(uint32(l0-126497) < uint32(f)))|(base.B2i32(b == 126464)|base.B2i32(uint32(l0-126469) < 27)|(base.B2i32(l0 == 125259)|base.B2i32(uint32(l0-125184) < 68)))|(base.B2i32(uint32(l0-124928) < 197)|base.B2i32(uint32(l0-124912) < 15)|(base.B2i32(b == 124904)|base.B2i32(uint32(l0-124909) < uint32(f)))|(base.B2i32(a == 124670)|base.B2i32(uint32(l0-124896) < uint32(c))|(base.B2i32(uint32(l0-124656) < uint32(o))|base.B2i32(uint32(l0-124647) < uint32(c)))))|(base.B2i32(a == 124644)|base.B2i32(uint32(l0-124640) < uint32(N))|(base.B2i32(l0 == 124400)|base.B2i32(uint32(l0-124608) < uint32(e)))|(base.B2i32(uint32(l0-124368) < uint32(g))|base.B2i32(uint32(l0-124112) < uint32(O))|(base.B2i32(uint32(l0-123584) < uint32(P))|base.B2i32(uint32(l0-123536) < uint32(g))))|(base.B2i32(l0 == 123214)|base.B2i32(uint32(l0-123191) < uint32(c))|(base.B2i32(uint32(l0-123136) < uint32(Q))|base.B2i32(uint32(l0-122928) < 62))|(base.B2i32(uint32(l0-122661) < uint32(p))|base.B2i32(uint32(l0-122624) < uint32(e))|(base.B2i32(uint32(l0-120772) < uint32(R))|base.B2i32(uint32(l0-120746) < uint32(d))))))|(base.B2i32(uint32(l0-120714) < uint32(e))|base.B2i32(uint32(l0-120688) < uint32(d))|(base.B2i32(uint32(l0-120656) < uint32(e))|base.B2i32(uint32(l0-120630) < uint32(d)))|(base.B2i32(uint32(l0-120598) < uint32(e))|base.B2i32(uint32(l0-120572) < uint32(d))|(base.B2i32(uint32(l0-120540) < uint32(e))|base.B2i32(uint32(l0-120514) < uint32(d))))|(base.B2i32(uint32(l0-120488) < uint32(d))|base.B2i32(uint32(l0-120146) < 340)|(base.B2i32(l0 == 120134)|base.B2i32(uint32(l0-120138) < uint32(c)))|(base.B2i32(uint32(l0-120128) < uint32(o))|base.B2i32(uint32(l0-120123) < uint32(q))|(base.B2i32(uint32(l0-120094) < uint32(O))|base.B2i32(uint32(l0-120086) < uint32(c)))))|(base.B2i32(uint32(l0-120077) < uint32(R))|base.B2i32(uint32(l0-120071) < uint32(q))|(base.B2i32(uint32(l0-120005) < 65)|base.B2i32(uint32(l0-119997) < uint32(c)))|(base.B2i32(l0 == 119995)|base.B2i32(uint32(l0-119982) < 12)|(base.B2i32(uint32(l0-119977) < uint32(q))|base.B2i32(uint32(l0-119973) < uint32(f))))|(base.B2i32(l0 == 119970)|base.B2i32(a == 119966)|(base.B2i32(uint32(l0-119894) < 71)|base.B2i32(uint32(l0-119808) < 85))|(base.B2i32(uint32(l0-113808) < 10)|base.B2i32(uint32(l0-113792) < uint32(S))|(base.B2i32(uint32(l0-113776) < uint32(r))|base.B2i32(uint32(l0-113664) < 107))))))|(base.B2i32(b == 110948)|base.B2i32(uint32(l0-110960) < 396)|(base.B2i32(l0 == 110933)|base.B2i32(uint32(l0-110928) < uint32(N)))|(base.B2i32(l0 == 110898)|base.B2i32(uint32(l0-110592) < 291)|(base.B2i32(uint32(l0-110589) < uint32(f))|base.B2i32(uint32(l0-110581) < uint32(c))))|(base.B2i32(b == 110576)|base.B2i32(uint32(l0-101760) < 115)|(base.B2i32(uint32(l0-101631) < uint32(T))|base.B2i32(uint32(l0-94208) < 7382))|(base.B2i32(l0 == 94179)|base.B2i32(uint32(l0-94194) < uint32(o))|(base.B2i32(a == 94176)|base.B2i32(uint32(l0-94099) < uint32(r)))))|(base.B2i32(l0 == 94032)|base.B2i32(uint32(l0-93952) < 75)|(base.B2i32(uint32(l0-93883) < uint32(d))|base.B2i32(uint32(l0-93856) < uint32(d)))|(base.B2i32(l0&-64 == 93760)|base.B2i32(uint32(l0-93504) < uint32(Q))|(base.B2i32(uint32(l0-93053) < uint32(U))|base.B2i32(uint32(l0-93027) < 21)))|(base.B2i32(b == 92992)|base.B2i32(uint32(l0-92928) < 48)|(base.B2i32(uint32(l0-92880) < uint32(g))|base.B2i32(uint32(l0-92784) < 79))|(base.B2i32(uint32(l0-92736) < uint32(e))|base.B2i32(uint32(l0-92160) < 569)|(base.B2i32(uint32(l0-90368) < uint32(g))|base.B2i32(uint32(l0-82944) < 583)))))|(base.B2i32(uint32(l0-78944) < 3995)|base.B2i32(uint32(l0-78913) < uint32(p))|(base.B2i32(uint32(l0-77824) < 1072)|base.B2i32(uint32(l0-77712) < 97))|(base.B2i32(uint32(l0-74880) < 196)|base.B2i32(uint32(l0-74752) < 111)|(base.B2i32(l0 == 73648)|base.B2i32(uint32(l0-73728) < 922)))|(base.B2i32(uint32(l0-73490) < 34)|base.B2i32(uint32(l0-73476) < uint32(r))|(base.B2i32(l0 == 73474)|base.B2i32(uint32(l0-73440) < uint32(U)))|(base.B2i32(l0 == 73112)|base.B2i32(uint32(l0-73136) < uint32(P))|(base.B2i32(uint32(l0-73066) < uint32(T))|base.B2i32(uint32(l0-73063) < uint32(f)))))|(base.B2i32(l0 == 73030)|base.B2i32(uint32(l0-73056) < uint32(p))|(base.B2i32(a == 72968)|base.B2i32(uint32(l0-72971) < 38))|(base.B2i32(uint32(l0-72960) < uint32(c))|base.B2i32(uint32(l0-72818) < uint32(g))|(base.B2i32(l0 == 72768)|base.B2i32(uint32(l0-72714) < 37)))|(base.B2i32(uint32(l0-72704) < uint32(S))|base.B2i32(uint32(l0-72640) < 33)|(base.B2i32(l0 == 72349)|base.B2i32(uint32(l0-72368) < 73))|base.B2i32(uint32(l0-72284) < 46))))) != 0 {
		goto a
	}
	switch l0 - 126500 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(b == 126516)|base.B2i32(uint32(l0-126505) < 10) != 0 {
		goto a
	}
	V = l0 - 126521
	if base.B2i32(uint32(V) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(V))%64)))&1) != 0 {
		goto b
	}
	W = 17
	X = 4
	if base.B2i32(uint32(l0-196608) < 4939)|base.B2i32(uint32(l0-194560) < 542)|(base.B2i32(uint32(l0-191472) < 622)|base.B2i32(uint32(l0-183984) < 7473))|(base.B2i32(uint32(l0-178208) < 5774)|base.B2i32(uint32(l0-173824) < 4382)|(base.B2i32(uint32(l0-131072) < 42720)|base.B2i32(uint32(l0-126635) < uint32(W))))|(base.B2i32(uint32(l0-126629) < 5)|base.B2i32(uint32(l0-126625) < 3)|(base.B2i32(uint32(l0-126603) < uint32(W))|base.B2i32(uint32(l0-126592) < 10))|(base.B2i32(l0 == 126590)|base.B2i32(uint32(l0-126585) < uint32(X))|(base.B2i32(b == 126580)|base.B2i32(uint32(l0-126572) < 7))))|(base.B2i32(l0 == 126564)|base.B2i32(uint32(l0-126567) < uint32(X))) != 0 {
		goto a
	}
	if uint32(l0-126561) < 2 {
		goto b
	}
	s = base.B2i32(uint32(l0-201552) < 8490)
	goto e
g:
	Y = int32(*(*uint8)(unsafe.Add(i, uint32(l0)+uint32(_consts[43]))))
	u = Y
	goto c
}
func Fn3276(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, a int32
	if uint32(l0) <= 127 {
		d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[44]))))
		a = d
	} else {
		if l0 == 160 {
			a = 1
		} else {
			if 65535 < uint32(l0) {
				a = 0
			} else {
				c = 6
				e = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l0)>>(uint(c)%32)))+uint32(_consts[40]))))
				f = int32(*(*uint8)(unsafe.Add(b, uint32(l0&63|e<<(uint(c)%32))+uint32(_consts[41]))))
				a = base.B2i32(f == 1)
			}
		}
	}
	return a & 1
}
func Fn3277(m *base.Module, l0 int32) int32 {
	t := m.M
	var a, u, h, i, b, j, v, w, x, y, z, A, B, k, C, l int32
	var D, E, F, G, H, I, J, K, f, c, n, L, e, g, N, O int32
	var P, o, Q, d, p, R, q, S, T, U, V, W, r, s, X, Y int32
	var Z int32
	if !(65536 <= uint32(l0)) {
		s = 6
		X = int32(*(*uint8)(unsafe.Add(t, uint32(int32(uint32(l0)>>(uint(s)%32)))+uint32(_consts[40]))))
		Y = int32(*(*uint8)(unsafe.Add(t, uint32(l0&63|X<<(uint(s)%32))+uint32(_consts[41]))))
		Z = int32(*(*uint8)(unsafe.Add(t, uint32(Y*s)+uint32(_consts[42]))))
		return int32(uint32(Z&2) >> 1)
	}
	if base.B2i32(uint32(l0-69891) < 36)|base.B2i32(uint32(l0-69840) < 25)|(base.B2i32(l0 == 69749)|base.B2i32(uint32(l0-69763) < 45))|(base.B2i32(uint32(l0-69745) < 2)|base.B2i32(uint32(l0-69635) < 53)|(base.B2i32(uint32(l0-69600) < 23)|base.B2i32(uint32(l0-69552) < 21)))|(base.B2i32(uint32(l0-69488) < 18)|base.B2i32(uint32(l0-69424) < 22)|(base.B2i32(l0 == 69415)|base.B2i32(uint32(l0-69376) < 29))|base.B2i32(uint32(l0-69314) < 6)) != 0 {
		goto a
	}
	a = l0 & -2
	u = 28
	if base.B2i32(a == 69296)|base.B2i32(uint32(l0-69248) < 42)|(base.B2i32(uint32(l0-68975) < 23)|base.B2i32(uint32(l0-68938) < uint32(u)))|(base.B2i32(uint32(l0-68864) < 36)|base.B2i32(uint32(l0&-65-68736) < 51)|(base.B2i32(uint32(l0-68608) < 73)|base.B2i32(uint32(l0-68480) < 18)))|(base.B2i32(uint32(l0-68448) < 19)|base.B2i32(uint32(l0-68416) < 22)|(base.B2i32(uint32(l0-68352) < 54)|base.B2i32(uint32(l0-68297) < uint32(u)))) != 0 {
		goto a
	}
	h = l0 & -8
	i = 29
	if base.B2i32(h == 68288)|base.B2i32(uint32(l0-68224) < uint32(i))|(base.B2i32(uint32(l0-68192) < uint32(i))|base.B2i32(uint32(l0-68121) < uint32(i)))|base.B2i32(uint32(l0-68117) < 3) != 0 {
		goto a
	}
	b = l0 & -4
	j = 26
	v = 22
	w = 19
	x = 23
	y = 2
	z = 6
	A = 52
	B = 7
	k = 15
	C = 11
	l = 36
	D = 30
	if base.B2i32(b == 68112)|base.B2i32(l0 == 68096)|(base.B2i32(a == 68030)|base.B2i32(uint32(l0-67968) < 56))|(base.B2i32(uint32(l0-67904) < uint32(j))|base.B2i32(uint32(l0-67872) < uint32(j))|(base.B2i32(a == 67828)|base.B2i32(uint32(l0-67840) < uint32(v))))|(base.B2i32(uint32(l0-67808) < uint32(w))|base.B2i32(uint32(l0-67712) < 31)|(base.B2i32(uint32(l0-67680) < uint32(x))|base.B2i32(uint32(l0-67647) < uint32(x)))|(base.B2i32(l0 == 67644)|base.B2i32(uint32(l0-67639) < uint32(y))|(base.B2i32(l0 == 67592)|base.B2i32(uint32(l0-67594) < 44))))|(base.B2i32(uint32(l0-67584) < uint32(z))|base.B2i32(uint32(l0-67506) < 9)|(base.B2i32(uint32(l0-67463) < 42)|base.B2i32(uint32(l0-67456) < uint32(z)))|(base.B2i32(h == 67424)|base.B2i32(uint32(l0-67392) < uint32(v))|(base.B2i32(uint32(l0-67072) < 311)|base.B2i32(uint32(l0-67008) < uint32(A))))|(base.B2i32(uint32(l0-67003) < uint32(y))|base.B2i32(uint32(l0-66995) < uint32(B))|(base.B2i32(uint32(l0-66979) < uint32(k))|base.B2i32(uint32(l0-66967) < uint32(C)))|(base.B2i32(a == 66964)|base.B2i32(uint32(l0-66956) < uint32(B))|(base.B2i32(uint32(l0-66940) < uint32(k))|base.B2i32(uint32(l0-66928) < uint32(C))))))|(base.B2i32(uint32(l0-66864) < uint32(A))|base.B2i32(uint32(l0-66816) < 40)|(base.B2i32(uint32(l0-66776) < uint32(l))|base.B2i32(uint32(l0-66736) < uint32(l)))|(base.B2i32(uint32(l0-66560) < 158)|base.B2i32(uint32(l0-66513) < 5)|(base.B2i32(h == 66504)|base.B2i32(uint32(l0-66464) < uint32(l))))|(base.B2i32(uint32(l0-66432) < uint32(D))|base.B2i32(uint32(l0-66384) < 38)|(base.B2i32(l0&-32 == 66304)|base.B2i32(uint32(l0-66349) < uint32(D)))|(base.B2i32(uint32(l0-66208) < 49)|base.B2i32(uint32(l0-66176) < 29)|(base.B2i32(uint32(l0-65856) < 53)|base.B2i32(uint32(l0-65664) < 123))))|(base.B2i32(uint32(l0-65616) < 14)|base.B2i32(uint32(l0-65599) < uint32(k))|(base.B2i32(a == 65596)|base.B2i32(uint32(l0-65576) < uint32(w)))|(base.B2i32(uint32(l0-65536) < 12)|base.B2i32(uint32(l0-65549) < uint32(j))))) != 0 {
		goto a
	}
	switch l0 - 69956 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(uint32(l0-70081) < 4)|base.B2i32(uint32(l0-70019) < 48)|(base.B2i32(l0 == 70006)|base.B2i32(uint32(l0-69968) < 35)) != 0 {
		goto a
	}
	switch l0 - 70106 {
	case 0, 2:
		goto b
	default:
	}
	E = 7
	F = 2
	if base.B2i32(a == 70450)|base.B2i32(uint32(l0-70453) < 5)|(base.B2i32(uint32(l0-70442) < uint32(E))|base.B2i32(uint32(l0-70419) < 22))|(base.B2i32(uint32(l0-70415) < uint32(F))|base.B2i32(uint32(l0-70405) < 8)|(base.B2i32(uint32(l0-70320) < 47)|base.B2i32(uint32(l0-70303) < 10)))|(base.B2i32(uint32(l0-70287) < 15)|base.B2i32(uint32(l0-70282) < 4)|(base.B2i32(l0 == 70280)|base.B2i32(uint32(l0-70272) < uint32(E)))|(base.B2i32(uint32(l0-70207) < uint32(F))|base.B2i32(uint32(l0-70144) < 18)|base.B2i32(uint32(l0-70163) < 25))) != 0 {
		goto a
	}
	G = l0 - 70461
	if base.B2i32(G == 0)|base.B2i32(G == 19) != 0 {
		goto b
	}
	if base.B2i32(uint32(l0-70493) < 5)|base.B2i32(uint32(l0-70528) < 10) != 0 {
		goto a
	}
	switch l0 - 70539 {
	case 0, 3:
		goto b
	default:
	}
	if uint32(l0-70544) < 38 {
		goto a
	}
	H = l0 - 70583
	I = 0
	J = 8
	K = 48
	if base.B2i32(base.B2i32(28 < uint32(H))|base.B2i32(int32(1)<<(uint(H)%32)&335544321 == I) == I)|base.B2i32(uint32(l0-71960) < 24)|(base.B2i32(uint32(l0-71957) < 2)|base.B2i32(uint32(l0-71948) < uint32(J)))|(base.B2i32(l0 == 71945)|base.B2i32(uint32(l0-71935) < uint32(J))|(base.B2i32(uint32(l0-71840) < 64)|base.B2i32(uint32(l0-71680) < 44)))|(base.B2i32(uint32(l0-71488) < 7)|base.B2i32(uint32(l0-71424) < 27)|(base.B2i32(l0 == 71352)|base.B2i32(uint32(l0-71296) < 43))|(base.B2i32(l0 == 71236)|base.B2i32(uint32(l0-71168) < uint32(K))|(base.B2i32(b == 71128)|base.B2i32(uint32(l0-71040) < 47))))|(base.B2i32(l0 == 70855)|base.B2i32(a == 70852)|(base.B2i32(uint32(l0-70784) < uint32(K))|base.B2i32(uint32(l0-70751) < 3))|(base.B2i32(uint32(l0-70656) < 53)|base.B2i32(uint32(l0-70727) < 4))) != 0 {
		goto a
	}
	switch l0 - 71999 {
	case 0, 2:
		goto b
	default:
	}
	if base.B2i32(h == 72096)|base.B2i32(uint32(l0-72106) < 39) != 0 {
		goto a
	}
	switch l0 - 72161 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if l0 != 72192 {
		goto c
	}
a:
	r = 1
d:
	return r
b:
	r = 1
	goto d
c:
	f = 2
	c = 7
	n = 5
	L = 3
	e = 31
	g = 30
	N = 28
	O = 44
	P = 45
	o = 6
	Q = 8
	d = 25
	p = 4
	R = 9
	q = 13
	S = 32
	T = 19
	if base.B2i32(l0 == 72250)|base.B2i32(uint32(l0-72203) < 40)|(base.B2i32(l0 == 72272)|base.B2i32(uint32(l0-126497) < uint32(f)))|(base.B2i32(b == 126464)|base.B2i32(uint32(l0-126469) < 27)|(base.B2i32(l0 == 125259)|base.B2i32(uint32(l0-125184) < 68)))|(base.B2i32(uint32(l0-124928) < 197)|base.B2i32(uint32(l0-124912) < 15)|(base.B2i32(b == 124904)|base.B2i32(uint32(l0-124909) < uint32(f)))|(base.B2i32(a == 124670)|base.B2i32(uint32(l0-124896) < uint32(c))|(base.B2i32(uint32(l0-124656) < uint32(n))|base.B2i32(uint32(l0-124647) < uint32(c)))))|(base.B2i32(a == 124644)|base.B2i32(uint32(l0-124640) < uint32(L))|(base.B2i32(l0 == 124400)|base.B2i32(uint32(l0-124608) < uint32(e)))|(base.B2i32(uint32(l0-124368) < uint32(g))|base.B2i32(uint32(l0-124112) < uint32(N))|(base.B2i32(uint32(l0-123584) < uint32(O))|base.B2i32(uint32(l0-123536) < uint32(g))))|(base.B2i32(l0 == 123214)|base.B2i32(uint32(l0-123191) < uint32(c))|(base.B2i32(uint32(l0-123136) < uint32(P))|base.B2i32(uint32(l0-122928) < 62))|(base.B2i32(uint32(l0-122661) < uint32(o))|base.B2i32(uint32(l0-122624) < uint32(e))|(base.B2i32(uint32(l0-120772) < uint32(Q))|base.B2i32(uint32(l0-120746) < uint32(d))))))|(base.B2i32(uint32(l0-120714) < uint32(e))|base.B2i32(uint32(l0-120688) < uint32(d))|(base.B2i32(uint32(l0-120656) < uint32(e))|base.B2i32(uint32(l0-120630) < uint32(d)))|(base.B2i32(uint32(l0-120598) < uint32(e))|base.B2i32(uint32(l0-120572) < uint32(d))|(base.B2i32(uint32(l0-120540) < uint32(e))|base.B2i32(uint32(l0-120514) < uint32(d))))|(base.B2i32(uint32(l0-120488) < uint32(d))|base.B2i32(uint32(l0-120146) < 340)|(base.B2i32(l0 == 120134)|base.B2i32(uint32(l0-120138) < uint32(c)))|(base.B2i32(uint32(l0-120128) < uint32(n))|base.B2i32(uint32(l0-120123) < uint32(p))|(base.B2i32(uint32(l0-120094) < uint32(N))|base.B2i32(uint32(l0-120086) < uint32(c)))))|(base.B2i32(uint32(l0-120077) < uint32(Q))|base.B2i32(uint32(l0-120071) < uint32(p))|(base.B2i32(uint32(l0-120005) < 65)|base.B2i32(uint32(l0-119997) < uint32(c)))|(base.B2i32(l0 == 119995)|base.B2i32(uint32(l0-119982) < 12)|(base.B2i32(uint32(l0-119977) < uint32(p))|base.B2i32(uint32(l0-119973) < uint32(f))))|(base.B2i32(l0 == 119970)|base.B2i32(a == 119966)|(base.B2i32(uint32(l0-119894) < 71)|base.B2i32(uint32(l0-119808) < 85))|(base.B2i32(uint32(l0-113808) < 10)|base.B2i32(uint32(l0-113792) < uint32(R))|(base.B2i32(uint32(l0-113776) < uint32(q))|base.B2i32(uint32(l0-113664) < 107))))))|(base.B2i32(b == 110948)|base.B2i32(uint32(l0-110960) < 396)|(base.B2i32(l0 == 110933)|base.B2i32(uint32(l0-110928) < uint32(L)))|(base.B2i32(l0 == 110898)|base.B2i32(uint32(l0-110592) < 291)|(base.B2i32(uint32(l0-110589) < uint32(f))|base.B2i32(uint32(l0-110581) < uint32(c))))|(base.B2i32(b == 110576)|base.B2i32(uint32(l0-101760) < 115)|(base.B2i32(uint32(l0-101631) < uint32(S))|base.B2i32(uint32(l0-94208) < 7382))|(base.B2i32(l0 == 94179)|base.B2i32(uint32(l0-94194) < uint32(n))|(base.B2i32(a == 94176)|base.B2i32(uint32(l0-94099) < uint32(q)))))|(base.B2i32(l0 == 94032)|base.B2i32(uint32(l0-93952) < 75)|(base.B2i32(uint32(l0-93883) < uint32(d))|base.B2i32(uint32(l0-93856) < uint32(d)))|(base.B2i32(l0&-64 == 93760)|base.B2i32(uint32(l0-93504) < uint32(P))|(base.B2i32(uint32(l0-93053) < uint32(T))|base.B2i32(uint32(l0-93027) < 21)))|(base.B2i32(b == 92992)|base.B2i32(uint32(l0-92928) < 48)|(base.B2i32(uint32(l0-92880) < uint32(g))|base.B2i32(uint32(l0-92784) < 79))|(base.B2i32(uint32(l0-92736) < uint32(e))|base.B2i32(uint32(l0-92160) < 569)|(base.B2i32(uint32(l0-90368) < uint32(g))|base.B2i32(uint32(l0-82944) < 583)))))|(base.B2i32(uint32(l0-78944) < 3995)|base.B2i32(uint32(l0-78913) < uint32(o))|(base.B2i32(uint32(l0-77824) < 1072)|base.B2i32(uint32(l0-77712) < 97))|(base.B2i32(uint32(l0-74880) < 196)|base.B2i32(uint32(l0-74752) < 111)|(base.B2i32(l0 == 73648)|base.B2i32(uint32(l0-73728) < 922)))|(base.B2i32(uint32(l0-73490) < 34)|base.B2i32(uint32(l0-73476) < uint32(q))|(base.B2i32(l0 == 73474)|base.B2i32(uint32(l0-73440) < uint32(T)))|(base.B2i32(l0 == 73112)|base.B2i32(uint32(l0-73136) < uint32(O))|(base.B2i32(uint32(l0-73066) < uint32(S))|base.B2i32(uint32(l0-73063) < uint32(f)))))|(base.B2i32(l0 == 73030)|base.B2i32(uint32(l0-73056) < uint32(o))|(base.B2i32(a == 72968)|base.B2i32(uint32(l0-72971) < 38))|(base.B2i32(uint32(l0-72960) < uint32(c))|base.B2i32(uint32(l0-72818) < uint32(g))|(base.B2i32(l0 == 72768)|base.B2i32(uint32(l0-72714) < 37)))|(base.B2i32(uint32(l0-72704) < uint32(R))|base.B2i32(uint32(l0-72640) < 33)|(base.B2i32(l0 == 72349)|base.B2i32(uint32(l0-72368) < 73))|base.B2i32(uint32(l0-72284) < 46))))) != 0 {
		goto a
	}
	switch l0 - 126500 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(b == 126516)|base.B2i32(uint32(l0-126505) < 10) != 0 {
		goto a
	}
	U = l0 - 126521
	if base.B2i32(uint32(U) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(U))%64)))&1) != 0 {
		goto b
	}
	V = 17
	W = 4
	if base.B2i32(uint32(l0-196608) < 4939)|base.B2i32(uint32(l0-194560) < 542)|(base.B2i32(uint32(l0-191472) < 622)|base.B2i32(uint32(l0-183984) < 7473))|(base.B2i32(uint32(l0-178208) < 5774)|base.B2i32(uint32(l0-173824) < 4382)|(base.B2i32(uint32(l0-131072) < 42720)|base.B2i32(uint32(l0-126635) < uint32(V))))|(base.B2i32(uint32(l0-126629) < 5)|base.B2i32(uint32(l0-126625) < 3)|(base.B2i32(uint32(l0-126603) < uint32(V))|base.B2i32(uint32(l0-126592) < 10))|(base.B2i32(l0 == 126590)|base.B2i32(uint32(l0-126585) < uint32(W))|(base.B2i32(b == 126580)|base.B2i32(uint32(l0-126572) < 7))))|(base.B2i32(l0 == 126564)|base.B2i32(uint32(l0-126567) < uint32(W))) != 0 {
		goto a
	}
	if uint32(l0-126561) < 2 {
		goto b
	}
	r = base.B2i32(uint32(l0-201552) < 8490)
	goto d
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	e = 1
	*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(e)
	m.StepsLeft = b - 1
	f = Fn2743(m, l0, a+4, 211, a+12)
	c = m.M
	b = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a)+8)))
	if 3 <= uint32(g) {
		*(*int32)(unsafe.Add(c, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		m.StepsLeft = b
		return f
	}
}
func Fn3284(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, e int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+760)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn6544(m, i, b+4, d, l1, b)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, e)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3298(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, d, w, x, y, z, b, A, B, C, f, n, i, D, E int32
	var F, G, e, H, I, J, o, g, j, k, p, q, l, K, L, r int32
	var N, O, s, t, P, Q, R, S, T, U, u int32
	h = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(h)
	w = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 952
	n = b + 48
	i = A + (C - B)
	m.StepsLeft = c - 1
	D = Fn3282(m, l0, n, i)
	a = m.M
	c = m.StepsLeft
	if D == h {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if E != F {
		goto a
	}
	m.StepsLeft = c - 1
	G = Fn3264(m, l0, n, i)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		goto c
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = 1
	g = b + 15
	j = J
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	p = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	L = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(L)
	r = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(r)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(O)
	s = o - k
	if s&255 != 0 {
		o = s
		g = l
		j = p
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3280(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	T = Fn1116(m, e, Q, P, R, S, 338, b)
	a = m.M
	c = m.StepsLeft
	if T == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, U, b+48, e, 334, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if u != 0 {
		goto f
	}
g:
	m.G0 = b + 80
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(f)+24))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+73)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
f:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto g
}
func Fn3300(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, d, x, n, y, z, A, B, b, C, D, E, f, o, i int32
	var F, G, H, I, e, J, K, L, p, g, j, k, q, r, l, N int32
	var O, s, P, Q, t, u, R, S, T, U, V, W, v int32
	h = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(x+l1-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(h)
	y = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 952
	o = b + 48
	i = C + (E - D)
	m.StepsLeft = c - 1
	F = Fn3282(m, l0, o, i)
	a = m.M
	c = m.StepsLeft
	if F == h {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if G != H {
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn3264(m, l0, o, i)
	a = m.M
	c = m.StepsLeft
	if I == 0 {
		goto c
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = l1
	g = b + 15
	j = L
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	q = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(N)
	O = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(O)
	s = 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(Q)
	t = p - k
	if t&255 != 0 {
		p = t
		g = l
		j = q
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3280(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(f)+36))
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	V = Fn1116(m, e, S, R, T, U, 338, b)
	a = m.M
	c = m.StepsLeft
	if V == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, W, b+48, e, 336, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if v != 0 {
		goto f
	}
g:
	m.G0 = b + 80
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
f:
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto g
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, h, i, p, q, C, j, D, r, E, c, F, G, H int32
	var f, s, k, I, J, K, L, d, N, O, P, t, g, l, n, u int32
	var v, o, Q, R, w, S, T, x, y, U, V, W, X, Y, Z, z int32
	A = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(A)
	h = l1
	i = e + 29
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 1
	q = 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h&q)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(i+p))) = uint8(C)
	j = i - p
	if uint32(q) < uint32(h) {
		h = int32(uint32(h) >> 4)
		i = j
		goto c
	}
	D = 30768
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	r = 0
	E = m.G0
	c = E - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	f = l0 - 952
	s = c + 48
	k = F + (H - G)
	m.StepsLeft = b - 1
	I = Fn3282(m, l0, s, k)
	a = m.M
	b = m.StepsLeft
	if I == r {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if J != K {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn3264(m, l0, s, k)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = l2
	g = c + 15
	l = P
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	u = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = g + 5
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Q)
	R = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+n))) = uint16(R)
	w = 4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(T)
	x = t - n
	if x&255 != 0 {
		t = x
		g = o
		l = u
		goto f
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b - 1
	Fn3280(m, l0, k, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Y = Fn1116(m, d, V, U, W, X, 338, c)
	a = m.M
	b = m.StepsLeft
	if Y == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn6544(m, Z, c+48, d, 337, c+76)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn3297(m, c+44)
	a = m.M
	b = m.StepsLeft
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	if z != 0 {
		goto g
	}
h:
	m.G0 = c + 80
	m.G0 = e + 32
	m.StepsLeft = b
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+24))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn3306(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, v, d, w, x, y, z, b, A, B, C, f, n, i, D, E int32
	var F, G, e, H, I, J, o, g, j, k, p, q, l, K, L, r int32
	var N, O, s, t, P, Q, R, S, T, U, u int32
	h = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(h)
	w = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1&240)>>4))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 940
	n = b + 48
	i = A + (C - B)
	m.StepsLeft = c - 1
	D = Fn3290(m, l0, n, i)
	a = m.M
	c = m.StepsLeft
	if D == h {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if E != F {
		goto a
	}
	m.StepsLeft = c - 1
	G = Fn3264(m, l0, n, i)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		goto c
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = 1
	g = b + 15
	j = J
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	p = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	L = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(L)
	r = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(r)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(O)
	s = o - k
	if s&255 != 0 {
		o = s
		g = l
		j = p
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3289(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	T = Fn1116(m, e, Q, P, R, S, 338, b)
	a = m.M
	c = m.StepsLeft
	if T == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, U, b+48, e, 334, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if u != 0 {
		goto f
	}
g:
	m.G0 = b + 80
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(f)+24))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+73)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
f:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto g
}
func Fn3308(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, d, x, n, y, z, A, B, b, C, D, E, f, o, i int32
	var F, G, H, I, e, J, K, L, p, g, j, k, q, r, l, N int32
	var O, s, P, Q, t, u, R, S, T, U, V, W, v int32
	h = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(x+l1-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(h)
	y = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	f = l0 - 940
	o = b + 48
	i = C + (E - D)
	m.StepsLeft = c - 1
	F = Fn3290(m, l0, o, i)
	a = m.M
	c = m.StepsLeft
	if F == h {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if G != H {
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn3264(m, l0, o, i)
	a = m.M
	c = m.StepsLeft
	if I == 0 {
		goto c
	}
a:
	m.StepsLeft = c - 1
	e = Fn1061(m, 16)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = l1
	g = b + 15
	j = L
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = 1
	q = j + k
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = g + 5
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(N)
	O = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(O)
	s = 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(Q)
	t = p - k
	if t&255 != 0 {
		p = t
		g = l
		j = q
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	m.StepsLeft = c - 1
	Fn3289(m, l0, i, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(f)+36))
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	V = Fn1116(m, e, S, R, T, U, 338, b)
	a = m.M
	c = m.StepsLeft
	if V == u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = c - 1
	Fn6544(m, W, b+48, e, 336, b+76)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	Fn3297(m, b+44)
	a = m.M
	c = m.StepsLeft
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if v != 0 {
		goto f
	}
g:
	m.G0 = b + 80
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto b
f:
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto g
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, h, i, p, q, C, j, D, r, E, c, F, G, H int32
	var f, s, k, I, J, K, L, d, N, O, P, t, g, l, n, u int32
	var v, o, Q, R, w, S, T, x, y, U, V, W, X, Y, Z, z int32
	A = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(A)
	h = l1
	i = e + 29
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 1
	q = 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h&q)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(i+p))) = uint8(C)
	j = i - p
	if uint32(q) < uint32(h) {
		h = int32(uint32(h) >> 4)
		i = j
		goto c
	}
	D = 30768
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	r = 0
	E = m.G0
	c = E - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	f = l0 - 940
	s = c + 48
	k = F + (H - G)
	m.StepsLeft = b - 1
	I = Fn3290(m, l0, s, k)
	a = m.M
	b = m.StepsLeft
	if I == r {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if J != K {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn3264(m, l0, s, k)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto d
	}
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = l2
	g = c + 15
	l = P
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	u = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = g + 5
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Q)
	R = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+n))) = uint16(R)
	w = 4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32)))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(T)
	x = t - n
	if x&255 != 0 {
		t = x
		g = o
		l = u
		goto f
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b - 1
	Fn3289(m, l0, k, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Y = Fn1116(m, d, V, U, W, X, 338, c)
	a = m.M
	b = m.StepsLeft
	if Y == y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn6544(m, Z, c+48, d, 337, c+76)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn3297(m, c+44)
	a = m.M
	b = m.StepsLeft
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	if z != 0 {
		goto g
	}
h:
	m.G0 = c + 80
	m.G0 = e + 32
	m.StepsLeft = b
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+24))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch b - 2 {
	case 0, 2, 3, 4, 5, 6, 7, 8:
		*(*int32)(unsafe.Add(a, _consts[0])) = 8586339
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		return l0
	default:
		*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3374(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch b - 1 {
	case 0, 1, 2, 3, 5, 7, 8, 9:
		*(*int32)(unsafe.Add(a, _consts[0])) = 8586339
		base.Wasm_trap_unreachable()
		for {
		}
	case 4, 6:
		return l0
	default:
		*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, j, g, e, h, k, l, i, n, d int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	j = Fn3680(m, b)
	a = m.M
	c = m.StepsLeft
	if j != 99 {
		d = f
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		e = g + 8
		h = l2 + e
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(k) < uint32(h) {
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			*(*int32)(unsafe.Add(a, uint32(g))) = l1 | l3
			l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			i = l + 1
			*(*int32)(unsafe.Add(a, uint32(l3)+16)) = i
			if i != 200 {
				d = e
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)+156))
				*(*int32)(unsafe.Add(a, uint32(l3)+8)) = n
				*(*int32)(unsafe.Add(a, uint32(b)+156)) = l3
				d = e
			}
		}
	}
	m.StepsLeft = c
	return d
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, t int64
	var f, u, h, j, E, n, F, G, H, I, J, K, L, N, O, P int32
	var c, v, k, Q, R, w, o, x, y, z, S, T, U, V, W, g int32
	var A, i, l, X, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d int32
	var B, ai, aj, ak, q, C, D, al, am, an, ao, ap int32
	r = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if r&-4294967296 != -523986010112 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
h:
	e = base.I64_extend_i32_u(l0)
	f = base.I32_wrap_i64(r)
	if f&1 == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(f&-2)+8)) = e
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if g&1 == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(g&-2))) = e
	goto i
j:
	u = f + 24
	s = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(s) < 18446743571198377984 {
		goto c
	}
	h = base.I32_wrap_i64(s)
	j = h & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if F == 0 {
		goto c
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if H == 1 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, N, h, P)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(u))) = e
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if v != f {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(k) {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = R + k
	if w == 0 {
		goto e
	}
	o = w
p:
	x = base.B2i32(k != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = x
	y = 2
	if uint32(o) <= uint32(y) {
		goto q
	}
	z = o
r:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z - x
s:
	goto k
m:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto c
	}
	goto n
t:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if T != 0 {
		goto a
	}
	if v != 0 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	W = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(V) < uint32(W) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	if k != 2 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o = Q + 2
	goto p
q:
	z = y
	goto r
u:
	m.StepsLeft = b - 1
	U = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto t
	}
	goto v
l:
	A = g + 16
	t = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(t) < 18446743571198377984 {
		goto d
	}
	i = base.I32_wrap_i64(t)
	l = i & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if X != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if Y == 0 {
		goto d
	}
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(Z)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if aa == 1 {
		goto w
	}
x:
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, af, i, ah)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(A))) = e
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if B != g {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch ai {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if al != 1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if am != 0 {
		goto b
	}
	if B != 0 {
		goto B
	}
f:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ao) < uint32(ap) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return 0
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ac != ae {
		goto d
	}
	goto x
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	C = 1
	if uint32(q) <= uint32(C) {
		goto D
	}
	D = q
E:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = D
	goto b
z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+196))
	q = ak
	goto g
A:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+196))
	q = aj + 1
	goto g
D:
	D = C
	goto E
B:
	m.StepsLeft = b - 1
	an = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto C
	}
	goto f
	goto f
}
func Fn3469(m *base.Module, l0 float64) float64 {
	var d, e float64
	var a, b, f int64
	var c, g int32
	d = base.F64_add(l0, base.F64_copysign(float64(0.49999999999999994), l0))
	a = base.I64_reinterpret_f64(d)
	c = base.I32_wrap_i64(int64(uint64(a)>>52)) & 2047
	if uint32(c) <= 1074 {
		g = 1023
		if uint32(c) < uint32(g) {
			b = int64(-9223372036854775807 - 1)
		} else {
			b = int64(-4503599627370496) >> (uint(base.I64_extend_i32_u(c-g)) % 64)
		}
		if (b^-1)&a == 0 {
			f = -1
		} else {
			f = b
		}
		e = base.F64_reinterpret_i64(f & a)
	} else {
		e = d
	}
	return e
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == d {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	} else {
	}
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f - 1
	return l1
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, o, D, p, g, d, E, F, h, G, H, I, q, r, J, i int32
	var K, L, N, s, f, O, t, j, u, k, v, l, w, P, x, y int32
	var z, A, c, Q, e, R, S, T, U, V, W, X, B, Y, Z, aa int32
	var ab, ac, n, ad, ae int32
	_, _, _ = O, Y, ad
	C = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	if C != 0 {
		goto a
	}
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l2)))))
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p == -1 {
		goto d
	}
	g = p
e:
	if uint32(o) < uint32(g) {
		goto a
	}
	d = l0 + 832
	E = 5
	F = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(F+172)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+968))
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2349)) = uint16(q)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2348)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+2351)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(d)+2340)) = base.I64_extend_i32_u(o) | base.I64_extend_i32_u(g)<<32
	if I == r {
		goto f
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+2316)) = uint8(aa)
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+3196))))
	if ab != 99 {
		goto a
	}
g:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+3196)), uint32(E))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n)+1260)), base.Ui32(int32(2))))
	ae = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+1276)), uint32(ae))
	m.StepsLeft = b - 1
	Fn7353(m, n)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
d:
	g = D
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+68))
	if i != h {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+968))
	if L&-2 == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+112))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+3668)) = uint8(s)
	f = *(*int32)(unsafe.Add(a, uint32(i)+112))
	O = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+944))
	if t == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+940))
	u = t << 2
	k = u - 4
	v = 28
	if k&v != v {
		goto h
	}
	A = j
i:
	if uint32(k) < 28 {
		goto c
	}
	c = A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+2316)) = uint8(e)
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(R)+2316)) = uint8(e)
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(S)+2316)) = uint8(e)
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(T)+2316)) = uint8(e)
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(U)+2316)) = uint8(e)
	V = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(V)+2316)) = uint8(e)
	W = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(W)+2316)) = uint8(e)
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(X)+2316)) = uint8(e)
	B = c + 32
	if B != j+u {
		c = B
		goto j
	}
c:
	Y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+3196))))
	if Z == 99 {
		goto g
	}
	goto a
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = j
	w = 0 - (int32(uint32(k)>>2)+1)&7
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+2316)) = uint8(x)
	y = l + 4
	z = w + x
	if z != 0 {
		l = y
		w = z
		goto k
	}
	A = y
	goto i
}
func Fn3519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, k, d, l, g, e, h int32
	f = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	d = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	l = m.G1
	g = l + 160
	e = c + d
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 832
	m.StepsLeft = b - 1
	Fn3491(m, l0, e, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != d {
		m.StepsLeft = b - 1
		Fn1062(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn3537(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, h, i, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0&-1048576)+32))
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	c = 7
	d = l0 & c
	if d == c {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(l0&-4096)+4)))
		i = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[35])))
		e = i
	} else {
		e = d
	}
	m.StepsLeft = a - 1
	Fn3508(m, g, l0&-8, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3550(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i int32
	d = 0
	c = l0 & -1048576
	e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(c|int32(uint32(l0)>>6)&16380-192)))))
	if int32(uint32(e)>>(uint(int32(uint32(l0)>>3))%32))&1 == d {
		f = *(*int32)(unsafe.Add(b, uint32(c)+32))
		g = *(*int32)(unsafe.Add(b, uint32(f)+4))
		h = int32(*(*uint8)(unsafe.Add(b, uint32(l0&-4096)+4)))
		i = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[35])))
		m.StepsLeft = a - 1
		Fn3508(m, g, l0, i)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3551(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n int32
	c = l0 & -1048576
	e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c|int32(uint32(l0)>>6)&16380-192)))))
	if int32(uint32(e)>>(uint(int32(uint32(l0)>>3))%32))&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if f == 1 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0&-4096)+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, k, l0, n)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if h != j {
		goto a
	}
	goto b
	goto b
}
func Fn3566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, q, r, s, t, c, u, v, k, w, x, y, e, l, z int32
	var n, o, f, g, h, A, B, p, C, D, E, F, i int32
	_ = D
	j = 0
	d = l0 & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		i = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+32))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 4 {
		i = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t&8 == 0 {
		goto a
	}
	c = l0 & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	k = v & -4
d:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if int32(1)<<(uint(x)%32)&28 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(y)+3752))
	if e == 0 {
		goto a
	}
	l = int32(uint32(l0) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(l0&-4096)+16))
	n = 5
	o = l&511 + z<<(uint(n)%32)
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(f<<(uint(n)%32)) <= uint32(o+1) {
		goto a
	}
	g = int32(uint32(o) >> 5)
	if uint32(f) <= uint32(g) {
		goto e
	}
	h = int32(1) << (uint(l) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A+g<<2)))
	if h&B == 0 {
		goto a
	}
	p = c + int32(uint32(l0)>>6)&16380 - 192
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if C&h != 0 {
		goto a
	}
	D = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(h)))
a:
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+int32(uint32(l0)>>6)&16380-192)))))
	i = base.B2i32(int32(uint32(F)>>(uint(int32(uint32(l0)>>3))%32))&1 == E)
b:
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	Fn10874(m, g, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = c + 32
	goto d
}
func Fn3568(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, i, j, e, k, f, g, h, l, n, b int32
	c = 0
	d = l0 & -1048576
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 4 {
		b = c
	} else {
		e = d - -64
		k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(l0)>>6)&16380-256)))))
		f = int32(uint32(l0) >> 3)
		if int32(uint32(k)>>(uint(f)%32))&1 != 0 {
			b = c
		} else {
			g = 1
			h = f&131071 + g
			l = 0
			n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(h)>>3)&32764-256)))))
			b = base.B2i32(int32(uint32(n)>>(uint(h)%32))&g == l)
		}
	}
	return b
}
func Fn3594(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d != 0 {
	} else {
		b = l0 + 4
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if c == b {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(e))) = c
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		}
	}
	return l0
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, u, l, n, o, v, w, d, x, y, p, z, A, B int32
	var h, q, C, r, s, i, j, k, D, E, t, F, G, H, e int32
	_ = G
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		e = f
		goto b
	}
	g = b & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 4 {
		goto c
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w&8 == 0 {
		goto a
	}
	d = b & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b-8)))
	p = y & -4
f:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if int32(1)<<(uint(A)%32)&28 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+3752))
	if h == 0 {
		goto a
	}
	q = int32(uint32(b) >> 3)
	C = *(*int32)(unsafe.Add(a, uint32(b&-4096)+16))
	r = 5
	s = q&511 + C<<(uint(r)%32)
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(i<<(uint(r)%32)) <= uint32(s+1) {
		goto a
	}
	j = int32(uint32(s) >> 5)
	if uint32(i) <= uint32(j) {
		goto g
	}
	k = int32(1) << (uint(q) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D+j<<2)))
	if k&E == 0 {
		goto a
	}
	t = d + int32(uint32(b)>>6)&16380 - 192
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if F&k != 0 {
		goto a
	}
	G = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(k)))
a:
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(b)>>6)&16380-192)))))
	e = int32(uint32(H)>>(uint(int32(uint32(b)>>3))%32)) & 1
b:
	m.StepsLeft = c
	return e
c:
	o = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if base.B2i32(o<<(uint(n)%32)&12 == 0)|base.B2i32(v != o) != 0 {
		e = f
		goto b
	}
	goto d
g:
	m.StepsLeft = c - 1
	Fn10874(m, j, i)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = d + 32
	goto f
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, i, f, g, h, j, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		c = d
		goto a
	}
	e = b & -1048576
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 4 {
		goto c
	}
b:
	k = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(b)>>6)&16380-192)))))
	c = int32(uint32(k)>>(uint(int32(uint32(b)>>3))%32)) & 1
a:
	return c
c:
	h = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(h<<(uint(g)%32)&12 == 0)|base.B2i32(j != h) != 0 {
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if g == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, H, I, k, J, l, K, n, L, N, o, p, q, d, O int32
	var P, Q, R, r, s, e, S, t, T, U, V, W, f, u, X, Y int32
	var v, Z, w, aa, ab, x, ac, ad, y, z, A, g, ae, af, ag, ah int32
	var B, C, h, ai, D, aj, ak, al, am, i, E, an, ao, F, ap, G int32
	var aq int32
	_, _, _, _ = P, T, af, aj
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto c
	}
	j = c & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+32))
	k = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if J == 2 {
		goto d
	}
	l = base.B2i32(k == 3)
e:
	if l != 1 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	x = c & -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	y = int32(uint32(c) >> 3)
	z = int32(1) << (uint(y) % 32)
	A = x - -64
	g = A + int32(uint32(c)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if z&ae != 0 {
		goto a
	}
	if ad == 2 {
		goto g
	}
	B = 1
	C = y&131071 + B
	h = A + int32(uint32(C)>>3)&32764 - 256
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	D = B << (uint(C) % 32)
	if ai&D != 0 {
		goto a
	}
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	al = int32(int64(ak) | int64(D))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(al))
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(am) < uint32(i+1) {
		goto i
	}
	F = i
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(ap+F<<2))) = c | G
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq + G
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ab
c:
	m.StepsLeft = b
	return 1
d:
	l = base.B2i32(int32(1)<<(uint(k)%32)&140 != 0)
	goto e
f:
	n = c & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = n - -64
	d = q + int32(uint32(c)>>6)&16380 - 256
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if p&O != 0 {
		goto b
	}
	if N == 2 {
		goto l
	}
	r = 1
	s = o&131071 + r
	e = q + int32(uint32(s)>>3)&32764 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	t = r << (uint(s) % 32)
	if S&t != 0 {
		goto b
	}
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	V = int32(int64(U) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(V))
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(W) < uint32(f+1) {
		goto n
	}
	v = f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(Z+v<<2))) = c | w
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aa + w
p:
	m.StepsLeft = b
	return 1
b:
	goto p
l:
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	R = int32(int64(Q) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(R))
	goto m
q:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	u = 0
	m.StepsLeft = b - 1
	X = Fn3528(m, l0+36, int32(1)<<(uint(u-base.I32_clz(f))%32))
	a = m.M
	b = m.StepsLeft
	if X == u {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = Y
	goto o
a:
	goto k
g:
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	ah = int32(int64(ag) | int64(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ah))
	goto h
r:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	E = 0
	m.StepsLeft = b - 1
	an = Fn3528(m, l0+36, int32(1)<<(uint(E-base.I32_clz(i))%32))
	a = m.M
	b = m.StepsLeft
	if an == E {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = ao
	goto j
}
func Fn3636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if g == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, C, D, l, E, n, F, o, G, p, g, H, I, J, K int32
	var q, r, d, s, t, L, u, h, N, O, P, Q, R, v, S, w int32
	var i, T, U, V, W, x, y, e, z, A, X, B, j, Y, Z, aa int32
	var ab int32
	_, _, _, _ = I, O, U, Z
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto c
	}
	k = c & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+32))
	l = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if E == 2 {
		goto d
	}
	n = base.B2i32(l == 3)
e:
	if n != 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	v = c & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if S != 0 {
		goto a
	}
	w = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	i = v + int32(uint32(c)>>6)&16380 - 192
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if w&T != 0 {
		goto a
	}
	U = 0
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	W = int32(int64(V) | int64(w))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(W))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
c:
	m.StepsLeft = b
	return 1
d:
	n = base.B2i32(int32(1)<<(uint(l)%32)&140 != 0)
	goto e
f:
	o = c & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 0 {
		goto b
	}
	p = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	g = o + int32(uint32(c)>>6)&16380 - 192
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if p&H != 0 {
		goto b
	}
	I = 0
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	K = int32(int64(J) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(K))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&16 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return 1
h:
	if q&32 == 0 {
		goto b
	}
	r = c
i:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&16 == 0 {
		goto b
	}
	t = d & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		goto b
	}
	u = int32(1) << (uint(int32(uint32(d)>>3)) % 32)
	h = t + int32(uint32(d)>>6)&16380 - 192
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if u&N != 0 {
		goto b
	}
	O = 0
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	Q = int32(int64(P) | int64(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(Q))
	if s&32 != 0 {
		r = d
		goto i
	}
	goto b
g:
	if x&32 == 0 {
		goto a
	}
	y = c
j:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&16 == 0 {
		goto a
	}
	A = e & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		goto a
	}
	B = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	j = A + int32(uint32(e)>>6)&16380 - 192
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if B&Y != 0 {
		goto a
	}
	Z = 0
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ab = int32(int64(aa) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ab))
	if z&32 != 0 {
		y = e
		goto j
	}
	goto a
	goto a
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, e, i, f, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i == 2 {
		goto b
	}
	f = base.B2i32(e == 3)
c:
	if f != 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3536(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
a:
	m.StepsLeft = b
	return 1
b:
	f = base.B2i32(int32(1)<<(uint(e)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn3536(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if g == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, H, I, g, J, h, K, i, L, N, j, k, l, n, O int32
	var P, o, p, q, Q, r, R, S, d, s, T, U, t, V, u, W int32
	var X, v, Y, Z, w, x, y, z, aa, ab, A, B, C, ac, D, ad int32
	var ae, e, E, af, ag, F, ah, G, ai int32
	_, _, _, _ = P, R, ab, ad
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto c
	}
	f = c & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if J == 2 {
		goto d
	}
	h = base.B2i32(g == 3)
e:
	if h != 1 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	v = c & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(uint32(c) >> 3)
	x = int32(1) << (uint(w) % 32)
	y = v - -64
	z = y + int32(uint32(c)>>6)&16380 - 256
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if x&aa != 0 {
		goto a
	}
	if Z == 2 {
		goto g
	}
	A = 1
	B = w&131071 + A
	C = y + int32(uint32(B)>>3)&32764 - 256
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	D = A << (uint(B) % 32)
	if ac&D != 0 {
		goto a
	}
	ad = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D)))
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ae) < uint32(e+1) {
		goto i
	}
	F = e
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(ah+F<<2))) = c | G
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ai + G
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = X
c:
	m.StepsLeft = b
	return 1
d:
	h = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto e
f:
	i = c & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	j = int32(uint32(c) >> 3)
	k = int32(1) << (uint(j) % 32)
	l = i - -64
	n = l + int32(uint32(c)>>6)&16380 - 256
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if k&O != 0 {
		goto b
	}
	if N == 2 {
		goto l
	}
	o = 1
	p = j&131071 + o
	q = l + int32(uint32(p)>>3)&32764 - 256
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	r = o << (uint(p) % 32)
	if Q&r != 0 {
		goto b
	}
	R = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(r)))
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(S) < uint32(d+1) {
		goto n
	}
	t = d
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(V+t<<2))) = c | u
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = W + u
p:
	m.StepsLeft = b
	return 1
b:
	goto p
l:
	P = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(k)))
	goto m
q:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	s = 0
	m.StepsLeft = b - 1
	T = Fn3528(m, l0+36, int32(1)<<(uint(s-base.I32_clz(d))%32))
	a = m.M
	b = m.StepsLeft
	if T == s {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = U
	goto o
a:
	goto k
g:
	ab = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(x)))
	goto h
r:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	E = 0
	m.StepsLeft = b - 1
	af = Fn3528(m, l0+36, int32(1)<<(uint(E-base.I32_clz(e))%32))
	a = m.M
	b = m.StepsLeft
	if af == E {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = ag
	goto j
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, e, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if g == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, e, i, f, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	d = c & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i == 2 {
		goto b
	}
	f = base.B2i32(e == 3)
c:
	if f != 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3547(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
a:
	m.StepsLeft = b
	return 1
b:
	f = base.B2i32(int32(1)<<(uint(e)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn3547(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j int32
	f = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, e, i, j int32
	f = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto b
	}
	e = base.B2i32(d == 3)
c:
	if e != 1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
a:
	m.StepsLeft = b
	return 1
b:
	e = base.B2i32(int32(1)<<(uint(d)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, f, k, l int32
	g = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == g {
		goto a
	}
	d = c & -1048576
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto b
	}
	f = base.B2i32(e == 3)
c:
	if f != 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	m.StepsLeft = b - 1
	Fn3547(m, l0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
a:
	m.StepsLeft = b
	return 1
b:
	f = base.B2i32(int32(1)<<(uint(e)%32)&140 != 0)
	goto c
d:
	m.StepsLeft = b - 1
	Fn3547(m, l0, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ab, d, c, v, ac, w, ad, x, g, h, y, i, z, A, ae int32
	var af, B, C, D, E, F, j, G, H, e, I, J, f, k, K, L int32
	var l, N, O, P, n, Q, o, p, q, ag, R, S, T, U, V, ah int32
	var W, X, ai, aj, r, ak, Y, al, Z, am, an, ao, ap, aq, s, aa int32
	var ar, as, at, t, au, av int32
	_ = au
	u = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = l0 + 40
	v = d + 12
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = 32 - x
	h = int32(1) << (uint(g) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		goto b
	}
	i = u
c:
	if uint32(int32(uint32(i*3)>>2)) <= uint32(w+ad) {
		goto d
	}
	D = x
	E = g
	F = h
	j = y
e:
	G = -2
	H = ac * -480352335
	if uint32(H) <= 1 {
		goto f
	}
	e = H & G
g:
	I = int32(uint32(e) >> (uint(D) % 32))
	J = 2
	f = j + I<<(uint(J)%32)
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(k) < uint32(J) {
		goto h
	}
	L = -1
	l = 1
	N = f
	O = I
	P = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = P | n
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = (l + O) & int32(int64(L<<(uint(E)%32))^int64(L))
	p = Q + o<<2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(q) {
		l = l + n
		N = p
		O = o
		P = q
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = 2
	S = p
	T = q
	U = Q + int32(1)<<(uint(32-ag)%32)<<(uint(R)%32) + o<<(uint(R)%32)
j:
	V = 1
	if T == V {
		goto k
	}
	X = e
l:
	*(*int32)(unsafe.Add(a, uint32(S))) = X
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj + 1
	r = V
m:
	if r == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = ak + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Y
	al = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(Y) <= uint32(al<<3) {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if an == 3 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if ao != 99 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = aq - 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) <= uint32(s) {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar+s<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = as - -1048576
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = *(*int32)(unsafe.Add(a, uint32(at)+68))
	au = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t)+1260)), base.Ui32(int32(1))))
	av = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+1276)), uint32(av))
	m.StepsLeft = b - 1
	Fn7353(m, t)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
b:
	i = h
	goto c
d:
	z = 2
	if uint32(w) < uint32(int32(uint32(i)>>(uint(z)%32))) {
		goto o
	}
	A = h
p:
	m.StepsLeft = b - 1
	ae = Fn1135(m, c, A)
	a = m.M
	b = m.StepsLeft
	if ae == 2 {
		r = u
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = 32 - B
	D = B
	E = C
	F = int32(1) << (uint(C) % 32)
	j = af
	goto e
o:
	A = z << (uint(g) % 32)
	goto p
f:
	e = G
	goto g
h:
	if j != 0 {
		goto q
	}
	K = 0
r:
	S = f
	T = k
	U = f + K<<2
	goto j
q:
	K = F
	goto r
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah - W
	X = e | W
	goto l
n:
	m.StepsLeft = b - 1
	Fn10874(m, s, aa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, f, h, i, c, e, j int32
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = d + 12
	m.StepsLeft = b - 1
	h = Fn3688(m, l0+776, f, f, d+8)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		i = m.G0
		c = i - 1056
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8458847
		e = c + 32
		m.StepsLeft = b - 1
		Fn3720(m, e, 8452071, c+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1669
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8466099
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		m.StepsLeft = b - 1
		Fn973(m, j, 8631474, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = d + 16
		m.StepsLeft = b
		return
	}
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, e, h, c, i int32
	if uint32(l1) < 15 {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		if f != l2 {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8615648
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			d = g + l1*12
			*(*int32)(unsafe.Add(a, uint32(l2))) = d + 3780
			e = *(*int32)(unsafe.Add(a, uint32(d)+3784))
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e
			*(*int32)(unsafe.Add(a, uint32(e))) = l2
			*(*int32)(unsafe.Add(a, uint32(d)+3784)) = l2
			m.StepsLeft = b
			return
		}
	} else {
		h = m.G0
		c = h - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		m.StepsLeft = b - 1
		i = Fn10873(m, 8584077, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3716(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25401212
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != l0+84 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(g))) = c
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn3770(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, d, e, h, t, u, j, v, w, x, k, l, y, n int32
	var z, A, B, C, D, E, o, F, G, p, H, q, I, J, K, f int32
	var i, L, N int32
	var g int64
	_ = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25404164
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = m.G0
	d = s - 32
	m.G0 = d
	e = c + 144
	h = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if h == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)+2384))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(t+h-1))))
		if u != 0 {
		} else {
			j = h
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+2400))
				w = *(*int32)(unsafe.Add(a, uint32(c)+2404))
				x = *(*int32)(unsafe.Add(a, uint32(c)+2384))
				k = 1
				l = int32(*(*uint8)(unsafe.Add(a, uint32(x+j-k))))
				*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(l)
				y = *(*int32)(unsafe.Add(a, uint32(c)+2404))
				*(*int32)(unsafe.Add(a, uint32(c)+2404)) = y + k
				m.StepsLeft = b - 1
				Fn3729(m, e, l)
				a = m.M
				b = m.StepsLeft
				n = *(*int32)(unsafe.Add(a, uint32(c)+2388))
				if n != 0 {
					j = n
					continue
				}
				break
				break
			}
			z = *(*int32)(unsafe.Add(a, uint32(c)+2400))
			A = *(*int32)(unsafe.Add(a, uint32(c)+2404))
			B = 128
			*(*uint8)(unsafe.Add(a, uint32(z+A))) = uint8(B)
			C = *(*int32)(unsafe.Add(a, uint32(c)+2404))
			*(*int32)(unsafe.Add(a, uint32(c)+2404)) = C + 1
		}
	}
	m.StepsLeft = b - 1
	D = Fn3718(m, e, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, e, D)
	a = m.M
	b = m.StepsLeft
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	E = Fn3478(m, l0, r, d)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if o != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(c)+2384))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o-1))))
		p = G
	} else {
		p = 127
	}
	m.StepsLeft = b - 1
	Fn3729(m, e, p&255)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if H != 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)+2404))
		if q == 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(c)+2400))
			J = int32(*(*uint8)(unsafe.Add(a, uint32(I+q-1))))
			if J != 128 {
			} else {
				m.StepsLeft = b - 1
				Fn3731(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if K != 0 {
	} else {
		f = l0 + 4
		i = *(*int32)(unsafe.Add(a, uint32(f)))
		if i == f {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(L))) = i
			N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, e, f, j, k, l, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
		if g != 4 {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if h&1 != 0 {
				i = 0
				e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
				f = e & -8
				j = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
				if j == i {
					d = f
				} else {
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(k)
					d = f
				}
			} else {
				m.StepsLeft = b - 1
				l = Fn3786(m, l0, c)
				a = m.M
				b = m.StepsLeft
				d = l
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
		}
	}
	m.StepsLeft = b
	return 1
}
func Fn3788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, F, G, H, o, p, I, J, K, h, q, i, L, N, g, O int32
	var P, Q, e, k, r, R, s, S, t, u, T, U, V, v, f, j int32
	var w, W, x, X, Y, y, z, A, c, Z, aa, B, ab, C, ac, D int32
	var ad, ae, af, l, ag, ah, E, ai, n int32
	var aj, ak int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b&-1048576)+8)))
	if F != 4 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G&1 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b-8)))
	h = K & -4
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = (q+1)&16777215 | q&-16777216
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1309)))
	if N != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(g)+152))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b&-1048576)+9)))
	if uint32(b&1048575|P<<20) <= uint32(O) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q&-536870912 == 1073741824 {
		goto g
	}
	e = i + 1568
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	r = k + 24
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(r) <= uint32(R) {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	m.StepsLeft = d - 1
	v = Fn3392(m, V, 1, 16, e)
	a = m.M
	d = m.StepsLeft
	if v != 0 {
		c = v
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(i)+560))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(j) < uint32(w) {
		goto j
	}
	if j == 0 {
		goto k
	}
	x = f + w
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Y)
l:
	y = f + j
	if y != 0 {
		c = y
		goto a
	}
k:
	z = 0
	m.StepsLeft = d - 1
	A = Fn3394(m, i+208, 42, z)
	a = m.M
	d = m.StepsLeft
	if A == z {
		goto m
	}
	c = A
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if Z != 0 {
		goto n
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	B = 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ab) < 3 {
		l = B
		goto d
	}
	C = c + 8
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = ac << 2
	m.StepsLeft = d - 1
	ad = Fn3700(m, C, c, D)
	a = m.M
	d = m.StepsLeft
	if ad == 0 {
		l = B
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	l = D + 16
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag + l
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah + E
	ai = c | E
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(ai))
	n = c
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
c:
	m.StepsLeft = d
	return 1
f:
	H = 0
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
	p = o & -8
	I = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if I == H {
		n = p
		goto e
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(J)
	n = p
	goto e
m:
	m.StepsLeft = d - 1
	Fn6691(m, 8572203)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	s = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = e | s
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = S + s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	u = k + 8
	if t != 200 {
		c = u
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = e
	c = u
	goto a
j:
	W = j + 16
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(W)
	goto l
n:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aa)
	goto o
}
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, e, f, j, k, l, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
		if g != 4 {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if h&1 != 0 {
				i = 0
				e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
				f = e & -8
				j = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
				if j == i {
					d = f
				} else {
					k = 1
					*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(k)
					d = f
				}
			} else {
				m.StepsLeft = b - 1
				l = Fn3791(m, l0, c)
				a = m.M
				b = m.StepsLeft
				d = l
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
		}
	}
	m.StepsLeft = b
	return 1
}
func Fn3803(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25404632
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if uint32(d) < 3 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		if e != 0 {
		} else {
			b = l0 + 4
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if c == b {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(f))) = c
				g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			}
		}
		return l0
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3804(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25404632
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if uint32(d) < 3 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		if e != 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if c == l0+4 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(f))) = c
				g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
			}
		}
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, e, g, h, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		c = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b&-1048576)))
		if f == 0 {
			c = d
		} else {
			e = 0
			g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
			if g&1 == e {
				c = e
			} else {
				h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b)))))
				*(*int32)(unsafe.Add(a, uint32(l1))) = h & -8
				c = 1
			}
		}
	}
	return c
}
func Fn3806(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, d, e, g, s, t, i, u, v, w, j, k, x, l int32
	var y, z, A, B, C, D, n, E, F, o, G, p, H, I, J, h int32
	var K, L int32
	var f int64
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25404164
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = m.G0
	d = r - 32
	m.G0 = d
	e = c + 144
	g = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if g == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)+2384))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(s+g-1))))
		if t != 0 {
		} else {
			i = g
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				u = *(*int32)(unsafe.Add(a, uint32(c)+2400))
				v = *(*int32)(unsafe.Add(a, uint32(c)+2404))
				w = *(*int32)(unsafe.Add(a, uint32(c)+2384))
				j = 1
				k = int32(*(*uint8)(unsafe.Add(a, uint32(w+i-j))))
				*(*uint8)(unsafe.Add(a, uint32(u+v))) = uint8(k)
				x = *(*int32)(unsafe.Add(a, uint32(c)+2404))
				*(*int32)(unsafe.Add(a, uint32(c)+2404)) = x + j
				m.StepsLeft = b - 1
				Fn3729(m, e, k)
				a = m.M
				b = m.StepsLeft
				l = *(*int32)(unsafe.Add(a, uint32(c)+2388))
				if l != 0 {
					i = l
					continue
				}
				break
				break
			}
			y = *(*int32)(unsafe.Add(a, uint32(c)+2400))
			z = *(*int32)(unsafe.Add(a, uint32(c)+2404))
			A = 128
			*(*uint8)(unsafe.Add(a, uint32(y+z))) = uint8(A)
			B = *(*int32)(unsafe.Add(a, uint32(c)+2404))
			*(*int32)(unsafe.Add(a, uint32(c)+2404)) = B + 1
		}
	}
	m.StepsLeft = b - 1
	C = Fn3718(m, e, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, e, C)
	a = m.M
	b = m.StepsLeft
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	D = Fn3478(m, l0, q, d)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if n != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(c)+2384))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(E+n-1))))
		o = F
	} else {
		o = 127
	}
	m.StepsLeft = b - 1
	Fn3729(m, e, o&255)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+2388))
	if G != 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)+2404))
		if p == 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(c)+2400))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(H+p-1))))
			if I != 128 {
			} else {
				m.StepsLeft = b - 1
				Fn3731(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = d + 32
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if J != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if h == l0+4 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(K))) = h
			L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn3812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, f, i, j, k, l, g, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	f = h + d>>(uint(e)%32)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&e != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		l = *(*int32)(unsafe.Add(a, uint32(k+c)))
		g = l
	} else {
		g = c
	}
	m.StepsLeft = b - 1
	n = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, i, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return n
}
func Fn3828(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, d, i, j, k, h, l, f int32
	_ = k
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = 0
			if d != 0 {
				i = *(*int32)(unsafe.Add(b, uint32(d)))
				j = *(*int32)(unsafe.Add(b, uint32(i)))
				m.StepsLeft = a - 1
				k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = c + 4
			if uint32(h) < uint32(e+g<<2) {
				c = h
				continue
			}
			break
			break
		}
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		f = l
	} else {
		f = e
	}
	if f != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn3829(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, c, d, i, j, k, h, l, f int32
	_ = k
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = 0
			if d != 0 {
				i = *(*int32)(unsafe.Add(b, uint32(d)))
				j = *(*int32)(unsafe.Add(b, uint32(i)))
				m.StepsLeft = a - 1
				k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = c + 4
			if uint32(h) < uint32(e+g<<2) {
				c = h
				continue
			}
			break
			break
		}
		l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		f = l
	} else {
		f = e
	}
	if f != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i, j int32
	e = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(e+172)))
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if c != g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+112))
	i = *(*int32)(unsafe.Add(b, uint32(h)+968))
	if i == 0 {
		m.StepsLeft = a - 1
		Fn3511(m, d+832)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		j = Fn1061(m, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, g, h, q, r, s, i, j, k, l, c, d, t, n, u int32
	var v, e int32
	var o int64
	f = 0
	p = m.G1
	g = *(*int32)(unsafe.Add(b, uint32(p+172)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(h)+68))
	if g != q {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+112))
	s = *(*int32)(unsafe.Add(b, uint32(r)+968))
	if s != 0 {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn3511(m, h+832)
	b = m.M
	a = m.StepsLeft
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	v = Fn1061(m, l2)
	b = m.M
	a = m.StepsLeft
	e = v
	goto a
f:
	m.StepsLeft = a - 1
	u = Fn1064(m, l3, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return u
e:
	i = 1
	j = 0
	if l2 == j {
		c = j
		goto b
	}
	o = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(i)
	k = base.I32_wrap_i64(o)
	if uint32(l2|i) < 65536 {
		c = k
		goto b
	}
	if base.I32_wrap_i64(int64(uint64(o)>>32)) != 0 {
		goto g
	}
	l = k
h:
	c = l
b:
	m.StepsLeft = a - 1
	d = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d-4))))
	n = 0
	if base.B2i32(t&3 == n)|base.B2i32(c == n) != 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), c)
c:
	m.StepsLeft = a
	return d
g:
	l = -1
	goto h
}
func Fn3851(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25405036
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != l0+28 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(g))) = d
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn3852(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25405036
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != l0+28 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(f))) = c
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn3885(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, h, f, b, i int32
	var d int64
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25341788
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	h = *(*int32)(unsafe.Add(a, uint32(g-12)))
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25406992
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25406972
	b = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 25769807874
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(f == e)
	m.StepsLeft = c - 1
	Fn804(m, l0+32)
	a = m.M
	c = m.StepsLeft
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25406936
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25406916
	m.StepsLeft = c
	return l0
}
func Fn3896(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, h, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25405084
	d = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if base.B2i32(4294967293 < uint32(d))|d&1 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+72)) = -2
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 25405068
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn3897(m, l0+56, h)
			b = m.M
			a = m.StepsLeft
			f = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = g
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn3898(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, i, g, h int32
	d = l0 - 32
	*(*int32)(unsafe.Add(b, uint32(d))) = 25405084
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(4294967293 < uint32(e))|e&1 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = -2
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25405068
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn3897(m, l0+24, i)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	} else {
	}
	m.StepsLeft = a
	return d
}
func Fn3899(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, g, f int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25405084
	d = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if base.B2i32(4294967293 < uint32(d))|d&1 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+72)) = -2
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 25405068
	e = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn3897(m, l0+56, g)
			b = m.M
			a = m.StepsLeft
			f = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3900(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, h, g int32
	d = l0 - 32
	*(*int32)(unsafe.Add(b, uint32(d))) = 25405084
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(4294967293 < uint32(e))|e&1 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = -2
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25405068
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(c)))
			m.StepsLeft = a - 1
			Fn3897(m, l0+24, h)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3986(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, e, n, o, p, h, q, c, i, r, s, j, t, k int32
	var f, u, v, w int32
	_ = p
	l = m.G0
	d = l - 16
	m.G0 = d
	g = 12
	e = d + g
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n-g)))
	m.StepsLeft = b - 1
	p = Fn805(m, e, l0+o+28)
	a = m.M
	b = m.StepsLeft
	h = 25946928
	q = m.G0
	c = q - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[48]))))
	if r != -1 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	j = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(j) < uint32((t-k)>>2) {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn659(m, l0, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn651(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, h, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	m.G0 = c + 16
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if f != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3995(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, e, j, k, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 12
	b = g + h*d
	i = *(*int32)(unsafe.Add(a, uint32(b-d)))
	e = *(*int32)(unsafe.Add(a, uint32(b-8)))
	switch e {
	case 0:
		goto b
	case 1:
		f = e
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return f + i
b:
	j = *(*int32)(unsafe.Add(a, uint32(b-4)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f = k
	goto a
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, e, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 9 < uint32(c) {
		goto a
	}
	if int32(1)<<(uint(c)%32)&943 != 0 {
		goto c
	}
	if c != 4 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = f
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, l1, l2, l3-1, l4, l5)
	a = m.M
	b = m.StepsLeft
a:
	if l2 != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if i != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
b:
	m.StepsLeft = b
	return
c:
	d = l0
	goto d
}
func Fn4018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if 9 < uint32(c) {
		goto a
	}
	if int32(1)<<(uint(c)%32)&943 != 0 {
		goto b
	}
	if c != 4 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = f
c:
	e = *(*int32)(unsafe.Add(b, uint32(d)+40))
	g = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, l1, l2, l3, l4, l5-1)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	d = l0
	goto c
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g int32
	if l5 != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, l1, l2, l3-1, l4, l5)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if g != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
a:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 1 {
		goto a
	}
	goto b
	goto b
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	c := m.M
	var g, b, d, e, f, h int32
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	if l3 < g {
		b = l3*12 + l1 + 13
		d = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = 1
			*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(e)
			f = d + e
			h = *(*int32)(unsafe.Add(c, uint32(l1)))
			if f < h {
				b = b + 12
				d = f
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
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, l1, l2, l3-1, l4, l5)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
		if h != 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+l5<<2)+28)) = l4
		}
	}
	m.StepsLeft = b
	return
}
func Fn4071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, c, h, i, j, k, l int32
	_ = l
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l1, d)
	b = m.M
	a = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if g == 1 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
		h = *(*int32)(unsafe.Add(b, uint32(c)+4))
		m.StepsLeft = a - 1
		i = Fn3887(m, h, 8539853, 2)
		b = m.M
		a = m.StepsLeft
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		m.StepsLeft = a - 1
		k = Fn658(m, i, j)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		l = Fn3887(m, k, 8478658, 1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4127(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, f, j int32
	_ = i
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(g)+20))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c < h {
		e = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			i = Fn3887(m, d, 8629912, 2)
			b = m.M
			a = m.StepsLeft
			f = e + 1
			j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if f < j {
				e = f
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return d
}
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, k, h, i, l, e, n, o, f, p, q, r, j, s, c int32
	d = 0
	if l1 < d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if k <= 0 {
		c = d
		goto a
	}
	h = 0
	i = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	e = *(*int32)(unsafe.Add(b, uint32(l+h)))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a - 1
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, e, l1-1)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+32))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	if 0 < r {
		c = f
		goto a
	}
	j = i + 1
	s = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if j < s {
		h = h + 4
		i = j
		goto b
	}
	c = f
a:
	m.StepsLeft = a
	return c
}
func Fn4149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, f, h, l, i, n, o, g, j, p, c int32
	d = 0
	if l1 < d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if k <= 0 {
		c = 1
		goto a
	}
	f = 0
	h = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	i = *(*int32)(unsafe.Add(b, uint32(l+f)))
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a - 1
	g = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, l1-1)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		c = g
		goto a
	}
	j = h + 1
	p = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if j < p {
		f = f + 4
		h = j
		goto b
	}
	c = g
a:
	m.StepsLeft = a
	return c
}
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, f, h, l, i, n, o, g, j, p, c int32
	d = 0
	if l1 < d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if k <= 0 {
		c = 1
		goto a
	}
	f = 0
	h = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	i = *(*int32)(unsafe.Add(b, uint32(l+f)))
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+24))
	m.StepsLeft = a - 1
	g = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, l1-1)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		c = g
		goto a
	}
	j = h + 1
	p = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if j < p {
		f = f + 4
		h = j
		goto b
	}
	c = g
a:
	m.StepsLeft = a
	return c
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, e, h, i, j, d int32
	c = 0
	if l1 < c {
		d = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		if f&1 == 0 {
			d = c
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			if g != 0 {
				d = c
			} else {
				e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
				h = *(*int32)(unsafe.Add(b, uint32(e)))
				i = *(*int32)(unsafe.Add(b, uint32(h)+20))
				m.StepsLeft = a - 1
				j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, l1-1)
				b = m.M
				a = m.StepsLeft
				d = j
			}
		}
	}
	m.StepsLeft = a
	return d
}
func Fn4179(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, k, f, g, l, h, d, n int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+244))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		g = 8539565
	} else {
		g = 8637602
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	l = m.G0
	h = 16
	d = l - h
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	m.StepsLeft = a - 1
	n = Fn1052(m, 25926168, 8630824, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + h
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, f, d, j, g, k, l int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l2 == 1 {
		e = 8422453
	} else {
		e = 8637602
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	m.StepsLeft = a - 1
	j = Fn1052(m, 25926168, 8632662, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+224))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8632764, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+20))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633028, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+240))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8632803, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+248))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633063, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+252))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633820, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+52))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633774, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+56))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	i = Fn1052(m, 25926168, 8633126, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+76))
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, k, e, l, g, n, h, f, o, i, p, q int32
	_, _ = l, o
	j = m.G0
	c = j - 32
	m.G0 = c
	d = 16
	*(*int32)(unsafe.Add(a, uint32(c+d))) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = m.G0
	e = k - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	m.StepsLeft = b - 1
	l = Fn1052(m, 25926168, 8629793, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + d
	m.StepsLeft = b - 1
	Fn4207(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	g = 0
	n = m.G0
	h = 16
	f = n - h
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	m.StepsLeft = b - 1
	o = Fn1052(m, 25926168, 8634364, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+100))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, i, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, f, d, j, g, k, l int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		e = 8521766
	} else {
		e = 8521758
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	j = Fn1052(m, 25926168, 8633719, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, g, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn4215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, e, f, j, g, d, k, h, l, n int32
	_ = k
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		e = 8518736
	} else {
		e = 8518732
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l2 != 0 {
		f = 8521766
	} else {
		f = 8521758
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	j = m.G0
	g = 16
	d = j - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	m.StepsLeft = c - 1
	k = Fn1052(m, 25926168, 8633651, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+64))
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32))(m, h, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633863, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+172))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8637278, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+176))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	m.StepsLeft = b - 1
	i = Fn1052(m, 25926168, 8633952, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	i = Fn1052(m, 25926168, 8633907, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+200))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, f, j, k int32
	_ = i
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = m.G0
	e = h - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	m.StepsLeft = b - 1
	i = Fn1052(m, 25926168, 8634005, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+192))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn4242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, e, h, i int32
	var f int64
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+260))
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + d
	m.StepsLeft = b
	return
}
func Fn4252(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l0 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 42, 43, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64:
		a = 1
		goto a
	default:
	case 65, 66, 67, 68, 69, 70, 71:
		goto b
	}
	a = 0
a:
	return a
b:
	return l1
}
func Fn4312(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, n, e, o, f, g, p, q, h, r, s, i, t, u int32
	var v, w, d, x, y, j, z int32
	_, _, _, _ = l, n, x, z
	k = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn8674(m, 25953144)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, _consts[52]))
	n = base.B2i32(128 < c)
	if 128 < c {
		e = 28
	} else {
		e = 0
	}
	if 128 < c {
		o = m.G1
		f = 40
		*(*int32)(unsafe.Add(b, uint32(o+f))) = e
		g = 8529987
		p = m.G1
		q = *(*int32)(unsafe.Add(b, uint32(p+f)))
		m.StepsLeft = a - 1
		h = Fn927(m, q)
		b = m.M
		a = m.StepsLeft
		r = *(*int32)(unsafe.Add(b, _consts[53]))
		if r < 0 {
			i = 0
		} else {
			m.StepsLeft = a - 1
			s = Fn1027(m, 25925896)
			b = m.M
			a = m.StepsLeft
			i = s
		}
		t = *(*int32)(unsafe.Add(b, _consts[54]))
		u = *(*int32)(unsafe.Add(b, _consts[55]))
		v = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
		if v == 0 {
		} else {
			m.StepsLeft = a - 1
			w = Fn1018(m, g)
			b = m.M
			a = m.StepsLeft
			d = 25925896
			m.StepsLeft = a - 1
			x = Fn985(m, g, w, 1, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn976(m, 58, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn976(m, 32, d)
			b = m.M
			a = m.StepsLeft
		}
		m.StepsLeft = a - 1
		y = Fn1018(m, h)
		b = m.M
		a = m.StepsLeft
		j = 25925896
		m.StepsLeft = a - 1
		z = Fn985(m, h, y, 1, j)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn976(m, 10, j)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[55])) = u
		*(*int32)(unsafe.Add(b, _consts[54])) = t
		if base.B2i32(i == 0) == 0 {
			m.StepsLeft = a - 1
			Fn1028(m, 25925896)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return
	}
}
func Fn4313(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, n, e, o, f, g, p, q, h, r, s, i, t, u int32
	var v, w, d, x, y, j, z int32
	_, _, _, _ = l, n, x, z
	k = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if k != 0 {
		m.StepsLeft = a - 1
		l = Fn8674(m, 25953328)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, _consts[58]))
	n = base.B2i32(128 < c)
	if 128 < c {
		e = 28
	} else {
		e = 0
	}
	if 128 < c {
		o = m.G1
		f = 40
		*(*int32)(unsafe.Add(b, uint32(o+f))) = e
		g = 8529987
		p = m.G1
		q = *(*int32)(unsafe.Add(b, uint32(p+f)))
		m.StepsLeft = a - 1
		h = Fn927(m, q)
		b = m.M
		a = m.StepsLeft
		r = *(*int32)(unsafe.Add(b, _consts[53]))
		if r < 0 {
			i = 0
		} else {
			m.StepsLeft = a - 1
			s = Fn1027(m, 25925896)
			b = m.M
			a = m.StepsLeft
			i = s
		}
		t = *(*int32)(unsafe.Add(b, _consts[54]))
		u = *(*int32)(unsafe.Add(b, _consts[55]))
		v = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
		if v == 0 {
		} else {
			m.StepsLeft = a - 1
			w = Fn1018(m, g)
			b = m.M
			a = m.StepsLeft
			d = 25925896
			m.StepsLeft = a - 1
			x = Fn985(m, g, w, 1, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn976(m, 58, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn976(m, 32, d)
			b = m.M
			a = m.StepsLeft
		}
		m.StepsLeft = a - 1
		y = Fn1018(m, h)
		b = m.M
		a = m.StepsLeft
		j = 25925896
		m.StepsLeft = a - 1
		z = Fn985(m, h, y, 1, j)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn976(m, 10, j)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[55])) = u
		*(*int32)(unsafe.Add(b, _consts[54])) = t
		if base.B2i32(i == 0) == 0 {
			m.StepsLeft = a - 1
			Fn1028(m, 25925896)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return
	}
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, g, h, i, j, k, e, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 != d {
		c = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+8))))
			if f != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				h = *(*int32)(unsafe.Add(a, uint32(c)+16))
				m.StepsLeft = b - 1
				Fn4907(m, g, c, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(l2))) = i
			j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
			k = j - 1
			*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(k)
			e = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if e != l0 {
				c = e
				continue
			}
			break
			break
		}
	} else {
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	n = l & 191
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(n)
	m.StepsLeft = b
	return
}
func Fn4335(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25412100
	c = *(*int32)(unsafe.Add(b, uint32(l0)+228))
	if c != l0+240 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if d != l0+96 {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e != l0+28 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	m.StepsLeft = a
	return l0
}
func Fn4336(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25412100
	c = *(*int32)(unsafe.Add(b, uint32(l0)+228))
	if c != l0+240 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if d != l0+96 {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e != l0+28 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+48))
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, l0+100, 8537855)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if h != e {
		*(*int32)(unsafe.Add(b, _consts[0])) = 8591038
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
}
func Fn4358(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25412844
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(g))) = d
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn4362(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if d == 0 {
	} else {
		m.StepsLeft = a - 1
		Fn4913(m, d)
		b = m.M
		a = m.StepsLeft
		g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		m.StepsLeft = a - 1
		Fn4913(m, g)
		b = m.M
		a = m.StepsLeft
		h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
		if h == 1 {
			i = *(*int32)(unsafe.Add(b, uint32(l0)+44))
			m.StepsLeft = a - 1
			Fn964(m, i)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		c = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+44)) = c
		e = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		*(*int32)(unsafe.Add(b, uint32(l0)+52)) = c
		if e == c {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn964(m, f)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, e, h, i int32
	_ = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 12 {
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 12
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	if d != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(e)
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	i = Fn985(m, 8634576, 31, 1, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[59])) = e
	m.StepsLeft = b
	return
}
func Fn4369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	if base.B2i32(uint32(b) <= uint32(l0))&base.B2i32(uint32(l0+l1) <= uint32(b+146800640)) == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8611925
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	e = c - d
	b = e & l0
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if base.B2i32(uint32(f) <= uint32(b))&base.B2i32(uint32((l0+l1+d+(b^-1))&e+b) <= uint32(f+146800640)) == c {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8587849
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8611950
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4372(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25412844
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(f))) = c
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, s, t, u, k, v, p, q, w, i, x, y, e, z, c int32
	var f, j, A, l, B, C, D, E, F, G, H, I, J, K, n, L int32
	var g, N, O int32
	var d, o int64
	r = m.G0
	h = r - 16
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(uint32(t)>>7)) | -541165879296
	u = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(q) <= uint32(k) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	e = y + k<<3
	z = m.G0
	c = z - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(d) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(d)
	j = f & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+32))
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if B == 0 {
		goto b
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(C)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if D == 1 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, I, f, K)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if n == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(d) {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, n, n, c+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
d:
	w = m.G0
	i = w - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	m.StepsLeft = b - 1
	x = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if F != H {
		goto b
	}
	goto f
c:
	if uint64(d) < 18446743571198377984 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if N != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if e == O {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1413(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if L != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto a
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, h, s, t, k, u, p, q, v, i, w, x, e, y, c, f int32
	var j, z, l, A, B, C, D, E, F, G, H, I, J, n, K, g int32
	var L, N int32
	var O, d, o int64
	r = m.G0
	h = r - 16
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	O = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O&4294967292 | -498216206336
	t = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	k = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(q) <= uint32(k) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	e = x + k<<3
	y = m.G0
	c = y - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(d) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(d)
	j = f & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+32))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if A == 0 {
		goto b
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(B)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if C == 1 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, H, f, J)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	if uint64(o) < 18446743571198377984 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if n == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(d) {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, n, n, c+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
d:
	v = m.G0
	i = v - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	m.StepsLeft = b - 1
	w = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+68))
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if E != G {
		goto b
	}
	goto f
c:
	if uint64(d) < 18446743571198377984 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if L != 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if e == N {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1413(m, g, c+12)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d)&-1048576)))
	if K != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto a
}
func Fn4485(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, f, c, g, h, k, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25415388
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = 0
			if g != 0 {
				m.StepsLeft = a - 1
				Fn1062(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = c + 4
			if uint32(h) < uint32(d+f<<2) {
				c = h
				continue
			}
			break
			break
		}
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		e = k
	} else {
		e = d
	}
	if e != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = i
		e = d << 2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			if f != 0 {
				m.StepsLeft = a - 1
				Fn4486(m, f, l1)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			g = 4
			h = e - g
			if h != 0 {
				c = c + g
				e = h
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
func Fn4710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, T, w, d, U, x, e, V, y, f, W, z, g, k, l int32
	var c, A, B, C, n, o, X, Y, D, p, E, F, q, r, Z, aa int32
	var G, H, I, J, s, t, ab, ac, K, L, N, O, u, v, ad, ae int32
	var P, Q, R, h, S int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i == j {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T&16 != 0 {
		d = i
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn5955(m, i, l0)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		d = w
		goto c
	}
	m.StepsLeft = a
	return 0
e:
	S = 0
f:
	*(*uint8)(unsafe.Add(b, uint32(l3))) = uint8(S)
	m.StepsLeft = a
	return 1
c:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U&16 != 0 {
		e = j
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn5955(m, j, l0)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		e = x
		goto d
	}
	m.StepsLeft = a
	return 0
d:
	V = *(*int32)(unsafe.Add(b, uint32(e)+8))
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	if y&64 != 0 {
		goto g
	}
	f = V
h:
	W = *(*int32)(unsafe.Add(b, uint32(d)+8))
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	if z&64 != 0 {
		goto i
	}
	g = W
j:
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(k) < uint32(l) {
		goto k
	}
	c = l
l:
	A = 1024
	B = y & A
	if z&A != 0 {
		goto m
	}
	if B != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	O = c
	u = f
	v = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	P = ad - ae
	if P != 0 {
		h = P
		goto b
	}
	Q = 2
	R = O - 1
	if R != 0 {
		O = R
		u = u + Q
		v = v + Q
		goto o
	}
a:
	h = l - k
b:
	S = int32(uint32(h) >> 31)
	goto f
g:
	f = e + 8
	goto h
i:
	g = d + 8
	goto j
k:
	c = k
	goto l
m:
	if B != 0 {
		goto p
	}
	if c == 0 {
		goto a
	}
	F = c
	q = f
	r = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	G = Z - aa
	if G != 0 {
		h = G
		goto b
	}
	H = 1
	I = F - H
	if I != 0 {
		F = I
		q = q + 2
		r = r + H
		goto q
	}
	goto a
p:
	if c == 0 {
		goto a
	}
	C = c
	n = f
	o = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	D = X - Y
	if D != 0 {
		h = D
		goto b
	}
	p = 1
	E = C - p
	if E != 0 {
		C = E
		n = n + p
		o = o + p
		goto r
	}
	goto a
n:
	if c == 0 {
		goto a
	}
	J = c
	s = f
	t = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	K = ab - ac
	if K != 0 {
		h = K
		goto b
	}
	L = 1
	N = J - L
	if N != 0 {
		J = N
		s = s + L
		t = t + 2
		goto s
	}
	goto a
	goto a
}
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, T, w, d, U, x, e, V, y, f, W, z, g, k, l int32
	var c, A, B, C, n, o, X, Y, D, p, E, F, q, r, Z, aa int32
	var G, H, I, J, s, t, ab, ac, K, L, N, O, u, v, ad, ae int32
	var P, Q, R, h, S int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i != j {
		goto e
	}
	S = 1
f:
	*(*uint8)(unsafe.Add(b, uint32(l3))) = uint8(S)
	m.StepsLeft = a
	return 1
e:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T&16 != 0 {
		d = i
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn5955(m, i, l0)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		d = w
		goto c
	}
	m.StepsLeft = a
	return 0
c:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U&16 != 0 {
		e = j
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn5955(m, j, l0)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		e = x
		goto d
	}
	m.StepsLeft = a
	return 0
d:
	V = *(*int32)(unsafe.Add(b, uint32(e)+8))
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	if y&64 != 0 {
		goto g
	}
	f = V
h:
	W = *(*int32)(unsafe.Add(b, uint32(d)+8))
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	if z&64 != 0 {
		goto i
	}
	g = W
j:
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(k) < uint32(l) {
		goto k
	}
	c = l
l:
	A = 1024
	B = y & A
	if z&A != 0 {
		goto m
	}
	if B != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	O = c
	u = f
	v = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	P = ad - ae
	if P != 0 {
		h = P
		goto b
	}
	Q = 2
	R = O - 1
	if R != 0 {
		O = R
		u = u + Q
		v = v + Q
		goto o
	}
a:
	h = l - k
b:
	S = base.B2i32(0 <= h)
	goto f
g:
	f = e + 8
	goto h
i:
	g = d + 8
	goto j
k:
	c = k
	goto l
m:
	if B != 0 {
		goto p
	}
	if c == 0 {
		goto a
	}
	F = c
	q = f
	r = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	G = Z - aa
	if G != 0 {
		h = G
		goto b
	}
	H = 1
	I = F - H
	if I != 0 {
		F = I
		q = q + 2
		r = r + H
		goto q
	}
	goto a
p:
	if c == 0 {
		goto a
	}
	C = c
	n = f
	o = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	D = X - Y
	if D != 0 {
		h = D
		goto b
	}
	p = 1
	E = C - p
	if E != 0 {
		C = E
		n = n + p
		o = o + p
		goto r
	}
	goto a
n:
	if c == 0 {
		goto a
	}
	J = c
	s = f
	t = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	K = ab - ac
	if K != 0 {
		h = K
		goto b
	}
	L = 1
	N = J - L
	if N != 0 {
		J = N
		s = s + L
		t = t + 2
		goto s
	}
	goto a
	goto a
}
func Fn4717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, f, g, h, i, j, k, c int32
	b = 1
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	f = e & -4
	switch e&3 - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	if g&64 != 0 {
		goto a
	}
	c = b
b:
	m.StepsLeft = a
	return c
c:
	e = l1 | b
	goto d
a:
	m.StepsLeft = a - 1
	k = Fn2475(m, l0, e)
	d = m.M
	a = m.StepsLeft
	c = k
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(d, uint32(f)+1)))
	if j != 1 {
		c = b
		goto b
	}
	goto a
g:
	i = int32(*(*uint8)(unsafe.Add(d, uint32(f)+24)))
	if i&2 != 0 {
		goto a
	}
	c = b
	goto b
e:
	h = int32(*(*uint8)(unsafe.Add(d, uint32(f)+32)))
	if h&64 != 0 {
		goto a
	}
	c = b
	goto b
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, g, h int32
	var c int64
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+306)))
	c = *(*int64)(unsafe.Add(b, uint32(l2+16)))
	d = 0
	if base.B2i32(f|base.B2i32(c&32 == 0) == d)&base.B2i32(c&528 != 16) == d {
		m.StepsLeft = a - 1
		Fn11176(m, l0, l1, l2, base.I32_wrap_i64(c), 6, 58)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn11171(m, l0, l1, 13, 25)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l2+32)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+8))
	h = *(*int32)(unsafe.Add(b, uint32(g+16)))
	m.StepsLeft = a - 1
	Fn11176(m, l0, l1, e, h, 9, 59)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4843(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, g, d, h, a int32
	var e int64
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f-16))))
	if g&8 != 0 {
		a = c
	} else {
		e = *(*int64)(unsafe.Add(b, uint32(l0+16)))
		if e&-4294967296 == -515396075520 {
			a = c
		} else {
			d = base.I32_wrap_i64(e)
			if d == 0 {
				a = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(b, uint32(d+40))))
				a = int32(uint32(h&8) >> 3)
			}
		}
	}
	return a
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		d = l0 + 12
		g = *(*int32)(unsafe.Add(b, uint32(l1)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+48))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, d, 8461967)
		b = m.M
		a = m.StepsLeft
		i = *(*int32)(unsafe.Add(b, uint32(d)))
		m.StepsLeft = a - 1
		Fn4921(m, i, l1)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn4952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if b == 2 {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if int32(uint32(c)>>(uint(l1)%32))&1 == 0 {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8613398
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8598365
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch e - b {
	case 0:
		d = b
		goto a
	case 1:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	d = int32(uint32(f)>>(uint(l1)%32)) & 1
	goto a
}
func Fn5072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, e, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn5060(m, l0, l1, l2, c+15)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
		if h == 1 {
			i = 2
			*(*uint8)(unsafe.Add(b, uint32(l4)+4)) = uint8(i)
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			f = j
		} else {
			e = 0
			*(*uint8)(unsafe.Add(b, uint32(l4)+4)) = uint8(e)
			f = e
		}
		*(*int32)(unsafe.Add(b, uint32(l3))) = f
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return d
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, d, a, e, h, f int32
	var i int64
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l2 + d
	i = *(*int64)(unsafe.Add(c, uint32(l2)+8))
	e = base.B2i32(i == -506806140923)
	*(*uint8)(unsafe.Add(c, uint32(a)+12)) = uint8(e)
	if e == 0 {
		*(*int32)(unsafe.Add(c, uint32(a))) = 8394631
		m.StepsLeft = b - 1
		Fn11038(m, l0, 50, a, 1)
		c = m.M
		b = m.StepsLeft
		f = 0
	} else {
		m.StepsLeft = b - 1
		h = Fn5110(m, l0, a+4, 8394631)
		c = m.M
		b = m.StepsLeft
		f = h
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn5113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e int64
	var d, i, j, c, f, k, l, n, o, g, h int32
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	if e&-4294967296 == -498216206336 {
		d = base.I32_wrap_i64(e)
		i = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
		if i&1 != 0 {
			j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
			c = j & -8
		} else {
			c = d
		}
		f = c & -1048576
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(f)+4))
			m.StepsLeft = b - 1
			n = Fn6878(m, c, l+5824)
			a = m.M
			b = m.StepsLeft
			g = n
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
			g = o
		}
		h = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(g))%64)&19993770695056 != 0)
	} else {
		h = 1
	}
	m.StepsLeft = b
	return h
}
func Fn5114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, g, e, h, i, j, k int32
	var l int64
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(g+d)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	i = Fn1120(m, l1, b+e, l3)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + d
	m.StepsLeft = c
	return i
}
func Fn5116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, d, j, f, k, l, n, g, o, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(d == 25515568)|base.B2i32(d == 25515592) != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if j&48 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	h = base.B2i32(o != 0)
d:
	m.StepsLeft = b
	return h
a:
	h = 1
	goto d
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+132))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return n
c:
	m.StepsLeft = b
	return 0
}
func Fn5139(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, j, k, l, e, f, g, n, o, p, h, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if d == c {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+112))
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
		l = *(*int32)(unsafe.Add(a, uint32(k)+448))
		m.StepsLeft = b
		return l
	}
	e = d - c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n == 1 {
		m.StepsLeft = b - 1
		o = Fn6720(m, g, c+f, e)
		a = m.M
		b = m.StepsLeft
		h = o
	} else {
		m.StepsLeft = b - 1
		p = Fn6721(m, g, f+c<<1, e)
		a = m.M
		b = m.StepsLeft
		h = p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	m.StepsLeft = b
	return h
}
func Fn5249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, g, e, c, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = b + 8
	if e != 0 {
		goto d
	}
	c = 4
e:
	if c != 0 {
		goto f
	}
	f = 4
g:
	h = *(*int32)(unsafe.Add(a, uint32(d<<2+f)))
	return h & -8
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) < uint32(g) {
		goto c
	}
	goto b
d:
	c = e
	goto e
f:
	f = c
	goto g
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, f, g, h, e, i, a int32
	c = l1 & 7
	if c == 0 {
		goto b
	}
	e = 1
	if l1&e != 0 {
		a = e
		goto a
	}
	if c != 4 {
		a = 0
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1&-8)+4))
	a = base.B2i32(i == 1)
a:
	return a
b:
	d = 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if f&2 != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+1004))
	if g == l1 {
		a = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	return base.B2i32(h == l1)
}
func Fn5293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, i, j, k, f, b int32
	var g, h int64
	c = 0
	g = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if g&8 == 0 {
		b = c
	} else {
		d = base.I32_wrap_i64(g)
		e = 0
		if base.B2i32(d&16 == e)|base.B2i32(d&96 == e) != 0 {
			b = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
			k = *(*int32)(unsafe.Add(a, uint32(j)+364))
			h = *(*int64)(unsafe.Add(a, uint32(l1+48)))
			if h&-4294967296 == -489626271744 {
				f = base.I32_wrap_i64(h)
			} else {
				f = 0
			}
			b = base.B2i32(k == f)
		}
	}
	return b
}
func Fn5294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, l, g, n, u, v, w, o, x, c, y, p, q, f, z int32
	var h, e, i, A, B, r, s, C, D, E, F, G, H, j, k int32
	t = m.G0
	d = t - 16
	m.G0 = d
	if l1 < 0 {
		l = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 33, l, 1)
		a = m.M
		b = m.StepsLeft
		k = l
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
		g = d + 12
		m.StepsLeft = b - 1
		Fn5282(m, d+4, l0, l1, 8637760)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(d)+4))
		u = *(*int32)(unsafe.Add(a, uint32(d)+12))
		v = *(*int32)(unsafe.Add(a, uint32(u)+88))
		w = *(*int32)(unsafe.Add(a, uint32(v)+796))
		if w == 0 {
			k = n
		} else {
			o = 0
			x = m.G0
			c = x - 16
			m.G0 = c
			y = *(*int32)(unsafe.Add(a, uint32(g)))
			p = *(*int32)(unsafe.Add(a, uint32(y)+88))
			q = *(*int32)(unsafe.Add(a, uint32(p)+248))
			*(*int32)(unsafe.Add(a, uint32(p)+248)) = o
			if q == o {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(g)))
				z = *(*int32)(unsafe.Add(a, uint32(f)+1100))
				if 1 < z {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(f)+160))
					*(*int32)(unsafe.Add(a, uint32(f)+160)) = h + 1
					e = *(*int32)(unsafe.Add(a, uint32(g)))
					i = *(*int32)(unsafe.Add(a, uint32(e)+84))
					A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1304)))
					if A != 0 {
						j = h
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(e)+1100))
						if B == 4 {
							j = h
						} else {
							r = 1
							*(*uint8)(unsafe.Add(a, uint32(i)+1304)) = uint8(r)
							s = 12
							*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + s
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
							C = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + 4
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
							D = *(*int32)(unsafe.Add(a, uint32(e)+88))
							m.StepsLeft = b - 1
							Fn5501(m, D, e, c+s)
							a = m.M
							b = m.StepsLeft
							E = *(*int32)(unsafe.Add(a, uint32(c)+4))
							F = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(E))) = F
							G = 0
							*(*uint8)(unsafe.Add(a, uint32(i)+1304)) = uint8(G)
							H = *(*int32)(unsafe.Add(a, uint32(f)+160))
							j = H - r
						}
					}
					*(*int32)(unsafe.Add(a, uint32(f)+160)) = j
				}
			}
			m.G0 = c + 16
			k = n
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return k
}
func Fn5351(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, H int64
	var I, g, J, o, p, K, h, L, k, i, N, l, q, r, O, s int32
	var t, P, Q, R, b, u, S, v, j, e, T, w, x, U, y, z int32
	var V, A, B, C, n, D, d, E, W, X, F, Y, Z, G int32
	_ = I
	f = l1
	I = base.B2i32(uint64(f) < 4294967296)
	if uint64(f) < 4294967296 {
		goto e
	}
	g = 2
f:
	if 32769 <= uint32(g) {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if 0 < uint32(L) {
		goto h
	}
	m.StepsLeft = c - 1
	R = Fn3396(m, l0, 42)
	a = m.M
	c = m.StepsLeft
	b = R
a:
	if b != 0 {
		goto i
	}
j:
	D = 0
k:
	d = D
b:
	if d == 0 {
		goto d
	}
	E = d + 8
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(X) < 3 {
		goto l
	}
	F = W
m:
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(f)
	if uint64(f) < 4294967296 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Z) < 3 {
		goto n
	}
	G = Y
o:
	H = int64(uint64(f) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(G)+4)) = uint32(H)
d:
	m.StepsLeft = c
	return d
e:
	g = 1
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = J + o
	p = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 695, p)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = K - o
	d = p
	goto b
h:
	k = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	q = l + 24
	if !(uint32(q) <= uint32(N)) {
		m.StepsLeft = c - 1
		Q = Fn3395(m, l0, 1, 42, 16, k)
		a = m.M
		c = m.StepsLeft
		b = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = k | r
	O = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	s = O + r
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = s
	t = l + 8
	if s != 200 {
		b = t
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = k
	b = t
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l2 != 0 {
		goto p
	}
	u = 0
q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(u))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if uint32(g) < 3 {
		D = b
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = *(*int32)(unsafe.Add(a, uint32(b&-1048576)))
	j = (g<<2 + 7) & 524280
	if base.B2i32(v == 0)|base.B2i32(1024 < uint32(j)) != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = w + j
	if uint32(T) < uint32(x) {
		goto r
	}
	A = w
	B = x
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	d = b
	goto b
p:
	u = 8
	goto q
c:
	m.StepsLeft = c - 1
	C = Fn3406(m, S+996, j, base.B2i32(v != 0))
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b))), uint32(n))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto j
r:
	m.StepsLeft = c - 1
	U = Fn3680(m, e)
	a = m.M
	c = m.StepsLeft
	if U != 99 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = y + j
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(V) < uint32(z) {
		goto c
	}
	A = y
	B = z
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	d = b
	goto b
l:
	F = E
	goto m
n:
	G = E
	goto o
}
func Fn5379(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, g, c, h int32
	var e, i, d, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 3 {
		c = l0 + 8
	} else {
		c = g
	}
	e = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	if b != 1 {
		i = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		d = i<<32 | e
	} else {
		d = e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h&8 != 0 {
		f = 0 - d
	} else {
		f = d
	}
	return f
}
func Fn5418(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, c, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25455728
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e == 1 {
		goto b
	}
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == l0+12 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5417(m, l0, d+88)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k, l, n int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	d = 37
	m.StepsLeft = a - 1
	e = Fn1014(m, l1, d)
	b = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h == d {
		f = e
	} else {
		f = 0
	}
	if f == 0 {
		m.StepsLeft = a - 1
		i = Fn1018(m, l1)
		b = m.M
		a = m.StepsLeft
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		k = *(*int32)(unsafe.Add(b, uint32(j)))
		m.StepsLeft = a - 1
		m.T0[k].(func(*base.Module, int32, int32, int32))(m, l0, l1, i)
		b = m.M
		a = m.StepsLeft
	} else {
		l = *(*int32)(unsafe.Add(b, uint32(c)))
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 25455972
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
		m.StepsLeft = a - 1
		n = Fn10906(m, c+4, l1, l)
		b = m.M
		a = m.StepsLeft
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn5446(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, h, e int32
	m.StepsLeft = b - 1
	c = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+44))
		m.StepsLeft = b - 1
		m.T0[g].(func(*base.Module, int32))(m, l0)
		a = m.M
		b = m.StepsLeft
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if d == 0 {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
			if h&1 == 0 {
			} else {
				m.StepsLeft = b - 1
				Fn6684(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 64
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(e)
	}
	m.StepsLeft = b
	return base.B2i32(c != 0)
}
func Fn5449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k int32
	d = l2
	e = m.G0
	c = e - 32
	m.G0 = c
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		m.T0[g].(func(*base.Module, int32, int32))(m, l0, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25455992
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5444(m, c+12, i, l1)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+12))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32, int32))(m, l0, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, b, i, j, k, e, l, f, g, n int32
	_ = l
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	k = m.G0
	e = k - d
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	m.StepsLeft = c - 1
	l = Fn996(m, j, i, 8451535, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) < uint32(l2) {
		g = f
	} else {
		g = l2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + g
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, i, C, e, j, D, d, k, E, c, l, F, f, n, g, o int32
	var h, G, H, I, J, K, p, L, N, O, q, P, r, Q, s, t int32
	var u, v, w, x, y int32
	var z, A int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2056
	i = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	e = C
	j = i * 48
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == D {
		goto d
	}
e:
	x = 48
	y = j - x
	if y != 0 {
		e = e + x
		j = y
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	d = e + 20
	k = 8503668
	E = m.G0
	c = E - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	f = F
	n = l * 12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o&3 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int64)(unsafe.Add(a, uint32(h)+88))
	if G != base.I32_wrap_i64(z) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if H != base.I32_wrap_i64(int64(uint64(z)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, c+16)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	if K == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if p == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if N < 4 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int64)(unsafe.Add(a, uint32(O+24)))
	if A&-4294967296 == -523986010112 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A))+60))
	if q != 0 {
		goto i
	}
	r = 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, p, 4, 8451795, c)
	a = m.M
	b = m.StepsLeft
a:
	s = 12
	t = n - s
	if t != 0 {
		f = f + s
		n = t
		goto g
	}
f:
	u = 1
	m.StepsLeft = b - 1
	Fn4917(m, l1, d, u, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + 32
	if v != w {
		goto k
	}
l:
	m.G0 = c + 32
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto m
i:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	r = P
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto l
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if e != 0 {
		c = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+1008))
		if f != 0 {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)+1016))
			if g != 0 {
				c = d
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+1024))
				if h != 0 {
					c = d
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(b)+1032))
					if i != 0 {
						c = d
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(b)+1040))
						c = base.B2i32(j == 0)
					}
				}
			}
		}
	}
	return c
}
func Fn5540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, d, i, e, j, k, l, n, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	h = *(*int32)(unsafe.Add(a, uint32(g+56)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = i - 16
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j != 0 {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if k != 0 {
			b = c
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
			b = base.B2i32(n&4 == 0)
		}
	}
	return b
}
func Fn5542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, j, d, k, e, c, l, h, n, o, i, p, q, r, s int32
	var t, b int32
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	j = *(*int32)(unsafe.Add(a, uint32(g)+72))
	d = *(*int32)(unsafe.Add(a, uint32(j+56)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k == 0 {
		b = f
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d)+36))
		if e == 0 {
			b = f
		} else {
			c = 0
			l = *(*int32)(unsafe.Add(a, uint32(e)+12))
			h = l - 16
			n = *(*int32)(unsafe.Add(a, uint32(h)+4))
			if n != 0 {
				b = c
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(h)+8))
				if o != 0 {
					b = c
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(e)))
					p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
					if p&4 != 0 {
						b = c
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(i)))
						r = *(*int32)(unsafe.Add(a, uint32(q)+8))
						s = *(*int32)(unsafe.Add(a, uint32(d)+12))
						if r != s {
							b = c
						} else {
							t = *(*int32)(unsafe.Add(a, uint32(g)+1144))
							b = base.B2i32(t == 0)
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, f, d, c, j, g, k, l, h, n, o, p, q, r, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	i = *(*int32)(unsafe.Add(a, uint32(e)+72))
	f = *(*int32)(unsafe.Add(a, uint32(i+56)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if d == 0 {
		return 1
	}
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = j - 16
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k != 0 {
		b = c
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(g)+8))
		if l != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
			if n&4 != 0 {
				b = c
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(h)))
				p = *(*int32)(unsafe.Add(a, uint32(o)+8))
				q = *(*int32)(unsafe.Add(a, uint32(f)+12))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(e)+1144))
					b = base.B2i32(r == 0)
				}
			}
		}
	}
	return b
}
func Fn5559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, e, d, q int32
	_ = q
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.G0
	e = 16
	d = p - e
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	q = Fn1052(m, o, 8631141, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + e
	*(*int32)(unsafe.Add(a, _consts[0])) = 8594834
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < 2 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8468385)
		a = m.M
		b = m.StepsLeft
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if i != 0 {
			e = j
		} else {
			e = 0
		}
		if e == d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn5594(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d != 0 {
	} else {
		b = l0 + 4
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if c == b {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(e))) = c
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		}
	}
	return l0
}
func Fn5604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, d, j, k int32
	_ = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(int32(8)<<(uint(32-g)%32))))
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if i != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(j))) = d
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn5605(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, c, i, j int32
	_ = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		g = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(int32(8)<<(uint(32-f)%32))))
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if h != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(i))) = c
			j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, f, g, h, i, c, d, r, j, s, t, e, k int32
	var l int64
	n = m.G1
	o = *(*int32)(unsafe.Add(b, uint32(n+172)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+112))
	q = *(*int32)(unsafe.Add(b, uint32(p)+968))
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3511(m, l0+832)
	b = m.M
	a = m.StepsLeft
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto c
b:
	if e != 0 {
		k = e
		goto c
	}
	if l4 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6684(m, l4)
	b = m.M
	a = m.StepsLeft
	goto a
f:
	m.StepsLeft = a - 1
	t = Fn1061(m, l2)
	b = m.M
	a = m.StepsLeft
	e = t
	goto b
h:
	m.StepsLeft = a - 1
	s = Fn1064(m, l3, l2)
	b = m.M
	a = m.StepsLeft
	e = s
	goto b
g:
	f = 1
	g = 0
	if l2 == g {
		c = g
		goto d
	}
	l = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(f)
	h = base.I32_wrap_i64(l)
	if uint32(l2|f) < 65536 {
		c = h
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(l)>>32)) != 0 {
		goto i
	}
	i = h
j:
	c = i
d:
	m.StepsLeft = a - 1
	d = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d-4))))
	j = 0
	if base.B2i32(r&3 == j)|base.B2i32(c == j) != 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), c)
e:
	e = d
	goto b
i:
	i = -1
	goto j
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, p, e, f, g, h, c, d, q, i, r, s, j int32
	var k int64
	l = m.G1
	n = *(*int32)(unsafe.Add(b, uint32(l+172)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+112))
	p = *(*int32)(unsafe.Add(b, uint32(o)+968))
	if p != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3511(m, l0+832)
	b = m.M
	a = m.StepsLeft
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = 0
g:
	m.StepsLeft = a
	return j
d:
	m.StepsLeft = a - 1
	s = Fn1061(m, l2)
	b = m.M
	a = m.StepsLeft
	j = s
	goto g
f:
	m.StepsLeft = a - 1
	r = Fn1064(m, l3, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return r
e:
	e = 1
	f = 0
	if l2 == f {
		c = f
		goto a
	}
	k = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(e)
	g = base.I32_wrap_i64(k)
	if uint32(l2|e) < 65536 {
		c = g
		goto a
	}
	if base.I32_wrap_i64(int64(uint64(k)>>32)) != 0 {
		goto h
	}
	h = g
i:
	c = h
a:
	m.StepsLeft = a - 1
	d = Fn1061(m, c)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d-4))))
	i = 0
	if base.B2i32(q&3 == i)|base.B2i32(c == i) != 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), c)
b:
	m.StepsLeft = a
	return d
h:
	h = -1
	goto i
}
func Fn5639(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d int64
	var c, f, g, e, h, i, j int32
	d = *(*int64)(unsafe.Add(a, uint32(l1+72)))
	if d&-4294967296 == -523986010112 {
	} else {
		c = base.I32_wrap_i64(d) & -2
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+4))
			g = *(*int32)(unsafe.Add(a, uint32(f)+68))
			e = 1
			h = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4)), base.Ui32(e)))
			if h != e {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(g)+112))
				j = *(*int32)(unsafe.Add(a, uint32(i)+348))
				m.StepsLeft = b - 1
				m.T0[j].(func(*base.Module, int32))(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn5658(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25487764
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(e) < 4 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l0
}
func Fn5659(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int64)(unsafe.Add(a, uint32(c+72)))
	if d&-4294967296 != -523986010112 {
		b = base.I32_wrap_i64(d) & -2
	} else {
		b = 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+568))
	return base.B2i32(b == f) | base.B2i32(b == 25928760)
}
func Fn5672(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, h, i, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c&-4096)+4)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[67]))))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c&-1048576)+32))
		m.StepsLeft = a - 1
		i = Fn3419(m, h+996, d)
		b = m.M
		a = m.StepsLeft
		e = i
	} else {
		e = 0
	}
	m.StepsLeft = a
	return base.I64_extend_i32_u(e + g)
}
func Fn5687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, d, c, e, o, G, f, p, q, g, r, h, j, s, t, k int32
	var H, u, v, w, x, l, i, n, I, y, z, A, B, C, J, K int32
	var D, E, L, N, O int32
	var P int64
	F = m.G0
	d = F - 16
	m.G0 = d
	c = d + 4
	e = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if o != 0 {
		e = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+396))
	if G == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+392))
	p = -2
	q = l1 * -480352335
	if uint32(q) <= 1 {
		goto d
	}
	g = q & p
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	h = int32(uint32(g) >> (uint(r) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(f+h<<2)))
	if j == 0 {
		goto a
	}
	s = 32 - r
	if f != 0 {
		goto f
	}
	t = 0
g:
	k = f + t<<2
	if g == j&-2 {
		goto h
	}
i:
	u = -1
	v = int32(int64(u<<(uint(s)%32)) ^ int64(u))
	w = v & (h + 1)
	x = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	if x == 0 {
		goto a
	}
	l = 2
	i = w
	n = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == n&-2 {
		goto k
	}
l:
	y = (l + i) & v
	z = *(*int32)(unsafe.Add(a, uint32(f+y<<2)))
	if z != 0 {
		l = l + 1
		i = y
		n = z
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if K != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = p
	goto e
f:
	t = int32(1) << (uint(s) % 32)
	goto g
b:
	if uint32(B) < 2 {
		goto a
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(C)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(C)
	P = *(*int64)(unsafe.Add(a, uint32(k+A*12)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	goto m
h:
	H = *(*int32)(unsafe.Add(a, uint32(k+h*12)))
	if H == l1 {
		A = h
		B = j
		goto b
	}
	goto i
k:
	I = *(*int32)(unsafe.Add(a, uint32(k+i*12)))
	if I == l1 {
		A = i
		B = n
		goto b
	}
	goto l
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	L = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if uint32(L) <= uint32(D) {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(E)+88))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+D*36)+1)))
	m.G0 = d + 16
	m.StepsLeft = b
	return int32(uint32(O) >> 7)
}
func Fn5690(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var b, c, d, e, a int32
	var f, g int64
	b = 0
	f = *(*int64)(unsafe.Add(h, uint32(l0+16)))
	if f&8 == 0 {
		a = b
	} else {
		c = base.I32_wrap_i64(f)
		d = 0
		if base.B2i32(c&16 == d)|base.B2i32(c&96 == d) != 0 {
			a = b
		} else {
			g = *(*int64)(unsafe.Add(h, uint32(l0+48)))
			if g&-4294967296 == -489626271744 {
				e = base.I32_wrap_i64(g)
			} else {
				e = 0
			}
			a = base.B2i32(e == l1)
		}
	}
	return a
}
func Fn5699(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, e int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8452766)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != d {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _, _ = e, h, k
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, l2)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5756(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var e, f, c, d int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b&-4294967296 == -498216206336 {
		e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b))))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		c = *(*int32)(unsafe.Add(a, uint32(f)))
		d = base.B2i32(25493792 <= uint32(c)) & base.B2i32(uint32(c) < 25494656)
	} else {
		d = 0
	}
	return d
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b int64
	var f int32
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = -515396075519
	d = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	e = d & -4294967296
	if e == -498216206336 {
		b = c
		goto a
	}
	if e == -485331304448 {
		goto d
	}
b:
	b = -515396075520
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = b
	return 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+4))
	if f != -2 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	switch l1 {
	case 0:
		*(*int32)(unsafe.Add(b, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		*(*int32)(unsafe.Add(b, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		m.StepsLeft = a - 1
		c = Fn5171(m, l0, l2+16, l2+24)
		b = m.M
		a = m.StepsLeft
		if c != 0 {
			*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(c) | -498216206336
		} else {
		}
		m.StepsLeft = a
		return base.B2i32(c != 0)
	}
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	var c int64
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		c = int64(*(*uint32)(unsafe.Add(a, uint32(b+20))))
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(c<<32 == -532575944704)) | -515396075520
		return 1
	}
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g int64
	var h, i, c int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		b = d&4294967295 | -498216206336
		h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		c = *(*int32)(unsafe.Add(a, uint32(i)))
		if c != 25454056 {
			e = -532575944704
		} else {
			e = b
		}
		if c == 25454032 {
			f = b
		} else {
			f = e
		}
		if c == 25454080 {
			g = b
		} else {
			g = f
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = g
		return 1
	}
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var g, h, f int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		c = b&4294967295 | -498216206336
		g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b))))
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		f = *(*int32)(unsafe.Add(a, uint32(h)))
		if f != 25489056 {
			d = -532575944704
		} else {
			d = c
		}
		if f == 25489032 {
			e = c
		} else {
			e = d
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = e
		return 1
	}
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b int64
	var e, f, g, h, i, c, j, k, l int32
	if l1 != 0 {
		d = -515396075520
		e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		if h != 25358736 {
			b = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e)+12))
			c = i - 16
			j = *(*int32)(unsafe.Add(a, uint32(c)+4))
			k = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if j != k {
				b = d
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				b = base.I64_extend_i32_u(base.B2i32(l&128 == 0)) | -515396075520
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l2))) = b
		return 1
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		b = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(25493792 <= uint32(b))&base.B2i32(uint32(b) < 25494656)) | -515396075520
		return 1
	}
}
func Fn5863(m *base.Module, l0 float64) int32 {
	var b, e int64
	var a, c, f, g, h, i, d, j, k int32
	b = base.I64_reinterpret_f64(l0)
	a = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if base.B2i32(uint32(a) < 1023)|base.B2i32(1082 < uint32(a)) != 0 {
		k = 0
	} else {
		c = (a - 1023) & 65535
		f = 52
		if 1076 <= uint32(a) {
			e = b << (uint(base.I64_extend_i32_u(c-f)) % 64)
		} else {
			e = int64(uint64(b) >> (uint(base.I64_extend_i32_u(f-c)) % 64))
		}
		g = base.I32_wrap_i64(e)
		h = 1
		i = h << (uint(c) % 32)
		if uint32(a) < 1031 {
			d = int32(int64(g&(i-h)) + int64(i))
		} else {
			d = g
		}
		if b < 0 {
			j = 0 - d
		} else {
			j = d
		}
		k = j
	}
	return base.I32_extend8_s(k)
}
func Fn5865(m *base.Module, l0 float64) int32 {
	var b, e int64
	var a, c, f, g, h, i, d, j, k int32
	b = base.I64_reinterpret_f64(l0)
	a = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if base.B2i32(uint32(a) < 1023)|base.B2i32(1090 < uint32(a)) != 0 {
		k = 0
	} else {
		c = (a - 1023) & 65535
		f = 52
		if 1076 <= uint32(a) {
			e = b << (uint(base.I64_extend_i32_u(c-f)) % 64)
		} else {
			e = int64(uint64(b) >> (uint(base.I64_extend_i32_u(f-c)) % 64))
		}
		g = base.I32_wrap_i64(e)
		h = 1
		i = h << (uint(c) % 32)
		if uint32(a) < 1039 {
			d = int32(int64(g&(i-h)) + int64(i))
		} else {
			d = g
		}
		if b < 0 {
			j = 0 - d
		} else {
			j = d
		}
		k = j
	}
	return base.I32_extend16_s(k)
}
func Fn5867(m *base.Module, l0 float64) int32 {
	var b, e int64
	var a, c, f, g, h, i, d, j, k int32
	b = base.I64_reinterpret_f64(l0)
	a = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if base.B2i32(uint32(a) < 1023)|base.B2i32(1106 < uint32(a)) != 0 {
		k = 0
	} else {
		c = (a - 1023) & 65535
		f = 52
		if 1076 <= uint32(a) {
			e = b << (uint(base.I64_extend_i32_u(c-f)) % 64)
		} else {
			e = int64(uint64(b) >> (uint(base.I64_extend_i32_u(f-c)) % 64))
		}
		g = base.I32_wrap_i64(e)
		h = 1
		i = h << (uint(c) % 32)
		if uint32(a) < 1055 {
			d = int32(int64(g&(i-h)) + int64(i))
		} else {
			d = g
		}
		if b < 0 {
			j = 0 - d
		} else {
			j = d
		}
		k = j
	}
	return k
}
func Fn5870(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25487764
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(f) < 4 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _, _, _ = e, h, k, o
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, 8519802)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+28, 8511748)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+24))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, 8503773)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, 8412112)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, j, e, f, k, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 != d&l2 {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+8))
		e = *(*int32)(unsafe.Add(a, uint32(c)+4))
		f = 31
		m.StepsLeft = b - 1
		k = Fn5878(m, l0, l1, l2|d, j, int32(uint32(e)>>6)&(e<<27>>(uint(f)%32))&f)
		a = m.M
		b = m.StepsLeft
		g = k
	} else {
		g = 1
	}
	m.StepsLeft = b
	return g
}
func Fn5904(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, e, i, j, k int32
	var f, g int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c&-4096)+4)))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[67]))))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d&3 == 1 {
		e = d & -4
		m.StepsLeft = a - 1
		i = m.T0[l1].(func(*base.Module, int32) int32)(m, e)
		b = m.M
		a = m.StepsLeft
		j = *(*int32)(unsafe.Add(b, uint32(e)+8))
		m.StepsLeft = a - 1
		k = m.T0[l1].(func(*base.Module, int32) int32)(m, j)
		b = m.M
		a = m.StepsLeft
		g = base.I64_extend_i32_u(i+k) + f
	} else {
		g = f
	}
	m.StepsLeft = a
	return g
}
func Fn5912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, f, g, h, i, j, k, b int32
	var e int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 25489056 {
		i = *(*int32)(unsafe.Add(a, uint32(c+16)))
		j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
		b = j
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c+24)))
		b = k
	}
	if b < 0 {
		e = base.I64_reinterpret_f64(base.F64_convert_i32_u(b))
	} else {
		e = base.I64_extend_i32_u(b) | -541165879296
	}
	*(*int64)(unsafe.Add(a, uint32(d-16))) = e
	return 1
}
func Fn5922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, i, j, k, f, b int32
	var g, h int64
	c = 0
	g = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if g&8 == 0 {
		b = c
	} else {
		d = base.I32_wrap_i64(g)
		e = 0
		if base.B2i32(d&16 == e)|base.B2i32(d&96 == e) != 0 {
			b = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
			k = *(*int32)(unsafe.Add(a, uint32(j)+384))
			h = *(*int64)(unsafe.Add(a, uint32(l1+48)))
			if h&-4294967296 == -489626271744 {
				f = base.I32_wrap_i64(h)
			} else {
				f = 0
			}
			b = base.B2i32(k == f)
		}
	}
	return b
}
func Fn5927(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, t, h, d, i, u, j, v, w, x, y, z, A, b, g, B int32
	var k, C, l, n, D, E, o, p, F, G, f, e, H, I, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(h == 25489032)|base.B2i32(h == 25489056) != 0 {
		goto c
	}
	d = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if u&48 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v != 25437567 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+672))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if x == z {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if A != 0 {
		f = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if b == 0 {
		f = b
		goto a
	}
	g = b & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 0 {
		f = b
		goto a
	}
	k = g - -64
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(b)>>6)&16380-256)))))
	l = int32(uint32(b) >> 3)
	if int32(uint32(C)>>(uint(l)%32))&1 != 0 {
		f = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E == 1 {
		f = b
		goto a
	}
	o = 1
	p = l&131071 + o
	F = 0
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(p)>>3)&32764-256)))))
	if int32(uint32(G)>>(uint(p)%32))&o == F {
		f = b
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, b)
	a = m.M
	c = m.StepsLeft
	f = b
a:
	e = f
b:
	if e != 0 {
		goto i
	}
j:
	if e == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	r = base.B2i32(q == 25489032) | base.B2i32(q == 25489056)
l:
	m.StepsLeft = c
	return r
c:
	r = 1
	goto l
e:
	e = d
	goto b
f:
	e = d
	goto b
g:
	e = d
	goto b
h:
	m.StepsLeft = c - 1
	Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	e = b
	goto b
i:
	if d != e {
		d = e
		goto d
	}
	goto j
k:
	m.StepsLeft = c
	return 0
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _, _, _ = e, h, k, o
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, l2)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+44))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+44))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f != 0 {
	} else {
		c = l0 + 4
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if d == c {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(g))) = d
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn5943(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == l0+4 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(f))) = c
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
		}
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, I, J, K, d, r, s, c, f, L, t, N, u, O, P int32
	var v, Q, w, h, i, j, x, y, z, A, R, k, S, B, T, U int32
	var C, l, n, o, D, E, F, G, g, e, p int32
	q = 0
	if l0 == l1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H != I {
		p = q
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J&8 != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1024
	s = d & r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f&r == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f&64 != 0 {
		goto h
	}
	k = R
i:
	if s != 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&64 != 0 {
		goto l
	}
	C = U
m:
	l = C
	n = c - 1
	o = k
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = base.B2i32(D == E)
	if D != E {
		g = F
		goto b
	}
	G = 1
	if n != 0 {
		l = l + 2
		n = n - G
		o = o + G
		goto n
	}
	g = F
b:
	e = g
a:
	p = e
c:
	m.StepsLeft = b
	return p
d:
	m.StepsLeft = b
	return 1
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K&8 != 0 {
		p = q
		goto c
	}
	goto f
g:
	if s == 0 {
		goto o
	}
	if c == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&64 != 0 {
		goto q
	}
	v = P
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f&64 != 0 {
		goto s
	}
	w = Q
t:
	h = w
	i = c - 1
	j = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = base.B2i32(x == y)
	if x != y {
		g = z
		goto b
	}
	A = 1
	if i != 0 {
		h = h + 2
		i = i - A
		j = j + A
		goto u
	}
	g = z
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f&64 != 0 {
		goto v
	}
	t = L
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&64 != 0 {
		goto x
	}
	u = N
y:
	m.StepsLeft = b - 1
	O = Fn1011(m, t, u, c<<1)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(O == 0)
	goto a
v:
	t = l0 + 8
	goto w
x:
	u = l1 + 8
	goto y
p:
	e = 1
	goto a
q:
	v = l1 + 8
	goto r
s:
	w = l0 + 8
	goto t
h:
	k = l0 + 8
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&64 != 0 {
		goto z
	}
	B = S
A:
	m.StepsLeft = b - 1
	T = Fn1011(m, k, B, c)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(T == 0)
	goto a
z:
	B = l1 + 8
	goto A
k:
	e = 1
	goto a
l:
	C = l1 + 8
	goto m
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, u, d, S, v, e, T, w, f, U, x, g, i, j, c, y int32
	var z, A, k, l, V, W, B, n, C, D, o, p, X, Y, E, F int32
	var G, H, q, r, Z, aa, I, J, K, L, s, t, ab, ac, N, O int32
	var P, h, Q int32
	if l1 == l2 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R&16 != 0 {
		d = l1
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn5955(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		d = u
		goto c
	}
	m.StepsLeft = a
	return 0
e:
	Q = 0
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = Q
	m.StepsLeft = a
	return 1
c:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if S&16 != 0 {
		e = l2
		goto d
	}
	m.StepsLeft = a - 1
	v = Fn5955(m, l2, l0)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		e = v
		goto d
	}
	m.StepsLeft = a
	return 0
d:
	T = *(*int32)(unsafe.Add(b, uint32(e)+8))
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	if w&64 != 0 {
		goto g
	}
	f = T
h:
	U = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x&64 != 0 {
		goto i
	}
	g = U
j:
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(i) < uint32(j) {
		goto k
	}
	c = j
l:
	y = 1024
	z = w & y
	if x&y != 0 {
		goto m
	}
	if z != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	L = c
	s = f
	t = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(s))))
	N = ab - ac
	if N != 0 {
		h = N
		goto b
	}
	O = 2
	P = L - 1
	if P != 0 {
		L = P
		s = s + O
		t = t + O
		goto o
	}
a:
	h = j - i
b:
	Q = h
	goto f
g:
	f = e + 8
	goto h
i:
	g = d + 8
	goto j
k:
	c = i
	goto l
m:
	if z != 0 {
		goto p
	}
	if c == 0 {
		goto a
	}
	D = c
	o = f
	p = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	E = X - Y
	if E != 0 {
		h = E
		goto b
	}
	F = 1
	G = D - F
	if G != 0 {
		D = G
		o = o + 2
		p = p + F
		goto q
	}
	goto a
p:
	if c == 0 {
		goto a
	}
	A = c
	k = f
	l = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	B = V - W
	if B != 0 {
		h = B
		goto b
	}
	n = 1
	C = A - n
	if C != 0 {
		A = C
		k = k + n
		l = l + n
		goto r
	}
	goto a
n:
	if c == 0 {
		goto a
	}
	H = c
	q = f
	r = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	I = Z - aa
	if I != 0 {
		h = I
		goto b
	}
	J = 1
	K = H - J
	if K != 0 {
		H = K
		q = q + J
		r = r + 2
		goto s
	}
	goto a
	goto a
}
func Fn6015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, z, c, q, A, i, j, r, s, d, k, B, C, l, e, t int32
	var D, f, u, g, v, h, n, w, E, F, o, G, x, H, I, y int32
	var J, K, L int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == z {
		goto c
	}
	x = p
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(H+x<<3))) = L
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I + y
	m.StepsLeft = b
	return y
c:
	c = l0 + 16
	q = l0 + 40
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == q {
		l = 16
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto f
	}
	if 134217727 < uint32(i) {
		d = 0
		goto a
	}
	j = 1
	r = i << (uint(j) % 32)
	s = r << 3
	d = base.B2i32(7 < uint32(j<<(uint(0-base.I32_clz(s-j))%32)-s)) | r
a:
	if d == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != q {
		goto h
	}
	l = d
e:
	m.StepsLeft = b - 1
	e = Fn163(m, c, l)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto i
	}
j:
	o = base.B2i32(e != 0)
b:
	if o == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = G
	goto d
h:
	m.StepsLeft = b - 1
	g = Fn163(m, c, d)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto l
	}
m:
	o = base.B2i32(g != 0)
	goto b
f:
	d = 1
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&1 != 0 {
		goto n
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+74)) = uint8(B)
o:
	o = 0
	goto b
n:
	m.StepsLeft = b - 1
	Fn6732(m, k&-2)
	a = m.M
	b = m.StepsLeft
	goto o
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = f + t
	if !(uint32(u) < uint32(t+D<<3)) {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f+e))) = J
	f = f + 8
	goto p
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = 0
	n = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + v
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(w) < uint32(n+E<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
		goto m
	}
	K = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h+g))) = K
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = h + 8
	n = F
	goto q
k:
	m.StepsLeft = b
	return 0
}
func Fn6055(m *base.Module, l0 float64) int32 {
	var a int32
	var b float64
	if base.F64_gt(l0, float64(0)) == 0 {
		return 0
	}
	if base.F64_ge(l0, float64(255)) != 0 {
		return 255
	}
	a = base.I32_trunc_sat_f64_u(l0)
	b = base.F64_sub(l0, base.F64_convert_i32_u(a))
	if base.F64_eq(b, float64(0.5)) != 0 {
		return a&1 + a
	}
	return base.F64_gt(b, float64(0.5)) + a
}
func Fn6124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b int32
	var d, e, f int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	d = *(*int64)(unsafe.Add(a, uint32(g+32)))
	b = base.I32_wrap_i64(d)
	if b != 0 {
		if b < 0 {
			e = base.I64_reinterpret_f64(base.F64_convert_i32_u(b))
		} else {
			e = d&4294967295 | -541165879296
		}
		f = e
	} else {
		f = -541165879296
	}
	*(*int64)(unsafe.Add(a, uint32(c-16))) = f
	return 1
}
func Fn6230(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, D, ad, ae, af, g, e, ag, f, E, F, G, j, H, k int32
	var I, h, l, n, o, p, ah, J, K, q, L, r, N, O, s, t int32
	var u, P, ai, v, Q, w, R, x, y, z, S, T, d, A, aj, U int32
	var ak, V, B, al, am, W, X, an, ao, Y, ap, Z, aa, aq, ar, C int32
	var ab, as, at, au, i int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = *(*int32)(unsafe.Add(a, uint32(af)+208))
	if g == 0 {
		goto f
	}
	e = c + 4
	ag = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ag == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+48))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	F = 32 - E
	if f != 0 {
		goto h
	}
	G = 0
i:
	j = f + G<<2
	H = -2
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = k * -480352335
	if uint32(I) <= 1 {
		goto j
	}
	h = I & H
k:
	l = int32(uint32(h) >> (uint(E) % 32))
	n = j + l<<3
	o = f + l<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		x = n
		y = o
		goto d
	}
	if h == p&-2 {
		goto l
	}
m:
	J = -1
	K = int32(int64(J<<(uint(F)%32)) ^ int64(J))
	q = K & (l + 1)
	L = j + q<<3
	r = f + q<<2
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		x = L
		y = r
		goto d
	}
	O = q
	s = 2
	t = L
	u = N
	P = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == u&-2 {
		goto o
	}
p:
	v = (O + s) & K
	Q = j + v<<3
	w = f + v<<2
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R != 0 {
		O = v
		s = s + 1
		t = Q
		u = R
		P = w
		goto n
	}
	x = Q
	y = w
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = x
b:
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == C {
		i = C
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(at) < 2 {
		i = C
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = base.B2i32(au != 0)
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
f:
	i = 0
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto b
h:
	G = int32(1) << (uint(F) % 32)
	goto i
j:
	h = H
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if uint32(S) < 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = d & -1048576
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj != 0 {
		goto a
	}
	U = A - -64
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(d)>>6)&16380-256)))))
	V = int32(uint32(d) >> 3)
	if int32(uint32(ak)>>(uint(V)%32))&1 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if al != 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ap == 1 {
		goto a
	}
	Z = 1
	aa = V&131071 + Z
	aq = 0
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(aa)>>3)&32764-256)))))
	if int32(uint32(ar)>>(uint(aa)%32))&Z == aq {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
a:
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == k {
		z = n
		S = p
		T = o
		goto e
	}
	goto m
o:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if ai == k {
		z = t
		S = u
		T = P
		goto e
	}
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = 7
	X = d & W
	if X == W {
		goto r
	}
	Y = X
s:
	m.StepsLeft = b - 1
	Fn3508(m, am, d&-8, Y)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[35])))
	Y = ao
	goto s
}
func Fn6234(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, i, j, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if f&48 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 25437567 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if h&1 != 0 {
		e = 0
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = j
b:
	return e
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c-16))))
	if d&8 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6239(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	h = Fn6240(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e-16))))
	if f&8 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c-16))))
	if d&8 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6242(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	h = Fn6243(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e-16))))
	if f&8 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c-16))))
	if d&8 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6245(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	h = Fn6246(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e-16))))
	if f&8 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c-16))))
	if d&8 == 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6254(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	h = Fn6255(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e-16))))
	if f&8 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, i, j, k, f, b int32
	var g, h int64
	c = 0
	g = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if g&8 == 0 {
		b = c
	} else {
		d = base.I32_wrap_i64(g)
		e = 0
		if base.B2i32(d&16 == e)|base.B2i32(d&96 == e) != 0 {
			b = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
			k = *(*int32)(unsafe.Add(a, uint32(j)+388))
			h = *(*int64)(unsafe.Add(a, uint32(l1+48)))
			if h&-4294967296 == -489626271744 {
				f = base.I32_wrap_i64(h)
			} else {
				f = 0
			}
			b = base.B2i32(k == f)
		}
	}
	return b
}
func Fn6337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d int32
	var f int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(c, uint32(l2)+8))
	if f == -506806140923 {
		d = 8425070
	} else {
		d = 8481132
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	Fn11038(m, l0, 620, b, 1)
	c = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	m.StepsLeft = a
	return 0
}
func Fn6374(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, i, j, a, e, f, g, c int32
	var h int64
	d = 0
	h = *(*int64)(unsafe.Add(b, uint32(l0)))
	if h&-4294967296 != -498216206336 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(h))))
		j = *(*int32)(unsafe.Add(b, uint32(i)))
		a = *(*int32)(unsafe.Add(b, uint32(j)))
		if base.B2i32(uint32(a) < 25493792)|base.B2i32(25494656 <= uint32(a)) != 0 {
			c = d
		} else {
			e = 25494368
			if uint32(a) < uint32(e) {
				f = 25494080
			} else {
				f = e
			}
			if uint32(a) < 25494080 {
				g = 25493792
			} else {
				g = f
			}
			c = base.B2i32(a-g == 24)
		}
	}
	return c
}
func Fn6399(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25493436
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = 0
			if g != 0 {
				m.StepsLeft = a - 1
				Fn1062(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = c + 16
			if uint32(h) < uint32(d+f<<4) {
				c = h
				continue
			}
			break
			break
		}
		i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		e = i
	} else {
		e = d
	}
	if l0+24 != e {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn6400(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25493436
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(c))) = 0
			if g != 0 {
				m.StepsLeft = a - 1
				Fn1062(m, g)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			h = c + 16
			if uint32(h) < uint32(d+f<<4) {
				c = h
				continue
			}
			break
			break
		}
		i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		e = i
	} else {
		e = d
	}
	if l0+24 != e {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, e, j, k, l, f, n, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(c == 25515568)|base.B2i32(c == 25515592) != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if i&48 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = base.B2i32(n != 0)
d:
	m.StepsLeft = b
	return g
a:
	g = 1
	goto d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+132))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b
	return 0
}
func Fn6443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, d, f int32
	if l0 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l0 + 8
	if c != 0 {
		goto d
	}
	a = 4
e:
	if a != 0 {
		goto f
	}
	d = 4
g:
	f = *(*int32)(unsafe.Add(b, uint32(l1<<2+d)))
	return f & -8
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l1) < uint32(e) {
		goto c
	}
	goto b
d:
	a = c
	goto e
f:
	d = a
	goto g
}
func Fn6463(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, h, e, a, i, f, j, k, l, n, g int32
	d = 0
	h = m.G0
	e = 16
	a = h - e
	m.G0 = a
	m.StepsLeft = b - 1
	i = Fn6464(m, l0)
	c = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = d
	f = *(*int32)(unsafe.Add(c, uint32(i)))
	j = *(*int32)(unsafe.Add(c, uint32(f)))
	k = *(*int32)(unsafe.Add(c, uint32(j)+24))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, f, base.F64_convert_i64_s(l1*1000), d, a+12, a+8, a+4)
	c = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(c, uint32(a)+4))
	n = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.G0 = a + e
	if l <= d {
		g = n
	} else {
		g = d
	}
	m.StepsLeft = b
	return g
}
func Fn6466(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, f, a, j, g, e, k, l, n, o, p, h int32
	d = 0
	i = m.G0
	f = 16
	a = i - f
	m.G0 = a
	m.StepsLeft = c - 1
	j = Fn6464(m, l0)
	b = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	e = 4
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+80))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, g, base.F64_convert_i64_s(l1*1000), e, e, a+12, a+8, a+e)
	b = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(a)+4))
	o = *(*int32)(unsafe.Add(b, uint32(a)+12))
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.G0 = a + f
	if n <= d {
		h = o + p
	} else {
		h = d
	}
	m.StepsLeft = c
	return h
}
func Fn6467(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h, e, a, i, f, j, k, l, n, o, g int32
	d = 0
	h = m.G0
	e = 16
	a = h - e
	m.G0 = a
	m.StepsLeft = c - 1
	i = Fn6464(m, l0)
	b = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	f = *(*int32)(unsafe.Add(b, uint32(i)))
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+24))
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, f, base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(base.F64_convert_i64_s(l1*1000))), d, a+12, a+8, a+4)
	b = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(a)+4))
	n = *(*int32)(unsafe.Add(b, uint32(a)+12))
	o = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.G0 = a + e
	if l <= d {
		g = n + o
	} else {
		g = d
	}
	m.StepsLeft = c
	return g
}
func Fn6478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, c, o, d, e, h, p, q, i, j, r, s, t, u, k int32
	var v, w, x, l, g, y, z, A, B, f, F, C, G, H, D int32
	var I, J, K int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == E {
		goto d
	}
	C = n
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(G+C<<3))) = K
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H + D
	m.StepsLeft = b
	return D
d:
	c = l0 + 4
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 8 {
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 0 {
		goto h
	}
i:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	f = t
a:
	if f == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = F
	goto e
b:
	f = B
	goto a
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	B = 1
	goto b
k:
	k = 1
	v = 0
	w = e << 4
	x = e<<(uint(k)%32) | base.B2i32(7 < uint32(k<<(uint(v-base.I32_clz(w-k))%32)-w))
	m.StepsLeft = b - 1
	l = Fn1061(m, x<<3)
	a = m.M
	b = m.StepsLeft
	if l == v {
		B = o
		goto b
	}
	g = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int64)(unsafe.Add(a, uint32(d+g)))
	*(*int64)(unsafe.Add(a, uint32(g+l))) = J
	y = g + 8
	if uint32(d+y) < uint32(d+e<<3) {
		g = y
		goto l
	}
	z = l
	A = x
	goto c
m:
	m.StepsLeft = b - 1
	u = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		z = u
		A = 1
		goto c
	}
	f = 0
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		goto m
	}
	if uint32(e) < 134217728 {
		goto k
	}
	f = 0
	goto a
g:
	f = 0
	goto a
h:
	q = 8
	i = h
	j = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = I
	r = 8
	s = j + r
	if uint32(s) < uint32(p<<3+q) {
		i = i + r
		j = s
		goto n
	}
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn6511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, f, g, c, h, i, j, k int32
	e = m.G0
	d = e - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(f)+656))
	if g != 0 {
		m.StepsLeft = b - 1
		c = Fn6497(m, d, l0, l1, l2)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn6512(m, l0, c)
		a = m.M
		b = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(c)+16))
		i = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		j = *(*int32)(unsafe.Add(a, uint32(c)+4))
		k = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(j))) = k
	} else {
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e, f int32
	c = *(*int64)(unsafe.Add(b, uint32(l2)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)))
	if d == int64(-9223372036854775807-1) {
		*(*uint8)(unsafe.Add(b, uint32(l3))) = uint8(base.B2i32(c == int64(-9223372036854775807-1)))
		m.StepsLeft = a
		return 1
	}
	if c == int64(-9223372036854775807-1) {
		e = 0
		*(*uint8)(unsafe.Add(b, uint32(l3))) = uint8(e)
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	f = Fn6525(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return f
}
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	_, _, _ = e, h, k
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, l2)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, o, h, p, q, e, r, d, c, i, s, j, t, u, v int32
	var w, x, y, z, A, B, C, k, l, D, f, E, F int32
	n = m.G0
	g = n - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	if 97 <= uint32(l1) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	e = q + l1<<3
	r = m.G0
	d = r - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	i = c & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if t == 0 {
		goto b
	}
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(u)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if v == 1 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, A, c, C)
	a = m.M
	b = m.StepsLeft
b:
	k = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if l == 0 {
		goto c
	}
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, l, l+128, d+8, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	o = m.G0
	h = o - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b - 1
	p = Fn10873(m, 8584077, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if x != z {
		goto b
	}
	goto f
c:
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if E != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if e == F {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1413(m, f+128, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if D != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
}
func Fn6662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, c, j, k, l, d int32
	_ = l
	e = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l1)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+24))
		m.StepsLeft = a - 1
		m.T0[g].(func(*base.Module, int32))(m, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn5421(m, l1, l0, 0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 1
	}
	h = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	i = Fn6659(m, h, l1)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		d = 1
	} else {
		m.StepsLeft = a - 1
		Fn6684(m, l0)
		b = m.M
		a = m.StepsLeft
		c = 0
		if l1 == c {
			d = c
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(l1)))
			k = *(*int32)(unsafe.Add(b, uint32(j)))
			m.StepsLeft = a - 1
			l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn1062(m, l1)
			b = m.M
			a = m.StepsLeft
			d = c
		}
	}
	m.StepsLeft = a
	return d
}
func Fn6691(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, h, i, f, e, j int32
	_ = j
	g = m.G0
	a = g - 1056
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	d = a + 32
	m.StepsLeft = c - 1
	Fn11121(m, d, 8452071, a+16, 1023, 1024)
	b = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 1669
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8466099
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	i = m.G0
	f = 16
	e = i - f
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = a
	m.StepsLeft = c - 1
	j = Fn1052(m, h, 8631474, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = e + f
	*(*int32)(unsafe.Add(b, _consts[0])) = d
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, f, g, l, n, o, h, i, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(e)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j+56)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+656))
	if f == c {
		goto b
	}
	i = f
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	g = e + 72
	m.StepsLeft = b - 1
	l = Fn6632(m, l0, g, 82, 1)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n+56)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+656))
	if h == 0 {
		d = c
		goto a
	}
	i = h
	goto c
}
func Fn6714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, d int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25515332
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if d != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn6717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, h, f, i, c, j, k, l int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h = *(*int32)(unsafe.Add(a, uint32(e)+944))
	if h == d {
		f = 0
		i = m.G0
		c = i - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		m.StepsLeft = b - 1
		j = Fn10873(m, 8584077, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(e)+940))
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = l
		m.StepsLeft = b
		return l0
	}
}
func Fn6731(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1304)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1304)) = uint8(d)
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, 0, d)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(e < 2)|base.B2i32(e == 3) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	} else {
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1304)) = uint8(f)
	m.StepsLeft = b
	return
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, b, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	m.StepsLeft = a - 1
	d = Fn6416(m, l0, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = l5
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		m.StepsLeft = a - 1
		Fn11038(m, l0, l1, b, 3)
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1062(m, d)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn6738(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, B, C, f, D, r, E, k, s, F, l, G, g, n, H, I int32
	var t, c, h, u, J, d, i, v, o, K, L, N, O, P, Q, R int32
	var S, T, w, e, U, V, x, y, z, W int32
	var j, A, p int64
	_, _ = D, W
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, q, l0)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	r = *(*int32)(unsafe.Add(a, uint32(f)+944))
	if r != 0 {
		goto c
	}
d:
	W = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4020)), base.Ui32(int32(1))))
	m.StepsLeft = b
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(f)+940))
	k = E
	s = r << 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = F + 2344
	G = m.G0
	g = G - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 0
	m.G0 = g + 16
	y = 4
	z = s - y
	if z != 0 {
		k = k + y
		s = z
		goto e
	}
	goto d
f:
	H = m.G1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	t = int32(1) << (uint(32-I) % 32)
	c = n + t<<2
	h = n
	u = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(J) < 2 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(j) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(j)
	i = d & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto i
	}
	e = v
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if U != 1 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if V == c {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1413(m, e, g+12)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	x = u - 1
	if x != 0 {
		c = c + 8
		h = h + 4
		u = x
		goto h
	}
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(i)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		p = j
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if N == 1 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, R, d, T)
	a = m.M
	b = m.StepsLeft
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(A) < 18446743571198377984 {
		goto a
	}
	p = A
b:
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if w == 0 {
		goto a
	}
	e = w
	goto j
l:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if P != Q {
		p = j
		goto b
	}
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
}
func Fn6745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(b, _consts[70]))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, _consts[71]))
		if e == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, _consts[72]))
			if f == 0 {
			} else {
				c = *(*int32)(unsafe.Add(b, _consts[73]))
				if c == 0 {
				} else {
					g = *(*int32)(unsafe.Add(b, _consts[74]))
					h = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(g)))))
					if h < 5 {
					} else {
						m.StepsLeft = a - 1
						Fn2034(m, 25926304, c, 5, 8544571, 0)
						b = m.M
						a = m.StepsLeft
					}
				}
			}
		}
	}
	m.StepsLeft = a - 1
	i = Fn6744(m, l0+32, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn6805(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25515332
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+8))
		if d != 0 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6816(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, h, q, V, i, r, s, W, t, u, v, j, w, x, X, e int32
	var y, Y, k, z, A, B, l, C, D, Z, f, E, aa, n, F, G int32
	var H, I, c, o, J, K, L, d, ab, ac, N, g, O, P, ad, Q int32
	var p, R, S, T int32
	var ae int64
	U = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if U != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if t != l0+148 {
		goto e
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if v != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if A != 0 {
		goto i
	}
j:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if G != l0+92 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if H != l0+56 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(I)+112))
	o = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[75])))
	if o == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[76])))
	K = o << 3
	L = K
	d = J
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)))
	if ab != 669 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ac != l0+28 {
		goto b
	}
	N = d + 8
	if uint32(N) < uint32(J+K) {
		goto p
	}
	p = o
q:
	if p == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[75]))) = p - 1
s:
	m.StepsLeft = a
	return
c:
	h = 4
	q = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	i = *(*int32)(unsafe.Add(b, uint32(V+h)))
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if r != i+24 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	Fn1062(m, i)
	b = m.M
	a = m.StepsLeft
	s = q + 1
	W = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if uint32(s) < uint32(W) {
		h = h + 8
		q = s
		goto t
	}
	goto d
u:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
	goto v
e:
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	j = u
	w = v
	x = u
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(b, uint32(X+j)))
	if e != 0 {
		goto x
	}
	k = w
y:
	z = x + 1
	if uint32(z) < uint32(k) {
		j = j + 4
		w = k
		x = z
		goto w
	}
	goto h
x:
	y = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if y != e+24 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	k = Y
	goto y
z:
	m.StepsLeft = a - 1
	Fn1062(m, y)
	b = m.M
	a = m.StepsLeft
	goto A
i:
	B = 0
	l = B
	C = A
	D = B
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(b, uint32(Z+l)))
	if f != 0 {
		goto C
	}
	n = C
D:
	F = D + 1
	if uint32(F) < uint32(n) {
		l = l + 4
		C = n
		D = F
		goto B
	}
	goto j
C:
	E = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if E != f+24 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	n = aa
	goto D
E:
	m.StepsLeft = a - 1
	Fn1062(m, E)
	b = m.M
	a = m.StepsLeft
	goto F
k:
	m.StepsLeft = a - 1
	Fn1062(m, G)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto n
r:
	T = 0
	m.StepsLeft = a - 1
	Fn10874(m, T, T)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
b:
	R = 8
	S = L - R
	if S != 0 {
		L = S
		d = d + R
		goto o
	}
	goto a
p:
	g = N
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 8
	ae = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(g-O))) = ae
	P = g + O
	ad = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[76])))
	Q = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[75])))
	if uint32(P) < uint32(ad+Q<<3) {
		g = P
		goto G
	}
	p = Q
	goto q
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, f, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	m.StepsLeft = b - 1
	f = Fn6542(m, l0, l2, a+12)
	c = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(a))) = 8440396
	m.StepsLeft = b - 1
	Fn11038(m, l0, 56, a, 2)
	c = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(c, uint32(a)+12))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	if d != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, d, a, f, g, h, i int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + 48
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = a + 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	m.StepsLeft = c - 1
	g = Fn6838(m, l0, l1, a+12, l3, l4)
	b = m.M
	c = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, uint32(a)+4))
	i = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	m.G0 = a + d
	m.StepsLeft = c
	return g
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, p, d, z, c, g, q, r, A, h, j, s, k, B, e, l int32
	var t, u, C, n, D, v, E, o, F, w, x, G, f, H, I int32
	var i int64
	y = m.G0
	p = 32
	d = y - p
	m.G0 = d
	z = m.G0
	c = z - p
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = g & 7
	if q == 0 {
		goto d
	}
	r = 1
	if g&r != 0 {
		i = base.I64_extend_i32_u(int32(uint32(g)>>(uint(r)%32))) | -541165879296
		goto a
	}
	if q != 4 {
		i = -523986010112
		goto a
	}
	i = base.I64_extend_i32_u(g&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	m.StepsLeft = b - 1
	h = Fn6046(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	j = 0
	if h == j {
		f = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s&16 == 0 {
		goto e
	}
	e = h
	l = s
f:
	t = e + 8
	u = l & 64
	if l&1024 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u != 0 {
		goto h
	}
	o = E
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + F<<1
	w = c + 28
	m.StepsLeft = b - 1
	Fn6418(m, w, l0, c+20)
	a = m.M
	b = m.StepsLeft
	x = w
j:
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	f = G
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = c + 32
	if f != 0 {
		goto k
	}
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return 0
d:
	i = base.I64_extend_i32_u(g) | -489626271744
	goto a
e:
	m.StepsLeft = b - 1
	k = Fn5955(m, h, l0)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		f = j
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	e = k
	l = B
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u != 0 {
		goto m
	}
	n = C
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n + D
	v = c + 28
	m.StepsLeft = b - 1
	Fn6424(m, v, l0, c+20)
	a = m.M
	b = m.StepsLeft
	x = v
	goto j
m:
	n = t
	goto n
h:
	o = t
	goto i
k:
	if l3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn11038(m, l0, l2, d, 3)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	m.StepsLeft = b - 1
	Fn11038(m, l0, l2, d+16, 3)
	a = m.M
	b = m.StepsLeft
	goto c
	goto c
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, d, i, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	c = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if d != 0 {
		m.StepsLeft = a - 1
		i = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a - 1
	j = Fn7007(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return j
}
func Fn6864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, e, f, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = -1
	m.StepsLeft = a - 1
	h = Fn6863(m, l0, l1, l2, b+12)
	c = m.M
	a = m.StepsLeft
	if h == 0 {
		d = 0
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(b)+12))
		if e == 0 {
			d = 1
		} else {
			f = 0
			m.StepsLeft = a - 1
			Fn11038(m, l0, e, f, 1)
			c = m.M
			a = m.StepsLeft
			d = f
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn6884(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, d, i, e, c, f, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = b + 8
	if e != 0 {
		goto d
	}
	c = 4
e:
	if c != 0 {
		goto f
	}
	f = 4
g:
	j = *(*int32)(unsafe.Add(a, uint32(d<<2+f)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j&-8)+4)))
	return base.B2i32(k == 14)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) < uint32(i) {
		goto c
	}
	goto b
d:
	c = e
	goto e
f:
	f = c
	goto g
}
func Fn6917(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int64)(unsafe.Add(a, uint32(e+24)))
	if c&-4294967296 != -523986010112 {
		b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+60))
		if b == 0 {
			return 0
		}
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		return f
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6925(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, n, c, h, o, p, q, r, s, i, t, j, k, u int32
	var v, l, w, f int32
	_, _, _, _, _, _, _ = n, p, q, r, s, t, u
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 0 {
		goto b
	}
	f = e
c:
	if l0+20 != f {
		goto d
	}
e:
	m.StepsLeft = a
	return l0
b:
	d = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn5928(m, d+4)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	h = 1
	o = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(h)))
	if o != h {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5928(m, c+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5928(m, c+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn5928(m, c+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn5928(m, c+60)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	j = Fn932(m, c+20)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto i
	}
	v = m.G1
	*(*int32)(unsafe.Add(b, uint32(v+40))) = j
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = w
	goto c
a:
	l = d + 8
	if uint32(l) < uint32(e+g<<3) {
		d = l
		goto f
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	if uint32(i) <= 2 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	goto h
l:
	m.StepsLeft = a - 1
	t = Fn5928(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto m
i:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if 8 <= uint32(k) {
		goto n
	}
	m.StepsLeft = a - 1
	u = Fn5928(m, c+8)
	b = m.M
	a = m.StepsLeft
o:
	goto k
n:
	if uint32(k) < 11 {
		goto o
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto e
}
func Fn6926(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, d, n, c, h, o, p, q, r, s, i, t, j, k, u int32
	var v, l, w, f int32
	_, _, _, _, _, _, _ = n, p, q, r, s, t, u
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 0 {
		goto b
	}
	f = e
c:
	if l0+20 != f {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
b:
	d = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn5928(m, d+4)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		goto a
	}
	h = 1
	o = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(h)))
	if o != h {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn5928(m, c+76)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	q = Fn5928(m, c+72)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn5928(m, c+68)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn5928(m, c+60)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	j = Fn932(m, c+20)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto i
	}
	v = m.G1
	*(*int32)(unsafe.Add(b, uint32(v+40))) = j
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = w
	goto c
a:
	l = d + 8
	if uint32(l) < uint32(e+g<<3) {
		d = l
		goto f
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	if uint32(i) <= 2 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	goto h
l:
	m.StepsLeft = a - 1
	t = Fn5928(m, c+48)
	b = m.M
	a = m.StepsLeft
	goto m
i:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if 8 <= uint32(k) {
		goto n
	}
	m.StepsLeft = a - 1
	u = Fn5928(m, c+8)
	b = m.M
	a = m.StepsLeft
o:
	goto k
n:
	if uint32(k) < 11 {
		goto o
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	goto e
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, e, o, p, f, g, h, i, d, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 0 {
	} else {
		e = l0 + 12
		o = *(*int32)(unsafe.Add(b, uint32(l1)))
		p = *(*int32)(unsafe.Add(b, uint32(o)+48))
		m.StepsLeft = a - 1
		m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, e, 8461967)
		b = m.M
		a = m.StepsLeft
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		g = *(*int32)(unsafe.Add(b, uint32(f)))
		if g == 0 {
		} else {
			h = f + 8
			if h != 0 {
				i = h
			} else {
				i = 4
			}
			d = i
			j = g
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn3526(m, l1, d)
				b = m.M
				a = m.StepsLeft
				k = j - 1
				if k != 0 {
					d = d + 4
					j = k
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn6952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, g, e, h, i, j, k int32
	var l int64
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(g+48)))
	e = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(l)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	i = Fn6951(m, l0, b+e)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	m.G0 = b + d
	m.StepsLeft = c
	return i
}
func Fn6967(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, q, r, h, i, s, t, c, d, u, j, v, w, x int32
	var k, l, n, o, e, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 48
	if f&g == g {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		r = *(*int32)(unsafe.Add(a, uint32(q-12)))
		return r
	}
	h = 1023
	i = int32(uint32(f)>>11) & h
	if i == h {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		c = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
		d = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if d == 0 {
			e = c
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+4))
			j = u&15 - 1
			v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			if v&8 != 0 {
				w = int32(*(*uint16)(unsafe.Add(a, uint32(d+j<<1)+36)))
				k = w
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(d+j<<2)+44))
				k = x
			}
			l = int32(uint32(k) >> 8)
			if l == 16777215 {
				e = c
			} else {
				n = l + 1
				if uint32(c) < uint32(n) {
					o = n
				} else {
					o = c
				}
				e = o
			}
		}
		p = e
	} else {
		p = i
	}
	return p
}
func Fn6984(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, x, y, f, g, z, A, d, h, e, i, n, o, B, C int32
	var p, D, c, j, E, q, F, k, r, G, H, I, s, J, t, u int32
	var v, K int32
	_ = F
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = w - 16
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2097152 <= uint32(x) {
		m.StepsLeft = b - 1
		Fn6982(m, l0)
		a = m.M
		b = m.StepsLeft
		y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		f = y - 16
	} else {
		f = l
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != z {
		A = m.G0
		d = A - 16
		m.G0 = d
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if base.B2i32(h == 25516576)|base.B2i32(h == 25516600) != 0 {
		} else {
			e = h - 16
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if i&1 != 0 {
			} else {
				if uint32(i) < 2097152 {
					c = 0
					j = e
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(e)+8))
					o = int32(uint32(i) >> 21)
					B = base.I32_div_u_s(n+o+2, int32(3))
					if uint32(B) <= uint32(n) {
						c = o
						j = e
					} else {
						m.StepsLeft = b - 1
						Fn6982(m, l0)
						a = m.M
						b = m.StepsLeft
						C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						p = C - 16
						D = *(*int32)(unsafe.Add(a, uint32(p)))
						c = int32(uint32(D) >> 21)
						j = p
					}
				}
				E = *(*int32)(unsafe.Add(a, uint32(j)+8))
				q = 0
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
				m.StepsLeft = b - 1
				F = Fn6990(m, l1, g+c, q, d+12)
				a = m.M
				b = m.StepsLeft
				k = *(*int32)(unsafe.Add(a, uint32(d)+12))
				r = c + E + 2
				if k == r {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(l1)+80))
					H = *(*int32)(unsafe.Add(a, uint32(l1)+84))
					I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					s = I - 16
					J = *(*int32)(unsafe.Add(a, uint32(s)))
					t = 3
					m.StepsLeft = b - 1
					u = Fn3686(m, G, H, l0, s-int32(uint32(J)>>18)&16376, r<<(uint(t)%32), k<<(uint(t)%32))
					a = m.M
					b = m.StepsLeft
					if u == 0 {
						m.StepsLeft = b - 1
						Fn6684(m, l1)
						a = m.M
						b = m.StepsLeft
						m.StepsLeft = b - 1
						Fn6687(m, l1)
						a = m.M
						b = m.StepsLeft
					} else {
						v = u + c<<3
						*(*int32)(unsafe.Add(a, uint32(v+8))) = k - c - 2
						*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + 16
					}
				}
			}
		}
		m.G0 = d + 16
		K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(K-8))) = g
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, o, p, q, r, e, s, f, i, t, u, j, k, v int32
	var l, d int32
	var n int64
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if q&c == 0 {
		d = c
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
		if r&1 != 0 {
			d = c
		} else {
			n = *(*int64)(unsafe.Add(a, uint32(g+16)))
			if base.B2i32(n&-4294967296 == -523986010112)|base.B2i32(n&4294967295 == 0) != 0 {
				d = c
			} else {
				m.StepsLeft = b - 1
				Fn1420(m, l0, l1)
				a = m.M
				b = m.StepsLeft
				e = 65536
				s = *(*int32)(unsafe.Add(a, uint32(l1)))
				f = *(*int32)(unsafe.Add(a, uint32(s)))
				i = *(*int32)(unsafe.Add(a, uint32(f)+8))
				if e != i&e {
					t = *(*int32)(unsafe.Add(a, uint32(f)))
					u = *(*int32)(unsafe.Add(a, uint32(t)+8))
					j = *(*int32)(unsafe.Add(a, uint32(f)+4))
					k = 31
					m.StepsLeft = b - 1
					v = Fn5878(m, l0, l1, e|i, u, int32(uint32(j)>>6)&(j<<27>>(uint(k)%32))&k)
					a = m.M
					b = m.StepsLeft
					l = v
				} else {
					l = 1
				}
				d = l
			}
		}
	}
	m.StepsLeft = b
	return d
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, h, e, i, j, f, k, l, n, o, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == h {
		goto a
	}
	f = d
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k+f<<2))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + g
	m.StepsLeft = c
	return g
a:
	e = 3
	m.StepsLeft = c - 1
	i = Fn11080(m, b, 1, 4, 2, e, e, 268435455)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = j
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, e, f, g, h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	j = m.G0
	e = j - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	f = Fn5133(m, 8452102, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(b, uint32(g)))
		*(*int32)(unsafe.Add(b, uint32(g))) = f
		if h == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, h)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
}
func Fn7051(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var p, b, e, q, i, r, j, s, t, c, l, d, n int32
	var o, f, h, k int64
	p = m.G0
	b = p - 1888
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1864)) = l0
	e = b + 1868
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		r = *(*int32)(unsafe.Add(a, uint32(i)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		s = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	} else {
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t+164))) = b + 1856
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	h = 4
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	m.StepsLeft = g - 1
	Fn4371(m, b+96)
	a = m.M
	g = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = c
	k = 8
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+804)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+840)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = k
	d = b + 844
	*(*int64)(unsafe.Add(a, uint32(d)+460)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 856
	n = b + 1324
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = b + 1316
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7142(m *base.Module, l0 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var q, f, e, r, j, s, k, t, b, c, n, d, o int32
	var p, h, i, l int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2920)))
	if q != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = l0 + 984
		*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = f
		e = l0 + 1044
		p = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = p
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
		r = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = r + 1
		j = *(*int32)(unsafe.Add(a, uint32(f)+4))
		if j != 0 {
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			s = *(*int32)(unsafe.Add(a, uint32(j)+4))
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
		} else {
		}
		k = *(*int32)(unsafe.Add(a, uint32(f)+12))
		if k != 0 {
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
			t = *(*int32)(unsafe.Add(a, uint32(k)+4))
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
		} else {
		}
		b = l0 + 1064
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = 28
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		n = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		h = 4
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
		m.StepsLeft = g - 1
		Fn4371(m, l0+1160)
		a = m.M
		g = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+776)) = c
		l = 8
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+800)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+780)) = 16
		*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+804)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+836)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
		*(*uint16)(unsafe.Add(a, uint32(b)+840)) = uint16(n)
		*(*int64)(unsafe.Add(a, uint32(b)+828)) = l
		d = l0 + 1908
		*(*int64)(unsafe.Add(a, uint32(d)+460)) = i
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = 68719476736
		*(*int64)(unsafe.Add(a, uint32(d)+468)) = i
		*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 1920
		o = l0 + 2388
		*(*int32)(unsafe.Add(a, uint32(d)+484)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+480)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+476)) = l0 + 2380
		*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn7145(m *base.Module, l0 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var p, b, e, q, i, r, j, s, t, c, l, d, n int32
	var o, f, h, k int64
	p = m.G0
	b = p - 1888
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1864)) = l0
	e = b + 1868
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		r = *(*int32)(unsafe.Add(a, uint32(i)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		s = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	} else {
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t+164))) = b + 1856
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	h = 4
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	m.StepsLeft = g - 1
	Fn4371(m, b+96)
	a = m.M
	g = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = c
	k = 8
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+804)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+840)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = k
	d = b + 844
	*(*int64)(unsafe.Add(a, uint32(d)+460)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+468)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 856
	n = b + 1324
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = b + 1316
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, o, h, p, i, e, f, d, j, q, r, s, k, t int32
	var l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 250 <= uint32(g&255) {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = o
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	p = m.G0
	i = 16
	e = p - i
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	m.StepsLeft = b - 1
	f = Fn5133(m, 8401623, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + i
	if f != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
		if j != 0 {
			k = j
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(d)+12))
			r = *(*int32)(unsafe.Add(a, uint32(d)+8))
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			k = q + r - s
		}
		m.StepsLeft = b - 1
		t = Fn7050(m, d, k, f)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
		l = t
	} else {
		l = 0
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return l
}
func Fn7182(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
	} else {
		d = 1
		f = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(d)))
		if f != d {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(c)+4))
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
			if e != 0 {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn7265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, h, i, j, k, f, l, n, o, p int32
	_, _, _ = j, k, p
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if c == 0 {
	} else {
		d = l1 & -1048576
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if g == 0 {
			e = *(*int32)(unsafe.Add(a, uint32(d)+32))
			h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if h == 5 {
				i = 56
				j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+56)), base.Ui32(i)))
			} else {
			}
			k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(int32(56))))
		} else {
		}
		f = 1
		l = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c)+4)), base.Ui32(f)))
		if l != f {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			m.StepsLeft = b - 1
			p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn7275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k int32
	_ = k
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if d&1|base.B2i32(d&2 == 0) != 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if e == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(e)+296))
			if c == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c)))
				g = *(*int32)(unsafe.Add(a, uint32(f)+4))
				m.StepsLeft = b - 1
				h = m.T0[g].(func(*base.Module, int32) int32)(m, c)
				a = m.M
				b = m.StepsLeft
				if h != 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(c)))
					j = *(*int32)(unsafe.Add(a, uint32(i)+8))
					m.StepsLeft = b - 1
					k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612165
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7332(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, d, w, g, i, n, x, e, c, h, o, j, y, z, A int32
	var B, C, D, E, F, G, p, k, q, f, H, I, r, J, l, K int32
	var s, t, L, N, O, P, Q int32
	_, _ = P, Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25520252
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	w = m.G0
	g = w - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto e
	}
	l = i
f:
	switch l {
	case 0, 4:
		goto g
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = K << 2
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L+160)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if O == 5 {
		goto h
	}
i:
	Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(s)))
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	x = m.G1
	e = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto a
	}
	h = c & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto k
	}
	f = o
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if H != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if I == e {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1413(m, f+128, g+12)
	a = m.M
	b = m.StepsLeft
a:
	r = e + 4
	if uint32(r) < uint32(i+n<<2) {
		e = r
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = J
	goto f
k:
	j = *(*int32)(unsafe.Add(a, uint32(h)+32))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		k = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if A == 1 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[35])))
	m.StepsLeft = b - 1
	Fn3508(m, E, c, G)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto a
	}
	k = p
b:
	q = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if q == 0 {
		goto a
	}
	f = q
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if C != D {
		k = c
		goto b
	}
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto a
h:
	P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+56)), base.Ui32(s)))
	goto i
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, c, h, o, p, q, i, r, j, s, f, t, g, k int32
	var u, d, v int32
	var w int64
	e = 0
	m.StepsLeft = b - 1
	l = Fn7409(m, l0, l3, l1)
	a = m.M
	b = m.StepsLeft
	if l == e {
		g = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 != n {
		goto b
	}
c:
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = s + j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(t+f<<3-8))) = w
	g = j
a:
	m.StepsLeft = b
	return g
d:
	k = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	v = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = v
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if h != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = o + p - q
f:
	m.StepsLeft = b - 1
	r = Fn7050(m, c, i, 8412920)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		g = e
		goto a
	}
	goto c
e:
	i = h
	goto f
}
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, n, d, j, A, c, o, e, B, p, C, D, E, F, G int32
	var H, q, r, I, J, f, s, K, L, N, t, O, g, u, P, Q int32
	var h, v, R, S, T, w, U, i int32
	var x, V, k, y int64
	l = 0
	z = m.G0
	n = 32
	d = z - n
	m.G0 = d
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 510
	j = d + 24
	A = m.G0
	c = A - n
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if o != 0 {
		goto e
	}
d:
	u = 0
	m.StepsLeft = b - 1
	Fn10874(m, u, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
f:
	if g == 0 {
		i = l
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn7409(m, l0, l3, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		i = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == l3 {
		i = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if v != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	w = R + S - T
h:
	m.StepsLeft = b - 1
	U = Fn7050(m, h, w, 8412920)
	a = m.M
	b = m.StepsLeft
	i = U
	goto a
b:
	m.G0 = c + 32
	goto f
c:
	k = *(*int64)(unsafe.Add(a, uint32(j)))
	if k&510 == 256 {
		g = 1
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(d+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if s == 0 {
		goto i
	}
	t = s
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	O = Fn7388(m, f, J, t, c+8, c)
	a = m.M
	b = m.StepsLeft
	g = O
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	p = B + o<<4
	C = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if e == C {
		goto k
	}
	if e == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int64)(unsafe.Add(a, uint32(H+e<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = V
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q - 1
	goto c
l:
	if e != 0 {
		goto m
	}
	r = 8485692
n:
	m.StepsLeft = b - 1
	I = Fn7124(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto c
	}
	g = 0
	goto b
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if D != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(F+1) <= uint32(E) {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto c
	}
	g = 0
	goto b
m:
	r = 8484990
	goto n
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	t = K + L - N
	goto j
g:
	w = v
	goto h
}
func Fn7438(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c, e int64
	var d float64
	b = l1 & 4503599627370495
	if b == 0 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if uint64(b) < uint64(e&4503599627370495) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1 & 9223372036854775807
a:
	return
b:
	c = *(*int64)(unsafe.Add(a, uint32(l0)+536))
	if c == 0 {
		goto c
	}
	if l1 == c {
		goto a
	}
	d = base.F64_reinterpret_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(l0)+536)) = base.F64_sub(d, d)
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = l1
	return
}
func Fn7439(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var d, e, g, f, h, i, j int32
	_, _ = i, j
	c = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if c&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(c)
		if d == 0 {
		} else {
			e = l1 & -1048576
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			if g == 0 {
				f = *(*int32)(unsafe.Add(a, uint32(e)+32))
				h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if h == 5 {
					i = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+56)), base.Ui32(int32(80))))
				} else {
				}
				j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(int32(80))))
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn7449(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	switch l1 - 2 {
	case 0:
		m.StepsLeft = a - 1
		Fn6684(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	default:
		*(*int32)(unsafe.Add(b, _consts[0])) = 8590939
		base.Wasm_trap_unreachable()
		for {
		}
	case 2:
		m.StepsLeft = a - 1
		Fn11038(m, l0, 532, 0, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	case 4:
		if l0 != 0 {
			d = *(*int32)(unsafe.Add(b, uint32(l0)+160))
			c = 1
			*(*int32)(unsafe.Add(b, uint32(l0)+160)) = d + c
			m.StepsLeft = a - 1
			Fn1069(m, l0, 129, 0)
			b = m.M
			a = m.StepsLeft
			e = *(*int32)(unsafe.Add(b, uint32(l0)+160))
			*(*int32)(unsafe.Add(b, uint32(l0)+160)) = e - c
		} else {
		}
		m.StepsLeft = a
		return
	}
}
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, T, c, e, f, r, D, s, U, g, t, h, u, V, i, E int32
	var W, F, X, v, j, G, k, l, H, I, w, Y, n, J, Z, K int32
	var aa, x, y, ab, o, p, L, N, O, ac, P, z, A, d, ad, Q int32
	var B, ae, R, af, S, ag, q, ah int32
	var ai, aj, ak, al, am int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C == T {
		goto e
	}
	Q = C
f:
	B = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	if B != 0 {
		goto g
	}
	S = 0
	ag = m.G0
	q = ag - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	m.StepsLeft = b - 1
	ah = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == l0+40 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto i
	}
	if uint32(f) <= 67108863 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&1 != 0 {
		goto k
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(U)
	d = 0
a:
	if d == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = ad
	goto f
b:
	t = g << 4
	m.StepsLeft = b - 1
	h = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if l0+40 == e {
		goto m
	}
	if h == 0 {
		goto n
	}
	x = e
	y = h
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == 0 {
		goto p
	}
	o = y
	p = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = al
	L = 16
	N = p + L
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(N) < uint32(O+ac<<4) {
		o = o + L
		p = N
		goto q
	}
	P = O
r:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	z = y
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = 1
d:
	d = A
	goto a
h:
	g = 16
	goto b
i:
	g = 1
	goto b
j:
	r = 1
	D = f << 5
	g = f<<(uint(r)%32) | base.B2i32(15 < uint32(r<<(uint(0-base.I32_clz(D-r))%32)-D))
	goto b
k:
	m.StepsLeft = b - 1
	Fn6732(m, s&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
m:
	if h == 0 {
		goto s
	}
	v = e
	j = h
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		z = j
		goto c
	}
	k = j
	l = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aj
	H = 16
	I = l + H
	if uint32(I) < uint32(v+G<<4) {
		k = k + H
		l = I
		goto u
	}
	z = j
	goto c
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&1 == 0 {
		goto v
	}
	i = 0
	E = u & -2
	W = *(*int32)(unsafe.Add(a, uint32(E)+112))
	m.StepsLeft = b - 1
	F = Fn5610(m, W, i, t, i, E)
	a = m.M
	b = m.StepsLeft
	if F == i {
		A = i
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = X
	j = F
	goto t
v:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(V)
	d = 0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&1 == 0 {
		goto w
	}
	n = 0
	J = w & -2
	Z = *(*int32)(unsafe.Add(a, uint32(J)+112))
	m.StepsLeft = b - 1
	K = Fn5610(m, Z, n, t, n, J)
	a = m.M
	b = m.StepsLeft
	if K == n {
		A = n
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aa
	y = K
	goto o
w:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(Y)
	d = 0
	goto a
p:
	P = x
	goto r
l:
	m.StepsLeft = b
	return 0
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = ae + B<<4
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(R-8))) = af
	*(*int64)(unsafe.Add(a, uint32(R-16))) = am
	m.StepsLeft = b
	return 1
}
func Fn7521(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		if d != 0 {
			f = *(*int32)(unsafe.Add(b, uint32(d)))
			g = *(*int32)(unsafe.Add(b, uint32(f)+4))
			m.StepsLeft = a - 1
			m.T0[g].(func(*base.Module, int32))(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if e != c+16 {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7522(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, d, h, i, f int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if g != 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		e = 0
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		if c == e {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			if d != 0 {
				h = *(*int32)(unsafe.Add(b, uint32(d)))
				i = *(*int32)(unsafe.Add(b, uint32(h)+4))
				m.StepsLeft = a - 1
				m.T0[i].(func(*base.Module, int32))(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if f != c+16 {
				m.StepsLeft = a - 1
				Fn1062(m, f)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[77])))
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = Fn5450(m, l0, g, 34)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		m.StepsLeft = a - 1
		Fn11038(m, l0, 540, c, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, d, e, h, f int32
	var i int64
	g = m.G0
	a = g - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3 + 4
	i = *(*int64)(unsafe.Add(b, uint32(a)+20))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	m.StepsLeft = c - 1
	d = Fn7685(m, l0, l1, l2, a+8, 540, a+28)
	b = m.M
	c = m.StepsLeft
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(a)+28))
		if uint32(e) <= 1 {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(e+l3))))
			f = h
		} else {
			f = 0
		}
		*(*uint8)(unsafe.Add(b, uint32(l4))) = uint8(f)
	} else {
	}
	m.G0 = a + 32
	m.StepsLeft = c
	return d
}
func Fn7703(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	var d, e, g, f, h, i, j, k int32
	_, _ = i, j
	c = *(*int64)(unsafe.Add(b, uint32(l1+32)))
	if c&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(c)
		if d == 0 {
		} else {
			e = l1 & -1048576
			g = *(*int32)(unsafe.Add(b, uint32(e)))
			if g == 0 {
				f = *(*int32)(unsafe.Add(b, uint32(e)+32))
				h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
				if h == 5 {
					i = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(f)+56)), base.Ui32(int32(5736))))
				} else {
				}
				j = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(f)+48)), base.Ui32(int32(5736))))
			} else {
			}
			m.StepsLeft = a - 1
			k = Fn2277(m, d)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn1062(m, k)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, c, k, e, s, d, l, i, t, f, j, n, o, p, u int32
	var v, q, w, x, y, z, A, B, C int32
	var g int64
	h = 0
	r = m.G0
	c = r - 48
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	k = 16
	e = c + k
	s = m.G0
	d = s - k
	m.G0 = d
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == h)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == h)|base.F64_ne(l2, base.F64_trunc(l2))) == h {
		goto c
	}
	x = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if x&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	z = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	m.StepsLeft = b - 1
	Fn10886(m, l2, d+4)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(C)
d:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	l = c + 47
	i = base.I32_trunc_sat_f64_s(l2)
	if 0 <= i {
		goto e
	}
	t = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	f = 0 - i
	j = c + 17
f:
	n = l - j
	if n <= 9 {
		goto g
	}
b:
	m.StepsLeft = b - 1
	v = Fn622(m, j, f)
	a = m.M
	b = m.StepsLeft
	q = v
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(w)
	goto d
e:
	f = i
	j = e
	goto f
g:
	o = 1
	p = int32(uint32((32-base.I32_clz(f|o))*1233) >> 12)
	u = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[78])))
	if n < p-base.B2i32(uint32(f) < uint32(u))+o {
		q = l
		goto h
	}
	goto b
	goto b
}
func Fn7829(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, k, t, l, e, h, u, d, n, i, v, f, j, o, p int32
	var q, w, x, r, y, z, A, B, C, D, E int32
	var g int64
	s = m.G0
	c = s - 48
	m.G0 = c
	k = base.F64_ge(base.F64_abs(l1), float64(4.294967296e+09))
	if k != 0 {
		goto c
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(k == 0)
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	l = 16
	e = c + l
	h = 0
	u = m.G0
	d = u - l
	m.G0 = d
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == h)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == h)|base.F64_ne(l1, base.F64_trunc(l1))) == h {
		goto e
	}
	z = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if z&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	B = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(B)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	m.StepsLeft = b - 1
	Fn10886(m, l1, d+4)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(E)
f:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn11038(m, t, 738, c, 1)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	n = c + 47
	i = base.I32_trunc_sat_f64_s(l1)
	if 0 <= i {
		goto g
	}
	v = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	f = 0 - i
	j = c + 17
h:
	o = n - j
	if o <= 9 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	x = Fn622(m, j, f)
	a = m.M
	b = m.StepsLeft
	r = x
j:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(y)
	goto f
g:
	f = i
	j = e
	goto h
i:
	p = 1
	q = int32(uint32((32-base.I32_clz(f|p))*1233) >> 12)
	w = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[78])))
	if o < q-base.B2i32(uint32(f) < uint32(w))+p {
		r = n
		goto j
	}
	goto b
	goto b
}
func Fn7836(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, e, f, d int64
	var g int32
	a = *(*int64)(unsafe.Add(b, uint32(l1)))
	c = 1000000000
	e = a * c
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = e + base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	d = 32
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(e))) + (base.I64_extend_i32_s(g>>31) + a>>63&-1000000000 + int64(uint64(int64(uint64(a)>>(uint(d)%64))*c+int64(uint64(a&4294967295*c)>>(uint(d)%64)))>>(uint(d)%64)))
	return
}
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var c, i, f, b, g, j, h, d int32
	c = 0
	i = m.G0
	f = 80
	b = i - f
	m.G0 = b
	base.MemoryFill(m, b, c, f)
	if l1 != 0 {
		g = l2 + 16
	} else {
		g = 8637704
	}
	m.StepsLeft = a - 1
	j = Fn7833(m, l0, g, b)
	e = m.M
	a = m.StepsLeft
	if j == 0 {
		d = c
	} else {
		m.StepsLeft = a - 1
		h = Fn7832(m, l0, b)
		e = m.M
		a = m.StepsLeft
		if h == 0 {
			d = c
		} else {
			*(*int64)(unsafe.Add(e, uint32(l2))) = base.I64_extend_i32_u(h) | -498216206336
			d = 1
		}
	}
	m.G0 = b + 80
	m.StepsLeft = a
	return d
}
func Fn7894(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, J, c, t, e, u, K, f, v, l, L, h, n, w, x, y int32
	var N, O, o, P, Q, R, S, z, T, U, A, V, B, d, C, g int32
	var W, X, Y, Z, D, aa, ab, ac, ad, ae, E, p, i, F, G, H int32
	var q, r, af, I, s int32
	var j int64
	k = 0
	J = m.G0
	c = J - 48
	m.G0 = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	t = 16
	e = c + t
	u = c + 12
	K = m.G0
	f = K - t
	m.G0 = f
	if base.B2i32(base.F64_ge(l0, float64(-2.147483648e+09)) == k)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l0)&9223372036854775807))|(base.B2i32(base.F64_le(l0, float64(2.147483647e+09)) == k)|base.F64_ne(l0, base.F64_trunc(l0))) == k {
		goto d
	}
	Q = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Q&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	S = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(S)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	m.StepsLeft = b - 1
	Fn10886(m, l0, f+4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(z+T))) = uint8(U)
	A = z
e:
	if u != 0 {
		goto f
	}
g:
	m.G0 = f + 16
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = e + V
	d = B - e
	C = l1 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if W == 1 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ac-g) < uint32(d) {
		goto i
	}
	E = g
j:
	p = E + d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	if uint32(p) < uint32(g) {
		goto k
	}
	if e != 0 {
		goto l
	}
	i = 1
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto n
	}
	G = 2
o:
	H = g<<1 + G
	if uint32(d) <= 15 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn315(m, i, d, H, p-g)
	a = m.M
	b = m.StepsLeft
a:
	s = 1
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
d:
	v = c + 47
	l = base.I32_trunc_sat_f64_s(l0)
	if 0 <= l {
		goto q
	}
	L = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
	h = 0 - l
	n = c + 17
r:
	w = v - n
	if w <= 9 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	O = Fn622(m, n, h)
	a = m.M
	b = m.StepsLeft
	o = O
u:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(P)
	A = o - e
	goto e
q:
	h = l
	n = e
	goto r
s:
	x = 1
	y = int32(uint32((32-base.I32_clz(h|x))*1233) >> 12)
	N = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[78])))
	if w < y-base.B2i32(uint32(h) < uint32(N))+x {
		o = v
		goto u
	}
	goto t
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	goto g
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(X) < uint32(d+g) {
		goto v
	}
	D = g
w:
	if d != 0 {
		goto x
	}
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ab + d
	goto a
v:
	m.StepsLeft = b - 1
	Y = Fn1105(m, C, d)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		D = Z
		goto w
	}
	s = 0
	goto c
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, aa+D, e, d)
	goto y
i:
	m.StepsLeft = b - 1
	ad = Fn1106(m, C, d)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		E = ae
		goto j
	}
	s = 0
	goto c
l:
	i = e
	goto m
n:
	G = F
	goto o
p:
	if e == B {
		goto a
	}
	q = H
	r = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(af)
	I = r + 1
	if uint32(I) < uint32(d+i) {
		q = q + 2
		r = I
		goto z
	}
	goto a
	goto a
}
func Fn7949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, g, h int32
	var i float64
	var b, f int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 16
	e = *(*int32)(unsafe.Add(a, uint32(c-8)))
	i = *(*float64)(unsafe.Add(a, uint32(e+d)))
	g = *(*int32)(unsafe.Add(a, uint32(e+24)))
	h = base.I32_div_s(g, int32(1000000))
	b = base.I64_trunc_sat_f64_s(i)*1000 + base.I64_extend_i32_s(h)
	if uint64(b+2147483648) < 4294967296 {
		f = b&4294967295 | -541165879296
	} else {
		f = base.I64_reinterpret_f64(base.F64_convert_i64_s(b))
	}
	*(*int64)(unsafe.Add(a, uint32(c-d))) = f
	return 1
}
func Fn7951(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var F, g, c, G, q, H, d, h, r, i, s, t, j, u, k, v int32
	var e, l, b, w, x, I, n, y, J int32
	var K, o, z, A, B, C, D, p, E int64
	var L float64
	F = m.G0
	g = 16
	c = F - g
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(G-8)))
	K = *(*int64)(unsafe.Add(a, uint32(q+24)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(K)
	L = *(*float64)(unsafe.Add(a, uint32(q+g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_trunc_sat_f64_s(L)
	H = m.G0
	d = H - g
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	r = base.B2i32(0 < h) & base.B2i32(o < 0)
	if r != 0 {
		goto c
	}
	i = h
d:
	s = i >> 31
	t = i ^ s - s
	z = o + base.I64_extend_i32_u(r)
	A = z >> 63
	B = z ^ A - A
	C = 1000000000
	D = B & 4294967295 * C
	j = t + base.I32_wrap_i64(D)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	p = 32
	u = base.I32_wrap_i64(int64(uint64(D)>>(uint(p)%64))) + base.B2i32(uint32(j) < uint32(t))
	E = int64(uint64(B)>>(uint(p)%64)) * C
	k = u + base.I32_wrap_i64(E)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	v = base.I32_wrap_i64(int64(uint64(E)>>(uint(p)%64))) + base.B2i32(uint32(k) < uint32(u))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if v != 0 {
		e = 3
		goto a
	}
	if k != 0 {
		e = 2
		goto a
	}
	e = base.B2i32(j != 0)
a:
	l = 0
	m.StepsLeft = f - 1
	b = Fn5350(m, l0, e, base.I32_wrap_i64(int64(uint64(o)>>63)), l)
	a = m.M
	f = m.StepsLeft
	if base.B2i32(b == l)|base.B2i32(e == l) != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(w) <= uint32(e-1) {
		goto e
	}
	x = e << 2
	if x == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) < 3 {
		goto f
	}
	n = I
g:
	if n != 0 {
		goto h
	}
	y = 4
i:
	base.MemoryCopy(m, y, d+4, x)
b:
	m.G0 = d + 16
	if b != 0 {
		goto j
	}
k:
	m.G0 = c + 16
	m.StepsLeft = f
	return base.B2i32(b != 0)
c:
	i = h - 1000000000
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = b + 8
	goto g
h:
	y = n
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(J-16))) = base.I64_extend_i32_u(b) | -493921239040
	goto k
}
func Fn7992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, h, i, e, c, j, k, f, l, n, o, p, q, x, r int32
	var s, y, t, z, g, d, A int32
	var u int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v-8)))
	u = *(*int64)(unsafe.Add(a, uint32(w+24)))
	if u&240 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 2
	i = base.I32_wrap_i64(u) & 15 << (uint(h) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	if uint32(c) <= uint32(h) {
		goto d
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = x + r
	s = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, s)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = y - r
	d = s
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	d = g
	goto e
a:
	m.StepsLeft = b - 1
	z = Fn5977(m, l0, e, c, 0)
	a = m.M
	b = m.StepsLeft
	g = z
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if t != 0 {
		g = t
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	if l == 255 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if n < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	if o == 255 {
		goto a
	}
	p = k + l<<8 + o<<2
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	g = q
	goto b
i:
	p = k + f<<2 + 16384
	goto j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(A-16))) = base.I64_extend_i32_u(d) | -489626271744
	goto g
}
func Fn8014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = m.G0
	b = d - 32
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e-16))) = -541165879289
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	return 1
}
func Fn8266(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, e, c, i, f, d, g int32
	h = m.G0
	b = h - 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c+1) <= uint32(e) {
		goto b
	}
	g = 0
c:
	return g
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(e) <= uint32(c) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	if f == 84 {
		d = b + 14
		goto a
	}
	if f != 116 {
		d = b + 16
		goto a
	}
	d = b + 15
a:
	g = base.B2i32(d-(b+14) != 2)
	goto c
}
func Fn8373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, h, i, e, c, j, k, f, l, n, o, p, q, x, r int32
	var s, y, t, z, g, d, A int32
	var u int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v-8)))
	u = *(*int64)(unsafe.Add(a, uint32(w+40)))
	if u&240 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 2
	i = base.I32_wrap_i64(u) & 15 << (uint(h) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	if uint32(c) <= uint32(h) {
		goto d
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = x + r
	s = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, s)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = y - r
	d = s
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	d = g
	goto e
a:
	m.StepsLeft = b - 1
	z = Fn5977(m, l0, e, c, 0)
	a = m.M
	b = m.StepsLeft
	g = z
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if t != 0 {
		g = t
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	if l == 255 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if n < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	if o == 255 {
		goto a
	}
	p = k + l<<8 + o<<2
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	g = q
	goto b
i:
	p = k + f<<2 + 16384
	goto j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(A-16))) = base.I64_extend_i32_u(d) | -489626271744
	goto g
}
func Fn8428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, d, e, c int32
	b = 25542640
	if l0 == b {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn1064(m, l0, l1)
	a = m.StepsLeft
	c = e
c:
	m.StepsLeft = a
	return c
a:
	if l1 == 0 {
		c = b
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn1061(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return 25542640
}
func Fn8431(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c int32
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = e
	*(*int32)(unsafe.Add(a, _consts[93])) = e
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	if f != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	*(*int32)(unsafe.Add(a, _consts[97])) = c
	m.StepsLeft = b
	return 1
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, c, q, z, d, g, f, e, h, i, j, A, B, r, s int32
	var k, l, n, C, D, t, u, o, p, v, w, E, F int32
	if l0 == l1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	c = y + 1
	q = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < z {
		o = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= d {
		o = 1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = g + 1
	e = c + d
	if base.B2i32(e <= c)|base.B2i32(e <= 0) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	if g < 0 {
		goto d
	}
	if f < d {
		goto j
	}
	i = d
k:
	if i < e {
		goto l
	}
	j = e
m:
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, A, j)
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
e:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	p = s
f:
	if p == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	w = v + 1
	if w == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, E, F, w)
a:
	m.StepsLeft = b
	return
b:
	p = o
	goto f
c:
	if c <= 0 {
		goto g
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	if g < 0 {
		goto h
	}
	if f < d {
		goto n
	}
	l = d
o:
	if l < c {
		goto p
	}
	n = c
q:
	if n == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, k, C, n)
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
i:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	p = u
	goto f
j:
	i = f
	goto k
l:
	j = i
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	o = 0
	goto b
n:
	l = f
	goto o
p:
	n = l
	goto q
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, c, q, y, d, g, f, e, h, i, j, z, A, r, s int32
	var k, l, n, B, C, t, u, o, p, v, D, E, F, G int32
	w = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = x + 2
	q = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < y {
		o = q
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= d {
		o = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = g + 1
	e = c + d
	if base.B2i32(e <= c)|base.B2i32(e <= 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	if g < 0 {
		goto c
	}
	if f < d {
		goto i
	}
	i = d
j:
	if i < e {
		goto k
	}
	j = e
l:
	if j == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, z, j)
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
d:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	p = s
e:
	if p != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return l0
a:
	p = o
	goto e
b:
	if c <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	if g < 0 {
		goto g
	}
	if f < d {
		goto o
	}
	l = d
p:
	if l < c {
		goto q
	}
	n = c
r:
	if n == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, k, B, n)
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
h:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	p = u
	goto e
i:
	i = f
	goto j
k:
	j = i
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	o = 0
	goto a
o:
	l = f
	goto p
q:
	n = l
	goto r
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(v+D))) = uint8(w)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(G)
	goto n
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h int32
	b = 0
	if base.B2i32(l1 <= l4)&base.B2i32(b < l1) == b {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l5))) = c
		return c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = e - f
	if l1 <= d {
		*(*int32)(unsafe.Add(a, uint32(l5))) = d
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return g + h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	return l3
}
func Fn8481(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, d, e int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch f {
	case 0:
		e = 8637602
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return e
b:
	e = l0 + 19
	goto a
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if c != 0 {
		goto d
	}
	d = 8637602
e:
	m.StepsLeft = a
	return d
d:
	d = c
	goto e
}
func Fn8483(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, e, g int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25543456
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h != 2 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(c)+8))
			f = 0
			if base.B2i32(d == f)|base.B2i32(d == 25542640) == f {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			e = *(*int32)(unsafe.Add(b, uint32(c)+4))
			g = 0
			if base.B2i32(e == g)|base.B2i32(e == 25542640) == g {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn8499(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, f, g, h, c, k, i, d int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch j {
	case 0:
		d = 8637602
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return d
b:
	d = l0 + 19
	goto a
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if f != 0 {
		d = f
		goto a
	}
	g = 8637602
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if h != 0 {
		goto d
	}
	c = g
e:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 64 {
		goto f
	}
	i = c
g:
	m.StepsLeft = a
	return i
d:
	c = h
	goto e
f:
	i = g
	goto g
}
func Fn8502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, g, d, n, e, h, i, j, o, k, p, f int32
	c = 0
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c < l {
		f = c
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+108))
		if g != 0 {
			d = g
		} else {
			d = 8637602
		}
		n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
		if n == 0 {
			f = c
		} else {
			e = d
			h = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				i = 1
				j = h + i
				m.StepsLeft = a - 1
				o = Fn1018(m, e)
				b = m.M
				a = m.StepsLeft
				k = o + e + i
				p = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
				if p != 0 {
					e = k
					h = j
					continue
				}
				break
				break
			}
			f = j
		}
	}
	m.StepsLeft = a
	return f
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, g, d, h, i, e int32
	f = 0
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f < j {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn1018(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = c + g + 1
	if l1 != 0 {
		h = c
		i = g
		goto b
	}
	e = c
c:
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	e = h
	goto c
a:
	d = 0
	if l1 == d {
		e = d
		goto c
	}
	h = d
	i = f
	goto b
}
func Fn8512(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25544324
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		f = 0
		if base.B2i32(d == f)|base.B2i32(d == 25542640) == f {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(e)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn8513(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25544324
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		f = 0
		if base.B2i32(d == f)|base.B2i32(d == 25542640) == f {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if e != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(e)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, e)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8524(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, y, d, z, o, e, f, p, g, h, q, r, s, i, j, t int32
	var k, l, u, v, w, A, B, n, C, D, x int32
	c = *(*int32)(unsafe.Add(b, _consts[98]))
	if c == 0 {
	} else {
		y = *(*int32)(unsafe.Add(b, uint32(c)))
		m.StepsLeft = a - 1
		Fn8838(m, y)
		b = m.M
		a = m.StepsLeft
		d = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if d == 0 {
		} else {
			z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
			if z == 0 {
			} else {
				o = *(*int32)(unsafe.Add(b, uint32(d)))
				if o == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, o)
					b = m.M
					a = m.StepsLeft
				}
			}
			if d == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			}
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)+264))
		if e == 0 {
		} else {
			f = e - 4
			p = *(*int32)(unsafe.Add(b, uint32(f)))
			if p != 0 {
				g = p * 28
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					h = *(*int32)(unsafe.Add(b, uint32(g+(e-16))))
					q = 0
					if base.B2i32(h == q)|base.B2i32(h == 25542640) == q {
						m.StepsLeft = a - 1
						Fn1062(m, h)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					r = g - 28
					if r != 0 {
						g = r
						continue
					}
					break
					break
				}
			} else {
			}
			if f == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, f)
				b = m.M
				a = m.StepsLeft
			}
		}
		s = *(*int32)(unsafe.Add(b, uint32(c)+276))
		if s != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, s)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+280))
		if i == 0 {
		} else {
			j = i - 4
			t = *(*int32)(unsafe.Add(b, uint32(j)))
			if t != 0 {
				k = t * 28
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					l = *(*int32)(unsafe.Add(b, uint32(k+(i-16))))
					u = 0
					if base.B2i32(l == u)|base.B2i32(l == 25542640) == u {
						m.StepsLeft = a - 1
						Fn1062(m, l)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					v = k - 28
					if v != 0 {
						k = v
						continue
					}
					break
					break
				}
			} else {
			}
			if j == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, j)
				b = m.M
				a = m.StepsLeft
			}
		}
		w = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if w != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, w)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		A = *(*int32)(unsafe.Add(b, uint32(c)+12))
		m.StepsLeft = a - 1
		Fn8591(m, A)
		b = m.M
		a = m.StepsLeft
		B = *(*int32)(unsafe.Add(b, uint32(c)+8))
		m.StepsLeft = a - 1
		Fn8591(m, B)
		b = m.M
		a = m.StepsLeft
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = 0
	n = *(*int32)(unsafe.Add(b, _consts[99]))
	if n != 0 {
		C = *(*int32)(unsafe.Add(b, uint32(n)))
		D = *(*int32)(unsafe.Add(b, uint32(C)+4))
		m.StepsLeft = a - 1
		m.T0[D].(func(*base.Module, int32))(m, n)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	x = 0
	*(*int32)(unsafe.Add(b, _consts[100])) = x
	*(*int32)(unsafe.Add(b, _consts[99])) = x
	m.StepsLeft = a
	return 1
}
func Fn8537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, A, B, h, C, D, i, j, k, e, E, l, n, F, G, o int32
	var H, I, p, q, r, f, J, s, t, K, R, L, N, u, O, P int32
	var v, w, x, g, Q, y, z, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(h == d)|base.B2i32(h != C) != 0 {
		l = h
		n = C
		goto b
	}
	D = 1
	i = A + D
	j = B + D
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto b
	}
	E = 1
	if e == k {
		i = i + E
		j = j + E
		goto e
	}
	l = e
	n = k
b:
	if l-n != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(o == 0)|base.B2i32(o != H) != 0 {
		s = o
		t = H
		goto c
	}
	I = 1
	p = F + I
	q = G + I
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f == 0 {
		s = f
		t = r
		goto c
	}
	J = 1
	if f == r {
		p = p + J
		q = q + J
		goto f
	}
	s = f
	t = r
c:
	if s-t != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != R {
		c = d
		goto a
	}
	if 0 < K {
		c = 1
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(u == 0)|base.B2i32(u != O) != 0 {
		y = u
		z = O
		goto d
	}
	P = 1
	v = L + P
	w = N + P
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 0 {
		y = g
		z = x
		goto d
	}
	Q = 1
	if g == x {
		v = v + Q
		w = w + Q
		goto g
	}
	y = g
	z = x
d:
	c = base.B2i32(y-z == 0)
a:
	m.StepsLeft = b
	return c
}
func Fn8544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn8549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, s, l, c, t, n, u, e, f, g, o, p, q, h, r int32
	var i, j int32
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != s {
		j = k
		goto a
	}
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = d - 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	if t != u {
		j = k
		goto a
	}
	e = 0
	if c == e {
		i = e
		goto b
	}
	f = l
	g = n
	o = c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == q {
		goto e
	}
	i = p - q
b:
	j = base.B2i32(i == 0)
a:
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return 1
e:
	h = 1
	r = o - h
	if r != 0 {
		f = f + h
		g = g + h
		o = r
		goto d
	}
	i = e
	goto b
}
func Fn8573(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, g, e, f int32
	if 0 < l1 {
		d = l1
		b = l0 + 12
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
			if g&1 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(b-8)))
				if e == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, e)
					c = m.M
					a = m.StepsLeft
				}
			}
			f = d - 1
			if f != 0 {
				d = f
				b = b + 16
				continue
			}
			break
			break
		}
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, f, d, c, i, j, k int32
	_ = k
	e = 0
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25837860
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if h == e {
		goto a
	}
	f = e
	d = l1 + 2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = f + 1
	i = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if i != 0 {
		f = c
		d = d + 2
		goto b
	}
	if c == 0 {
		goto a
	}
	if c < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn8749(m, l0, l1, 0, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return l0
c:
	j = 1
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(j)
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a
	return l0
}
func Fn8586(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, e int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto b
	}
	if l0 == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(c == 0)|base.B2i32(c == 25542640) != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = f
d:
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	e = d
	goto d
}
func Fn8598(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var b, c, d, h, l, e, i, n, j, k, f int32
	b = 0
	c = *(*int32)(unsafe.Add(g, uint32(l0)))
	if c == b {
		f = b
	} else {
		m.StepsLeft = a - 1
		d = Fn1018(m, c)
		g = m.M
		a = m.StepsLeft
		h = 32
		l = base.I32_div_s(d-h, h)
		if d <= 0 {
			f = b
		} else {
			e = c
			i = b
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = int32(*(*uint8)(unsafe.Add(g, uint32(e))))
				j = n + i*37
				k = e + l + 1
				if uint32(k) < uint32(c+d) {
					e = k
					i = j
					continue
				}
				break
				break
			}
			f = j
		}
	}
	m.StepsLeft = a
	return f
}
func Fn8599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, f, g, j, p, h, k, i, l, n, o, c int32
	a = 0
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	if e == a {
		c = a
	} else {
		f = *(*int32)(unsafe.Add(d, uint32(e)))
		if f == 0 {
			c = a
		} else {
			g = *(*int32)(unsafe.Add(d, uint32(e)+4))
			j = 32
			p = base.I32_div_s(g-j, j)
			if g <= 0 {
				c = a
			} else {
				h = f
				k = a
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					i = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
					if uint32((i-65)&255) < 26 {
						l = i | 32
					} else {
						l = i
					}
					n = k*37 + l&255
					o = h + p + 1
					if uint32(o) < uint32(f+g) {
						h = o
						k = n
						continue
					}
					break
					break
				}
				c = n
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn8617(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e int32
	var d int64
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto b
	}
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
a:
	m.StepsLeft = b
	return
b:
	if c != 25542640 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	if l0 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn8625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, g, j, h, e, k, c int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < i {
		c = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if f == 0 {
			c = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if g == 0 {
				c = d
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(g)+4))
				*(*int32)(unsafe.Add(a, uint32(f))) = j
				h = 0
				e = *(*int32)(unsafe.Add(a, uint32(g)))
				if base.B2i32(l1 == h)|base.B2i32(e == h) != 0 {
					c = e
				} else {
					m.StepsLeft = b - 1
					k = Fn1018(m, e)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(l1))) = k
					c = e
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn8635(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, d, e, f, a int32
	b = 0
	if uint32(l1) < 3 {
		a = b
	} else {
		d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
		if d != 45 {
			a = b
		} else {
			e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			switch e - 84 {
			case 0, 1, 4, 32, 33, 36:
				f = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
				a = base.B2i32(f == 45)
			default:
				a = b
			}
		}
	}
	return a
}
func Fn8638(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, j, d, k, l, g, h, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[101]))
	if f == 0 {
		goto b
	}
	d = f
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	switch k {
	case 0:
		e = 8637602
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	j = Fn8475(m, c+12)
	b = m.M
	a = m.StepsLeft
	d = j
	goto c
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	e = d + 19
	goto a
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+28))
	g = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if g != 0 {
		goto f
	}
	h = 8637602
g:
	e = h
	goto a
f:
	h = g
	goto g
}
func Fn8642(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, e)
		b = m.M
		a = m.StepsLeft
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		c = f
	} else {
		c = d
	}
	if c != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, e, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if i == 0 {
		e = 0
		g = e
		h = e
	} else {
		m.StepsLeft = a - 1
		f = Fn1018(m, c)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(d)+4)) = c + f + 1
		g = c
		h = f
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = h
	} else {
	}
	m.StepsLeft = a
	return g
}
func Fn8678(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d, f int32
	var e int64
	_ = f
	m.StepsLeft = c - 1
	a = Fn1061(m, 152)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
		d = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+20)) = uint8(d)
		*(*int64)(unsafe.Add(b, uint32(a)+12)) = 4294967321
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 25808120
		*(*int32)(unsafe.Add(b, uint32(a))) = 25808064
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 52
		m.StepsLeft = c - 1
		f = Fn8670(m, a, l0, d)
		b = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn8703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, G, k, q, r, s, H, d, I, t, u, l, h, v, e, w int32
	var f, x, b, g, y, J, z, i, j, A, n, B, K, L, N, O int32
	var P, C, Q, D, E, F, R, o int32
	_ = Q
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&1 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_extend16_s(p)
	if k < 0 {
		goto h
	}
	q = k >> 5
i:
	if q == 0 {
		goto j
	}
	r = k & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
j:
	s = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	R = Fn8702(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	o = R
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
g:
	r = 2
	goto k
h:
	q = G
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t <= 0 {
		o = l1
		goto e
	}
	u = t
	l = s
	h = s
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = 1
	e = h + v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(w+h<<(uint(v)%32)))))
	if f&64512 != 55296 {
		b = f
		g = e
		goto d
	}
	if e == u {
		b = f
		g = e
		goto d
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w+e<<1))))
	if x&64512 != 56320 {
		b = f
		g = e
		goto d
	}
	b = f<<10 + x - 56613888
	g = h + 2
d:
	if l2 != 0 {
		goto n
	}
	if uint32(b) < 32 {
		goto a
	}
	if uint32(b) < 127 {
		goto b
	}
	if uint32(b) < 160 {
		goto a
	}
	if uint32(b) < 55296 {
		goto b
	}
	y = 65534
	if base.B2i32(b&y == y)|base.B2i32(uint32(b) < 57344)|base.B2i32(uint32(b-64976) < 32) != 0 {
		goto a
	}
	if uint32(b) < 1114112 {
		goto o
	}
a:
	if l&-2147483647 != 1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	i = base.I32_extend16_s(z)
	if i < 0 {
		goto p
	}
	j = i >> 5
q:
	A = 1
	n = j - A
	B = 0
	if n|base.B2i32(z&A == B) == B {
		goto r
	}
	if j == 0 {
		goto c
	}
	if j <= 1024 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	N = i | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(N)
c:
	m.StepsLeft = c - 1
	Fn8921(m, l1, b)
	a = m.M
	c = m.StepsLeft
	E = 0
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g < F {
		u = F
		l = E
		h = g
		goto m
	}
	o = l1
	goto e
f:
	m.StepsLeft = c - 1
	Q = Fn8749(m, l1, d+12, 0, C)
	a = m.M
	c = m.StepsLeft
	if b == 92 {
		goto u
	}
	D = 0
v:
	E = D
	goto t
b:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b)
	C = 1
	goto f
o:
	if uint32(b) < 65536 {
		goto b
	}
	O = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(O)
	P = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(P)
	C = 2
	goto f
n:
	if uint32(b-127) < 4294967201 {
		goto a
	}
	goto b
p:
	j = J
	goto q
r:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(K)
	goto c
s:
	L = i&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(L)
	goto c
u:
	D = l + 1
	goto v
}
func Fn8704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, H, l, r, s, e, t, I, d, J, u, v, n, i, w, f int32
	var x, g, y, b, h, z, K, A, j, k, B, o, C, L, N, O int32
	var P, Q, D, R, E, F, G, S, p int32
	_ = R
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&1 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_extend16_s(q)
	if l < 0 {
		goto h
	}
	r = l >> 5
i:
	if r == 0 {
		goto j
	}
	s = l & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(s)
j:
	e = l0 - 4
	t = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if J != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	S = Fn8702(m, e, l1, l2)
	a = m.M
	c = m.StepsLeft
	p = S
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return p
g:
	s = 2
	goto k
h:
	r = H
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if u <= 0 {
		p = l1
		goto e
	}
	v = u
	n = t
	i = t
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = 1
	f = i + w
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(x+i<<(uint(w)%32)))))
	if g&64512 != 55296 {
		b = g
		h = f
		goto d
	}
	if f == v {
		b = g
		h = f
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x+f<<1))))
	if y&64512 != 56320 {
		b = g
		h = f
		goto d
	}
	b = g<<10 + y - 56613888
	h = i + 2
d:
	if l2 != 0 {
		goto n
	}
	if uint32(b) < 32 {
		goto a
	}
	if uint32(b) < 127 {
		goto b
	}
	if uint32(b) < 160 {
		goto a
	}
	if uint32(b) < 55296 {
		goto b
	}
	z = 65534
	if base.B2i32(b&z == z)|base.B2i32(uint32(b) < 57344)|base.B2i32(uint32(b-64976) < 32) != 0 {
		goto a
	}
	if uint32(b) < 1114112 {
		goto o
	}
a:
	if n&-2147483647 != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	j = base.I32_extend16_s(A)
	if j < 0 {
		goto p
	}
	k = j >> 5
q:
	B = 1
	o = k - B
	C = 0
	if o|base.B2i32(A&B == C) == C {
		goto r
	}
	if k == 0 {
		goto c
	}
	if k <= 1024 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	O = j | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(O)
c:
	m.StepsLeft = c - 1
	Fn8921(m, l1, b)
	a = m.M
	c = m.StepsLeft
	F = 0
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h < G {
		v = G
		n = F
		i = h
		goto m
	}
	p = l1
	goto e
f:
	m.StepsLeft = c - 1
	R = Fn8749(m, l1, d+12, 0, D)
	a = m.M
	c = m.StepsLeft
	if b == 92 {
		goto u
	}
	E = 0
v:
	F = E
	goto t
b:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b)
	D = 1
	goto f
o:
	if uint32(b) < 65536 {
		goto b
	}
	P = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(P)
	Q = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(Q)
	D = 2
	goto f
n:
	if uint32(b-127) < 4294967201 {
		goto a
	}
	goto b
p:
	k = K
	goto q
r:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(L)
	goto c
s:
	N = j&31 | o<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(N)
	goto c
u:
	E = n + 1
	goto v
}
func Fn8724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	return base.B2i32(b|c == 0) & base.B2i32(d == 69) & base.B2i32(19 < uint32(e)) & base.B2i32(f == 109) & base.B2i32(g == 111) & base.B2i32(h == 106) & base.B2i32(i == 1)
}
func Fn8741(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	_ = h
	d = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	e = l0 + 4
	if base.B2i32(d == 0)|base.B2i32(d == e) != 0 {
	} else {
		m.StepsLeft = a - 1
		f = Fn8674(m, d)
		b = m.M
		a = m.StepsLeft
		if f == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, f)
			b = m.M
			a = m.StepsLeft
		}
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	g = 0
	if base.B2i32(c == 25542640)|base.B2i32(c == g)|base.B2i32(c == l0+192) == g {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	h = Fn8674(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8751(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e, j int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
}
func Fn8760(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, d, g, h, i int32
	m.StepsLeft = a - 1
	c = Fn1061(m, 64)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	f = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(c))) = 25837860
	e = 0
	m.StepsLeft = a - 1
	d = Fn8750(m, c, l0, e)
	b = m.M
	a = m.StepsLeft
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&1 == e {
		m.StepsLeft = a
		return d
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn8761(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn8762(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25837860
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		c = g - 4
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(b, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if uint32(l0) < uint32(c) {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if b&2 != 0 {
			d = l1 + 6
		} else {
			d = g
		}
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1+d))))
		e = h
	} else {
		e = 65535
	}
	return e
}
func Fn8767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if uint32(l1) < uint32(c) {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if b&2 != 0 {
			d = l0 + 6
		} else {
			d = g
		}
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1+d))))
		e = h
	} else {
		e = 65535
	}
	return e
}
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, e, f, p, g, b, h, i, d, j, k, l, n, q int32
	_ = q
	o = *(*int32)(unsafe.Add(c, uint32(l3)+16))
	e = int32(*(*uint16)(unsafe.Add(c, uint32(l3)+4)))
	if e&2 != 0 {
		f = l3 + 6
	} else {
		f = o
	}
	p = *(*int32)(unsafe.Add(c, uint32(l3)+8))
	g = base.I32_extend16_s(e)
	if g < 0 {
		b = p
	} else {
		b = g >> 5
	}
	if l4 < b {
		h = l4
	} else {
		h = b
	}
	i = 0
	if i <= l4 {
		d = h
	} else {
		d = i
	}
	j = b - d
	if l5 < j {
		k = l5
	} else {
		k = j
	}
	l = 0
	if l <= l5 {
		n = k
	} else {
		n = l
	}
	m.StepsLeft = a - 1
	q = Fn8759(m, l0, l1, l2, f, d, n)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, e, f, p, g, b, h, i, d, j, k, l, n, q int32
	_ = q
	if l3 != 0 {
		o = *(*int32)(unsafe.Add(c, uint32(l1)+16))
		e = int32(*(*uint16)(unsafe.Add(c, uint32(l1)+4)))
		if e&2 != 0 {
			f = l1 + 6
		} else {
			f = o
		}
		p = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		g = base.I32_extend16_s(e)
		if g < 0 {
			b = p
		} else {
			b = g >> 5
		}
		if l2 < b {
			h = l2
		} else {
			h = b
		}
		i = 0
		if i <= l2 {
			d = h
		} else {
			d = i
		}
		j = b - d
		if l3 < j {
			k = l3
		} else {
			k = j
		}
		l = 0
		if l <= l3 {
			n = k
		} else {
			n = l
		}
		m.StepsLeft = a - 1
		q = Fn8749(m, l0, f, d, n)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, d, e, j, f, b, g, h, k int32
	_ = k
	i = *(*int32)(unsafe.Add(c, uint32(l3)+16))
	d = int32(*(*uint16)(unsafe.Add(c, uint32(l3)+4)))
	if d&2 != 0 {
		e = l3 + 6
	} else {
		e = i
	}
	j = *(*int32)(unsafe.Add(c, uint32(l3)+8))
	f = base.I32_extend16_s(d)
	if f < 0 {
		b = j
	} else {
		b = f >> 5
	}
	g = 0
	if g < b {
		h = b
	} else {
		h = g
	}
	m.StepsLeft = a - 1
	k = Fn8759(m, l0, l1, l2-l1, e, b>>31&b, h)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8818(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l1 - 4096 {
	case 0:
		a = 22
		goto a
	default:
	case 6:
		goto b
	case 7:
		goto c
	case 21:
		goto d
	}
	a = -1
a:
	return a
d:
	return 2
c:
	return 5
b:
	return 105
}
func Fn8823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch c {
	case 0:
		a = 20692
	default:
		a = 0
	case 2:
		a = 50813489
	case 12:
		a = 346
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return int32(uint32(d&a) >> (uint(e) % 32))
}
func Fn8825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l1-1568) < 684 {
		goto a
	}
	if 1031 < uint32(l1-68288) {
		c = 0
		goto b
	}
	a = -68288
	b = 25809952
c:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(b+l1+a))))
	c = d
b:
	return c
a:
	a = -1568
	b = 25809264
	goto c
}
func Fn8833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, g, c, r, J, K, s, i, t, u, j, k, v, L, w int32
	var d, x, y, l, z, A, B, N, n, C, D, O, P, E, F, Q int32
	var o, G, R, h, S, p, q, H, T, U, V, e int32
	f = 0
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	c = g + 12
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= f {
		J = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
		if J == 0 {
			K = 1
			*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(K)
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			if 0 < s {
				*(*int32)(unsafe.Add(a, _consts[103])) = 0
				h = s
			} else {
				i = 0
				m.StepsLeft = b - 1
				t = Fn8614(m, i, 8403854, 8407461, 4863, i, c)
				a = m.M
				b = m.StepsLeft
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, _consts[103])) = t
				if i < u {
					h = u
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(t)+4))
					k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
					v = 8
					L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
					if L != 0 {
						w = k<<(uint(v)%32) | int32(uint32(k)>>(uint(v)%32))
					} else {
						w = k
					}
					d = j + w&65535
					x = *(*int32)(unsafe.Add(a, uint32(d)))
					if x <= 11 {
						y = 3
						*(*int32)(unsafe.Add(a, uint32(c))) = y
						h = y
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(d)+4))
						z = x << 2
						A = l - z
						if 16 <= A {
							B = -1
							m.StepsLeft = b - 1
							N = Fn8561(m, B, B, z+d, A, c)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, _consts[104])) = N
						} else {
						}
						n = *(*int32)(unsafe.Add(a, uint32(d)+8))
						C = n - l
						if 16 <= C {
							D = -1
							m.StepsLeft = b - 1
							O = Fn8561(m, D, D, d+l, C, c)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, _consts[105])) = O
						} else {
						}
						P = *(*int32)(unsafe.Add(a, uint32(d)+12))
						E = P - n
						if 16 <= E {
							F = -1
							m.StepsLeft = b - 1
							Q = Fn8561(m, F, F, n+d, E, c)
							a = m.M
							b = m.StepsLeft
							*(*int32)(unsafe.Add(a, _consts[106])) = Q
						} else {
						}
						o = *(*int32)(unsafe.Add(a, uint32(d)+36))
						*(*int32)(unsafe.Add(a, _consts[107])) = 4864
						*(*int32)(unsafe.Add(a, _consts[108])) = int32(uint32(o) >> 24)
						G = 255
						*(*int32)(unsafe.Add(a, _consts[109])) = int32(uint32(o)>>16) & G
						*(*int32)(unsafe.Add(a, _consts[110])) = int32(uint32(o)>>8) & G
						R = *(*int32)(unsafe.Add(a, uint32(c)))
						h = R
					}
				}
			}
			*(*int32)(unsafe.Add(a, _consts[111])) = h
			S = *(*int32)(unsafe.Add(a, uint32(c)))
			q = S
		} else {
			p = *(*int32)(unsafe.Add(a, _consts[111]))
			if p <= 0 {
				q = r
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = p
				q = p
			}
		}
		H = base.B2i32(q <= 0)
	} else {
		H = 0
	}
	if H == 0 {
		e = f
	} else {
		switch l1 - 4118 {
		case 0:
			T = *(*int32)(unsafe.Add(a, _consts[108]))
			e = T
		case 1:
			U = *(*int32)(unsafe.Add(a, _consts[109]))
			e = U
		case 2:
			V = *(*int32)(unsafe.Add(a, _consts[110]))
			e = V
		default:
			e = f
		}
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn8864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, f, k, l, g, h, n, e int32
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < j {
		e = d
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		g = Fn8862(m, 8409831, l, c+12)
		a = m.M
		b = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if f < h {
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
			e = d
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
			*(*int32)(unsafe.Add(a, uint32(l0))) = g
			e = 1
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn8873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, u, v, e, n, w, f, x, o, y, g, i, p, j, q int32
	var z, r, A, B, C, D, E, s, F, G, H, I, J, K, L, d int32
	var t, N, k, l int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v-1 <= u {
		k = h
		l = 0
		goto c
	}
	e = b + 112
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	if l2 == n {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		d = e
		goto a
	}
	if b == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == y-1 {
		goto e
	}
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = int32(uint32(i) >> 28)
	if 14 < uint32(p) {
		d = e
		goto a
	}
	j = int32(1) << (uint(p) % 32)
	if j&16579 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	D = Fn8839(m, e, b, l2)
	a = m.M
	c = m.StepsLeft
	d = D
a:
	m.G0 = f + 16
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	N = Fn1018(m, t)
	a = m.M
	c = m.StepsLeft
	k = t
	l = N
c:
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = c
	return k
b:
	k = h
	l = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	d = e
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = 12
	m.StepsLeft = c - 1
	F = Fn8892(m, E+20, i, g, f+s)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = *(*int32)(unsafe.Add(a, uint32(b+s)))
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	m.StepsLeft = c - 1
	L = Fn8846(m, G, F, H, I, J, K, 0, e, l2)
	a = m.M
	c = m.StepsLeft
	d = L
	goto a
f:
	if j&52 != 0 {
		goto i
	}
	if j&768 == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	z = Fn8894(m, q+20, i, g)
	a = m.M
	c = m.StepsLeft
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	m.StepsLeft = c - 1
	C = Fn8846(m, q, z, r, g, A, B, r, e, l2)
	a = m.M
	c = m.StepsLeft
	d = C
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto h
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c = 0
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if uint32(e) < 20 {
		b = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
		if f != 0 {
			b = c
		} else {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
			if g != 0 {
				b = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
				if h != 2 {
					b = c
				} else {
					i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
					if i != 82 {
						b = c
					} else {
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
						if j != 101 {
							b = c
						} else {
							k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
							if k != 115 {
								b = c
							} else {
								l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
								if l != 66 {
									b = c
								} else {
									n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
									b = base.B2i32(uint32((n-1)&255) < 3)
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
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if b&-268435456 != 1879048192 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 17
			g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			c = g
		} else {
			c = b
		}
		d = 4
		e = c << (uint(d) % 32) >> (uint(d) % 32)
	} else {
		e = 0
	}
	return e
}
func Fn8881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if b&-268435456 != 1879048192 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 17
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			c = f
		} else {
			c = b
		}
		d = c & 268435455
	} else {
		d = 0
	}
	return d
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, l, z, c, A, n, o, p, q, r, B, e, d, C int32
	var s, t, u, f, D, E, h, v, F, G, H, w, i, I, g, k int32
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	l = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if l == j {
		k = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		k = j
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn8750(m, l0+4, l, 0)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto e
	}
f:
	p = 0
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&17 != 0 {
		g = p
		goto a
	}
	r = c + 6
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = base.I32_extend16_s(q)
	if e < 0 {
		goto g
	}
	d = e >> 5
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = e & 2
	if s != 0 {
		goto i
	}
	t = C
j:
	if d < t {
		goto k
	}
	if d == 2147483647 {
		g = p
		goto a
	}
c:
	h = 0
	v = 1
	m.StepsLeft = b - 1
	F = Fn8754(m, c, d+v, -1, v, h, h)
	a = m.M
	b = m.StepsLeft
	if F == h {
		g = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&2 != 0 {
		goto l
	}
	w = G
m:
	i = w
d:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(i+d<<1))) = uint16(I)
	g = i
a:
	k = g
b:
	m.StepsLeft = b
	return k
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if n < 0 {
		goto n
	}
	o = n >> 5
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto f
n:
	o = A
	goto o
g:
	d = B
	goto h
i:
	t = 29
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s != 0 {
		goto p
	}
	f = u
q:
	if e&8 != 0 {
		goto r
	}
	if e&4 == 0 {
		i = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if E != 1 {
		goto c
	}
	i = f
	goto d
p:
	f = r
	goto q
r:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1))))
	if D != 0 {
		goto c
	}
	g = f
	goto a
l:
	w = r
	goto m
}
func Fn8926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d int32
	var e int64
	c = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b
	return
}
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857440
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return l0
}
func Fn8929(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, d, h, l, i, n, o, e, j int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == c {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if f <= 0 {
		} else {
			g = f
			d = c
			h = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
				i = *(*int32)(unsafe.Add(b, uint32(l+d)))
				if i != 0 {
					n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
					m.StepsLeft = a - 1
					m.T0[n].(func(*base.Module, int32))(m, i)
					b = m.M
					a = m.StepsLeft
					o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
					e = o
				} else {
					e = g
				}
				j = h + 1
				if j < e {
					g = e
					d = d + 4
					h = j
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, d, a, e, f, h, i int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	m.StepsLeft = c - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, a+4, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + d
	m.StepsLeft = c
	return i
}
func Fn8941(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25857492
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto a
	}
b:
	return 0
a:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if int32(uint32(b)>>7)&15 == l1 {
		goto c
	}
	if int32(uint32(b)>>11)&15 == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	return d
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	return e
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	var i, j int64
	c = l2 + 1
	if c < l2 {
		*(*int32)(unsafe.Add(b, uint32(l3))) = 1
		m.StepsLeft = a
		return 0
	}
	d = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+160))
	m.StepsLeft = a - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, c, d, l3)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+160))
	m.StepsLeft = a - 1
	j = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, l2, d, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I32_wrap_i64(i - j)
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d int32
	var j, k int64
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+160))
	m.StepsLeft = a - 1
	j = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1+1, c, c, l2)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+160))
	m.StepsLeft = a - 1
	k = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, c, c, l2)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if i <= c {
		d = base.I32_wrap_i64(j - k)
	} else {
		d = c
	}
	m.StepsLeft = a
	return d
}
func Fn9015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j int32
	if l1 == 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	c = Fn899(m, l1, 25838104, 25838028, d)
	b = m.M
	a = m.StepsLeft
	if c != d {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+28))
		m.StepsLeft = a - 1
		g = m.T0[f].(func(*base.Module, int32) int32)(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return g
	}
a:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return j
}
func Fn9021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, P, Q, c, R, S, T, w, x, j, k, y, U, z, A int32
	var l, n, B, V, o, C, p, q, D, W, E, X, d, f, e, i int32
	var aj, F, r, s, G, Y, H, Z, aa, I, t, J, u, ab, ac, ad int32
	var K, L, v, ae, N, af, ag, O, g, h, ak int32
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch ah {
	case 0:
		c = 8637602
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if (l1^c)&3 != 0 {
		goto h
	}
	R = 0
	S = base.B2i32(l2 != R)
	if c&3 == R {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	if T == 0 {
		goto k
	}
	w = 1
	x = l1 + w
	j = l2 - w
	k = 0
	y = c + w
	if base.B2i32(y&3 == k)|base.B2i32(j == k) == k {
		goto l
	}
	d = j
	f = y
	e = x
	i = base.B2i32(j != k)
b:
	if i == 0 {
		O = e
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj == 0 {
		goto m
	}
	if uint32(d) < 4 {
		t = d
		J = f
		u = e
		goto e
	}
	F = d
	r = f
	s = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = -2139062144
	if (16843008-G|G)&Y != Y {
		ab = F
		ac = r
		ad = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	H = 4
	Z = s + H
	aa = r + H
	I = F - H
	if 3 < uint32(I) {
		F = I
		r = aa
		s = Z
		goto n
	}
	t = I
	J = aa
	u = Z
e:
	if t == 0 {
		O = u
		goto d
	}
	ab = t
	ac = J
	ad = u
o:
	K = ab
	L = ac
	v = ad
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ae)
	if ae == 0 {
		goto q
	}
	N = 1
	af = v + N
	ag = K - N
	if ag != 0 {
		K = ag
		L = L + N
		v = af
		goto p
	}
	O = af
d:
	g = 0
	h = O
a:
	if g != 0 {
		goto r
	}
s:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))) = uint8(ak)
	m.StepsLeft = b
	return l1
f:
	c = l0 + 31
	goto c
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if P != 0 {
		goto t
	}
	Q = 8637602
u:
	c = Q
	goto c
t:
	Q = P
	goto u
h:
	t = l2
	J = c
	u = l1
	goto e
i:
	d = l2
	f = c
	e = l1
	i = S
	goto b
j:
	d = l2
	f = c
	e = l1
	i = S
	goto b
k:
	g = l2
	h = l1
	goto a
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(U)
	if U == 0 {
		g = j
		h = x
		goto a
	}
	z = 2
	A = l1 + z
	l = l2 - z
	n = 0
	B = c + z
	if base.B2i32(B&3 == n)|base.B2i32(l == n) != n {
		d = l
		f = B
		e = A
		i = base.B2i32(l != n)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(V)
	if V == 0 {
		g = l
		h = A
		goto a
	}
	o = 3
	C = l1 + o
	p = l2 - o
	q = 0
	D = c + o
	if base.B2i32(D&o == q)|base.B2i32(p == q) != q {
		d = p
		f = D
		e = C
		i = base.B2i32(p != q)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(W)
	if W == 0 {
		g = p
		h = C
		goto a
	}
	E = 4
	X = l2 - E
	d = X
	f = c + E
	e = l1 + E
	i = base.B2i32(X != 0)
	goto b
m:
	g = d
	h = e
	goto a
q:
	g = K
	h = v
	goto a
r:
	base.MemoryFill(m, h, int32(0), g)
	goto s
}
func Fn9031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var l, d, a, n, e, f, g, h, i, j, o, k int32
	l = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	d = int32(*(*int16)(unsafe.Add(c, uint32(l0)+8)))
	if d < 0 {
		a = l
	} else {
		a = d >> 5
	}
	if a != 0 {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+20))
		if d&2 != 0 {
			e = l0 + 10
		} else {
			e = n
		}
		f = a >> 31 & a
		g = a - f
		if a < g {
			h = a
		} else {
			h = g
		}
		i = 0
		if i <= a {
			j = h
		} else {
			j = i
		}
		m.StepsLeft = b - 1
		o = Fn8749(m, l1, e, f, j)
		c = m.M
		b = m.StepsLeft
		k = o
	} else {
		k = l1
	}
	m.StepsLeft = b
	return k
}
func Fn9033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n int32
	_, _ = h, j
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+36))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = 47
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(i)
	m.StepsLeft = a - 1
	j = Fn8749(m, l1, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + d
	m.StepsLeft = a
	return n
}
func Fn9036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, d, k, e, l, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25862648
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if i&4 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		d = j - 4
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		if e != 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			f = l - 4
			if f == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h int32
	_ = h
	d = l3
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if f&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		g = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(c))) = 25862648
		m.StepsLeft = b - 1
		h = Fn8750(m, c+8, l2, 0)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(d)
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, i, j, k, d, g, h, l, n, e int32
	c = 0
	if l1 == c {
		e = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
		if f == 0 {
			e = c
		} else {
			m.StepsLeft = a - 1
			i = Fn8936(m, f, l1)
			b = m.M
			a = m.StepsLeft
			if i == 0 {
				*(*int32)(unsafe.Add(b, uint32(l2))) = 1
				d = l1
				g = c
				h = 4
			} else {
				j = *(*int32)(unsafe.Add(b, uint32(l0)))
				k = *(*int32)(unsafe.Add(b, uint32(j)+72))
				m.StepsLeft = a - 1
				m.T0[k].(func(*base.Module, int32))(m, l0)
				b = m.M
				a = m.StepsLeft
				d = l0
				g = 1
				h = 16
			}
			l = *(*int32)(unsafe.Add(b, uint32(d)))
			n = *(*int32)(unsafe.Add(b, uint32(l+h)))
			m.StepsLeft = a - 1
			m.T0[n].(func(*base.Module, int32))(m, d)
			b = m.M
			a = m.StepsLeft
			e = g
		}
	}
	m.StepsLeft = a
	return e
}
func Fn9054(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, d, g, h, l, i, n, o, e, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if c != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if k == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if f <= 0 {
			} else {
				d = 0
				g = f
				h = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					l = *(*int32)(unsafe.Add(b, uint32(c)+12))
					i = *(*int32)(unsafe.Add(b, uint32(l+d)))
					if i != 0 {
						n = *(*int32)(unsafe.Add(b, uint32(c)+16))
						m.StepsLeft = a - 1
						m.T0[n].(func(*base.Module, int32))(m, i)
						b = m.M
						a = m.StepsLeft
						o = *(*int32)(unsafe.Add(b, uint32(c)+4))
						e = o
					} else {
						e = g
					}
					j = h + 1
					if j < e {
						d = d + 4
						g = e
						h = j
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, f, b, g, h, e int32
	_ = h
	d = 0
	if l1 == d {
		e = d
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l2)))
		if 0 < f {
			e = d
		} else {
			m.StepsLeft = a - 1
			b = Fn1061(m, 68)
			c = m.M
			a = m.StepsLeft
			if b == 0 {
				e = d
			} else {
				g = 2
				*(*uint16)(unsafe.Add(c, uint32(b)+8)) = uint16(g)
				*(*int32)(unsafe.Add(c, uint32(b)+4)) = 25837860
				*(*int32)(unsafe.Add(c, uint32(b))) = 25862600
				m.StepsLeft = a - 1
				h = Fn8750(m, b+4, l1, 0)
				c = m.M
				a = m.StepsLeft
				e = b
			}
		}
	}
	m.StepsLeft = a
	return e
}
func Fn9065(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[112]))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		if d != 0 {
			m.StepsLeft = a - 1
			Fn8591(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[112])) = 0
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn9088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, i, j, k, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < e {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if f != h {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i <= c {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c + 1
	if c < 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = *(*int32)(unsafe.Add(a, uint32(j+c<<2)))
	d = k
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	return 0
}
func Fn9089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 25 {
		goto a
	}
	if 0 < c {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b - 1
	Fn9048(m, d, l0+116, l1)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
}
func Fn9100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var l, d, a, n, e, f, g, h, i, j, o, k int32
	l = *(*int32)(unsafe.Add(c, uint32(l0)+80))
	d = int32(*(*int16)(unsafe.Add(c, uint32(l0)+76)))
	if d < 0 {
		a = l
	} else {
		a = d >> 5
	}
	if a != 0 {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+88))
		if d&2 != 0 {
			e = l0 + 78
		} else {
			e = n
		}
		f = a >> 31 & a
		g = a - f
		if a < g {
			h = a
		} else {
			h = g
		}
		i = 0
		if i <= a {
			j = h
		} else {
			j = i
		}
		m.StepsLeft = b - 1
		o = Fn8749(m, l1, e, f, j)
		c = m.M
		b = m.StepsLeft
		k = o
	} else {
		k = l1
	}
	m.StepsLeft = b
	return k
}
func Fn9101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, l, d, a, n, f, g, h, i, j, k, o int32
	_ = o
	e = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+204)))
	if e&1 != 0 {
	} else {
		l = *(*int32)(unsafe.Add(c, uint32(l0)+208))
		d = base.I32_extend16_s(e)
		if d < 0 {
			a = l
		} else {
			a = d >> 5
		}
		if a == 0 {
		} else {
			n = *(*int32)(unsafe.Add(c, uint32(l0)+216))
			if d&2 != 0 {
				f = l0 + 206
			} else {
				f = n
			}
			g = a >> 31 & a
			h = a - g
			if a < h {
				i = a
			} else {
				i = h
			}
			j = 0
			if j <= a {
				k = i
			} else {
				k = j
			}
			m.StepsLeft = b - 1
			o = Fn8749(m, l1, f, g, k)
			c = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return l1
}
func Fn9113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, b, e, j, f, g, k, h, c int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < i {
		c = d
		goto a
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if b <= e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f - 543
	k = base.B2i32(b <= 0)
	if b <= 0 {
		goto c
	}
	h = g
d:
	if k|base.B2i32(g < f) != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
a:
	return c
b:
	if !(e <= 0) {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		return j
	}
	return 1970
c:
	h = 1970
	goto d
}
func Fn9126(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	_ = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25863944
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		m.StepsLeft = a - 1
		d = Fn9123(m, l0, 0)
		b = m.M
		a = m.StepsLeft
		if d != 0 {
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	e = Fn9123(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8591(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	m.StepsLeft = a
	return l0
}
func Fn9127(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, g, h int32
	_ = e
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25863944
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		m.StepsLeft = a - 1
		d = Fn9123(m, l0, 0)
		b = m.M
		a = m.StepsLeft
		if d != 0 {
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	e = Fn9123(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8591(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 0
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, d, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < g {
		goto b
	}
	c = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c < l1 {
		goto d
	}
	e = 1
	m.StepsLeft = a - 1
	h = Fn9145(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn9135(m, l0, base.F64_convert_i32_s(c+25), e, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn9145(m, l0, i, l3)
	b = m.M
	a = m.StepsLeft
	if h == j {
		goto e
	}
a:
	d = 0
	m.StepsLeft = a - 1
	l = Fn9135(m, l0, base.F64_convert_i32_s(c-25), d, l3)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if n <= d {
		c = l
		goto c
	}
	f = d
f:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if k <= 0 {
		f = e
		goto f
	}
	goto a
	goto a
}
func Fn9155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, aw, N, O, o, p, ax, ay, P, q, r, Q, R, c, i, s int32
	var t, e, az, S, T, u, U, v, w, x, V, j, y, z, W, X int32
	var Y, d, A, Z, aa, ab, ac, ad, B, C, ae, af, f, ag, D, E int32
	var F, aA, ah, ai, aj, ak, G, H, al, am, k, I, an, ao, g, l int32
	var ap, aq, h, ar, as, at, au, av, n, J, aB, aC, aD, aE, K int32
	L = 0
	aw = *(*int32)(unsafe.Add(b, uint32(l2)))
	if L < aw {
		K = L
		goto c
	}
	N = 25861632
	O = 0
	o = *(*int32)(unsafe.Add(b, _consts[36]))
	if o == -1 {
		goto e
	}
	p = l0 + 100
	ax = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	ay = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if ay <= ax {
		goto f
	}
	ad = o
	B = O
	C = 25861636
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = N + B*384
	af = 0
	f = ad
	ag = 24
	D = C
	E = af
	F = af
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = base.B2i32(31 < f)
	ah = aA << 2
	ai = *(*int32)(unsafe.Add(b, uint32(ah+(ae+E<<5))))
	if ai == -1 {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(ai+p))))
	if aj == 0 {
		goto j
	}
	G = 0
	H = ah + D
	al = aj
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = base.I32_extend8_s(al)
	if am < G {
		goto l
	}
	k = am
m:
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	an = base.B2i32(I == -1)
	if I == -1 {
		g = k
		l = an
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(I+p))))
	if ao != 0 {
		G = k
		H = H + 4
		al = ao
		goto k
	}
	g = k
	l = an
a:
	if 31 < f {
		goto n
	}
	ap = f
o:
	aq = l & base.B2i32(F < g)
	if aq != 0 {
		goto p
	}
	h = ag
q:
	if aq != 0 {
		goto r
	}
	ar = F
s:
	as = E + 1
	at = *(*int32)(unsafe.Add(b, uint32(ae+as<<5)))
	if at != -1 {
		f = at
		ag = h
		D = D + 32
		E = as
		F = ar
		goto h
	}
	au = B + 1
	av = *(*int32)(unsafe.Add(b, uint32(au*384)+uint32(_consts[36])))
	if av == -1 {
		n = h
		goto b
	}
	if h == 24 {
		ad = av
		B = au
		C = C + 384
		goto g
	}
	n = h
b:
	J = n
t:
	if J != 23 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)))
	aD = *(*int32)(unsafe.Add(b, uint32(aC)+140))
	m.StepsLeft = a - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	K = aE
c:
	m.StepsLeft = a
	return K
e:
	J = 24
	goto t
f:
	P = o
	q = 25861636
	r = O
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = N + r*384
	R = 0
	c = P
	i = 24
	s = q
	t = R
	e = R
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = base.B2i32(31 < c)
	S = az << 2
	T = *(*int32)(unsafe.Add(b, uint32(S+(Q+t<<5))))
	if T == -1 {
		goto x
	}
	u = 0
	U = T
	v = S + s
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(U+p))))
	if w == 0 {
		d = i
		A = e
		goto d
	}
	if w < u {
		goto z
	}
	x = w
A:
	V = *(*int32)(unsafe.Add(b, uint32(v)))
	if V != -1 {
		u = x
		U = V
		v = v + 4
		goto y
	}
	j = x
B:
	if j <= e {
		d = i
		A = e
		goto d
	}
	y = c & 31
	if y == 5 {
		goto C
	}
	z = y
D:
	if 31 < c {
		goto E
	}
	W = c
F:
	if z != y {
		goto G
	}
	X = j
H:
	if 31 < c {
		goto I
	}
	Y = j
J:
	d = W
	A = Y
d:
	Z = t + 1
	aa = *(*int32)(unsafe.Add(b, uint32(Q+Z<<5)))
	if aa != -1 {
		c = aa
		i = d
		s = s + 32
		t = Z
		e = A
		goto w
	}
	ab = r + 1
	ac = *(*int32)(unsafe.Add(b, uint32(ab*384)+uint32(_consts[36])))
	if ac == -1 {
		n = d
		goto b
	}
	if d == 24 {
		P = ac
		q = q + 384
		r = ab
		goto v
	}
	n = d
	goto b
x:
	j = 0
	goto B
z:
	x = u
	goto A
C:
	z = i
	goto D
E:
	W = z
	goto F
G:
	X = e
	goto H
I:
	Y = X
	goto J
i:
	g = 0
	l = 1
	goto a
j:
	ak = 0
	g = ak
	l = ak
	goto a
l:
	k = G
	goto m
n:
	ap = f & 31
	goto o
p:
	h = ap
	goto q
r:
	ar = g
	goto s
u:
	if J != 2 {
		K = l1
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a
	return aB
}
func Fn9172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, e, g, h, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < f {
		b = c
		goto a
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if d <= e {
		goto b
	}
	if d <= 0 {
		b = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = h
a:
	return b
b:
	if e <= 0 {
		b = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	return g
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		e = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		e = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		m.StepsLeft = b
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e <= 0 {
		goto a
	}
	d = l1
b:
	m.StepsLeft = a
	return d
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+16))
		m.StepsLeft = a - 1
		i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
		b = m.M
		a = m.StepsLeft
		d = i
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	m.StepsLeft = a
	return l1
}
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e <= 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a
	return d
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+20))
		m.StepsLeft = a - 1
		i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
		b = m.M
		a = m.StepsLeft
		d = i
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	m.StepsLeft = a
	return 0
}
func Fn9218(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868144
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9219(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868144
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9223(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, f, r, s, t, c, g, k, h, l, u, d, i, n int32
	var j, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868204
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		s = *(*int32)(unsafe.Add(a, uint32(r)+4))
		m.StepsLeft = b - 1
		m.T0[s].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if t != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			k = 0
			if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+4))
			l = 0
			if base.B2i32(h == l)|base.B2i32(h == 25542640) == l {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+8))
			n = 0
			if base.B2i32(i == n)|base.B2i32(i == 25542640) == n {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			j = *(*int32)(unsafe.Add(a, uint32(d)+4))
			o = 0
			if base.B2i32(j == o)|base.B2i32(j == 25542640) == o {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if d == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var g, c float64
	d = *(*int32)(unsafe.Add(b, uint32(l4)))
	if d <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return l2
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	switch e {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a - 1
	Fn9226(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	g = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	c = g
	goto a
e:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = base.F64_convert_i32_s(f)
	goto a
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g int32
	var h, c float64
	_ = g
	d = *(*int32)(unsafe.Add(b, uint32(l4)))
	if d <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return l2
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	switch e {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a - 1
	g = Fn9228(m, l0, c, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	goto c
d:
	h = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	c = h
	goto a
e:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = base.F64_convert_i32_s(f)
	goto a
}
func Fn9239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		e = *(*int32)(unsafe.Add(a, uint32(d)+4))
		m.StepsLeft = b - 1
		m.T0[e].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h int32
	if l1 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+136))
			if d != 0 {
				e = *(*int32)(unsafe.Add(a, uint32(d)))
				f = *(*int32)(unsafe.Add(a, uint32(e)+4))
				m.StepsLeft = b - 1
				m.T0[f].(func(*base.Module, int32))(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = l1
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
			h = g & 253
			*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(h)
		}
	}
	m.StepsLeft = b
	return
}
func Fn9243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, e, d, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+48))
		m.StepsLeft = b - 1
		e = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		b = m.StepsLeft
		if e == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+136))
			if d != 0 {
				h = *(*int32)(unsafe.Add(a, uint32(d)))
				i = *(*int32)(unsafe.Add(a, uint32(h)+4))
				m.StepsLeft = b - 1
				m.T0[i].(func(*base.Module, int32))(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = e
			j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
			k = j & 253
			*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(k)
		}
	}
	m.StepsLeft = b
	return
}
func Fn9244(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, e, f, i, c, j, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)+136))
		m.StepsLeft = b
		return g
	}
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	if h == 0 {
		*(*int32)(unsafe.Add(a, _consts[114])) = 1363
		*(*int32)(unsafe.Add(a, _consts[113])) = 1
		*(*int32)(unsafe.Add(a, _consts[115])) = 1364
		e = *(*int32)(unsafe.Add(a, _consts[116]))
		if e != 0 {
			c = e
		} else {
			m.StepsLeft = b - 1
			f = Fn10587(m)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[116])) = f
			c = f
		}
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[116]))
		c = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l
}
func Fn9245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, e, j, f, g, k, l, n, o, p, q int32
	_, _ = n, q
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
		if l1 != 0 {
			e = 16
		} else {
			e = 0
		}
		j = i&239 | e
		*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(j)
	} else {
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = c + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+108))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l1, g)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+108))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, l1, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn9254(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, d, g, e, h, f, i int32
	_ = i
	m.StepsLeft = c - 1
	a = Fn1061(m, 112)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		d = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+16)) = uint8(d)
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = 25543456
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(d)
		g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
		e = 16
		m.StepsLeft = c - 1
		Fn8478(m, a+e, l0+e)
		b = m.M
		c = m.StepsLeft
		h = 2
		*(*uint16)(unsafe.Add(b, uint32(a)+52)) = uint16(h)
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = 25837860
		*(*int32)(unsafe.Add(b, uint32(a))) = 25868164
		f = 48
		m.StepsLeft = c - 1
		i = Fn8750(m, a+f, l0+f, d)
		b = m.M
		c = m.StepsLeft
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn9268(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, C, f, o, d, p, q, D, g, h, r, i, j int32
	var E, s, F, t, G, u, H, v, w, e, x, y, I, J, z, K int32
	var A, L, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k == 0 {
		goto a
	}
	c = -1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 12
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+28))
	f = c*l + l
	o = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = o + 1
	if C <= d {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = f + 12
	D = *(*int32)(unsafe.Add(a, uint32(p+f)))
	if D < 0 {
		f = q
		o = d
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(q+p-8)))
	if g == 0 {
		c = d
		goto b
	}
	h = g - 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		goto g
	}
h:
	if h == 25542640 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	c = d
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I&4 == y {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	A = K - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = L - 4
	if B == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return l0
a:
	goto i
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto j
	}
k:
	if e == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	i = r << 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i + g
	*(*int32)(unsafe.Add(a, uint32(j+-64))) = 25837860
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j-60))))
	if E&4 == 0 {
		goto d
	}
	s = j - 48
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	t = F - 4
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	u = G - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	v = H - 4
	if v == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
d:
	w = i + -64
	if w != 0 {
		i = w
		goto l
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn8591(m, x)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn9269(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, C, f, o, d, p, q, D, g, h, r, i, j int32
	var E, s, F, t, G, u, H, v, w, e, x, y, I, J, z, K int32
	var A, L, B int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if k == 0 {
		goto a
	}
	c = -1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 12
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	C = *(*int32)(unsafe.Add(b, uint32(n)+28))
	f = c*l + l
	o = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = o + 1
	if C <= d {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(n)))
	q = f + 12
	D = *(*int32)(unsafe.Add(b, uint32(p+f)))
	if D < 0 {
		f = q
		o = d
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(q+p-8)))
	if g == 0 {
		c = d
		goto b
	}
	h = g - 4
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	if r != 0 {
		goto g
	}
h:
	if h == 25542640 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, h)
	b = m.M
	a = m.StepsLeft
	c = d
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25837860
	y = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = y
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if I&4 == y {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	z = J - 4
	K = *(*int32)(unsafe.Add(b, uint32(z)))
	A = K - 1
	*(*int32)(unsafe.Add(b, uint32(z))) = A
	if A != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	B = L - 4
	if B == 25542640 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1062(m, B)
	b = m.M
	a = m.StepsLeft
c:
	if l0 != 25542640 {
		goto j
	}
k:
	m.StepsLeft = a
	return
a:
	goto i
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	if x != 0 {
		goto l
	}
m:
	if e == 25542640 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
g:
	i = r << 6
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + g
	*(*int32)(unsafe.Add(b, uint32(j+-64))) = 25837860
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j-60))))
	if E&4 == 0 {
		goto d
	}
	s = j - 48
	F = *(*int32)(unsafe.Add(b, uint32(s)))
	t = F - 4
	G = *(*int32)(unsafe.Add(b, uint32(t)))
	u = G - 1
	*(*int32)(unsafe.Add(b, uint32(t))) = u
	if u != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	v = H - 4
	if v == 25542640 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn1062(m, v)
	b = m.M
	a = m.StepsLeft
d:
	w = i + -64
	if w != 0 {
		i = w
		goto n
	}
	goto h
l:
	m.StepsLeft = a - 1
	Fn8591(m, x)
	b = m.M
	a = m.StepsLeft
	goto m
j:
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	goto k
}
func Fn9295(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, j, k, h, e, l, n, i int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25870728
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = l0 + c
		g = f + 4
		d = *(*int32)(unsafe.Add(b, uint32(g)))
		if d != 0 {
			j = *(*int32)(unsafe.Add(b, uint32(d)))
			k = *(*int32)(unsafe.Add(b, uint32(j)+4))
			m.StepsLeft = a - 1
			m.T0[k].(func(*base.Module, int32))(m, d)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(g))) = 0
		} else {
		}
		h = f + 8
		e = *(*int32)(unsafe.Add(b, uint32(h)))
		if e != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(e)))
			n = *(*int32)(unsafe.Add(b, uint32(l)+4))
			m.StepsLeft = a - 1
			m.T0[n].(func(*base.Module, int32))(m, e)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(h))) = 0
		} else {
		}
		i = c + 8
		if i != 208 {
			c = i
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return l0
}
func Fn9334(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25837860
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9335(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25872580
	m.StepsLeft = a - 1
	Fn9332(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 25837860
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+32)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
		c = g - 4
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(b, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(b, uint32(l0)+44))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, d, h, f, i, j, k int32
	_ = k
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+8)))
	c = base.I32_extend16_s(e)
	if e&17 != 0 {
		d = 0
	} else {
		if c&2 != 0 {
			d = l0 + 10
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			d = g
		}
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c < 0 {
		f = h
	} else {
		f = c >> 5
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return l1
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d != 0 {
		goto c
	}
b:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + l3
a:
	return
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if e != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, d, f int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if e == -1 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if c == -1 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + c
				d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				f = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + l1
			}
		}
	}
	return
}
func Fn9352(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25872948
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		m.StepsLeft = a - 1
		Fn9358(m, c, d, l0+16)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, i, d, j, e, f, k, l, g, n int32
	if l1 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if 0 < h {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			b = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if b <= 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+16))
				d = i + b<<2 - 4
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = j + l1
				if b == 1 {
				} else {
					e = b - 2
					f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					k = *(*int32)(unsafe.Add(a, uint32(f)+4))
					if k <= e {
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(f)+16))
						g = l + e<<2
						n = *(*int32)(unsafe.Add(a, uint32(g)))
						*(*int32)(unsafe.Add(a, uint32(g))) = n + l1
					}
				}
			}
		}
	}
	return
}
func Fn9357(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25873120
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = *(*int32)(unsafe.Add(b, uint32(d)+4))
		m.StepsLeft = a - 1
		m.T0[e].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = -4294967296
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, f, c, d, g, h, a int32
	b = 0
	f = *(*int32)(unsafe.Add(e, uint32(l2)))
	if b < f {
		a = b
		goto a
	}
	c = l1 & 3
	d = *(*int32)(unsafe.Add(e, uint32(l0)+244))
	if c|base.B2i32(l1 < d) == 0 {
		goto c
	}
	if c|base.B2i32(d <= l1) != 0 {
		a = 365
		goto a
	}
b:
	a = 366
a:
	return a
c:
	g = base.I32_rem_s(l1, int32(100))
	if g != 0 {
		goto b
	}
	h = base.I32_rem_s(l1, int32(400))
	if h == 0 {
		goto b
	}
	a = 365
	goto a
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h int32
	b = l2 & 3
	c = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if b|base.B2i32(l2 < c) == 0 {
		goto a
	}
	if b|base.B2i32(c <= l2) != 0 {
		d = l1 + 25873508
		goto b
	}
c:
	d = l1 + 25873496
b:
	h = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	return h
a:
	e = base.I32_rem_s(l2, int32(400))
	f = base.I32_rem_s(l2, int32(100))
	if base.B2i32(e == 0)|f != 0 {
		goto c
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))))
	return g
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var f, g, b, a, h, c, d, i, e int32
	if uint32(l2-22) <= 6 {
		if l0&3 != 0 {
			a = 0
		} else {
			f = base.I32_rem_s(l0, int32(100))
			if f != 0 {
				a = 12
			} else {
				g = base.I32_rem_s(l0, int32(400))
				if g != 0 {
					b = 0
				} else {
					b = 12
				}
				a = b
			}
		}
		h = int32(*(*int8)(unsafe.Add(j, uint32(a+l1)+uint32(_consts[118]))))
		if h < l2+7 {
			c = -1
		} else {
			c = 4
		}
		return c
	}
	d = 7
	i = base.I32_div_s(l2+6, d)
	if uint32(l2-29) < uint32(d) {
		e = -1
	} else {
		e = i
	}
	return e
}
func Fn9396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, l int32
	var c, d, e int64
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+172))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = 12
	d = base.I64_rem_s(base.I64_extend_i32_s(h)*c+17, int64(19))
	if d < 0 {
		goto b
	}
	e = c
c:
	if e <= d {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+140))
	m.StepsLeft = a - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	if k != 5 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(0 < l) {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 1
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn8998(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	goto d
b:
	e = -7
	goto c
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var f, k, g, l, a, h, b, c, i, d, n, o, e, j int32
	if 12 <= uint32(l2) {
		f = 12
		k = base.I32_div_u_s(l2, f)
		g = -1
		l = base.I32_div_u_s(l2^g, f)
		if 0 <= l2 {
			a = k
		} else {
			a = l ^ g
		}
		h = a + l1
		b = a*-12 + l2
	} else {
		h = l1
		b = l2
	}
	if uint32(b-1) < 5 {
		c = 31
	} else {
		c = 30
	}
	if b != 0 {
		i = c
	} else {
		i = 31
	}
	d = h + 78
	if d&3 != 0 {
		e = 0
	} else {
		n = base.I32_rem_s(d, int32(100))
		if n != 0 {
			e = 1
		} else {
			o = base.I32_rem_s(d, int32(400))
			e = base.B2i32(o == 0)
		}
	}
	if e != 0 {
		j = i
	} else {
		j = c
	}
	return j
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var d, a, e, f, b, c int32
	d = *(*int32)(unsafe.Add(g, uint32(l2)))
	if d <= 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	a = l1 + 78
	if a&3 != 0 {
		goto c
	}
	e = base.I32_rem_s(a, int32(100))
	if e != 0 {
		goto d
	}
	f = base.I32_rem_s(a, int32(400))
	if f != 0 {
		goto e
	}
	b = 366
f:
	c = b
	goto b
c:
	return 365
d:
	return 366
e:
	b = 365
	goto f
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i int32
	var f, g int64
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if h <= 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	c = l1 - 1
	if l1 <= c {
		goto a
	}
	f = base.I64_extend_i32_s(c) * 12
	if 4294967295 < uint64(f+2147483648) {
		goto a
	}
	d = base.I32_wrap_i64(f)
	e = d + l2
	if base.B2i32(l2 < 0) == base.B2i32(e < d) {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	i = Fn9424(m, e, l3)
	b = m.M
	a = m.StepsLeft
	g = base.I64_extend_i32_s(i)
	goto c
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	var a, b, c, d, f, g, e int64
	a = base.I64_extend_i32_s(l1)
	b = a * 11
	c = 354
	d = 30
	f = base.I64_div_u_s(b+3, d)
	g = base.I64_div_u_s(-4-b, d)
	if 0 <= l1 {
		e = f
	} else {
		e = g ^ -1
	}
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(l2), float64(29.5))), base.F64_convert_i64_s(a*c-c)), base.F64_convert_i64_s(e)))
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, c, n, o, p, q, e int32
	var f, g, h, i int64
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+228))
	m.StepsLeft = a - 1
	f = m.T0[k].(func(*base.Module, int32, int32, int32) int64)(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d < l {
		goto a
	}
	if 0 < l2 {
		goto b
	}
	i = f
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	g = f
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+164))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < q {
		goto e
	}
	h = g + base.I64_extend_i32_s(p)
	e = c + 1
	if l2 != e {
		g = h
		c = e
		goto d
	}
	i = h
	goto c
e:
	m.StepsLeft = a
	return 0
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.M
	var g, a, b, c, h, d, i, e, f int32
	if uint32(l1-1601) <= 4294966994 {
		goto a
	}
	i = *(*int32)(unsafe.Add(j, uint32(l1<<2)+uint32(_consts[119])))
	if int32(uint32(i)>>(uint(11-l2)%32))&1 != 0 {
		goto b
	}
	e = 29
c:
	f = e
d:
	return f
a:
	g = base.I32_rem_s(l2+1, int32(2))
	a = g + 29
	if l2 != 11 {
		f = a
		goto d
	}
	b = 30
	c = 11
	h = base.I32_rem_s(l1*c+14, b)
	if h < c {
		goto e
	}
	d = a
f:
	return d
e:
	d = b
	goto f
b:
	e = 30
	goto c
}
func Fn9469(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[120]))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		if d != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[120])) = 0
	} else {
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[121])) = e
	*(*int32)(unsafe.Add(b, _consts[122])) = e
	m.StepsLeft = a
	return 1
}
func Fn9489(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25879664
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+148)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if g != 1 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if d != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0)+88))
		if e == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn9490(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25879664
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+148)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if g != 1 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if d != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0)+88))
		if e == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i int32
	_ = i
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	e = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g != 0 {
		c = f
	} else {
		c = l1 + 8
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	i = Fn8749(m, l0, e<<1+c, 0, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9513(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25882208
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if e == 1 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+56)) = uint8(d)
		*(*int32)(unsafe.Add(b, uint32(l0)+48)) = d
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn9514(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25882208
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if e == 1 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
		if c != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+56)) = uint8(d)
		*(*int32)(unsafe.Add(b, uint32(l0)+48)) = d
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, d int32
	if l1 != 0 {
		d = l1
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+428))
		if e != 0 {
			d = e
		} else {
			m.StepsLeft = a - 1
			f = Fn9974(m, l2, l3)
			b = m.M
			a = m.StepsLeft
			c = *(*int32)(unsafe.Add(b, uint32(l0)+428))
			if c != 0 {
				g = *(*int32)(unsafe.Add(b, uint32(c)))
				h = *(*int32)(unsafe.Add(b, uint32(g)+4))
				m.StepsLeft = a - 1
				m.T0[h].(func(*base.Module, int32))(m, c)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+428)) = f
			d = f
		}
	}
	m.StepsLeft = a
	return d
}
func Fn9559(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, d, e, h, i int32
	m.StepsLeft = a - 1
	c = Fn1061(m, 20)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
		*(*int32)(unsafe.Add(b, uint32(c))) = 25879776
		m.StepsLeft = a - 1
		f = Fn9504(m, c, l0)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(f))) = 25882852
		g = 12
		d = l0 + g
		e = f + g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
			*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(h)
			i = 2
			if h != 0 {
				d = d + i
				e = e + i
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn9591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(e+l1<<3)))
	if 0 <= b {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
		return g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b^-1)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d-b))))
	return h<<8 | i
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, k, c, e, f, g, h, l int32
	d = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	c = i + l1<<3
	e = l1 - d
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = *(*int32)(unsafe.Add(b, uint32(c)))
		g = e + 1
		h = f >> 31
		l = int32(*(*int8)(unsafe.Add(b, uint32(k+l2+d+(f^h-h)))))
		if base.I32_extend8_s(l3) == l {
			c = c + 8
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn9613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn9615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if e != o {
		b = c
		goto a
	}
	if e != 0 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = base.B2i32(r == s)
a:
	return b
c:
	return 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != q {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn9622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if k != l {
			b = c
		} else {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
			if n != o {
				b = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
					s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
					b = base.B2i32(r == s)
				}
			}
		}
	}
	return b
}
func Fn9623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+16))
		m.StepsLeft = b - 1
		j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, c, l1)
		a = m.M
		b = m.StepsLeft
		d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+16))
		m.StepsLeft = b - 1
		e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, j-1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		f = e
	} else {
		f = l1
	}
	m.StepsLeft = b
	return f
}
func Fn9645(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if e == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if f == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9669(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[123]))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		if d != 0 {
			m.StepsLeft = a - 1
			Fn8591(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(b, _consts[123])) = 0
	m.StepsLeft = a
	return 1
}
func Fn9689(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e, f, g, i, h, j int32
	_, _ = i, j
	m.StepsLeft = a - 1
	b = Fn1061(m, 140)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		d = 2
		*(*uint16)(unsafe.Add(c, uint32(b)+12)) = uint16(d)
		e = 25837860
		*(*int32)(unsafe.Add(c, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(c, uint32(b))) = 25885808
		f = 8
		g = 0
		m.StepsLeft = a - 1
		i = Fn8750(m, b+f, l0+f, g)
		c = m.M
		a = m.StepsLeft
		*(*uint16)(unsafe.Add(c, uint32(b)+80)) = uint16(d)
		*(*int32)(unsafe.Add(c, uint32(b)+76)) = e
		h = 76
		m.StepsLeft = a - 1
		j = Fn8750(m, b+h, l0+h, g)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, f, g, a, k, c, h, l, i, n, j int32
	if l1&512 != 0 {
		d = 196
	} else {
		d = 68
	}
	if l1&256 != 0 {
		e = 4
	} else {
		e = d
	}
	f = 768
	if l1&f == f {
		g = 132
	} else {
		g = e
	}
	a = l0 + g
	k = *(*int32)(unsafe.Add(b, uint32(a)+8))
	c = int32(*(*int16)(unsafe.Add(b, uint32(a)+4)))
	if c < 0 {
		h = k
	} else {
		h = c >> 5
	}
	if uint32(l2) < uint32(h) {
		l = *(*int32)(unsafe.Add(b, uint32(a)+16))
		if c&2 != 0 {
			i = a + 6
		} else {
			i = l
		}
		n = int32(*(*uint16)(unsafe.Add(b, uint32(l2<<1+i))))
		j = n
	} else {
		j = 65535
	}
	return j
}
func Fn9695(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var a, b, c, d, e, i, f, g int32
	if l1&512 != 0 {
		a = 196
	} else {
		a = 68
	}
	if l1&256 != 0 {
		b = 4
	} else {
		b = a
	}
	c = 768
	if l1&c == c {
		d = 132
	} else {
		d = b
	}
	e = l0 + d
	i = *(*int32)(unsafe.Add(h, uint32(e)+8))
	f = int32(*(*int16)(unsafe.Add(h, uint32(e)+4)))
	if f < 0 {
		g = i
	} else {
		g = f >> 5
	}
	return g
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, f, h int32
	_ = h
	g = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25837860
	if l2&512 != 0 {
		c = 196
	} else {
		c = 68
	}
	if l2&256 != 0 {
		d = 4
	} else {
		d = c
	}
	e = 768
	if l2&e == e {
		f = 132
	} else {
		f = d
	}
	m.StepsLeft = a - 1
	h = Fn8750(m, l0, l1+f, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, C, g, aI, c, aJ, U, V, k, x, D, W, X, aK, Y, Z int32
	var aL, E, F, aM, aa, aN, aO, ab, ac, G, aP, aQ, aR, aS, ad, p int32
	var h, u, aT, d, aU, ae, af, l, y, H, ag, ah, aV, ai, aj, aW int32
	var I, J, aX, ak, aY, aZ, al, am, K, a0, a1, a2, a3, an, q, i int32
	var v, a4, e, a5, ao, ap, n, z, L, aq, ar, a6, as, at, a7, N int32
	var O, a8, au, a9, ba, av, aw, P, bb, bc, bd, be, ax, r, j, w int32
	var bf, f, bg, ay, az, o, A, Q, aA, aB, bh, aC, aD, bi, R, S int32
	var bj, aE, bk, bl, aF, aG, T, bm, bn, bo, bp, aH, s, B int32
	var bq, br, bs, bt, bu, bv, bw, bx int64
	t = 0
	C = 1
	g = l0 + 4
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if U < t {
		goto j
	}
	V = U >> 5
k:
	if V == 0 {
		p = t
		goto a
	}
	k = 0
	x = t
	D = t
	W = t
	X = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < 0 {
		p = x
		goto a
	}
	if k == 0 {
		goto m
	}
	switch D {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = br
	m.StepsLeft = b - 1
	Fn9733(m, c+32, c, g, l2)
	a = m.M
	b = m.StepsLeft
	G = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < aP {
		p = G
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ad != l1 {
		k = aS
		x = G
		D = aQ
		W = aR
		X = ad
		goto l
	}
	p = 1
a:
	m.G0 = c + 48
	if p != 0 {
		B = C
		goto i
	}
	h = l0 + 68
	u = 0
	aT = m.G0
	d = aT - 48
	m.G0 = d
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ae < u {
		goto p
	}
	af = ae >> 5
q:
	if af == 0 {
		q = u
		goto b
	}
	l = 0
	y = u
	H = u
	ag = u
	ah = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l < 0 {
		q = y
		goto b
	}
	if l == 0 {
		goto s
	}
	switch H {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bt
	m.StepsLeft = b - 1
	Fn9733(m, d+32, d, h, l2)
	a = m.M
	b = m.StepsLeft
	K = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K < a0 {
		q = K
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if an != l1 {
		l = a3
		y = K
		H = a1
		ag = a2
		ah = an
		goto r
	}
	q = 1
b:
	m.G0 = d + 48
	if q != 0 {
		B = C
		goto i
	}
	i = l0 + 132
	v = 0
	a4 = m.G0
	e = a4 - 48
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if ao < v {
		goto v
	}
	ap = ao >> 5
w:
	if ap == 0 {
		r = v
		goto c
	}
	n = 0
	z = v
	L = v
	aq = v
	ar = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < 0 {
		r = z
		goto c
	}
	if n == 0 {
		goto y
	}
	switch L {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bv
	m.StepsLeft = b - 1
	Fn9733(m, e+32, e, i, l2)
	a = m.M
	b = m.StepsLeft
	P = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < bb {
		r = P
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ax != l1 {
		n = be
		z = P
		L = bc
		aq = bd
		ar = ax
		goto x
	}
	r = 1
c:
	m.G0 = e + 48
	if r != 0 {
		B = C
		goto i
	}
	j = l0 + 196
	w = 0
	bf = m.G0
	f = bf - 48
	m.G0 = f
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if ay < w {
		goto B
	}
	az = ay >> 5
C:
	if az == 0 {
		s = w
		goto d
	}
	o = 0
	A = w
	Q = w
	aA = w
	aB = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < 0 {
		s = A
		goto d
	}
	if o == 0 {
		goto E
	}
	switch Q {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	bw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bx
	m.StepsLeft = b - 1
	Fn9733(m, f+32, f, j, l2)
	a = m.M
	b = m.StepsLeft
	T = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < bm {
		s = T
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aH != l1 {
		o = bp
		A = T
		Q = bn
		aA = bo
		aB = aH
		goto D
	}
	s = 1
d:
	m.G0 = f + 48
	B = s
i:
	m.StepsLeft = b
	return B
j:
	V = aJ
	goto k
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if Y < 0 {
		goto H
	}
	Z = Y >> 5
I:
	if 0 < Z {
		goto e
	}
	p = x
	goto a
H:
	Z = aK
	goto I
n:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ab < 0 {
		goto J
	}
	ac = ab >> 5
K:
	if ac <= k {
		p = x
		goto a
	}
	goto e
o:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if E < 0 {
		goto L
	}
	F = E >> 5
M:
	if base.B2i32(uint32(F) <= uint32(k))|base.B2i32(k != F-1) != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E&2 != 0 {
		goto N
	}
	aa = aM
O:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+aa))))
	if aN != 39 {
		goto e
	}
	p = 0
	goto a
L:
	F = aL
	goto M
N:
	aa = l0 + 10
	goto O
J:
	ac = aO
	goto K
p:
	af = aU
	goto q
s:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ai < 0 {
		goto P
	}
	aj = ai >> 5
Q:
	if 0 < aj {
		goto f
	}
	q = y
	goto b
P:
	aj = aV
	goto Q
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if al < 0 {
		goto R
	}
	am = al >> 5
S:
	if am <= l {
		q = y
		goto b
	}
	goto f
u:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if I < 0 {
		goto T
	}
	J = I >> 5
U:
	if base.B2i32(uint32(J) <= uint32(l))|base.B2i32(l != J-1) != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I&2 != 0 {
		goto V
	}
	ak = aX
W:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+ak))))
	if aY != 39 {
		goto f
	}
	q = 0
	goto b
T:
	J = aW
	goto U
V:
	ak = l0 + 74
	goto W
R:
	am = aZ
	goto S
v:
	ap = a5
	goto w
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if as < 0 {
		goto X
	}
	at = as >> 5
Y:
	if 0 < at {
		goto g
	}
	r = z
	goto c
X:
	at = a6
	goto Y
z:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if av < 0 {
		goto Z
	}
	aw = av >> 5
aa:
	if aw <= n {
		r = z
		goto c
	}
	goto g
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if N < 0 {
		goto ab
	}
	O = N >> 5
ac:
	if base.B2i32(uint32(O) <= uint32(n))|base.B2i32(n != O-1) != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if N&2 != 0 {
		goto ad
	}
	au = a8
ae:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+au))))
	if a9 != 39 {
		goto g
	}
	r = 0
	goto c
ab:
	O = a7
	goto ac
ad:
	au = l0 + 138
	goto ae
Z:
	aw = ba
	goto aa
B:
	az = bg
	goto C
E:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aC < 0 {
		goto af
	}
	aD = aC >> 5
ag:
	if 0 < aD {
		goto h
	}
	s = A
	goto d
af:
	aD = bh
	goto ag
F:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aF < 0 {
		goto ah
	}
	aG = aF >> 5
ai:
	if aG <= o {
		s = A
		goto d
	}
	goto h
G:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if R < 0 {
		goto aj
	}
	S = R >> 5
ak:
	if base.B2i32(uint32(S) <= uint32(o))|base.B2i32(o != S-1) != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if R&2 != 0 {
		goto al
	}
	aE = bj
am:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+aE))))
	if bk != 39 {
		goto h
	}
	s = 0
	goto d
aj:
	S = bi
	goto ak
al:
	aE = l0 + 202
	goto am
ah:
	aG = bl
	goto ai
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, e, f, k, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < 0 {
		d = i
	} else {
		d = c >> 5
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < 0 {
		f = j
	} else {
		f = e >> 5
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if g < 0 {
		h = k
	} else {
		h = g >> 5
	}
	m.StepsLeft = b - 1
	Fn8777(m, l0, d, l1, f, l2, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn9739(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, j, e, k, l, f, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886584
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		m.StepsLeft = b - 1
		m.T0[j].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		m.StepsLeft = b - 1
		m.T0[l].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int32)(unsafe.Add(a, uint32(n)+4))
		m.StepsLeft = b - 1
		m.T0[o].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn9758(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, _consts[124]))
	if c == 0 {
	} else {
		m.StepsLeft = a - 1
		d = Fn8674(m, c)
		b = m.M
		a = m.StepsLeft
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[124])) = e
	f = *(*int32)(unsafe.Add(b, _consts[125]))
	if f == e {
	} else {
		m.StepsLeft = a - 1
		g = Fn8674(m, f)
		b = m.M
		a = m.StepsLeft
		if g == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, g)
			b = m.M
			a = m.StepsLeft
		}
	}
	h = 0
	*(*uint8)(unsafe.Add(b, _consts[126])) = uint8(h)
	*(*int32)(unsafe.Add(b, _consts[125])) = h
	m.StepsLeft = a
	return 1
}
func Fn9767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if f == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	m.StepsLeft = b
	return
}
func Fn9768(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, d int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b == 0 {
	} else {
		e = int32(*(*uint8)(unsafe.Add(c, uint32(b)+8)))
		if e == 0 {
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(b)))
			if d == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				c = m.M
				a = m.StepsLeft
			}
		}
		if b == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, b)
			c = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, e, k, l, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + k
		l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e + l
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		m.StepsLeft = b - 1
		Fn9522(m, l1, f, c+12)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9841(m, l2+96, l1, l3)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l2)+184))
	if f == 0 {
		m.StepsLeft = a - 1
		Fn9787(m, l0, l2, l1, l3)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9791(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, d, j, k, c, e, l, g, n, o, p, h, q int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch k {
	case 0, 3:
		goto d
	case 1, 4:
		goto e
	case 2:
		g = f
		goto c
	case 5, 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
a:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	h = l0 + 264
	m.StepsLeft = b - 1
	Fn9831(m, j, 1, g, n, o, p, 0, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn9734(m, h, l0+8, d+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return q
c:
	goto h
b:
	l = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	g = l
	goto c
g:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888364
	goto b
f:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888348
	goto b
e:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888332
	goto b
d:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888316
	goto b
}
func Fn9792(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, d, j, k, c, e, l, g, n, o, p, h, q int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	switch k {
	case 0, 3:
		goto d
	case 1, 4:
		goto e
	case 2:
		g = f
		goto c
	case 5, 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
a:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = l0 + 260
	m.StepsLeft = b - 1
	Fn9831(m, j, 1, g, n, o, p, 0, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn9734(m, h, l0+4, d+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return q
c:
	goto h
b:
	l = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	g = l
	goto c
g:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888364
	goto b
f:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888348
	goto b
e:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888332
	goto b
d:
	if 4 <= uint32(c) {
		goto a
	}
	e = 25888316
	goto b
}
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, c, d, e, a, f, h, i int32
	b = 1536
	if l1&b == b {
		a = 384
	} else {
		if l1&1024 != 0 {
			a = 224
		} else {
			c = 768
			if l1&c == c {
				a = 368
			} else {
				if l1&512 != 0 {
					d = 376
				} else {
					d = 216
				}
				if l1&256 != 0 {
					e = 208
				} else {
					e = d
				}
				a = e
			}
		}
	}
	f = a + l0
	h = *(*int32)(unsafe.Add(g, uint32(f)+4))
	i = *(*int32)(unsafe.Add(g, uint32(f)))
	return h - i
}
func Fn9832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, e, c int32
	switch l0 {
	case 0, 3:
		goto d
	case 1, 4:
		goto e
	case 2:
		c = 0
		goto c
	case 5, 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
a:
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	d = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = a
	return c
b:
	e = *(*int32)(unsafe.Add(d, uint32(b+l1<<2)))
	c = e
	goto c
g:
	if 4 <= uint32(l1) {
		goto a
	}
	b = 25888364
	goto b
f:
	if 4 <= uint32(l1) {
		goto a
	}
	b = 25888348
	goto b
e:
	if 4 <= uint32(l1) {
		goto a
	}
	b = 25888332
	goto b
d:
	if 4 <= uint32(l1) {
		goto a
	}
	b = 25888316
	goto b
}
func Fn9862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, b, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = h
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = i
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = j
	} else {
		f = 65535
	}
	return f
}
func Fn9863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, b, d, j, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	c = l2 + h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = i
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = j
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = k
	} else {
		f = 65535
	}
	return f
}
func Fn9870(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, j, c, d, f, g, h, e, l, i, n, o, p int32
	var q, r, v, w, x, y, z, A, B, C, D int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f = d + j
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if f <= g {
		goto c
	}
	h = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = h << 1
	if e <= f {
		h = e
		goto d
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, h<<2)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto f
	}
	i = l
g:
	if d <= 0 {
		goto b
	}
	n = d << 1
	if n == 0 {
		goto b
	}
	o = 1
	base.MemoryCopy(m, i+(e-d)<<(uint(o)%32), c+(g-d)<<(uint(o)%32), n)
b:
	if c != 25542640 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = i
	p = i
	q = e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = f
	if j <= 0 {
		goto a
	}
	r = j << 1
	if r == 0 {
		goto a
	}
	base.MemoryCopy(m, p+(q-f)<<1, u, r)
k:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v, w, z+A-1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	m.StepsLeft = b
	return
a:
	goto k
f:
	if c != 25542640 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l1)+84)) = 0
	goto a
c:
	p = c
	q = g
	goto j
e:
	i = 25542640
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn9904(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, g, p, h, i, q, j, r, k, l, d, s, t int32
	var e int32
	if l0 == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if n != 1178881536 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
			c = l0 + 24
			*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25882208
			*(*int32)(unsafe.Add(a, uint32(c))) = 25887356
			o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+408)))
			if o == 1 {
				f = *(*int32)(unsafe.Add(a, uint32(c)+400))
				if f != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				g = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+400)) = g
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25882208
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
			if p == 1 {
				h = *(*int32)(unsafe.Add(a, uint32(c)+336))
				if h != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				i = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(i)
				*(*int32)(unsafe.Add(a, uint32(c)+336)) = i
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c))) = 25879664
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
			if q == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(c)+140))
				if j == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, j)
					a = m.M
					b = m.StepsLeft
				}
			}
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
			if r != 1 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if k != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, k)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				l = *(*int32)(unsafe.Add(a, uint32(c)+88))
				if l == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, l)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25887324
			d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if d != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(d)))
				t = *(*int32)(unsafe.Add(a, uint32(s)+4))
				m.StepsLeft = b - 1
				m.T0[t].(func(*base.Module, int32))(m, d)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			e = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			if l0 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, l0)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn9926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, e, c, j, k, l, n, f int32
	if 12 <= uint32(l3) {
		goto b
	}
	if l2&3 != 0 {
		c = 0
		goto a
	}
	h = base.I32_rem_s(l2, int32(100))
	if h != 0 {
		c = 12
		goto a
	}
	i = base.I32_rem_s(l2, int32(400))
	if i != 0 {
		goto c
	}
	e = 12
d:
	c = e
a:
	j = int32(*(*int8)(unsafe.Add(b, uint32(c+l3)+uint32(_consts[118]))))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, j, l7)
	b = m.M
	a = m.StepsLeft
	f = n
e:
	m.StepsLeft = a
	return f
b:
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l7)))
	if d < g {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = 1
	m.StepsLeft = a
	return 0
c:
	e = 0
	goto d
}
func Fn9929(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, r, aa, ab, ac, c, d, B, C, s, ad, ae, D, af, ag, ah int32
	var j, e, E, F, G, H, k, l, t, u, I, J, f, n, v, w int32
	var K, ai, aj, L, N, ak, al, O, o, P, Q, p, am, R, x, S int32
	var T, an, h, g, U, V, ao, ap, aq, ar, W, as, at, au, av, X int32
	var aw, y, ax int32
	var ay, q float64
	var az, aA, aB, aC, aD, z, aE, aF, aG, aH, aI, A, aJ, aK, aL, aM int64
	var aN, i, Y int64
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Z <= 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if r == 0 {
		goto j
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, ay) != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(r)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
		m.StepsLeft = b - 1
		m.T0[ab].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, r, l1, l2, l3, l4, l5)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
j:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	B = base.I32_extend16_s(ac + (c + d))
	if 0 < B {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = at * 1000
	au = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = au + 4
b:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax * 1000
	goto i
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = aw + X<<2
	goto b
d:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = av * 1000
	X = 1
	goto c
k:
	q = base.F64_floor(base.F64_div(l1, float64(1000)))
	if l2 != 0 {
		goto l
	}
	if 0 < d {
		goto m
	}
	s = base.I32_extend16_s(0 - d)
	if s < c {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = ae + base.I32_extend16_s(s-c)<<3
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(D+4))))
	z = aC<<32 | aD
e:
	if base.F64_lt(q, base.F64_convert_i64_s(z)) != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ag * 1000
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		y = ah + 4
		goto b
	}
l:
	j = B & 65535
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l2 == 0 {
		goto o
	}
	J = E - 2
	f = j
	n = j<<3 + H - 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= 0 {
		goto d
	}
	v = f - 1
	if f <= d {
		goto q
	}
	w = base.I32_extend16_s(v - d)
	if w < c {
		goto r
	}
	K = G + base.I32_extend16_s(w-c)<<3
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(K+4))))
	i = aM<<32 | aN
f:
	if base.F64_le(base.F64_convert_i64_s(i-86400), q) != 0 {
		goto s
	}
	Y = i
t:
	if base.F64_ge(q, base.F64_convert_i64_s(Y)) == 0 {
		f = v
		n = n - 8
		goto p
	}
	U = v
u:
	V = U & 65535
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E+V))))
	ap = *(*int32)(unsafe.Add(a, uint32(e+ao<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap * 1000
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+V))))
	W = 1
	X = ar<<(uint(W)%32) | W
	goto c
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	z = az<<32 | aA
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aB = int64(*(*int32)(unsafe.Add(a, uint32(ad+s<<2))))
	z = aB
	goto e
o:
	k = j<<3 + H - 8
	l = j
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l <= 0 {
		goto d
	}
	t = l - 1
	if l <= d {
		goto w
	}
	u = base.I32_extend16_s(t - d)
	if c <= u {
		goto x
	}
	aI = int64(*(*int32)(unsafe.Add(a, uint32(F+u<<2))))
	A = aI
g:
	if base.F64_ge(q, base.F64_convert_i64_s(A)) == 0 {
		k = k - 8
		l = t
		goto v
	}
	U = t
	goto u
w:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(k+4))))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	A = aE | aF<<32
	goto g
x:
	I = G + base.I32_extend16_s(u-c)<<3
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(I+4))))
	A = aG<<32 | aH
	goto g
q:
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(n+4))))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	i = aJ | aK<<32
	goto f
r:
	aL = int64(*(*int32)(unsafe.Add(a, uint32(F+w<<2))))
	i = aL
	goto f
s:
	if f == 1 {
		goto y
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	N = e + L<<3
	ak = *(*int32)(unsafe.Add(a, uint32(N)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 1
	o = ak + al
	P = L<<(uint(O)%32) | O
z:
	Q = *(*int32)(unsafe.Add(a, uint32(e+P<<2)))
	p = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+J+1))))
	R = e + am<<3
	x = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = base.B2i32(Q == p) & base.B2i32(x != p)
	T = base.B2i32(x == p) & base.B2i32(Q != p)
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	h = x + an
	if o <= h {
		goto A
	}
	if T&0 != 0 {
		goto B
	}
	if S&0 != 0 {
		goto C
	}
	g = h
a:
	Y = i + base.I64_extend_i32_s(g)
	goto t
y:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	o = ai + aj
	P = 1
	goto z
A:
	if 0&T != 0 {
		g = o
		goto a
	}
	if 0&S != 0 {
		g = o
		goto a
	}
	g = h
	goto a
B:
	g = h
	goto a
C:
	g = h
	goto a
}
func Fn9930(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, p, aa, ab, ac, q, r, A, B, e, C, ad, ae, af, s, i int32
	var j, D, t, f, k, u, v, E, ag, ah, F, G, ai, aj, H, c int32
	var I, J, l, ak, K, w, n, o, al, d, am, an, x, L, y, N int32
	var O, ao, ap, P, z, Q, R, S, g, T, aq, ar, as, at, U, au int32
	var av, aw, ax, V, ay, W, az int32
	var aA, X float64
	var aB, aC, aD, aE, aF, h, Y int64
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if Z <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if p == 0 {
		goto f
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, aA) != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(p)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+80))
		m.StepsLeft = b - 1
		m.T0[ab].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, p, l1, l2, l3, l4, l5, l6)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
f:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	A = base.I32_extend16_s(ac + (q + r))
	if 0 < A {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = av * 1000
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	W = aw + 4
h:
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = az * 1000
	goto e
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	W = ay + V<<2
	goto h
i:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax * 1000
	V = 1
	goto b
g:
	X = base.F64_floor(base.F64_div(l1, float64(1000)))
	B = A & 65535
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	s = 3
	i = l3 & s
	j = l2 & s
	D = C - 2
	t = 12
	f = B
	k = B<<(uint(s)%32) + af - 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= 0 {
		goto i
	}
	u = f - 1
	if f <= r {
		goto k
	}
	v = base.I32_extend16_s(u - r)
	if v < q {
		goto l
	}
	E = ae + base.I32_extend16_s(v-q)<<3
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	h = aE<<32 | aF
c:
	if base.F64_le(base.F64_convert_i64_s(h-86400), X) != 0 {
		goto m
	}
	Y = h
n:
	if base.F64_ge(X, base.F64_convert_i64_s(Y)) == 0 {
		f = u
		k = k - 8
		goto j
	}
	T = u & 65535
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C+T))))
	ar = *(*int32)(unsafe.Add(a, uint32(e+aq<<3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar * 1000
	as = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+T))))
	U = 1
	V = at<<(uint(U)%32) | U
	goto b
k:
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(k+4))))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	h = aB | aC<<32
	goto c
l:
	aD = int64(*(*int32)(unsafe.Add(a, uint32(ad+v<<2))))
	h = aD
	goto c
m:
	if f == 1 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	G = e + F<<3
	ai = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1
	c = ai + aj
	I = F<<(uint(H)%32) | H
p:
	J = *(*int32)(unsafe.Add(a, uint32(e+I<<2)))
	l = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+D+1))))
	K = e + ak<<3
	w = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = base.B2i32(J == l) & base.B2i32(w != l)
	o = base.B2i32(w == l) & base.B2i32(J != l)
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	d = w + al
	if c <= d {
		goto q
	}
	ao = base.B2i32(i == 1)
	if o&ao != 0 {
		goto r
	}
	ap = base.B2i32(i == 3)
	if n&ap != 0 {
		goto s
	}
	if o != 0 {
		goto t
	}
	P = d
u:
	if i == 3 {
		goto v
	}
	z = d
w:
	if n != 0 {
		goto x
	}
	Q = z
y:
	if i == 1 {
		goto z
	}
	R = z
A:
	if l3&t == 4 {
		goto B
	}
	S = R
C:
	g = S
a:
	Y = h + base.I64_extend_i32_s(g)
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	c = ag + ah
	I = 1
	goto p
q:
	am = base.B2i32(j == 1)
	if am&o != 0 {
		g = c
		goto a
	}
	an = base.B2i32(j == 3)
	if an&n != 0 {
		g = c
		goto a
	}
	if l2&t == t {
		goto D
	}
	x = d
E:
	if o != 0 {
		goto F
	}
	L = x
G:
	if j == 3 {
		goto H
	}
	y = x
I:
	if n != 0 {
		goto J
	}
	N = y
K:
	if j == 1 {
		goto L
	}
	O = y
M:
	g = O
	goto a
D:
	x = c
	goto E
F:
	L = d
	goto G
H:
	y = L
	goto I
J:
	N = d
	goto K
L:
	O = N
	goto M
r:
	g = d
	goto a
s:
	g = d
	goto a
t:
	P = c
	goto u
v:
	z = P
	goto w
x:
	Q = c
	goto y
z:
	R = Q
	goto A
B:
	S = c
	goto C
}
func Fn9931(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, f, e, l, d, n, o, p, q, r int32
	var g, h, i, s, j, t, u int64
	_ = n
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = 16
	e = b + f
	l = m.G0
	d = l - f
	m.G0 = d
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		m.StepsLeft = c - 1
		n = Fn918(m, 0, 1000, d+8)
		a = m.M
		c = m.StepsLeft
		g = *(*int64)(unsafe.Add(a, uint32(d)+8))
		h = 1000000000
		i = base.I64_div_u_s(g, h)
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		o = base.I32_div_u_s(base.I32_wrap_i64(g-i*h), int32(1000))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(o)
	} else {
	}
	m.G0 = d + 16
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = 1000
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_div_s(t, j)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, base.F64_convert_i64_s(s*j+u), 0, e, b+8, b+12)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return r
}
func Fn9949(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[127]))
	if c != 0 {
		m.StepsLeft = a - 1
		d = Fn8674(m, c)
		b = m.M
		a = m.StepsLeft
		if d != 25542640 {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, _consts[127])) = 0
	} else {
	}
	e = 0
	*(*uint8)(unsafe.Add(b, _consts[128])) = uint8(e)
	m.StepsLeft = a
	return 1
}
func Fn9965(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, c, h, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25893048
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(d)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+4))
		m.StepsLeft = a - 1
		m.T0[g].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if h == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(c)))
			if e == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn9966(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, c, h, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25893048
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(d)))
		g = *(*int32)(unsafe.Add(b, uint32(f)+4))
		m.StepsLeft = a - 1
		m.T0[g].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if h == 0 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(c)))
			if e == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, g, c, h, i, j int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < d {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn1061(m, 136)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	c = Fn9979(m, e, g, l1)
	b = m.M
	a = m.StepsLeft
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h <= 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn9983(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893128
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	m.StepsLeft = b
	return l0
}
func Fn9984(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893128
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9986(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893144
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return l0
}
func Fn9987(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893144
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9990(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893176
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9991(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893176
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < e {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if f <= c {
			d = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
			if c < 0 {
				d = b
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
				h = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
				d = h
			}
		}
	}
	return d
}
func Fn10016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, c, i, j, k, l, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l7)))
	if f <= 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = a
	return e
b:
	if 12 <= uint32(l3) {
		goto d
	}
	if l2&3 != 0 {
		c = 0
		goto a
	}
	g = base.I32_rem_s(l2, int32(100))
	if g != 0 {
		c = 12
		goto a
	}
	h = base.I32_rem_s(l2, int32(400))
	if h != 0 {
		goto e
	}
	d = 12
f:
	c = d
a:
	i = int32(*(*int8)(unsafe.Add(b, uint32(c+l3)+uint32(_consts[118]))))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+20))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, i, l7)
	b = m.M
	a = m.StepsLeft
	e = l
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l7))) = 1
	m.StepsLeft = a
	return 0
e:
	d = 0
	goto f
}
func Fn10023(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, g, b, h, e, i, j, k, f int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(c, uint32(l2)))
	if h <= d {
		e = 0
		i = *(*int32)(unsafe.Add(c, uint32(l0)))
		j = *(*int32)(unsafe.Add(c, uint32(i)+24))
		m.StepsLeft = a - 1
		m.T0[j].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, e, b+12, b+8, l2)
		c = m.M
		a = m.StepsLeft
		k = *(*int32)(unsafe.Add(c, uint32(b)+8))
		f = base.B2i32(k != e)
	} else {
		f = d
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return f
}
func Fn10036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, d, h, i, f, c int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < g {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if e == 0 {
			c = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			if d < 0 {
				c = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if h <= d {
					c = b
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(e)+12))
					f = *(*int32)(unsafe.Add(a, uint32(i+d<<2)))
					if f == 0 {
						c = b
					} else {
						*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
						c = f
					}
				}
			}
		}
	}
	return c
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if e == 0 {
		goto d
	}
b:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn10059(m, l0, l2)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l1 == f {
		goto a
	}
	goto b
	goto b
}
func Fn10063(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, f int32
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+68)))
		if h == d&255 {
		} else {
			*(*uint8)(unsafe.Add(b, uint32(l0)+76)) = uint8(d)
			f = 0
			*(*uint8)(unsafe.Add(b, uint32(e)+68)) = uint8(base.B2i32(d != f))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10064(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, e, h, f int32
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(e)+445)))
		if h == d&255 {
		} else {
			*(*uint8)(unsafe.Add(b, uint32(l0)+96)) = uint8(d)
			f = 0
			*(*uint8)(unsafe.Add(b, uint32(e)+445)) = uint8(base.B2i32(d != f))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10065(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, d, c, f, g, j, k, h int32
	e = l1
	i = m.G0
	d = i - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	f = 0
	g = base.B2i32(e == f)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if j == f {
		goto c
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(e)
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if k == g {
		goto a
	}
	goto b
	goto b
}
func Fn10067(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, u, v, w, g, h, x, y, n, o, p, z, c, i, q int32
	var j, r, A, d, k, s, l, t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25895188
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+992))
	if f != 0 {
		goto d
	}
	g = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+996))
	if h != 0 {
		goto f
	}
	o = g
g:
	m.StepsLeft = b - 1
	p = Fn10058(m, o)
	a = m.M
	b = m.StepsLeft
	if p == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if z != 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	if base.B2i32(i == q)|base.B2i32(i == 25542640) == q {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = 0
	if base.B2i32(j == r)|base.B2i32(j == 25542640) == r {
		goto j
	}
k:
	if c == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = 0
	if base.B2i32(k == s)|base.B2i32(k == 25542640) == s {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 0
	if base.B2i32(l == t)|base.B2i32(l == 25542640) == t {
		goto n
	}
o:
	if d == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return l0
d:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = w
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n == 0 {
		goto a
	}
	o = n
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn10069(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn1061(m, 116)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn10066(m, d, l0)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(c)+112))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
}
func Fn10087(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g, h, i, j int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if d != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(d)+744))
			if e != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(e)))
				h = *(*int32)(unsafe.Add(a, uint32(g)+4))
				m.StepsLeft = b - 1
				m.T0[h].(func(*base.Module, int32))(m, e)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(d)+744)) = l1
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			m.StepsLeft = b - 1
			Fn10059(m, l0, c+12)
			a = m.M
			b = m.StepsLeft
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1)))
			j = *(*int32)(unsafe.Add(a, uint32(i)+4))
			m.StepsLeft = b - 1
			m.T0[j].(func(*base.Module, int32))(m, l1)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, e, g, h, i, j int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+40))
		if e != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			h = *(*int32)(unsafe.Add(a, uint32(g)+4))
			m.StepsLeft = b - 1
			m.T0[h].(func(*base.Module, int32))(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		m.StepsLeft = b - 1
		Fn10059(m, l0, c+12)
		a = m.M
		b = m.StepsLeft
	} else {
		if l1 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1)))
			j = *(*int32)(unsafe.Add(a, uint32(i)+4))
			m.StepsLeft = b - 1
			m.T0[j].(func(*base.Module, int32))(m, l1)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10098(m *base.Module, l0 int32, l1 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d int32
	var f float64
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		f = *(*float64)(unsafe.Add(b, uint32(d)+720))
		if base.F64_eq(l1, f) != 0 {
		} else {
			*(*float64)(unsafe.Add(b, uint32(d)+720)) = l1
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10102(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(d)+60))
		if l1 == f {
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+60)) = l1
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, g, h, e int32
	f = m.G0
	d = f - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+372)))
	if g == 0 {
		goto c
	}
b:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	m.StepsLeft = b - 1
	Fn10059(m, l0, d+12)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if l1 == h {
		goto a
	}
	goto b
	goto b
}
func Fn10108(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, e, g int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		if l1 != 0 {
			e = 1
		} else {
			e = -1
		}
		g = *(*int32)(unsafe.Add(b, uint32(d)+88))
		if e == g {
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+88)) = e
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10110(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(d)+88))
		if f == l1 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+88)) = l1
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10112(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+54)))
		if g == l1&255 {
		} else {
			e = 0
			*(*uint8)(unsafe.Add(b, uint32(d)+54)) = uint8(base.B2i32(l1 != e))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10113(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(d)+64))
		if l1 == f {
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+64)) = l1
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(d)+736))
		if l1 == f {
		} else {
			*(*int32)(unsafe.Add(b, uint32(d)+736)) = l1
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10115(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+53)))
		if g == l1&255 {
		} else {
			e = 0
			*(*uint8)(unsafe.Add(b, uint32(d)+53)) = uint8(base.B2i32(l1 != e))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10116(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+52)))
		if g == l1&255 {
		} else {
			e = 0
			*(*uint8)(unsafe.Add(b, uint32(d)+52)) = uint8(base.B2i32(l1 != e))
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
			m.StepsLeft = a - 1
			Fn10059(m, l0, c+12)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+80))
		if l1 == h {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+100))
			if base.B2i32(e < 0)|base.B2i32(e <= l1) != 0 {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+100)) = l1
				i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				f = i
			}
			*(*int32)(unsafe.Add(a, uint32(f)+80)) = l1
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			m.StepsLeft = b - 1
			Fn10059(m, l0, d+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10124(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+100))
		if l1 == h {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+80))
			if base.B2i32(e < 0)|base.B2i32(l1 <= e) != 0 {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
				i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				f = i
			}
			*(*int32)(unsafe.Add(a, uint32(f)+100)) = l1
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			m.StepsLeft = b - 1
			Fn10059(m, l0, d+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, f, g, e, k, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)+76))
		if l1 == j {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+92))
			g = 999
			if g <= l1 {
				e = g
			} else {
				e = l1
			}
			if base.B2i32(f < 0)|base.B2i32(f <= e) != 0 {
				h = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
				k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				h = k
			}
			*(*int32)(unsafe.Add(a, uint32(h)+76)) = e
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			m.StepsLeft = b - 1
			Fn10059(m, l0, d+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10126(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, e, i, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+92))
		if l1 == h {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)+76))
			if base.B2i32(e < 0)|base.B2i32(l1 <= e) != 0 {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
				i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				f = i
			}
			*(*int32)(unsafe.Add(a, uint32(f)+92)) = l1
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			m.StepsLeft = b - 1
			Fn10059(m, l0, d+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn10146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e {
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25808856
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+80))
		m.StepsLeft = c - 1
		m.T0[g].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, b+4)
		a = m.M
		c = m.StepsLeft
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 3
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= 0 {
		goto b
	}
c:
	return
b:
	if l1 == 0 {
		g = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(g)
		goto c
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(b)
	if b == 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(c)
	if c == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+102)) = uint16(e)
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(f)
	return
}
func Fn10163(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, d int32
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[130])) = 0
	} else {
	}
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(g)
	d = *(*int32)(unsafe.Add(a, _consts[132]))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[132])) = 0
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn10164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, f, i int32
	_ = i
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if c&1 != 0 {
		g = 2
		*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
		f = 0
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		d = base.I32_extend16_s(c)
		if d < 0 {
			e = h
		} else {
			e = d >> 5
		}
		f = e
	}
	m.StepsLeft = a - 1
	i = Fn8759(m, l0, 0, f, l1, 0, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10187(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, p, c, e, h, i, j, f, q, k, l, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if d != 0 {
		n = *(*int32)(unsafe.Add(b, uint32(d)))
		o = *(*int32)(unsafe.Add(b, uint32(n)+12))
		m.StepsLeft = a - 1
		p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return p
	}
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if e == c {
		g = c
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(e)))
		if h == 0 {
			g = c
		} else {
			i = h
			j = c
			f = e + 4
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = int32(*(*uint8)(unsafe.Add(b, uint32(i)+121)))
				k = j + base.B2i32(q != 0)
				l = *(*int32)(unsafe.Add(b, uint32(f)))
				if l != 0 {
					i = l
					j = k
					f = f + 4
					continue
				}
				break
				break
			}
			g = k
		}
	}
	m.StepsLeft = a
	return g
}
func Fn10202(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g int32
	_ = f
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25837860
	c = *(*int32)(unsafe.Add(b, uint32(l1)+124))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+121)))
	if e != 0 {
		m.StepsLeft = a - 1
		f = Fn8750(m, l0, c+4, 0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
a:
	g = 1
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(g)
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 0
	m.StepsLeft = a
	return
}
func Fn10203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b {
		goto a
	}
	if l1&-256 != 256 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(0 < c)|base.B2i32(1 < uint32(l1-259)) != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if d != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(e)
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn10230(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25896760
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)))
		e = *(*int32)(unsafe.Add(b, uint32(d)+4))
		m.StepsLeft = a - 1
		m.T0[e].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, c int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	c = v
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return base.B2i32(h == 0)
}
func Fn10243(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	var i int64
	c = *(*int32)(unsafe.Add(b, uint32(l5)))
	if c <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+32))
		m.StepsLeft = a - 1
		i = m.T0[f].(func(*base.Module, int32, int64) int64)(m, l0, l1)
		b = m.M
		a = m.StepsLeft
		g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		Fn10223(m, g, i, l2, h+l3, l4, l5)
		b = m.M
		a = m.StepsLeft
		goto b
	}
	m.StepsLeft = a - 1
	Fn10235(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10244(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	var i float64
	c = *(*int32)(unsafe.Add(b, uint32(l5)))
	if c <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+36))
		m.StepsLeft = a - 1
		i = m.T0[f].(func(*base.Module, int32, float64) float64)(m, l0, l1)
		b = m.M
		a = m.StepsLeft
		g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		Fn10224(m, g, i, l2, h+l3, l4, l5)
		b = m.M
		a = m.StepsLeft
		goto b
	}
	m.StepsLeft = a - 1
	Fn10236(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f int32
	var g float64
	e = *(*int32)(unsafe.Add(b, uint32(l4)))
	if e <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return l2
a:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	d = 0
	if base.B2i32(5 < uint32(c))|base.B2i32(int32(1)<<(uint(c)%32)&38 == d) != d {
		*(*int32)(unsafe.Add(b, uint32(l4))) = 1
		goto b
	}
	g = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	f = Fn10286(m, l0, l1, g, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return f
}
func Fn10321(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25898160
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if e == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25900184
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if f == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn10322(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25898160
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if e == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25900184
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if f == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, l1)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		m.StepsLeft = a
		return 1
	}
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d)))
		i = *(*int32)(unsafe.Add(b, uint32(h)+16))
		m.StepsLeft = a - 1
		j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return j
	}
	m.StepsLeft = a
	return 0
}
func Fn10360(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25899412
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25899388
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if d == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10361(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25899412
	c = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(c))) = 25899388
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return c
}
func Fn10362(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25899412
	c = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(c))) = 25899388
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, d, e, k, l, n, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+28))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if c != d {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		k = *(*int32)(unsafe.Add(b, uint32(e)))
		l = *(*int32)(unsafe.Add(b, uint32(k)+16))
		m.StepsLeft = a - 1
		n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, l1)
		b = m.M
		a = m.StepsLeft
		f = n
	} else {
		f = l1
	}
	m.StepsLeft = a
	return f & base.B2i32(d != c)
}
func Fn10369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, e, c, f, l, n, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+28))
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+32))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if d != e {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			l = *(*int32)(unsafe.Add(b, uint32(f)))
			n = *(*int32)(unsafe.Add(b, uint32(l)+20))
			m.StepsLeft = a - 1
			m.T0[n].(func(*base.Module, int32, int32))(m, f, l1)
			b = m.M
			a = m.StepsLeft
			g = c + 4
			if g != e {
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
func Fn10393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, d, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if h != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i - d
			j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
			*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j - d
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			m.StepsLeft = b - 1
			Fn9520(m, l1, e, c+12)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b {
		goto a
	}
	if l1&-256 != 256 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(0 < c)|base.B2i32(1 < uint32(l1-259)) != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if d != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+277)) = uint8(e)
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn10443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, d, c, g, h, i, j int32
	if 12 <= uint32(l3) {
		*(*int32)(unsafe.Add(b, uint32(l7))) = 1
		m.StepsLeft = a
		return 0
	}
	if l2&3 != 0 {
		c = 0
	} else {
		e = base.I32_rem_s(l2, int32(100))
		if e != 0 {
			c = 12
		} else {
			f = base.I32_rem_s(l2, int32(400))
			if f != 0 {
				d = 0
			} else {
				d = 12
			}
			c = d
		}
	}
	g = int32(*(*int8)(unsafe.Add(b, uint32(c+l3)+uint32(_consts[118]))))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, g, l7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return j
}
func Fn10461(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, k, h, e, f, l, i, n, j int32
	d = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = l0 + d
		c = *(*int32)(unsafe.Add(b, uint32(g)))
		if c != 0 {
			k = *(*int32)(unsafe.Add(b, uint32(c)+8))
			h = k - 1
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
			if h == 0 {
				e = *(*int32)(unsafe.Add(b, uint32(c)+12))
				if e != 0 {
					f = e
				} else {
					f = c
				}
				l = *(*int32)(unsafe.Add(b, uint32(f)))
				if e != 0 {
					i = 12
				} else {
					i = 4
				}
				n = *(*int32)(unsafe.Add(b, uint32(l+i)))
				m.StepsLeft = a - 1
				m.T0[n].(func(*base.Module, int32))(m, f)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(g))) = 0
		} else {
		}
		j = d + 4
		if j != 152 {
			d = j
			continue
		}
		break
		break
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10469(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, d, e, i, g, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == b {
	} else {
		if b == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+8))
			f = h - 1
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
			if f != 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if d != 0 {
					e = d
				} else {
					e = b
				}
				i = *(*int32)(unsafe.Add(a, uint32(e)))
				if d != 0 {
					g = 12
				} else {
					g = 4
				}
				j = *(*int32)(unsafe.Add(a, uint32(i+g)))
				m.StepsLeft = c - 1
				m.T0[j].(func(*base.Module, int32))(m, e)
				a = m.M
				c = m.StepsLeft
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0
		if l0 == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 1
		}
	}
	m.StepsLeft = c
	return
}
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, f, e, a, g int32
	d = 0
	f = m.G0
	e = 32
	a = f - e
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = d
	*(*uint16)(unsafe.Add(c, uint32(a)+24)) = uint16(d)
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 25872920
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = d
	m.StepsLeft = b - 1
	g = Fn10473(m, l0, l1, l2, a+12, a+28)
	c = m.M
	b = m.StepsLeft
	m.G0 = a + e
	m.StepsLeft = b
	return g
}
func Fn10478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var c, i, e, a, j, f, g, h, k int32
	_ = k
	if base.B2i32(l1 < 0)|base.B2i32(l3 <= l1) != 0 {
	} else {
		c = l2 + l1<<6
		i = *(*int32)(unsafe.Add(d, uint32(c)+8))
		e = int32(*(*int16)(unsafe.Add(d, uint32(c)+4)))
		if e < 0 {
			a = i
		} else {
			a = e >> 5
		}
		if a == 0 {
		} else {
			j = *(*int32)(unsafe.Add(d, uint32(c)+16))
			if e&2 != 0 {
				f = c + 6
			} else {
				f = j
			}
			g = 0
			if g < a {
				h = a
			} else {
				h = g
			}
			m.StepsLeft = b - 1
			k = Fn8749(m, l0, f, a>>31&a, h)
			d = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn10481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, g, d, i, j, k, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if c != 0 {
		f = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < h {
		f = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn1061(m, 840)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto b
	}
c:
	e = 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = e
	f = e
a:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	d = Fn10609(m, g, l0+284, l1)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i <= 0 {
		e = d
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn10490(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, j, k, e, f, g, l int32
	_ = l
	h = l1
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(h)
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if d&1 != 0 {
		j = 2
		*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(j)
		g = 0
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		e = base.I32_extend16_s(d)
		if e < 0 {
			f = k
		} else {
			f = e >> 5
		}
		g = f
	}
	m.StepsLeft = a - 1
	l = Fn8759(m, l0, 0, g, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, t, f, n, g, C, d, h, D, o, E, u, v, p, F int32
	var q, i, G, w, x, H, y, I, r, j, z, J, A, K, L, e int32
	var N, s, k, B int32
	_, _ = H, N
	l = 0
	if l3 <= l {
		goto d
	}
	c = l2
	t = -1
	f = l
	n = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h&17 != 0 {
		o = g
		goto b
	}
	if h&2 != 0 {
		o = l0 + 6
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = D
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto f
	}
	u = h >> 5
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = base.I32_extend16_s(v)
	if v&17 != 0 {
		q = g
		goto c
	}
	if p&2 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = F
c:
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p < i {
		goto i
	}
	w = p >> 5
j:
	x = 0
	m.StepsLeft = b - 1
	H = Fn8901(m, o+l1<<1, u-l1, q, w, x, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < x {
		goto k
	}
	j = r >> 5
l:
	if y != j {
		goto m
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = L
a:
	m.G0 = d + 16
	N = base.B2i32(f < e)
	if f < e {
		goto o
	}
	s = f
p:
	if f < e {
		goto q
	}
	k = t
r:
	B = n + 1
	if l3 != B {
		c = c - -64
		t = k
		f = s
		n = B
		goto e
	}
	if !(k < 0) {
		*(*int32)(unsafe.Add(a, uint32(l4))) = k
		m.StepsLeft = b
		return l1 + s
	}
d:
	m.StepsLeft = b
	return 0 - l1
f:
	u = E
	goto g
h:
	q = c + 6
	goto c
i:
	w = G
	goto j
k:
	j = I
	goto l
m:
	if j == 0 {
		e = i
		goto a
	}
	z = j - 1
	if y != z {
		e = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto s
	}
	A = J
t:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+A))))
	if K != 46 {
		e = i
		goto a
	}
	goto n
s:
	A = c + 6
	goto t
o:
	s = e
	goto p
q:
	k = n
	goto r
}
func Fn10503(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, g, h, d, k, l, n, e, i int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if g == f {
		goto a
	}
	i = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a - 1
	h = Fn1061(m, 840)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto c
	}
d:
	e = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = e
	i = e
	goto b
c:
	m.StepsLeft = a - 1
	d = Fn10609(m, h, l0+284, c+12)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k <= 0 {
		e = d
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn10508(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, h, f, i, d, g int32
	e = *(*int32)(unsafe.Add(b, _consts[133]))
	c = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if base.B2i32(c == 0)|base.B2i32(c == 25542640) != 0 {
		f = e
	} else {
		m.StepsLeft = a - 1
		Fn1062(m, c)
		b = m.M
		a = m.StepsLeft
		h = *(*int32)(unsafe.Add(b, _consts[133]))
		f = h
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn8591(m, i)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, _consts[133]))
	g = 0
	if base.B2i32(d == g)|base.B2i32(d == 25542640) == g {
		m.StepsLeft = a - 1
		Fn1062(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(b, _consts[133])) = 0
	m.StepsLeft = a
	return 1
}
func Fn10526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, e, f, g, j, k int32
	h = m.G0
	c = h - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if i != l2 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+207)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l2
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
		if e&1 != 0 {
			f = 2
		} else {
			f = e & 30
		}
		*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(f)
	} else {
	}
	if l3 != 0 {
		g = l3
	} else {
		g = c + 8
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, g, l4)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 80
	m.StepsLeft = b
	return
}
func Fn10544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	m.StepsLeft = b - 1
	d = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, c+12)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		Fn9332(m, l2)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 4
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn10545(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, k, e, f, g, h, i, j int32
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(76)))
	m.StepsLeft = a - 1
	b = Fn1061(m, d)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
	} else {
		k = int32(*(*uint8)(unsafe.Add(c, uint32(b-4))))
		e = 0
		if base.B2i32(k&3 == e)|base.B2i32(d == e) != 0 {
		} else {
			base.MemoryFill(m, b, int32(0), d)
		}
	}
	if b != 0 {
		m.StepsLeft = a - 1
		f = Fn8492(m)
		c = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = 25543456
		if f != 0 {
			g = 648
		} else {
			g = 0
		}
		m.StepsLeft = a - 1
		Fn8478(m, b+8, f+g+4)
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		h = Fn8492(m)
		c = m.M
		a = m.StepsLeft
		i = 0
		*(*uint8)(unsafe.Add(c, uint32(b)+44)) = uint8(i)
		*(*int32)(unsafe.Add(c, uint32(b)+40)) = 25543456
		if h != 0 {
			j = 648
		} else {
			j = i
		}
		m.StepsLeft = a - 1
		Fn8478(m, b+44, h+j+4)
		c = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(c, uint32(b))) = 25905212
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, e, g, h, i, j, d int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < f {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		g = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if g <= c {
			d = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
			if c < 0 {
				d = b
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if h <= c {
					d = b
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(e)+12))
					j = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
					d = j
				}
			}
		}
	}
	return d
}
func Fn10558(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, v, w, g, o, h, x, e, i, p, j, q, y, z int32
	var f, k, r, l, s, A, t, B, u int32
	_, _ = v, w
	m.StepsLeft = b - 1
	c = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
		n = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
		m.StepsLeft = b - 1
		v = Fn8480(m, c+4, d, d)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
		m.StepsLeft = b - 1
		w = Fn8480(m, c+40, d, d)
		a = m.M
		b = m.StepsLeft
		if c != l0 {
			g = c + 44
			o = 8
			h = c + o
			x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			if x != 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if e == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(e)+8))
					p = 0
					if base.B2i32(i == p)|base.B2i32(i == 25542640) == p {
						m.StepsLeft = b - 1
						Fn1062(m, i)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					j = *(*int32)(unsafe.Add(a, uint32(e)+4))
					q = 0
					if base.B2i32(j == q)|base.B2i32(j == 25542640) == q {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if e == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, e)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			y = 0
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
			m.StepsLeft = b - 1
			Fn8478(m, h, l0+o)
			a = m.M
			b = m.StepsLeft
			z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			if z != 2 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if f == 0 {
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)+8))
					r = 0
					if base.B2i32(k == r)|base.B2i32(k == 25542640) == r {
						m.StepsLeft = b - 1
						Fn1062(m, k)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					l = *(*int32)(unsafe.Add(a, uint32(f)+4))
					s = 0
					if base.B2i32(l == s)|base.B2i32(l == 25542640) == s {
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if f == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, f)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			A = 0
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
			m.StepsLeft = b - 1
			Fn8478(m, g, l0+44)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = 25905676
		t = 80
		m.StepsLeft = b - 1
		Fn9542(m, c+t, l0+t)
		a = m.M
		b = m.StepsLeft
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+324)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(c)+320)) = 25543456
		u = 324
		m.StepsLeft = b - 1
		Fn8478(m, c+u, l0+u)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn10582(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, h, k, w, d, x, y, l, n, o, p, i, b, z, f, A int32
	var q, B, C, r, D, s, E, t, e, u, F, G, H, j int32
	var g int64
	_ = A
	v = m.G0
	h = v - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = c - 1
	k = Fn10583(m, l0, h+12)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		j = k
	} else {
		w = m.G0
		d = w - 80
		m.G0 = d
		m.StepsLeft = c - 1
		x = Fn10585(m, l0, d+76, d+72, d+68, d - -64)
		a = m.M
		c = m.StepsLeft
		if x == 0 {
			e = 0
		} else {
			y = 2
			*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(y)
			*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
			l = *(*int32)(unsafe.Add(a, uint32(d)+72))
			n = *(*int32)(unsafe.Add(a, uint32(d)+68))
			o = *(*int32)(unsafe.Add(a, uint32(d)+64))
			p = *(*int32)(unsafe.Add(a, uint32(d)+76))
			m.StepsLeft = c - 1
			i = Fn10586(m, l, n, o, int32(uint32(p)>>31), d)
			a = m.M
			c = m.StepsLeft
			m.StepsLeft = c - 1
			b = Fn1061(m, 136)
			a = m.M
			c = m.StepsLeft
			if b != 0 {
				z = 2
				*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(z)
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
				*(*int32)(unsafe.Add(a, uint32(b))) = 25906288
				f = 0
				m.StepsLeft = c - 1
				A = Fn8750(m, b+4, i, f)
				a = m.M
				c = m.StepsLeft
				g = 0
				*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
				*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(f)
				*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(f)
				*(*int32)(unsafe.Add(a, uint32(b))) = 25903012
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
				*(*int64)(unsafe.Add(a, uint32(b)+79)) = g
				*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
				*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(f)
				*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3600000
				*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4294967297
				*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(f)
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
				q = 60
				*(*int32)(unsafe.Add(a, uint32(b)+96)) = p * ((l*q+n)*q + o) * 1000
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
			B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			if B&4 == 0 {
				e = b
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(i)+16))
				r = C - 4
				D = *(*int32)(unsafe.Add(a, uint32(r)))
				s = D - 1
				*(*int32)(unsafe.Add(a, uint32(r))) = s
				if s != 0 {
					e = b
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(i)+16))
					t = E - 4
					if t == 25542640 {
						e = b
					} else {
						m.StepsLeft = c - 1
						Fn1062(m, t)
						a = m.M
						c = m.StepsLeft
						e = b
					}
				}
			}
		}
		m.G0 = d + 80
		if e != 0 {
			j = e
		} else {
			m.StepsLeft = c - 1
			u = Fn10578(m)
			a = m.M
			c = m.StepsLeft
			F = *(*int32)(unsafe.Add(a, uint32(u)))
			G = *(*int32)(unsafe.Add(a, uint32(F)+48))
			m.StepsLeft = c - 1
			H = m.T0[G].(func(*base.Module, int32) int32)(m, u)
			a = m.M
			c = m.StepsLeft
			j = H
		}
	}
	m.G0 = h + 16
	m.StepsLeft = c
	return j
}
func Fn10588(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, f, h, c, d, i, j, k int32
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	c = h
c:
	if c != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return k
b:
	*(*int32)(unsafe.Add(a, _consts[114])) = 1363
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	*(*int32)(unsafe.Add(a, _consts[115])) = 1364
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	if e != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[116])) = f
	c = f
	goto c
}
func Fn10596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, f, c, v, S, g, T, r, w, x, y, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, d, j, z, ag, h, ah, s, A, B int32
	var C, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, e, au, l int32
	var av, aw, k, ax, ay, az, aA, aB, aC, aD, aE, aF, i, aG, D, n int32
	var aH, E, t, F, o, G, H, aI, aJ, I, p, aK, J, u, K, q int32
	var L, N, aL, aM, O, P, Q int32
	_, _ = ap, at
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R <= 0 {
		goto i
	}
	Q = 0
j:
	m.StepsLeft = b
	return Q
i:
	f = 0
	m.StepsLeft = b - 1
	c = Fn8848(m, f, f, 8575778, 2, l1)
	a = m.M
	b = m.StepsLeft
	v = 8445920
	S = m.G0
	g = S - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	if l1 == f {
		d = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < T {
		d = f
		goto b
	}
	if c == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(r&-268435456 != 536870912)&base.B2i32(r&-536870912 != 1073741824) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	d = f
b:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	j = Fn10597(m, d, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = 8441290
	ag = m.G0
	h = ag - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if l1 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ah {
		goto c
	}
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(s&-268435456 != 536870912)&base.B2i32(s&-536870912 != 1073741824) == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
c:
	m.G0 = h + 16
	e = 0
	au = m.G0
	l = au - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	if l1 == e {
		i = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < av {
		i = e
		goto a
	}
	if d == 0 {
		goto o
	}
	if j < 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aw <= j {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(k) >> 28) {
	case 0, 6:
		goto p
	case 1, 7, 14:
		goto q
	case 2, 4, 5:
		goto r
	case 3:
		goto s
	case 8, 9:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	i = e
a:
	m.G0 = l + 16
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		goto u
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = 0
	if base.B2i32(t == F)|base.B2i32(t == 25542640) == F {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = 0
	if base.B2i32(o == 25542640)|base.B2i32(o == G)|base.B2i32(o == d+20) == G {
		goto y
	}
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	aI = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(aI != 19700503) != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if aJ != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	if c == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = 0
	if base.B2i32(u == K)|base.B2i32(u == 25542640) == K {
		goto C
	}
D:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = 0
	if base.B2i32(q == 25542640)|base.B2i32(q == L)|base.B2i32(q == c+20) == L {
		goto E
	}
F:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(aL != 19700503) != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aM != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
e:
	O = 0
	if aG <= O {
		goto G
	}
	P = O
H:
	Q = P
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = f
	goto b
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = g + 8
	m.StepsLeft = b - 1
	y = Fn8891(m, w+20, r, g+4, x)
	a = m.M
	b = m.StepsLeft
	if y == -1 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	af = Fn8846(m, w, y, ac, -1, ad, ae, 0, f, l1)
	a = m.M
	b = m.StepsLeft
	d = af
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	d = f
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if U == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	V = Fn8856(m, c, x, g+12, l1)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < W {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	ab = Fn8846(m, V, X, Y, -1, Z, aa, 0, f, l1)
	a = m.M
	b = m.StepsLeft
	d = ab
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = h + 8
	m.StepsLeft = b - 1
	C = Fn8891(m, A+20, s, h+4, B)
	a = m.M
	b = m.StepsLeft
	if C == -1 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	at = Fn8846(m, A, C, aq, -1, ar, as, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if ai == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn8856(m, c, B, h+12, l1)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ak {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	ap = Fn8846(m, aj, al, am, -1, an, ao, 0, d, l1)
	a = m.M
	b = m.StepsLeft
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = e
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	i = e
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	i = e
	goto a
s:
	m.StepsLeft = b - 1
	aF = Fn8843(m, d, k, j, e, l1)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto a
t:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	aD = Fn8894(m, aC+20, k, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aE = Fn8843(m, d, aD, j, e, l1)
	a = m.M
	b = m.StepsLeft
	i = aE
	goto a
r:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	aA = Fn8892(m, az+20, k, j, l+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aB = Fn8843(m, d, aA, j, e, l1)
	a = m.M
	b = m.StepsLeft
	i = aB
	goto a
p:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ay = Fn8876(m, ax+20, k, e)
	a = m.M
	b = m.StepsLeft
	i = ay
	goto a
u:
	n = D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = aH - 1
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		n = E
		goto K
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	p = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aK - 1
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if J != 0 {
		p = J
		goto L
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	P = i
	goto H
}
func Fn10598(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, v, k, d, e, w, O, h, P, s, x, y, z, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, c, j, f, ac, n, ad int32
	var ae, l, af, ag, ah, ai, aj, ak, al, am, an, i, ao, A, o, ap int32
	var B, t, C, p, D, E, aq, ar, F, q, as, G, u, H, r, I int32
	var J, at, au, K, L int32
	g = 0
	N = m.G0
	v = 16
	k = N - v
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	d = k + 12
	m.StepsLeft = b - 1
	e = Fn8848(m, g, g, 8575778, 2, d)
	a = m.M
	b = m.StepsLeft
	w = 8445920
	O = m.G0
	h = O - v
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	if d == g {
		c = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < P {
		c = g
		goto b
	}
	if e == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(s&-268435456 != 536870912)&base.B2i32(s&-536870912 != 1073741824) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	c = g
b:
	m.G0 = h + 16
	m.StepsLeft = b - 1
	j = Fn10597(m, c, l0, d)
	a = m.M
	b = m.StepsLeft
	f = 0
	ac = m.G0
	n = ac - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	if d == f {
		i = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ad {
		i = f
		goto a
	}
	if c == 0 {
		goto i
	}
	if j < 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ae <= j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch int32(uint32(l) >> 28) {
	case 0, 6:
		goto j
	case 1, 7, 14:
		goto k
	case 2, 4, 5:
		goto l
	case 3:
		goto m
	case 8, 9:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	i = f
a:
	m.G0 = n + 16
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if c == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = 0
	if base.B2i32(t == C)|base.B2i32(t == 25542640) == C {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = 0
	if base.B2i32(p == 25542640)|base.B2i32(p == D)|base.B2i32(p == c+20) == D {
		goto s
	}
t:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(aq != 19700503) != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ar != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	if e == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = 0
	if base.B2i32(u == H)|base.B2i32(u == 25542640) == H {
		goto w
	}
x:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == I)|base.B2i32(r == e+20) == I {
		goto y
	}
z:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	at = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(at != 19700503) != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if au != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	K = 0
	if ao <= K {
		goto A
	}
	L = K
B:
	m.StepsLeft = b
	return L
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = g
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = h + 8
	m.StepsLeft = b - 1
	z = Fn8891(m, x+20, s, h+4, y)
	a = m.M
	b = m.StepsLeft
	if z == -1 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ab = Fn8846(m, x, z, Y, -1, Z, aa, 0, g, d)
	a = m.M
	b = m.StepsLeft
	c = ab
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	c = g
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if Q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = Fn8856(m, e, y, h+12, d)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e+12)))
	W = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	X = Fn8846(m, R, T, U, -1, V, W, 0, g, d)
	a = m.M
	b = m.StepsLeft
	c = X
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	i = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	i = f
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	i = f
	goto a
m:
	m.StepsLeft = b - 1
	an = Fn8843(m, c, l, j, f, d)
	a = m.M
	b = m.StepsLeft
	i = an
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	al = Fn8894(m, ak+20, l, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn8843(m, c, al, j, f, d)
	a = m.M
	b = m.StepsLeft
	i = am
	goto a
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ai = Fn8892(m, ah+20, l, j, n+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aj = Fn8843(m, c, ai, j, f, d)
	a = m.M
	b = m.StepsLeft
	i = aj
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ag = Fn8876(m, af+20, l, f)
	a = m.M
	b = m.StepsLeft
	i = ag
	goto a
o:
	o = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ap - 1
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if B != 0 {
		o = B
		goto D
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	q = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = as - 1
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G != 0 {
		q = G
		goto E
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	L = i
	goto B
}
func Fn10600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	f = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+32))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	if f == i {
		j = *(*int32)(unsafe.Add(b, uint32(l0)))
		k = *(*int32)(unsafe.Add(b, uint32(j)+36))
		m.StepsLeft = a - 1
		l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		b = m.M
		a = m.StepsLeft
		n = *(*int32)(unsafe.Add(b, uint32(l1)))
		o = *(*int32)(unsafe.Add(b, uint32(n)+36))
		m.StepsLeft = a - 1
		p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
		b = m.M
		a = m.StepsLeft
		c = base.B2i32(l == p)
	} else {
		c = 0
	}
	m.StepsLeft = a
	return c
}
func Fn10634(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, e, d, i, j, f int32
	c = *(*int32)(unsafe.Add(a, _consts[134]))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[134])) = e
	d = *(*int32)(unsafe.Add(a, _consts[136]))
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+4))
		m.StepsLeft = b - 1
		m.T0[j].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	m.StepsLeft = b
	return 1
}
func Fn10638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, i, e, j, k, f, g, l, c int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < h {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if i != 0 {
		goto c
	}
	g = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
b:
	c = 1
a:
	return c
c:
	e = 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j <= 0 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		c = e
		goto a
	}
	g = f
	goto d
}
func Fn10643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		return 1
	}
	f = 0
	if base.B2i32(b == f)|base.B2i32(c == f) != 0 {
		d = e
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if g != h {
			d = e
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+4))
			j = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if i != j {
				d = e
			} else {
				k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
				l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
				d = base.B2i32(k == l)
			}
		}
	}
	return d
}
func Fn10644(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if c != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+4))
		m.StepsLeft = a - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn8591(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn8591(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10662(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d - 1
b:
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	if l0 == 25542640 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn10664(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907420
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f <= 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - 1
a:
	m.StepsLeft = b
	return l0
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto c
	}
	e = c
d:
	if e == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = i
	goto d
}
func Fn10665(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, h, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907420
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if f <= 1 {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				h = *(*int32)(unsafe.Add(a, uint32(g)+4))
				m.StepsLeft = b - 1
				m.T0[h].(func(*base.Module, int32))(m, d)
				a = m.M
				b = m.StepsLeft
				i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				e = i
			} else {
				e = c
			}
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - 1
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn10683(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, d, i, e int32
	if l0 == 0 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 25837860
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		if f&4 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			c = g - 4
			h = *(*int32)(unsafe.Add(b, uint32(c)))
			d = h - 1
			*(*int32)(unsafe.Add(b, uint32(c))) = d
			if d != 0 {
			} else {
				i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
				e = i - 4
				if e == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, e)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
		if l0 == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn10701(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c int32
	if base.B2i32(l0 == 0)|base.B2i32(l0 == 25907828) != 0 {
	} else {
		d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+29)))
		if d == 0 {
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
		if l0 == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, l0)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn10737(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if d != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[138])) = 0
	} else {
	}
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(e)
	c = *(*int32)(unsafe.Add(a, _consts[140]))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+4))
		m.StepsLeft = b - 1
		m.T0[g].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[140])) = 0
	} else {
	}
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(h)
	m.StepsLeft = b
	return 1
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e, j int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	m.StepsLeft = b
	return l3
}
func Fn10745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn10748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, e, d, f int32
	var g int64
	_ = f
	m.StepsLeft = b - 1
	a = Fn1061(m, 76)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		e = 2
		*(*uint16)(unsafe.Add(c, uint32(a)+8)) = uint16(e)
		*(*int32)(unsafe.Add(c, uint32(a)+4)) = 25837860
		*(*int32)(unsafe.Add(c, uint32(a))) = 25908572
		d = 4
		m.StepsLeft = b - 1
		f = Fn8750(m, a+d, l0+d, 0)
		c = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(c, uint32(a))) = 25908624
		g = *(*int64)(unsafe.Add(c, uint32(l0)+68))
		*(*int64)(unsafe.Add(c, uint32(a)+68)) = g
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn10749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	if l0 == l1 {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 4
	d = *(*int32)(unsafe.Add(a, uint32(c-b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f-b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != h {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	return base.B2i32(i == j) & base.B2i32(k == l)
}
func Fn10770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, e, f, c int32
	var g, d, h float64
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i <= b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if e == 0 {
			c = b
		} else {
			g = *(*float64)(unsafe.Add(a, uint32(e)))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if f == 2 {
				d = g
			} else {
				d = base.F64_sub(g, base.F64_convert_i32_s(l1))
			}
			if f != 0 {
				h = d
			} else {
				h = base.F64_sub(d, base.F64_convert_i32_s(l2))
			}
			*(*float64)(unsafe.Add(a, uint32(l3))) = h
			c = 1
		}
	}
	return c
}
func Fn10771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, c int32
	var h, d, i float64
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e <= b {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if f == 0 {
			c = b
		} else {
			h = *(*float64)(unsafe.Add(a, uint32(f+e<<3-8)))
			g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if g == 2 {
				d = h
			} else {
				d = base.F64_sub(h, base.F64_convert_i32_s(l1))
			}
			if g != 0 {
				i = d
			} else {
				i = base.F64_sub(d, base.F64_convert_i32_s(l2))
			}
			*(*float64)(unsafe.Add(a, uint32(l3))) = i
			c = 1
		}
	}
	return c
}
func Fn10775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25908952
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(e)+4))
		m.StepsLeft = b - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		m.StepsLeft = b - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn10776(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25908952
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		f = *(*int32)(unsafe.Add(b, uint32(e)+4))
		m.StepsLeft = a - 1
		m.T0[f].(func(*base.Module, int32))(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(d)))
		h = *(*int32)(unsafe.Add(b, uint32(g)+4))
		m.StepsLeft = a - 1
		m.T0[h].(func(*base.Module, int32))(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10781(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, e, i, f, j, g int32
	_, _, _ = h, i, j
	c = -156
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[142])))
		if d != 0 {
			m.StepsLeft = a - 1
			h = m.T0[d].(func(*base.Module) int32)(m)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[142]))) = 0
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[143])))
		if e != 0 {
			m.StepsLeft = a - 1
			i = m.T0[e].(func(*base.Module) int32)(m)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[143]))) = 0
		} else {
		}
		f = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[144])))
		if f != 0 {
			m.StepsLeft = a - 1
			j = m.T0[f].(func(*base.Module) int32)(m)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[144]))) = 0
		} else {
		}
		g = c + 12
		if g != 0 {
			c = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return 1
}
func Fn10794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, g, E, F, q, h, i, e, G, c, H, I, J, K, L int32
	var j, k, r, N, O, n, o, s, p, t, u, v, l, w, x, y int32
	var z, A, B, d int32
	var P, Q, R, S, C float64
	f = 0
	D = m.G0
	g = D - 16
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	q = 8
	h = F + q
	i = E + q
	e = g + 12
	G = m.G0
	c = G - 192
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < H {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 2 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65804
	d = f
a:
	m.G0 = c + 192
	m.G0 = g + 16
	m.StepsLeft = b
	return 0 - d
d:
	m.StepsLeft = b - 1
	K = Fn10799(m, h, i, l0, e)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < L {
		d = f
		goto a
	}
	if K&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10801(m, c+184, h, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10801(m, c+176, i, l0, e)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(c)+180))
	k = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if k == 0 {
		goto f
	}
	if j == 0 {
		goto g
	}
	r = 0
	if r < k {
		goto h
	}
	x = 0
i:
	if x < j {
		goto j
	}
	y = r
k:
	d = y
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J != 2 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65804
	d = f
	goto a
l:
	z = c + 88
	m.StepsLeft = b - 1
	Fn10802(m, z, h, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10802(m, c, i, l0, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10797(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10797(m, c)
	a = m.M
	b = m.StepsLeft
	P = *(*float64)(unsafe.Add(a, uint32(c)+88))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+96))
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	C = base.F64_sub(base.F64_div(P, Q), base.F64_div(R, S))
	if base.F64_lt(C, float64(0)) != 0 {
		goto m
	}
	A = 0
n:
	if base.F64_gt(C, float64(0)) != 0 {
		goto o
	}
	B = A
p:
	d = B
	goto a
f:
	if j == 0 {
		goto l
	}
	d = -1
	goto a
g:
	d = 1
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+176))
	O = *(*int32)(unsafe.Add(a, uint32(c)+184))
	n = N
	o = O
	s = k
	p = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	if p == 0 {
		d = t
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if u < v {
		goto r
	}
	if v < u {
		d = t
		goto a
	}
	l = 1
	w = s - l
	if w != 0 {
		n = n + l
		o = o + l
		s = w
		p = p - l
		goto q
	}
	x = k
	goto i
r:
	d = -1
	goto a
j:
	y = -1
	goto k
m:
	A = -1
	goto n
o:
	B = 1
	goto p
}
func Fn10907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var C, b, D, c, k, S, E, l, u, n, T, F, o, v, p, U int32
	var w, q, x, r, V, G, H, e, f, i, I, W, s, y, X, J int32
	var K, L, N, z, O, A, g, h, t, P, Y, Q, R, j, Z, B int32
	C = l0 + l3 - 1
	b = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 0
	if uint32(C) <= uint32(b) {
		B = D
		goto c
	}
	c = C - b
	k = 0
	if base.B2i32(b&3 == k)|base.B2i32(c == k) == k {
		goto f
	}
	e = b
	f = c
	i = base.B2i32(c != k)
b:
	if i == 0 {
		goto d
	}
	I = l1 & 255
	W = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(I == W)|base.B2i32(uint32(f) < 4) == 0 {
		goto g
	}
	O = e
	A = f
h:
	if A == 0 {
		goto d
	}
	g = O
	h = A
a:
	t = g
	P = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(d, uint32(t))))
	if l1&255 == Y {
		goto j
	}
	Q = 1
	R = P - Q
	if R != 0 {
		t = t + Q
		P = R
		goto i
	}
d:
	j = 0
k:
	if j == 0 {
		B = D
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(d, uint32(j)+1)))
	if Z != l2&255 {
		b = j + 1
		goto e
	}
	B = j
c:
	m.StepsLeft = a
	return B
f:
	S = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if S == l1&255 {
		goto l
	}
	E = 1
	l = c - E
	u = 0
	n = b + E
	if base.B2i32(n&3 == u)|base.B2i32(l == u) != 0 {
		e = n
		f = l
		i = base.B2i32(l != u)
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if T == l1&255 {
		g = n
		h = l
		goto a
	}
	F = 2
	o = c - F
	v = 0
	p = b + F
	if base.B2i32(p&3 == v)|base.B2i32(o == v) != 0 {
		e = p
		f = o
		i = base.B2i32(o != v)
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if U == l1&255 {
		g = p
		h = o
		goto a
	}
	w = 3
	q = c - w
	x = 0
	r = b + w
	if base.B2i32(r&w == x)|base.B2i32(q == x) != 0 {
		e = r
		f = q
		i = base.B2i32(q != x)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(d, uint32(r))))
	if V == l1&255 {
		g = r
		h = q
		goto a
	}
	G = 4
	H = c - G
	e = b + G
	f = H
	i = base.B2i32(H != 0)
	goto b
l:
	g = b
	h = c
	goto a
g:
	s = e
	y = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(d, uint32(s)))
	J = X ^ I*16843009
	K = -2139062144
	if (16843008-J|J)&K != K {
		g = s
		h = y
		goto a
	}
	L = 4
	N = s + L
	z = y - L
	if 3 < uint32(z) {
		s = N
		y = z
		goto m
	}
	O = N
	A = z
	goto h
j:
	j = t
	goto k
}
func Fn10914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, e, j, k, f, l, g, d, n, o, p, h, q, r, s int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l2)))))
	if j != -1 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = k - 1
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(f) < uint32((l-g)>>2) {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 9 <= t {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, l2, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	m.G0 = c + 16
	goto e
c:
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if d != 0 {
		goto g
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn11063(m, 8407303, 8627439)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, h, i, e, c, j, k, f, l, n, o, p, q, x, r int32
	var s, y, t, z, g, d, A int32
	var u int64
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v-8)))
	u = *(*int64)(unsafe.Add(a, uint32(w+l2)))
	if u&240 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 2
	i = base.I32_wrap_i64(u) & 15 << (uint(h) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	if uint32(c) <= uint32(h) {
		goto d
	}
	if uint32(c) < 1073741823 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = x + r
	s = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, s)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = y - r
	d = s
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	d = g
	goto e
a:
	m.StepsLeft = b - 1
	z = Fn5977(m, l0, e, c, 0)
	a = m.M
	b = m.StepsLeft
	g = z
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if t != 0 {
		g = t
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 1 {
		goto i
	}
	if base.I32_extend8_s(f) < 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	if l == 255 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if n < 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	if o == 255 {
		goto a
	}
	p = k + l<<8 + o<<2
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	g = q
	goto b
i:
	p = k + f<<2 + 16384
	goto j
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(A-16))) = base.I64_extend_i32_u(d) | -489626271744
	goto g
}
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, h, i, U, d, V, W, X, p, q, j, Y, Z, aa, r, ab int32
	var ac, s, t, u, ad, ae, af, v, ag, w, ah, x, ai, aj, e, ak int32
	var k, al, c, am, an, ao, y, z, l, ap, aq, A, B, ar, as, C int32
	var D, E, at, g, F, au, av, aw, G, ax, H, ay, I, n, az, f int32
	var aA, aB, aC, J, K, o, aD, aE, aF, L, aG, aH, N, O, P, aI int32
	var aJ, aK, Q, aL, R, aM, S, aN int32
	_, _, _, _ = ad, at, au, aI
	T = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if T == 513 {
		goto i
	}
j:
	e = l0 + l4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ak == 768 {
		goto k
	}
	n = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aB {
	case 0:
		o = 8637602
		goto b
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return l2
i:
	h = l0 + l4
	i = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch W {
	case 0:
		j = 8637602
		goto c
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aj&1 == 0 {
		goto g
	}
	goto j
c:
	m.StepsLeft = b - 1
	Y = Fn8533(m, V, j, l5, i, l1, d+8, d+12)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z <= 0 {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ae&4 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = af - 4
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	x = ah - 4
	if x == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
d:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
r:
	m.G0 = d + 16
	goto p
n:
	j = h + 23
	goto c
o:
	X = *(*int32)(unsafe.Add(a, uint32(h)+32))
	p = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if p != 0 {
		goto s
	}
	q = 8637602
t:
	j = q
	goto c
s:
	q = p
	goto t
q:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 != 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = base.I32_extend16_s(r)
	if s < 0 {
		goto v
	}
	t = s >> 5
w:
	u = t
x:
	m.StepsLeft = b - 1
	ad = Fn8759(m, l2, 0, u, Y, 0, aa)
	a = m.M
	b = m.StepsLeft
	goto r
u:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ab)
	u = 0
	goto x
v:
	t = ac
	goto w
k:
	k = 0
	al = m.G0
	c = al - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch an {
	case 0:
		l = 8637602
		goto e
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return l2
e:
	m.StepsLeft = b - 1
	ap = Fn8533(m, am, l, l3, k, l1, c+72, c+76)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < aq {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if A <= 0 {
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if B&1 != 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = base.I32_extend16_s(B)
	if C < 0 {
		goto C
	}
	D = C >> 5
D:
	E = D
E:
	m.StepsLeft = b - 1
	at = Fn8759(m, l2, 0, E, ap, 0, A)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	goto A
y:
	l = e + 23
	goto e
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if y != 0 {
		goto F
	}
	z = 8637602
G:
	l = z
	goto e
F:
	z = y
	goto G
h:
	m.StepsLeft = b - 1
	g = Fn8756(m, c+8, l1, -1)
	a = m.M
	b = m.StepsLeft
	F = 0
	m.StepsLeft = b - 1
	au = Fn8750(m, l2, g, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&4 == F {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = aw - 4
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ax - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = ay - 4
	if I == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ar)
	E = 0
	goto E
C:
	D = as
	goto D
b:
	m.StepsLeft = b - 1
	aD = Fn8533(m, aA, o, l3, n, l1, f+8, f+12)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aE <= 0 {
		goto H
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aJ&4 == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Q = aK - 4
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	S = aM - 4
	if S == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
f:
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
I:
	m.G0 = f + 16
	goto g
l:
	o = e + 23
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	J = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if J != 0 {
		goto J
	}
	K = 8637602
K:
	o = K
	goto b
J:
	K = J
	goto K
H:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if L&1 != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = base.I32_extend16_s(L)
	if N < 0 {
		goto M
	}
	O = N >> 5
N:
	P = O
O:
	m.StepsLeft = b - 1
	aI = Fn8759(m, l2, 0, P, aD, 0, aF)
	a = m.M
	b = m.StepsLeft
	goto I
L:
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aG)
	P = 0
	goto O
M:
	O = aH
	goto N
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, k, a int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if uint32(d) < 20 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
		if e != 0 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
			if f != 0 {
				a = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
				if g != l5 {
					a = c
				} else {
					h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
					if h != l4 {
						a = c
					} else {
						i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
						if i != l3 {
							a = c
						} else {
							j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+11)))
							if j != l2 {
								a = c
							} else {
								k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
								a = base.B2i32(k == l1)
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn10995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, h, c, y, ad, ae, z, k, A, B, l, n, C, af, D int32
	var e, E, F, o, G, H, I, ag, p, J, K, ah, ai, L, N, aj int32
	var q, O, ak, i, al, r, s, P, d, Q, R, am, an, ao, ap, j int32
	var S, aq, T, U, t, V, W, ar, u, X, Y, as, Z, at, aa, au int32
	var f, v, av, aw, ax, ay, ab, w, x int32
	g = 0
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	c = h + 12
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y <= g {
		goto f
	}
	P = 0
g:
	if P == 0 {
		x = g
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		x = g
		goto c
	}
	if uint32(l0) < 128 {
		f = l0
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if Q != 0 {
		goto h
	}
	R = 65535
i:
	if uint32(l0) <= uint32(R) {
		goto j
	}
	if uint32(l0) <= 1114111 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = au - 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	switch av {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		ab = -1
	}
o:
	w = ab
d:
	x = w
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return x
f:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ad == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	if r <= 0 {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = r
e:
	P = base.B2i32(s <= 0)
	goto g
p:
	ae = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(ae)
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < z {
		goto q
	}
	k = 0
	m.StepsLeft = b - 1
	A = Fn8614(m, k, 8403854, 8407461, 4863, k, c)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[103])) = A
	if k < B {
		i = B
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	C = 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if af != 0 {
		goto r
	}
	D = n
s:
	e = l + D&65535
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E <= 11 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = E << 2
	H = o - G
	if 16 <= H {
		goto u
	}
v:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = p - o
	if 16 <= J {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = ai - p
	if 16 <= L {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, _consts[107])) = 4864
	*(*int32)(unsafe.Add(a, _consts[108])) = int32(uint32(q) >> 24)
	O = 255
	*(*int32)(unsafe.Add(a, _consts[109])) = int32(uint32(q)>>16) & O
	*(*int32)(unsafe.Add(a, _consts[110])) = int32(uint32(q)>>8) & O
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ak
b:
	*(*int32)(unsafe.Add(a, _consts[111])) = i
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	s = al
	goto e
q:
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	i = z
	goto b
r:
	D = n<<(uint(C)%32) | int32(uint32(n)>>(uint(C)%32))
	goto s
t:
	F = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	i = F
	goto b
u:
	I = -1
	m.StepsLeft = b - 1
	ag = Fn8561(m, I, I, G+e, H, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[104])) = ag
	goto v
w:
	K = -1
	m.StepsLeft = b - 1
	ah = Fn8561(m, K, K, e+o, J, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[105])) = ah
	goto x
y:
	N = -1
	m.StepsLeft = b - 1
	aj = Fn8561(m, N, N, p+e, L, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[106])) = aj
	goto z
h:
	R = 4095
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+int32(uint32(l0)>>5)&134217726))))
	f = an + l0&63
	goto a
k:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao <= l0 {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q != 0 {
		goto B
	}
	S = 2040
C:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l0)>>13)&524286+S))))
	T = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(l0)>>8)&62+aq<<1))))
	U = T & 65535
	t = int32(uint32(l0) >> 4)
	V = t & 31
	if 0 <= T {
		goto D
	}
	u = 1
	X = 2
	Y = j + U&32767<<(uint(u)%32) + t&24<<(uint(u)%32) + int32(uint32(V)>>(uint(X)%32))&6
	as = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	Z = t & 7 << (uint(u) % 32)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(Z+Y)+2)))
	aa = as<<(uint(Z+X)%32)&196608 | at
E:
	f = aa + l0&15
	goto a
A:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = ap - 2
	goto a
B:
	S = 128
	goto C
D:
	W = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j+V<<(uint(W)%32)+U<<(uint(W)%32)))))
	aa = ar
	goto E
n:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f+v))))
	ab = ay
	goto o
m:
	ax = *(*int32)(unsafe.Add(a, uint32(v+f<<2)))
	w = ax
	goto d
l:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(v+f<<1))))
	w = aw
	goto d
}
func Fn10996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, d, f, g, b, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto a
	}
b:
	return 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != c&-268435456 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = 17
		goto b
	}
	d = c & 268435455
	if d != 0 {
		goto c
	}
	b = l3
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return b + 4
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = g + d<<2
	goto d
}
func Fn10999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn11000(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, f, e, g int32
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 25543456
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 2 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(c)+8))
			f = 0
			if base.B2i32(d == f)|base.B2i32(d == 25542640) == f {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			e = *(*int32)(unsafe.Add(b, uint32(c)+4))
			g = 0
			if base.B2i32(e == g)|base.B2i32(e == 25542640) == g {
				m.StepsLeft = a - 1
				Fn1062(m, e)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			}
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn11005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, d, f, e int32
	m.StepsLeft = b - 1
	a = Fn1061(m, 48)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		d = 0
		*(*uint8)(unsafe.Add(c, uint32(a)+8)) = uint8(d)
		*(*uint8)(unsafe.Add(c, uint32(a)+16)) = uint8(d)
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = 25543456
		*(*int32)(unsafe.Add(c, uint32(a))) = l1
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		*(*int32)(unsafe.Add(c, uint32(a)+4)) = f
		e = 16
		m.StepsLeft = b - 1
		Fn8478(m, a+e, l0+e)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, h, i, e, j, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+4))
		m.StepsLeft = b - 1
		m.T0[g].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		i = *(*int32)(unsafe.Add(a, uint32(h)+4))
		m.StepsLeft = b - 1
		m.T0[i].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		m.StepsLeft = b - 1
		m.T0[k].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	} else {
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.StepsLeft = b
	return 1
}
func Fn11014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn11015(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn11016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, h, d, i, e int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 25837860
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f&4 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = g - 4
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = i - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, V, n, e, o, W, b, X, z, A, g, p, r, B, C, Y int32
	var D, E, Z, s, t, aa, F, ab, ac, G, H, u, ad, ae, af, ag int32
	var I, j, f, l, ah, c, ai, J, K, h, q, v, L, N, aj, O int32
	var P, ak, w, x, al, Q, am, an, R, S, y, ao, ap, aq, ar, T int32
	var k, U int32
	var as, at, au, av int64
	i = 0
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25542748
	e = l0 + l3
	o = n + 12
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if z < i {
		goto e
	}
	A = z >> 5
f:
	if A == 0 {
		j = i
		goto a
	}
	g = 0
	p = i
	r = i
	B = i
	C = i
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if g < 0 {
		j = p
		goto a
	}
	if g == 0 {
		goto h
	}
	switch r {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = d - 1
	Fn9733(m, b+32, b, e, o)
	a = m.M
	d = m.StepsLeft
	u = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if u < ad {
		j = u
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != l1 {
		g = ag
		p = u
		r = ae
		B = af
		C = I
		goto g
	}
	j = 1
a:
	m.G0 = b + 48
	if j == 0 {
		goto k
	}
	U = 1
l:
	m.G0 = n + 16
	m.StepsLeft = d
	return U
e:
	A = X
	goto f
h:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if D < 0 {
		goto m
	}
	E = D >> 5
n:
	if 0 < E {
		goto c
	}
	j = p
	goto a
m:
	E = Y
	goto n
i:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if G < 0 {
		goto o
	}
	H = G >> 5
p:
	if H <= g {
		j = p
		goto a
	}
	goto c
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if s < 0 {
		goto q
	}
	t = s >> 5
r:
	if base.B2i32(uint32(t) <= uint32(g))|base.B2i32(g != t-1) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s&2 != 0 {
		goto s
	}
	F = aa
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+F))))
	if ab != 39 {
		goto c
	}
	j = 0
	goto a
q:
	t = Z
	goto r
s:
	F = e + 6
	goto t
o:
	H = ac
	goto p
k:
	f = l0 + l2
	l = 0
	ah = m.G0
	c = ah - 48
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if J < l {
		goto u
	}
	K = J >> 5
v:
	if K == 0 {
		k = l
		goto b
	}
	h = 0
	q = l
	v = l
	L = l
	N = l
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if h < 0 {
		k = q
		goto b
	}
	if h == 0 {
		goto x
	}
	switch v {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	m.StepsLeft = d - 1
	Fn9733(m, c+32, c, f, o)
	a = m.M
	d = m.StepsLeft
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if y < ao {
		k = y
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T != l1 {
		h = ar
		q = y
		v = ap
		L = aq
		N = T
		goto w
	}
	k = 1
b:
	m.G0 = c + 48
	U = k
	goto l
u:
	K = ai
	goto v
x:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if O < 0 {
		goto A
	}
	P = O >> 5
B:
	if 0 < P {
		goto d
	}
	k = q
	goto b
A:
	P = aj
	goto B
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if R < 0 {
		goto C
	}
	S = R >> 5
D:
	if S <= h {
		k = q
		goto b
	}
	goto d
z:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto E
	}
	x = w >> 5
F:
	if base.B2i32(uint32(x) <= uint32(h))|base.B2i32(h != x-1) != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto G
	}
	Q = al
H:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+Q))))
	if am != 39 {
		goto d
	}
	k = 0
	goto b
E:
	x = ak
	goto F
G:
	Q = f + 6
	goto H
C:
	S = an
	goto D
}
func Fn11020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if e == 0 {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			if d == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn11021(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
		if e == 0 {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			if d == 25542640 {
			} else {
				m.StepsLeft = a - 1
				Fn1062(m, d)
				b = m.M
				a = m.StepsLeft
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, c)
			b = m.M
			a = m.StepsLeft
		}
	}
	if l0 != 25542640 {
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, e, h int32
	_ = g
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 25355336
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	m.StepsLeft = c - 1
	g = Fn10906(m, a+16, l3, l1)
	b = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if uint32(l2) <= uint32(d) {
		e = l2
	} else {
		e = d
	}
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+e))) = uint8(h)
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn11052(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c int32
	var b, e, d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int64)(unsafe.Add(a, uint32(c-8)))
	if b&-4294967296 != l1 {
		e = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)+16))))
		d = e
	} else {
		d = b
	}
	*(*int64)(unsafe.Add(a, uint32(c-16))) = d&4294967295 | l1
	return 1
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, c int64
	var d, e, f int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = b & -4294967296
	if l2 == c {
		return 1
	}
	if c == -498216206336 {
		d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b))))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		return base.B2i32(f == l1)
	}
	return 0
}
func Fn11057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c int64
	var e, f, b, d int32
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if c&-4294967296 == -498216206336 {
		e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(f)))
		d = base.B2i32(b == l3) | (base.B2i32(b == l2) | base.B2i32(b == l1))
	} else {
		d = 0
	}
	return d
}
func Fn11082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c int32
	var d, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b-8)))
	d = *(*int64)(unsafe.Add(a, uint32(f+l1)))
	c = base.I32_wrap_i64(d)
	if c < 0 {
		e = base.I64_reinterpret_f64(base.F64_convert_i32_u(c))
	} else {
		e = d&4294967295 | -541165879296
	}
	*(*int64)(unsafe.Add(a, uint32(b-16))) = e
	return 1
}
func Fn11097(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, d, k, l, e int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch h - 2 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l1
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = j - 8
	d = 1
	k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(d)))
	if k != d {
		goto a
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	e = c
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i
	goto b
}
func Fn11098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, c, d, k, l, e int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch h - 2 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = j - 8
	d = 1
	k = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(d)))
	if k != d {
		goto a
	}
	l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	e = c
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i
	goto b
}
func Fn11103(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e int32
	var f float64
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l0
	e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(c, uint32(l2)))))
	if e != -1 {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = a + 4
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = a + 12
		m.StepsLeft = b - 1
		Fn605(m, l2, a+8, l1)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*float64)(unsafe.Add(c, uint32(l0)))
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn11105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var d, a, e, f int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l3
	e = int32(atomic.LoadUint32((*uint32)(unsafe.Add(c, uint32(l2)))))
	if e != -1 {
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = a + 4
		*(*int32)(unsafe.Add(c, uint32(a)+8)) = a + 12
		m.StepsLeft = b - 1
		Fn605(m, l2, a+8, l1)
		c = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.G0 = a + 16
	m.StepsLeft = b
	return f
}
func Fn11121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, e, h int32
	_ = g
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 25355336
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	m.StepsLeft = c - 1
	g = Fn10906(m, a+16, l1, l2)
	b = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if uint32(l3) <= uint32(d) {
		e = l3
	} else {
		e = d
	}
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+e))) = uint8(h)
	m.G0 = a + 32
	m.StepsLeft = c
	return
}
func Fn11135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, n, c, h, f, i, o, p, j, k, l, q, d, r int32
	g = 0
	e = l1 - l4
	n = *(*int32)(unsafe.Add(a, uint32(e)+616))
	c = l3 - n
	h = c + 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(h) < uint32(f) {
		goto a
	}
	k = g
	l = g
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.StepsLeft = b
	return
c:
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	r = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if uint32(f) <= uint32(c) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+92))
	o = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	if uint32(o) <= uint32(l2) {
		goto d
	}
	j = 0
e:
	k = j
	l = 1
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(i+h<<2)))
	j = base.B2i32(uint32(l2) < uint32(p))
	goto e
}
func Fn11137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, g, i, e, f, j, k int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	d = 16
	g = c + d
	i = m.G0
	e = i - d
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = g
	m.StepsLeft = a - 1
	f = Fn5133(m, 8541757, g)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + d
	if f == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0-l2)))
		k = 1
		*(*uint8)(unsafe.Add(b, uint32(j)+73)) = uint8(k)
	} else {
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		m.StepsLeft = a - 1
		Fn11114(m, l0, 230, c, 1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return
}
func Fn11144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if uint32(d) < 3 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25400100
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		if e != 0 {
		} else {
			b = l0 + 4
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if c == b {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(f))) = c
				g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			}
		}
		return l0
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if uint32(d) < 3 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		if e != 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if c == l0+4 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(f))) = c
				g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
			}
		}
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, b, d, g, h, e, i int32
	f = m.G0
	b = f - 32
	m.G0 = b
	d = b + 4
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn348(m, d, g+8, l0)
	c = m.M
	a = m.StepsLeft
	h = int32(*(*uint8)(unsafe.Add(c, uint32(b)+29)))
	if h == 2 {
		e = d
	} else {
		e = l1 + b
	}
	i = *(*int32)(unsafe.Add(c, uint32(e)))
	m.G0 = b + 32
	m.StepsLeft = a
	return i
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, g, e, h, i, r, j, k, s, c, y, l, t, z, A int32
	var f, n, u, o, p, q, B, v, C, D int32
	var w int64
	x = m.G0
	d = x - 16
	m.G0 = d
	g = 4
	e = d + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = h << 1
	if uint32(r) <= uint32(g) {
		goto d
	}
	j = r
e:
	k = 1
	s = 4
	w = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(j)
	if base.B2i32(int64(uint64(w)>>32) == 0) == 0 {
		goto f
	}
	c = base.I32_wrap_i64(w)
	if uint32(-2147483648-l2) < uint32(c) {
		goto g
	}
	if h != 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn10868(m, l2, c)
	a = m.M
	b = m.StepsLeft
	f = A
b:
	if f != 0 {
		n = f
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	u = k
l:
	o = c
	p = 8
	q = u
c:
	*(*int32)(unsafe.Add(a, uint32(e+p))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B == 1 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	j = g
	goto e
f:
	o = 0
	p = s
	q = k
	goto c
g:
	o = 0
	p = s
	q = k
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	u = 0
	goto l
h:
	if uint32(l2) <= uint32(c) {
		goto n
	}
	m.StepsLeft = b - 1
	l = Fn10868(m, l2, c)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto k
	}
	t = h * l1
	if t != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	n = l
	goto a
n:
	m.StepsLeft = b - 1
	y = Fn1064(m, i, c)
	a = m.M
	b = m.StepsLeft
	f = y
	goto b
o:
	base.MemoryCopy(m, l, i, t)
	goto p
i:
	n = l2
	goto a
j:
	m.StepsLeft = b - 1
	z = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	f = z
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn193(m, v, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int64
	var d, e, f int32
	if l0 == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b))))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		if f != l2 {
			c = -532575944704
		} else {
			c = b&4294967295 | -498216206336
		}
		*(*int64)(unsafe.Add(a, uint32(l1))) = c
		return 1
	}
}
func Fn11201(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32) int32 {
	var b, e int64
	var a, c, f, g, h, i, d, j, k int32
	b = base.I64_reinterpret_f64(l0)
	a = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if base.B2i32(uint32(a) < 1023)|base.B2i32(uint32(l3) < uint32(a)) != 0 {
		k = 0
	} else {
		c = (a - 1023) & 65535
		f = 52
		if 1076 <= uint32(a) {
			e = b << (uint(base.I64_extend_i32_u(c-f)) % 64)
		} else {
			e = int64(uint64(b) >> (uint(base.I64_extend_i32_u(f-c)) % 64))
		}
		g = base.I32_wrap_i64(e)
		h = 1
		i = h << (uint(c) % 32)
		if uint32(a) < uint32(l2) {
			d = int32(int64(g&(i-h)) + int64(i))
		} else {
			d = g
		}
		if b < 0 {
			j = 0 - d
		} else {
			j = d
		}
		k = j
	}
	return k & l1
}
