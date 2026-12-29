//go:build !arm64 && !amd64

package p123

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p122"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, d, n, e, o, p, q, h, i, f, g, r, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	l = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = 10
c:
	if uint32(l2) <= uint32(d) {
		goto d
	}
	if uint32(l2) < 2147483639 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
b:
	d = k&2147483647 - 1
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < 0 {
		goto f
	}
	e = l0
g:
	if l2 != 0 {
		goto h
	}
i:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	if o < 0 {
		goto j
	}
	p = l2 & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(p)
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(q)
	goto a
f:
	e = n
	goto g
h:
	base.MemoryCopy(m, e, l1, l2)
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto k
e:
	h = d << 1
	if uint32(h) < uint32(l2) {
		goto l
	}
	i = h
m:
	if 1073741811 < uint32(d) {
		goto n
	}
	f = i&2147483640 + 8
o:
	m.StepsLeft = b - 1
	g = Fn909(m, f)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto p
	}
q:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+g))) = uint8(j)
	if c < j {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f | -2147483648
	goto a
l:
	i = l2
	goto m
n:
	f = 2147483640
	goto o
p:
	base.MemoryCopy(m, g, l1, l2)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	var d, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = e
	return
}
func Fn181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, h, i, j, c, n, e, o, d, p, k, q, r, s, f int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 4 {
		goto b
	}
	e = 1
c:
	if 1073741823 < uint32(e) {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, e<<2)
	a = m.M
	b = m.StepsLeft
	d = o
e:
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < uint32(c) {
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn1064(m, r, c<<2)
	a = m.M
	b = m.StepsLeft
	f = s
j:
	if f != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return base.B2i32(f != 0)
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto m
	}
	c = 1
a:
	if c == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 4 {
		goto h
	}
	e = c
	goto c
m:
	if 268435455 < uint32(g) {
		c = 0
		goto a
	}
	h = 1
	i = g << (uint(h) % 32)
	j = i << 2
	c = base.B2i32(3 < uint32(h<<(uint(0-base.I32_clz(j-h))%32)-j)) | i
	goto a
n:
	m.StepsLeft = b
	return 0
d:
	d = 0
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = p << 2
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto g
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, d, q, k)
	goto p
i:
	f = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto l
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, h, e, f, y, p, g, q, r, i, j, d, z, A, k int32
	var s, t, u, l, n, o, B, v, C, D int32
	var w int64
	x = m.G0
	c = x - 16
	m.G0 = c
	h = l1 + l2
	if uint32(h) < uint32(l2) {
		goto c
	}
	e = 4
	f = c + e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 0
	g = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = q << (uint(g) % 32)
	if uint32(r) < uint32(h) {
		goto d
	}
	i = r
e:
	if uint32(i) <= 4 {
		goto f
	}
	j = i
g:
	w = base.I64_extend_i32_u(l3) * base.I64_extend_i32_u(j)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != 0 {
		l = p
		n = g
		o = e
		goto a
	}
	d = base.I32_wrap_i64(w)
	if d < 0 {
		l = p
		n = g
		o = e
		goto a
	}
	if q != 0 {
		goto h
	}
	if d == 0 {
		t = g
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	k = A
i:
	if k != 0 {
		t = k
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	u = s
j:
	l = d
	n = u
	o = 8
a:
	*(*int32)(unsafe.Add(a, uint32(f+o))) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B == 1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = h
	goto e
f:
	j = e
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	u = 0
	goto j
h:
	m.StepsLeft = b - 1
	z = Fn1064(m, y, d)
	a = m.M
	b = m.StepsLeft
	k = z
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn193(m, v, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, h, e, f, i, g, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 25338978, 4)
	a = m.M
	b = m.StepsLeft
	d = z
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	k = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 25338982, 4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519896, 2)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	t = Fn285(m, h, s, c, 21519904)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn286(m, c, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		d = e
		goto a
	}
d:
	m.StepsLeft = b - 1
	v = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519900, 1)
	a = m.M
	b = m.StepsLeft
	d = v
	goto a
c:
	m.StepsLeft = b - 1
	n = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519895, 1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	p = Fn285(m, h, o, f, i)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto d
	}
	d = e
	goto a
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, f, h, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, i, j, A, d int32
	var B int64
	k = m.G0
	c = k - 32
	m.G0 = c
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	l = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		d = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if n&128 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519896, 2)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		d = e
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	m.StepsLeft = b - 1
	v = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = e
		goto a
	}
	i = g
	j = f
c:
	m.StepsLeft = b - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, j, 21519900, 1)
	a = m.M
	b = m.StepsLeft
	d = A
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	o = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 21519895, 1)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	p = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
	j = q
	goto c
}
func Fn328(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, n, b, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, o, p, e, q, g, r, s, t, u, h, v, f, w int32
	var V, W, X, Y, i, j, x, y, z, k, A, Z, B, C, D, l int32
	d = l1 & 2147483632
	if d == 0 {
		goto a
	}
	n = d
	b = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= base.I32_extend8_s(E|(F|(G|(H|(I|(J|(K|(L|(N|(O|(P|(Q|(R|(S|(T|U))))))))))))))) {
		goto d
	}
	m.StepsLeft = c
	return 0
a:
	e = l1 & 15
	if e == 0 {
		goto e
	}
	q = l0 + d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e == 1 {
		l = g
		goto b
	}
	r = e - 1
	s = 3
	t = r & s
	u = 0
	if uint32(s) <= uint32(e-2) {
		goto f
	}
	x = u
	y = g
g:
	z = t
	k = x + d + l0 + 1
	A = y
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	B = Z | A
	C = 1
	D = z - C
	if D != 0 {
		z = D
		k = k + C
		A = B
		goto h
	}
	l = B
b:
	m.StepsLeft = c
	return base.B2i32(0 <= base.I32_extend8_s(l))
d:
	o = 16
	p = n - o
	if p != 0 {
		n = p
		b = b + o
		goto c
	}
	goto a
e:
	m.StepsLeft = c
	return 1
f:
	h = u
	v = g
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = h + q
	w = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	i = V | (W | (X | (Y | v)))
	j = h + w
	if r&-4 != j {
		h = j
		v = i
		goto i
	}
	if t == 0 {
		l = i
		goto b
	}
	x = j
	y = i
	goto g
}
func Fn511(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, c, D, e, E, F, G, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if 0 < g {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if i != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if k != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			m.StepsLeft = b - 1
			Fn1062(m, l)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if n != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			m.StepsLeft = b - 1
			Fn1062(m, o)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		if p != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		if r != 0 {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		if t != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		if v != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		x = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		if x != 0 {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		z = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		if z != 0 {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		B = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		if B != 0 {
			C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if d == 25338986 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 25338986
			c = d - 8
			D = *(*int32)(unsafe.Add(a, uint32(c)))
			e = D - 1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if E != 0 {
					F = *(*int32)(unsafe.Add(a, uint32(c)+8))
					m.StepsLeft = b - 1
					Fn1062(m, F)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if c == -1 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(c)+4))
					f = G - 1
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
					if f != 0 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, c)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, d, r, f, j, k, g, c, l, h, i, n, o, p int32
	_ = r
	e = l1 + l2
	if uint32(e) < 2147483639 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		d = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
		r = base.B2i32(d < 0)
		if d < 0 {
			f = q&2147483647 - 1
		} else {
			f = 10
		}
		j = f << 1
		if uint32(j) < uint32(e) {
			k = e
		} else {
			k = j
		}
		if 1073741811 < uint32(f) {
			g = 2147483640
		} else {
			g = k&2147483640 + 8
		}
		m.StepsLeft = a - 1
		c = Fn909(m, g)
		b = m.M
		a = m.StepsLeft
		l = *(*int32)(unsafe.Add(b, uint32(l0)))
		if d < 0 {
			h = l
		} else {
			h = l0
		}
		if l4 != 0 {
			base.MemoryCopy(m, c, h, l4)
		} else {
		}
		if l5 != 0 {
			base.MemoryCopy(m, c+l4, l6, l5)
		} else {
		}
		i = l3 - l4
		n = 0
		if base.B2i32(i == n)|base.B2i32(l3 == l4) == n {
			base.MemoryCopy(m, c+l4+l5, h+l4, i)
		} else {
		}
		o = l4 + l5 + i
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(c+o))) = uint8(p)
		if d < p {
			m.StepsLeft = a - 1
			Fn1062(m, l)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(b, uint32(l0))) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g | -2147483648
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn155(m, 8493326)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, i, c, r, f, j, k, d, g, l, h, n, o, p int32
	_ = r
	e = l1 + l2
	if uint32(e) < 1073741815 {
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		i = 1
		c = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
		r = base.B2i32(c < 0)
		if c < 0 {
			f = q&2147483647 - i
		} else {
			f = i
		}
		j = f << 1
		if uint32(j) < uint32(e) {
			k = e
		} else {
			k = j
		}
		if 536870899 < uint32(f) {
			d = 1073741816
		} else {
			d = k&2147483646 + 2
		}
		if 1073741824 <= uint32(d) {
			m.StepsLeft = a - 1
			Fn624(m, 8518470, 0)
			b = m.M
			a = m.StepsLeft
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = a - 1
			g = Fn909(m, d<<2)
			b = m.M
			a = m.StepsLeft
			l = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c < 0 {
				h = l
			} else {
				h = l0
			}
			if l4 == 0 {
			} else {
				n = l4 << 2
				if n == 0 {
				} else {
					base.MemoryCopy(m, g, h, n)
				}
			}
			if l3 == l4 {
			} else {
				o = (l3 - l4) << 2
				if o == 0 {
				} else {
					p = l4 << 2
					base.MemoryCopy(m, p+g, p+h, o)
				}
			}
			if c < 0 {
				m.StepsLeft = a - 1
				Fn1062(m, l)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+4)) = -1
			*(*int32)(unsafe.Add(b, uint32(l0))) = g
			*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d | -2147483648
			m.StepsLeft = a
			return
		}
	} else {
		m.StepsLeft = a - 1
		Fn155(m, 8493326)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, A, B, n, h, C, D, E, o, F, c, p, G, H, q int32
	var I, r, i, J, K, f, L, N, O, j, P, s, Q, d, t, R int32
	var S, u, T, v, k, U, V, w, W, x, X, Y, Z, aa, ab, g int32
	var ac, ad, y, ae, af, l int32
	_, _, _ = A, E, P
	z = m.G0
	e = z - 16
	m.G0 = e
	m.StepsLeft = b - 1
	A = Fn656(m, e+4, l0)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if B != 1 {
		goto a
	}
	n = 12
	h = e + n
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C-n)))
	m.StepsLeft = b - 1
	E = Fn805(m, h, l0+D+28)
	a = m.M
	b = m.StepsLeft
	o = 25946608
	F = m.G0
	c = F - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if G != -1 {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	q = H - 1
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(q) < uint32((I-r)>>2) {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn657(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
g:
	m.StepsLeft = b - 1
	Fn806(m, h)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J-12)))
	f = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if N == 1 {
		goto h
	}
	j = e + 12
	m.StepsLeft = b - 1
	P = Fn805(m, j, f+28)
	a = m.M
	b = m.StepsLeft
	s = 25946928
	Q = m.G0
	d = Q - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if R != -1 {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	u = S - 1
	T = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(u) < uint32((T-v)>>2) {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, o, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	m.G0 = c + 16
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(r+q<<2)))
	if i != 0 {
		goto m
	}
	goto f
b:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, L, f, base.I32_extend8_s(x), l1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-12)))
	g = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+24))
	y = ac | 5 | base.B2i32(ad == 0)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ae&y != 0 {
		goto n
	}
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(f)+76))
	x = O
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	m.StepsLeft = b - 1
	w = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = w
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(W)
	x = w
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	Fn605(m, s, d+8, 186)
	a = m.M
	b = m.StepsLeft
	goto j
p:
	m.G0 = d + 16
	goto o
k:
	k = *(*int32)(unsafe.Add(a, uint32(v+u<<2)))
	if k != 0 {
		goto p
	}
	goto l
n:
	af = m.G0
	l = af - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = 8464649
	m.StepsLeft = b - 1
	Fn624(m, 8627506, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, e, l, n, o, f, p, g, h, q, r, d, s, i int32
	var t, u, v int32
	_ = k
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	k = Fn805(m, c+12, l3+28)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if n != -1 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	f = o - 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((p-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn697(m, c+16, l2, d, d+168, h, l4, 0)
	a = m.M
	b = m.StepsLeft
	i = s - d
	if i <= 167 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+24, 186)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = base.I32_div_s(i, int32(12))
	u = base.I32_rem_s(t, int32(7))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = u
	goto e
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, n, o, p, f, q, g, h, r, s, d, t, i int32
	var j, u, v, w int32
	_ = l
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	l = Fn805(m, c+12, l3+28)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if o != -1 {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	f = p - 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((q-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	d = m.T0[s].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn697(m, c+16, l2, d, d+288, h, l4, 0)
	a = m.M
	b = m.StepsLeft
	i = t - d
	if i <= 287 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+24, 186)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 12
	u = base.I32_div_s(i, j)
	v = base.I32_rem_s(u, j)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = v
	goto e
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, e, o, p, q, f, r, g, h, i, d, s, j, k int32
	var t int32
	_ = n
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	m.StepsLeft = c - 1
	n = Fn805(m, b+12, l3+28)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 25946928
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if p != -1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	f = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((r-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn806(m, b+12)
	a = m.M
	c = m.StepsLeft
	i = 4
	m.StepsLeft = c - 1
	d = Fn765(m, b+16, l2, l4, h, i)
	a = m.M
	c = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if s&i == 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 28
	m.StepsLeft = c - 1
	Fn605(m, 25946928, b+24, 186)
	a = m.M
	c = m.StepsLeft
	goto c
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(d) < 100 {
		goto f
	}
	j = d
g:
	if d < 69 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = k - 1900
	goto e
f:
	j = d + 1900
	goto g
h:
	k = d + 2000
	goto i
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, e, l, n, o, f, p, g, h, q, r, d, s, i int32
	var t, u, v int32
	_ = k
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	k = Fn805(m, c+12, l3+28)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if n != -1 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	f = o - 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((p-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn715(m, c+16, l2, d, d+168, h, l4, 0)
	a = m.M
	b = m.StepsLeft
	i = s - d
	if i <= 167 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+24, 186)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = base.I32_div_s(i, int32(12))
	u = base.I32_rem_s(t, int32(7))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = u
	goto e
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, e, n, o, p, f, q, g, h, r, s, d, t, i int32
	var j, u, v, w int32
	_ = l
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	l = Fn805(m, c+12, l3+28)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if o != -1 {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	f = p - 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((q-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	d = m.T0[s].(func(*base.Module, int32) int32)(m, l0+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn715(m, c+16, l2, d, d+288, h, l4, 0)
	a = m.M
	b = m.StepsLeft
	i = t - d
	if i <= 287 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+24, 186)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 12
	u = base.I32_div_s(i, j)
	v = base.I32_rem_s(u, j)
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = v
	goto e
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, e, o, p, q, f, r, g, h, i, d, s, j, k int32
	var t int32
	_ = n
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	m.StepsLeft = c - 1
	n = Fn805(m, b+12, l3+28)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 25946920
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[4]))))
	if p != -1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	f = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32((r-g)>>2) <= uint32(f) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if h == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn806(m, b+12)
	a = m.M
	c = m.StepsLeft
	i = 4
	m.StepsLeft = c - 1
	d = Fn773(m, b+16, l2, l4, h, i)
	a = m.M
	c = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if s&i == 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 28
	m.StepsLeft = c - 1
	Fn605(m, 25946920, b+24, 186)
	a = m.M
	c = m.StepsLeft
	goto c
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(d) < 100 {
		goto f
	}
	j = d
g:
	if d < 69 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = k - 1900
	goto e
f:
	j = d + 1900
	goto g
h:
	k = d + 2000
	goto i
}
func Fn869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, h, I, e, J, K, i, u, L, N, j, k, O, P, v int32
	var Q, R, l, S, f, T, U, n, w, V, W, o, p, X, Y, x int32
	var y, z, A, B, g, Z, aa, C, q, D, ab, E, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, r, F, am, an, ao, ap, s, t, aq int32
	var ar, as, d, at, au, av, aw, ax, ay, az int32
	_, _, _ = N, W, Z
	G = base.AtomicLoad32_8u(m, int32(25947036), int32(0))
	if G&1 != 0 {
		goto a
	}
	H = 25947036
	h = 0
	I = m.G0
	e = I - 32
	m.G0 = e
	J = base.AtomicLoad32_8u(m, H, h)
	if J == h {
		goto d
	}
	v = h
e:
	m.G0 = e + 32
	if v == 0 {
		goto a
	}
	Q = base.AtomicLoad32_8u(m, int32(25948136), int32(0))
	if Q&1 != 0 {
		goto b
	}
	R = 25948136
	l = 0
	S = m.G0
	f = S - 32
	m.G0 = f
	T = base.AtomicLoad32_8u(m, R, l)
	if T == l {
		goto f
	}
	x = l
g:
	m.G0 = f + 32
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if y == 0 {
		goto h
	}
	A = y
i:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if B == 32 {
		goto j
	}
	C = A
	q = B
k:
	*(*int32)(unsafe.Add(a, _consts[9])) = q + 1
	D = C + q<<2
	*(*int32)(unsafe.Add(a, uint32(D+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 193
l:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	ab = 25948136
	E = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	ad = 1
	base.AtomicStore32_8(m, ab, E, ad)
	m.StepsLeft = b - 1
	ae = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ae == E {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, c+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b
	return az
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	K = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto o
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if i&2 != 0 {
		goto p
	}
	k = i
q:
	if k != 1 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	P = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto n
	}
	v = base.B2i32(k != 1)
	goto e
p:
	u = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = u | 4
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(L)
	m.StepsLeft = b - 1
	N = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if j&2 != 0 {
		u = j
		goto t
	}
	k = j
	goto q
r:
	O = 2
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(O)
	goto s
b:
	aj = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	if aj < 0 {
		goto u
	}
	al = 2
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(al)
	r = 25948112
v:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(F)
	am = 19777
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(am)
	an = int32(*(*int8)(unsafe.Add(a, _consts[11])))
	if an < F {
		goto w
	}
	ap = 2
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(ap)
	s = 25948124
x:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(t)
	aq = 19792
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aq)
	*(*int32)(unsafe.Add(a, _consts[6])) = 25948112
	ar = 25947036
	as = m.G0
	d = as - 48
	m.G0 = d
	at = 1
	base.AtomicStore32_8(m, ar, t, at)
	m.StepsLeft = b - 1
	au = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if au == t {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	U = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto A
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if n&2 != 0 {
		goto B
	}
	p = n
C:
	if p != 1 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Y = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto z
	}
	x = base.B2i32(p != 1)
	goto g
B:
	w = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = w | 4
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(V)
	m.StepsLeft = b - 1
	W = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if o&2 != 0 {
		w = o
		goto F
	}
	p = o
	goto C
D:
	X = 2
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(X)
	goto E
h:
	z = 25948596
	*(*int32)(unsafe.Add(a, _consts[8])) = z
	A = z
	goto i
j:
	m.StepsLeft = b - 1
	g = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto l
	}
	Z = 25948588
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	C = g
	q = 0
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, c+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(ag)
	m.StepsLeft = b - 1
	ah = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto H
	}
	if af&4 != 0 {
		goto I
	}
J:
	m.G0 = c + 48
	goto b
I:
	m.StepsLeft = b - 1
	ai = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto G
	}
	goto J
u:
	*(*int32)(unsafe.Add(a, _consts[13])) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	r = ak
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[15])) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	s = ao
	goto x
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aw = 1
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(aw)
	m.StepsLeft = b - 1
	ax = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto L
	}
	if av&4 != 0 {
		goto M
	}
c:
	m.G0 = d + 48
	goto a
M:
	m.StepsLeft = b - 1
	ay = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto K
	}
	goto c
	goto c
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, i, e, j, f, q, r, k, s, g, t, l, h int32
	var u, v int32
	var d int64
	_, _ = u, v
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == p {
		goto b
	}
	i = 0
	m.StepsLeft = c - 1
	e = Fn899(m, l1, 25349608, 25349656, i)
	a = m.M
	c = m.StepsLeft
	if e == i {
		g = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32, int32, int32, int32))(m, e, b+20, j, f)
	a = m.M
	c = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k == f {
		goto d
	}
e:
	g = base.B2i32(k == 1)
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8572880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 487
	*(*int32)(unsafe.Add(a, uint32(b))) = 8466148
	t = m.G0
	l = t - 16
	m.G0 = l
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	u = Fn985(m, 8628985, 11, 1, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	m.StepsLeft = c - 1
	v = Fn1052(m, h, 8452391, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = 1
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto e
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var f, t, E, F, G, c, u, g, v, w, h, i, j, d, x, k int32
	var l, H, I, y, z, n, A, B, o, p, q, e, C, r, s, J int32
	var K, L, D, N, O, P int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto h
	}
	if l0 == f {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(g == 0)|base.B2i32(g != v) != 0 {
		k = g
		l = v
		goto d
	}
	w = 1
	h = c + w
	i = u + w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto d
	}
	x = 1
	if d == j {
		h = h + x
		i = i + x
		goto i
	}
	k = d
	l = j
d:
	if k-l != 0 {
		goto j
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if I != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != l2 {
		goto k
	}
e:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	m.StepsLeft = b
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(n == 0)|base.B2i32(n != A) != 0 {
		r = n
		s = A
		goto f
	}
	B = 1
	o = c + B
	p = z + B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto f
	}
	C = 1
	if e == q {
		o = o + C
		p = p + C
		goto l
	}
	r = e
	s = q
f:
	if r-s != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == E {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if t == G {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = L + D
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N != D {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O != 2 {
		goto g
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(P)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != K {
		goto m
	}
	goto e
	goto e
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, k, l, e, n, o, f, g, h, c, p, i, j, x int32
	var y, z, q, r, A, s, t, B, C, D, u, E, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto f
	}
	if l0 == d {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(e == 0)|base.B2i32(e != n) != 0 {
		i = e
		j = n
		goto c
	}
	o = 1
	f = k + o
	g = l + o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto c
	}
	p = 1
	if c == h {
		f = f + p
		g = g + p
		goto g
	}
	i = c
	j = h
c:
	if i-j != 0 {
		goto d
	}
b:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != y {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(z)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto h
	}
	if q == l2 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = C + 1
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(D)
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, u, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == w {
		goto b
	}
	goto d
h:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != r {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A == 1 {
		goto e
	}
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 2 {
		goto j
	}
	t = s
k:
	if t != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if B == 1 {
		goto e
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	t = l4
	goto k
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, k, e, l, n, g, o, p, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(p+40))) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	n = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, l&4095)
	a = m.M
	c = m.StepsLeft
	g = n & 65535
	if g == 0 {
		goto f
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o+40))) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn919(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k+40))) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var t, k, l, c, f, n, o, d, g, i, p, u, q, r, s, j int32
	var h, v, w, x, b int32
	if l0 == 14 {
		goto d
	}
	l = 65535
	c = l0 & l
	f = l0 >> 16
	if base.B2i32(c != l)|base.B2i32(5 < f) == 0 {
		goto e
	}
	d = 8637602
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = d
	case 3:
		goto h
	case 4:
		goto i
	}
a:
	m.StepsLeft = a
	return b
d:
	t = *(*int32)(unsafe.Add(e, uint32(l1)))
	if t != 0 {
		goto j
	}
	k = 8558739
k:
	m.StepsLeft = a
	return k
j:
	k = 8574429
	goto k
e:
	n = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	if n != 0 {
		goto l
	}
	o = 8572277
m:
	m.StepsLeft = a
	return o
l:
	o = n + 8
	goto m
c:
	v = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if v == 0 {
		b = h
		goto a
	}
	w = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	m.StepsLeft = a - 1
	x = Fn948(m, h, w)
	e = m.M
	a = m.StepsLeft
	b = x
	goto a
b:
	if c != 0 {
		goto n
	}
	j = g
o:
	if f == 1 {
		b = j
		goto a
	}
	h = j
	goto c
i:
	if 3 < uint32(c) {
		b = d
		goto a
	}
	g = 25352544
	goto b
h:
	if c == 0 {
		h = d
		goto c
	}
	b = d
	goto a
g:
	if 49 < uint32(c) {
		b = d
		goto a
	}
	g = 25352224
	goto b
f:
	if 1 < uint32(c) {
		b = d
		goto a
	}
	g = 25352214
	goto b
n:
	i = g
	p = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn1018(m, i)
	e = m.M
	a = m.StepsLeft
	q = 1
	r = u + i + q
	s = p - q
	if s != 0 {
		i = r
		p = s
		goto p
	}
	j = r
	goto o
}
func Fn976(m *base.Module, l0 int32, l1 int32) {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, w, x, l, y, g, z, A, B, C, h, D, d, n, E int32
	var o, p, q, c, r, F, s, G, t, u, H, i, I, J, j, k int32
	var K, L, N int32
	_, _, _ = A, J, N
	e = l0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if 0 <= f {
		goto e
	}
f:
	l = e & 255
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if l == y {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	m.StepsLeft = b
	return
c:
	B = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l1)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if B != 0 {
		goto g
	}
h:
	u = e & 255
	H = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if u == H {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == I {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e)
i:
	j = l1 + 68
j:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	K = 0
	L = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(k), base.Ui32(K)))
	if k != L {
		goto j
	}
	if k&1073741824 != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	if f == 0 {
		goto c
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w+52)+20))
	if x != f&1073741823 {
		goto c
	}
	goto f
b:
	m.StepsLeft = b - 1
	A = Fn975(m, l1, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	C = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(C+52)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h == D&-1073741825 {
		goto a
	}
	d = l1 + 68
	n = 0
	E = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(n), base.Ui32(h)))
	if E == n {
		goto a
	}
	o = 0
	p = h | 1073741824
	q = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(o), base.Ui32(p)))
	if q == o {
		goto a
	}
	c = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c&1073741824 == 0 {
		goto n
	}
	s = c
o:
	m.StepsLeft = b - 1
	Fn1032(m, d, 0, s)
	a = m.M
	b = m.StepsLeft
p:
	G = 0
	t = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(G), base.Ui32(p)))
	if t != 0 {
		c = t
		goto m
	}
a:
	goto h
n:
	r = c | 1073741824
	F = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(c), base.Ui32(r)))
	if c != F {
		goto p
	}
	s = r
	goto o
d:
	m.StepsLeft = b - 1
	J = Fn975(m, l1, u)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	N = base.AtomicNotify(m, j, int32(0), int32(1))
	goto l
}
func Fn979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, t, u, v, n, o, w, x, y, z, p int32
	var A, B, C, h, D, E, F, i, G, j, H, k, I, d, J, e int32
	var K, l int32
	c = l0
	q = m.G0
	f = q - 16
	m.G0 = f
	r = m.G1
	g = r + 52
	s = *(*int32)(unsafe.Add(a, uint32(g)+92))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if t <= 0 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = B
	if uint32(c) <= 127 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i+4) < uint32(F) {
		goto g
	}
	k = f + 12
	if k == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	I = Fn963(m, k, c)
	a = m.M
	b = m.StepsLeft
	d = I
i:
	if d < 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn984(m, k, d, l1)
	a = m.M
	b = m.StepsLeft
	if uint32(J) < uint32(d) {
		goto a
	}
	e = c
b:
	if e != -1 {
		l = e
		goto c
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K | 32
	l = -1
c:
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = s
	m.G0 = f + 16
	m.StepsLeft = b
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if u < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	v = Fn1027(m, l1)
	a = m.M
	b = m.StepsLeft
	n = v
k:
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if w == o {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if A == 0 {
		goto n
	}
o:
	if base.B2i32(n == o) == 0 {
		goto p
	}
q:
	goto e
j:
	n = 0
	goto k
l:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x+52)+92))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto r
	}
	p = 25352632
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = p
	goto m
r:
	p = 25352656
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 1
	goto o
p:
	m.StepsLeft = b - 1
	Fn1028(m, l1)
	a = m.M
	b = m.StepsLeft
	goto q
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if c == C {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != D {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + 1
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
		l = c
		goto c
	}
t:
	m.StepsLeft = b - 1
	E = Fn975(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = E
	goto b
g:
	if i == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	G = Fn963(m, i, c)
	a = m.M
	b = m.StepsLeft
	j = G
v:
	if j < 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + j
	e = c
	goto b
u:
	j = 0
	goto v
h:
	d = 0
	goto i
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var d uint32
	a := m.StepsLeft
	b := m.M
	var l, c, i, n, o, e, p, q, r, f, s, j, g, t, k, u int32
	var v, w, h, x int32
	_, _, _ = p, s, v
	l = m.G0
	c = l - 16
	m.G0 = c
	i = -100
d:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != l2 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	p = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c)+12)), base.Ui32(e), base.Ui32(e)))
	if l1 != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r != l2 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	s = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(c)+12)), base.Ui32(f), base.Ui32(f)))
	j = i + 2
	if j != 0 {
		i = j
		goto d
	}
	if l1 != 0 {
		goto a
	}
	k = 1
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l2 == u {
		goto c
	}
j:
	if k != 0 {
		goto b
	}
k:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(l1))), base.Ui32(h), base.Ui32(h-1)))
	if h != x {
		goto k
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(l1))), base.Ui32(g), base.Ui32(g+1)))
	if g != t {
		goto a
	}
	k = 0
	goto i
e:
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q != 0 {
		goto a
	}
	goto h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0&3 == 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	if w == l2 {
		goto c
	}
	goto j
l:
	v = base.AtomicWait32(m, l0, int32(0), l2, int64(-1))
	goto m
}
func Fn1046(m *base.Module, l0 int32) int32 {
	var v uint32
	b := m.StepsLeft
	a := m.M
	var f, c, o, w, p, q, d, x, r, s, t, u, g, h, i, j int32
	var k, y, l, e, z, n int32
	_ = z
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = c & 128
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = c & 15
	if p == f {
		h = f
		i = f
		goto a
	}
	q = m.G1
	d = q + 52
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != r&1073741823 {
		n = 63
		goto b
	}
	if c&3 != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s - 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return n
a:
	j = l0 + 4
d:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(k), base.Ui32(h)))
	if k != y {
		goto d
	}
	l = 0
	if base.B2i32(p == l)|base.B2i32(o == l) == l {
		goto e
	}
f:
	e = 0
	if base.B2i32(w == e)&base.B2i32(e <= k) != 0 {
		n = e
		goto b
	}
	z = base.AtomicNotify(m, j, int32(0), int32(1))
	n = e
	goto b
c:
	if o != 0 {
		goto g
	}
h:
	t = r << 1 & (c << 29) >> 31 & 2147483647
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	if g == q+124 {
		h = t
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g-4))) = u
	h = t
	i = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 + 16
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 0
	goto f
}
func Fn1095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, f, e, k, g, u, l, h, n, o, i, p, q, d int32
	var v, r, w, x, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1240))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1244))
	if j == t {
		goto c
	}
	r = j
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
	*(*int32)(unsafe.Add(a, uint32(w+r<<2))) = 6
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1240))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1240)) = x + s
	m.StepsLeft = b
	return s
c:
	c = l0 + 1236
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != l0+1248 {
		goto e
	}
	k = 0
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g == k {
		d = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = u << 2
	if l != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = 1
a:
	if d == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1240))
	r = v
	goto d
b:
	p = 0
	m.StepsLeft = b - 1
	q = Fn1064(m, f, i<<2)
	a = m.M
	b = m.StepsLeft
	if q == p {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	d = 1
	goto a
i:
	h = 1
	n = 3
	o = e << (uint(n) % 32)
	i = e<<(uint(h)%32) | base.B2i32(uint32(n) < uint32(h<<(uint(0-base.I32_clz(o-h))%32)-o))
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		i = 1
		goto b
	}
	if uint32(e) <= 268435455 {
		goto i
	}
	d = 0
	goto a
f:
	base.MemoryCopy(m, g, f, l)
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn1159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, n, o, p, f, q, g, r, s, t, u, v, w, h int32
	var i, j, k, d, x, y, z, A, B int32
	e = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(u-c) <= 4 {
		goto b
	}
	h = c
c:
	i = h + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(c) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(c+5) {
		goto e
	}
	f = c
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + 5
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	o = Fn1105(m, e, 5)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = p
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn1106(m, e, 5)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = w
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto g
	}
	k = 2
h:
	d = c<<1 + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(B)
	m.StepsLeft = b
	return 1
g:
	k = j
	goto h
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, l, b, n, f, g, h, i, o, p, q, r, j, e, s, t int32
	var k int32
	var u int64
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != -506806140923 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(l2+l1<<3)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != o {
		goto d
	}
a:
	m.StepsLeft = c - 1
	j = Fn11045(m, l0, h, 8637704, 25358576)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	e = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	k = e
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485952
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	k = d
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	m.StepsLeft = c - 1
	p = Fn6852(m, l0, b+28, 86, h)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if p == 0 {
		e = d
		goto b
	}
	goto a
	goto a
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, g, P, Q, R, v, S, T, U, j, V, W, X, Y, Z int32
	var w, aa, ab, ac, ad, e, ae, af, x, ag, y, z, ah, l, A, B int32
	var ai, n, aj, ak, al, am, an, ao, d, ap, C, D, aq, ar, E, o int32
	var F, as, G, at, au, av, aw, f, H, I, p, q, ax, ay, az int32
	var r, J, s, aA, K, k, t, L, u int64
	var aB, h, N, i float64
	_, _, _ = T, W, ax
	O = m.G0
	c = O - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 16
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(r == -506806140923))
	J = r & -4294967296
	if J != -493921239040 {
		goto l
	}
m:
	ad = m.G0
	e = ad - 32
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int64)(unsafe.Add(a, uint32(ae-8)))
	if s&-4294967296 != -493921239040 {
		goto n
	}
	K = s
o:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e + 20
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(K)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	x = 10
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag == 0 {
		l = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int64)(unsafe.Add(a, uint32(y)))
	t = k & -4294967296
	if t == -523986010112 {
		l = x
		goto b
	}
	if t == -541165879296 {
		i = base.F64_convert_i32_s(base.I32_wrap_i64(k))
		goto c
	}
	if uint64(k) < 18446743528248705024 {
		goto p
	}
	if t != -489626271744 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	if z&2048 == 0 {
		goto e
	}
	i = base.F64_convert_i32_u(int32(uint32(z) >> 16))
c:
	if base.F64_lt(i, float64(2)) != 0 {
		goto f
	}
	if base.F64_gt(i, float64(36)) == 0 {
		goto q
	}
f:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 112, 0)
	a = m.M
	b = m.StepsLeft
r:
	n = 0
g:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	m.G0 = e + 32
	p = n
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto s
	}
t:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
j:
	P = 8506434
	Q = 8493908
	R = c + 12
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(S) <= uint32(v) {
		goto u
	}
v:
	T = 4
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	j = U + v*40
	V = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(P))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(Q))
	W = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(R))
	X = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(X))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(V))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	Z = Y + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(Z))
	goto k
u:
	m.StepsLeft = b - 1
	Fn5250(m, g)
	a = m.M
	b = m.StepsLeft
	goto v
i:
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ap - 16
	L = *(*int64)(unsafe.Add(a, uint32(C)))
	if L&-4294967296 == -498216206336 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, C, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = d + 32
	p = 0
	goto h
y:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if am&48 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	an = Fn5044(m, l0, 492, 494, c)
	a = m.M
	b = m.StepsLeft
	p = an
	goto h
l:
	if J != -498216206336 {
		goto i
	}
	w = base.I32_wrap_i64(r)
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 25358672 {
		goto y
	}
	goto m
n:
	aA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)+16)))
	K = aA
	goto o
b:
	A = 0
	m.StepsLeft = b - 1
	B = Fn5390(m, l0, e+28, l)
	a = m.M
	b = m.StepsLeft
	if B == A {
		n = A
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ai-16))) = base.I64_extend_i32_u(B) | -489626271744
	n = 1
	goto g
q:
	l = base.I32_trunc_sat_f64_u(i)
	goto b
p:
	h = base.F64_reinterpret_i64(k)
z:
	if base.F64_eq(h, float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(h, h) != 0 {
		goto A
	}
	N = float64(0)
B:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		i = N
		goto c
	}
	i = base.F64_add(base.F64_trunc(h), float64(0))
	goto c
e:
	m.StepsLeft = b - 1
	ah = Fn1672(m, l0, y, e+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto r
	}
	aB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h = aB
	goto z
A:
	N = h
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	F = Fn5683(m, l0, D, d+28)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	if H == I {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	D = base.I32_wrap_i64(L)
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto C
	}
	goto x
D:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(as-8)))
	if 18446743528248705024 <= uint64(u) {
		goto F
	}
	G = 0
G:
	switch G {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto H
	case 6:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 14:
		goto N
	case 15:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto E
J:
	f = 8477382
	goto a
K:
	f = 8534366
	goto a
L:
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto a
M:
	f = 8411591
	goto a
O:
	f = 8479425
	goto a
N:
	f = 8493787
	goto a
H:
	f = 8480040
	goto a
I:
	f = 8529440
	goto a
F:
	G = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto G
s:
	ax = 8
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	az = ay - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+8)), uint32(az))
	goto t
}
func Fn1258(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, s, b, t, f, u, g, h, i, j, v, c, k, l, n, o int32
	var p, w, x int32
	var y int64
	var e, q float64
	r = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(t-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(y)
	f = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(r)
	m.StepsLeft = d - 1
	g = Fn1244(m, l0, b+f, l1, b+2)
	a = m.M
	d = m.StepsLeft
	if g != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
		i = 16
		j = h << (uint(i) % 32) & -2147483648
		v = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = h & 32767
		if c != 0 {
			k = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(c)))%32)) | int64(j))
			if uint32(c) <= 1023 {
				l = base.I32_clz(c) - 21
				n = k - l<<20
				o = c << (uint(l) % 32)
			} else {
				n = k
				o = c
			}
			p = n + o<<10
		} else {
			p = j
		}
		e = base.F64_reinterpret_i64(base.I64_extend_i32_u(p) << 32)
		if base.F64_ne(e, e) != 0 {
			q = math.Float64frombits(uint64(0x7ff8000000000000))
		} else {
			q = e
		}
		*(*float64)(unsafe.Add(a, uint32(v-i))) = q
	} else {
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	m.G0 = b + 16
	m.StepsLeft = d
	return g
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, o, p, D, h, q, E, d, f, F, i, G, H, I, J, K int32
	var L, N, O, P, r, Q, R, e, j, g, k, s, t, S, T, u int32
	var U, c, l, V, v, W, n, w, X, Y, Z, x, aa, y, z, A int32
	var B int64
	_ = W
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = C - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(l2) < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
		m.StepsLeft = b
		return
	}
	D = m.G1
	h = l2 << 3
	q = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int64)(unsafe.Add(a, uint32(E+h)))
	if uint64(B) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(B)
	f = d & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+32))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if G == 0 {
		goto a
	}
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(H)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if I == 1 {
		goto e
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, N, d, P)
	a = m.M
	b = m.StepsLeft
a:
	r = q - 1
	if l2 != r {
		h = h + 8
		q = r
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Q-12))) = l2
	R = m.G0
	e = R - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(j == 25516576)|base.B2i32(j == 25516600) != 0 {
		goto b
	}
	g = j - 16
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k&1 != 0 {
		goto b
	}
	if uint32(k) < 2097152 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = int32(uint32(k) >> 21)
	S = base.I32_div_u_s(s+t+2, int32(3))
	if uint32(S) <= uint32(s) {
		c = t
		l = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn6982(m, l1)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = T - 16
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	c = int32(uint32(U) >> 21)
	l = u
c:
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	m.StepsLeft = b - 1
	W = Fn6990(m, l0, l2+c, v, e+12)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = c + V + 2
	if n == w {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = Z - 16
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 3
	m.StepsLeft = b - 1
	z = Fn3686(m, X, Y, l1, x-int32(uint32(aa)>>18)&16376, w<<(uint(y)%32), n<<(uint(y)%32))
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto h
	}
	A = z + c<<3
	*(*int32)(unsafe.Add(a, uint32(A+8))) = n - c - 2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A + 16
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if K != L {
		goto a
	}
	goto f
g:
	c = 0
	l = g
	goto c
h:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, f, B, C, D, n, E, F, G, g, H, I, J, K, L int32
	var o, p, N, d, O, q, r, P, Q, s, h, t, R, u, S, T int32
	var U, V, e, v, w, x, W, i, X, Y, y, j, Z, aa, ab int32
	var k, z, l int64
	_, _, _ = F, I, Z
	A = m.G0
	c = A - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	if f != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto e
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(k)
	x = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + x
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	m.StepsLeft = b - 1
	i = Fn1156(m, l0, c+x)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto f
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	y = base.B2i32(i != 0)
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto i
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return y
c:
	B = 8506399
	C = 8519969
	D = c + 28
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(n) {
		goto k
	}
l:
	F = 4
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = G + n*40
	H = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(C))
	I = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(D))
	J = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(H))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	L = K + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(L))
	goto d
k:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
e:
	o = 16
	p = c + o
	N = m.G0
	d = N - 32
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = O - o
	z = *(*int64)(unsafe.Add(a, uint32(q)))
	if z&-4294967296 == -498216206336 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	y = 0
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, d+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	r = base.I32_wrap_i64(z)
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto o
	}
	goto n
p:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	l = *(*int64)(unsafe.Add(a, uint32(R-8)))
	if 18446743528248705024 <= uint64(l) {
		goto r
	}
	u = 0
s:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto t
	case 6:
		goto u
	case 8:
		goto v
	case 10:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto q
v:
	e = 8477382
	goto a
w:
	e = 8534366
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto a
y:
	e = 8411591
	goto a
A:
	e = 8479425
	goto a
z:
	e = 8493787
	goto a
t:
	e = 8480040
	goto a
u:
	e = 8529440
	goto a
r:
	u = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto s
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -489626271744
	goto g
i:
	Z = 8
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ab = aa - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ab))
	goto j
}
func Fn1357(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, n, o, p, f, q, g, r, s, t, u, h, i, j int32
	var k, d, v int32
	var w, x int64
	e = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s-c) <= 12 {
		goto b
	}
	h = c
c:
	i = h + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(c) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(c+13) {
		goto e
	}
	f = c
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	w = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(g)+5)) = w
	x = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 13
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	o = Fn1105(m, e, 13)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = p
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn1106(m, e, 13)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = u
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto g
	}
	k = 2
h:
	d = c<<1 + k
	v = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 30962664056619116
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 31244199160578080
	*(*int64)(unsafe.Add(a, uint32(d))) = 33495956027473960
	m.StepsLeft = b
	return 1
g:
	k = j
	goto h
}
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, l, b, n, f, g, h, i, o, p, q, r, j, e, s, t int32
	var k int32
	var u int64
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != -506806140923 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(l2+l1<<3)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != o {
		goto d
	}
a:
	m.StepsLeft = c - 1
	j = Fn11045(m, l0, h, 8637704, 25361928)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	e = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	k = e
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485957
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	k = d
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	m.StepsLeft = c - 1
	p = Fn6852(m, l0, b+28, 85, h)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if p == 0 {
		e = d
		goto b
	}
	goto a
	goto a
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, h, w, x, c, i, j, d, k, l, n, y, o, z int32
	var p, A, B, e, C, q, r, f, D, s, E, t int32
	g = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if u == 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(z) < uint32(p+l1) {
		goto b
	}
	e = p
c:
	if l1 != 0 {
		goto d
	}
	t = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + l1
	m.StepsLeft = b
	return 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(v) < uint32(h+l1) {
		goto f
	}
	c = h
g:
	if l1 != 0 {
		goto h
	}
	o = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + l1
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	w = Fn1105(m, g, l1)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c = x
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = i + (l1 + c)
	d = c + i
	k = d + 1
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	n = l - d
	if n != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = y
	goto i
j:
	l = j
	goto k
l:
	base.MemoryFill(m, d, int32(32), n)
	goto m
b:
	m.StepsLeft = b - 1
	A = Fn1106(m, g, l1)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = B
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 1
	r = C + e<<(uint(q)%32)
	f = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 32
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	s = f + 2
	if uint32(s) < uint32(r+l1<<(uint(q)%32)) {
		f = s
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = E
	goto e
}
func Fn1446(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, f, h, g, e, n, o, p, i, q, r, s, t, j, k, u int32
	var v, w, x, y, z, A, B, l, C, D, E, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(25493792 <= uint32(g))&base.B2i32(uint32(g) < 25494656) != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e != 0 {
		goto e
	}
f:
	if g == 25358736 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&16 == 0 {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A&4 != 0 {
		b = c
		goto a
	}
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if l == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	m.StepsLeft = d - 1
	E = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, D, 1, l0)
	a = m.M
	d = m.StepsLeft
	if E != 0 {
		b = c
		goto a
	}
b:
	b = 1
a:
	m.StepsLeft = d
	return b
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != 0 {
		b = c
		goto a
	}
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = p - 16
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q == r {
		goto h
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t&4 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if j != w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+1152))
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = d - 1
	y = Fn1136(m, l0)
	a = m.M
	d = m.StepsLeft
	if y == 0 {
		goto b
	}
	b = c
	goto a
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s&128 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, h, e, z, A, B, q, C, D, E, i, F, G, H, I, J int32
	var r, K, c, L, N, O, P, Q, R, S, T, s, U, t, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, d, j, k, ah, u, v int32
	var l, n, ai, aj, ak int32
	var w, o, al, f, g int64
	var p, x float64
	_, _, _ = D, G, ai
	y = m.G0
	h = y - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	if e != 0 {
		goto d
	}
e:
	if l1 == 0 {
		goto f
	}
	r = l2 + 16
	w = *(*int64)(unsafe.Add(a, uint32(r)))
	if w&-4294967296 == -489626271744 {
		goto g
	}
	K = m.G0
	c = K - 16
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(r)))
	if o&-4294967296 == -498216206336 {
		goto h
	}
	f = o
i:
	g = f & -4294967296
	if g != -541165879296 {
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn1778(m, l0, base.I32_wrap_i64(f), 0)
	a = m.M
	b = m.StepsLeft
	d = Q
a:
	m.G0 = c + 16
	j = d
k:
	k = 0
	if j == k {
		l = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah&16 == 0 {
		goto l
	}
	v = j
m:
	m.StepsLeft = b - 1
	p = Fn1378(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if base.F64_ne(p, p) != 0 {
		goto n
	}
	x = p
o:
	*(*float64)(unsafe.Add(a, uint32(l2))) = x
p:
	l = 1
b:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n != 0 {
		goto q
	}
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
d:
	z = 8503635
	A = 8504591
	B = h + 12
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(C) <= uint32(q) {
		goto s
	}
t:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	i = E + q*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(J))
	goto e
s:
	m.StepsLeft = b - 1
	Fn5250(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto p
g:
	j = base.I32_wrap_i64(w)
	goto k
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+1300))
	d = ag
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	d = 0
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	N = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto v
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	f = al
	goto i
w:
	if uint64(f) <= 18446743528248705023 {
		goto x
	}
	if g <= -493921239041 {
		goto y
	}
	if g != -493921239040 {
		goto z
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	m.StepsLeft = b - 1
	W = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	d = W
	goto a
j:
	if g != -489626271744 {
		goto w
	}
	d = base.I32_wrap_i64(f)
	goto a
x:
	m.StepsLeft = b - 1
	R = Fn1790(m, l0, base.F64_reinterpret_i64(f), 10)
	a = m.M
	b = m.StepsLeft
	d = R
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+2112))
	d = ab
	goto a
y:
	if g == -532575944704 {
		goto u
	}
	if g != -515396075520 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	if base.I32_wrap_i64(f) != 0 {
		goto A
	}
	s = 544
B:
	U = *(*int32)(unsafe.Add(a, uint32(T+s)))
	d = U
	goto a
A:
	s = 1876
	goto B
z:
	if g != -485331304448 {
		goto c
	}
	t = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, t)
	a = m.M
	b = m.StepsLeft
	d = t
	goto a
l:
	m.StepsLeft = b - 1
	u = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		l = k
		goto b
	}
	v = u
	goto m
n:
	x = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
q:
	ai = 8
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	ak = aj - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(ak))
	goto r
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, f, B, C, D, o, E, F, G, g, H, I, J, K, L int32
	var p, h, N, O, P, q, r, Q, R, S, T, U, c, V, s, t int32
	var W, X, u, i, v, Y, w, Z, aa, ab, ac, e, x, y, j, k int32
	var ad, ae, af int32
	var l, z, n int64
	_, _, _ = F, I, ad
	A = m.G0
	d = A - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	p = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(l == -506806140923))
	if l&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(l)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25377296 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if S&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn5044(m, l0, 801, 810, d)
	a = m.M
	b = m.StepsLeft
	j = T
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	B = 8506844
	C = 8409075
	D = d + 12
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(o) {
		goto j
	}
k:
	F = 4
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = G + o*40
	H = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(C))
	I = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(D))
	J = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(H))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	L = K + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(L))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	s = V - 16
	z = *(*int64)(unsafe.Add(a, uint32(s)))
	if z&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	j = 0
	goto d
g:
	if l1 != 0 {
		goto n
	}
	q = 8637704
o:
	if uint32(l1) <= 1 {
		goto p
	}
	r = l2 + 24
q:
	m.StepsLeft = b - 1
	Q = Fn1621(m, h, l0, q, r, l2)
	a = m.M
	b = m.StepsLeft
	j = Q
	goto d
n:
	q = p
	goto o
p:
	r = 8637704
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	v = Fn5683(m, l0, t, c+28)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if x == y {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	t = base.I32_wrap_i64(z)
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(u == 25515568)|base.B2i32(u == 25515592) != 0 {
		goto r
	}
	goto m
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int64)(unsafe.Add(a, uint32(Y-8)))
	if 18446743528248705024 <= uint64(n) {
		goto u
	}
	w = 0
v:
	switch w {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 10:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto t
y:
	e = 8477382
	goto a
z:
	e = 8534366
	goto a
A:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto a
B:
	e = 8411591
	goto a
D:
	e = 8479425
	goto a
C:
	e = 8493787
	goto a
w:
	e = 8480040
	goto a
x:
	e = 8529440
	goto a
u:
	w = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto v
h:
	ad = 8
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	af = ae - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(af))
	goto i
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, f, z, A, B, o, C, D, E, g, F, G, H, I, J int32
	var h, K, L, N, O, P, Q, p, R, c, S, q, r, T, U, s int32
	var i, t, V, u, W, X, Y, Z, e, v, w, j, k, aa, ab, ac int32
	var l, x, n int64
	_, _, _ = D, G, aa
	y = m.G0
	d = y - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2 + 16
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(l == -506806140923))
	if l&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(l)
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 25377320 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if P&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn5044(m, l0, 814, 820, d+12)
	a = m.M
	b = m.StepsLeft
	j = Q
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto h
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
e:
	z = 8506455
	A = 8464659
	B = d + 24
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(o) {
		goto j
	}
k:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = E + o*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(B))
	H = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(J))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	p = d + 12
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	q = S - 16
	x = *(*int64)(unsafe.Add(a, uint32(q)))
	if x&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	j = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	m.StepsLeft = b - 1
	Fn1655(m, d+28, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	j = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(x)
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto n
	}
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	n = *(*int64)(unsafe.Add(a, uint32(V-8)))
	if 18446743528248705024 <= uint64(n) {
		goto q
	}
	u = 0
r:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	e = 8477382
	goto a
v:
	e = 8534366
	goto a
w:
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto a
x:
	e = 8411591
	goto a
z:
	e = 8479425
	goto a
y:
	e = 8493787
	goto a
s:
	e = 8480040
	goto a
t:
	e = 8529440
	goto a
q:
	u = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto r
h:
	aa = 8
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	ac = ab - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(ac))
	goto i
}
func Fn1689(m *base.Module, l0 float64) float64 {
	k := m.M
	var y, I, J int64
	var q, z, r, l, ay, K, A, g, L, B, s, n, az, N, C, h int32
	var O int32
	var P, D, a, Q, R, aA, aB, aC, S, T, U, t, u, V, b, E float64
	var W, i, X, Y, Z, o, aa, ab, F, ac, ad, ae, af, f, c, ag float64
	var ah, aD, aE, aF, ai, aj, ak, v, w, al, d, G, am, j, an, ao float64
	var ap, p, aq, ar, H, as, at, au, av, e, aG, x, aw, ax float64
	_, _ = ay, az
	y = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(y)>>32)) & 2147483647
	if 2146435072 <= uint32(q) {
		goto l
	}
	if uint32(q) <= 1077280767 {
		goto m
	}
	aG = *(*float64)(unsafe.Add(k, _consts[23]))
	x = base.F64_sub(float64(1), aG)
g:
	if y < 0 {
		goto n
	}
	aw = x
o:
	ax = aw
p:
	return ax
l:
	P = base.F64_div(float64(1), l0)
	if !(0 <= y) {
		return base.F64_add(P, float64(-1))
	}
	return base.F64_add(P, float64(1))
m:
	if base.B2i32(uint32(q) < 1043333120)&base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(1)) != 0 {
		ax = l0
		goto p
	}
	D = base.F64_abs(l0)
	if 1072693248 <= uint32(q) {
		goto q
	}
	c = base.F64_mul(D, float64(-2))
	J = base.I64_reinterpret_f64(c)
	B = base.I32_wrap_i64(int64(uint64(J) >> 32))
	s = B & -2147483648
	n = B & 2147483647
	if 1078159482 <= uint32(n) {
		goto r
	}
	if 1071001155 <= uint32(n) {
		goto s
	}
	if 1016070143 < uint32(n) {
		goto t
	}
	aF = *(*float64)(unsafe.Add(k, _consts[24]))
	ai = base.F64_add(c, aF)
	e = base.F64_sub(c, base.F64_sub(ai, ai))
a:
	x = base.F64_div(base.F64_neg(e), base.F64_add(e, float64(2)))
	goto g
q:
	a = base.F64_add(D, D)
	I = base.I64_reinterpret_f64(a)
	z = base.I32_wrap_i64(int64(uint64(I) >> 32))
	r = z & -2147483648
	l = z & 2147483647
	if 1078159482 <= uint32(l) {
		goto u
	}
	if 1071001155 <= uint32(l) {
		goto v
	}
	if 1016070143 < uint32(l) {
		goto w
	}
	aC = *(*float64)(unsafe.Add(k, _consts[24]))
	S = base.F64_add(a, aC)
	f = base.F64_sub(a, base.F64_sub(S, S))
b:
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(f, float64(2))))
	goto g
h:
	f = af
	goto b
i:
	W = base.F64_mul(b, float64(0.5))
	i = base.F64_mul(b, W)
	X = base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(W, X))
	Z = base.F64_mul(i, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(b, Y))))
	if g == 0 {
		goto x
	}
	o = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(Z, E)), E), i)
	switch g + 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	L = g << 20
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(L+1072693248) << 32)
	if uint32(g-57) <= 4294967237 {
		goto A
	}
	if uint32(g) <= 19 {
		goto B
	}
	ad = base.F64_add(o, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-L)<<32))
	ae = float64(1)
C:
	af = base.F64_mul(base.F64_add(base.F64_sub(b, ad), ae), ab)
	goto h
c:
	V = base.F64_sub(u, t)
	b = V
	E = base.F64_sub(base.F64_sub(u, V), t)
	g = A
	goto i
d:
	if r != 0 {
		goto D
	}
	T = float64(0.5)
E:
	K = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), T))
	U = base.F64_convert_i32_s(K)
	t = base.F64_mul(U, float64(1.9082149292705877e-10))
	A = K
	u = base.F64_add(a, base.F64_mul(U, float64(-0.6931471803691238)))
	goto c
u:
	if uint32(l) < 1082535490 {
		goto F
	}
	if 2146435072 <= uint32(l) {
		goto G
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		ay = 25936976
		aA = *(*float64)(unsafe.Add(k, _consts[24]))
		aB = *(*float64)(unsafe.Add(k, _consts[24]))
		f = base.F64_mul(aA, aB)
		goto b
	}
F:
	if base.F64_lt(base.F64_add(a, float64(1e-300)), float64(0)) == 0 {
		goto d
	}
	if r != 0 {
		af = float64(-1)
		goto h
	}
	goto d
G:
	if r != 0 {
		goto H
	}
	Q = a
I:
	if base.I32_wrap_i64(I)|z&1048575 != 0 {
		goto J
	}
	R = Q
K:
	f = R
	goto b
H:
	Q = float64(-1)
	goto I
J:
	R = base.F64_add(a, a)
	goto K
v:
	if 1072734897 < uint32(l) {
		goto d
	}
	if r != 0 {
		t = float64(-1.9082149292705877e-10)
		A = -1
		u = base.F64_add(a, float64(0.6931471803691238))
		goto c
	}
	t = float64(1.9082149292705877e-10)
	A = 1
	u = base.F64_add(a, float64(-0.6931471803691238))
	goto c
w:
	b = a
	E = float64(0)
	g = 0
	goto i
D:
	T = float64(-0.5)
	goto E
x:
	f = base.F64_sub(b, base.F64_sub(base.F64_mul(b, Z), i))
	goto b
z:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto L
	}
	aa = base.F64_sub(b, o)
	f = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
y:
	f = base.F64_add(base.F64_mul(base.F64_sub(b, o), float64(0.5)), float64(-0.5))
	goto b
L:
	f = base.F64_mul(base.F64_sub(o, base.F64_add(b, float64(0.5))), float64(-2))
	goto b
A:
	F = base.F64_add(base.F64_sub(b, o), float64(1))
	if g == 1024 {
		goto M
	}
	ac = base.F64_mul(F, ab)
N:
	f = base.F64_add(ac, float64(-1))
	goto b
M:
	ac = base.F64_mul(base.F64_add(F, F), float64(8.98846567431158e+307))
	goto N
B:
	ad = o
	ae = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(g)%32))) << 32)
	goto C
j:
	e = av
	goto a
k:
	am = base.F64_mul(d, float64(0.5))
	j = base.F64_mul(d, am)
	an = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ao = base.F64_sub(float64(3), base.F64_mul(am, an))
	ap = base.F64_mul(j, base.F64_div(base.F64_sub(an, ao), base.F64_sub(float64(6), base.F64_mul(d, ao))))
	if h == 0 {
		goto O
	}
	p = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(ap, G)), G), j)
	switch h + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	O = h << 20
	ar = base.F64_reinterpret_i64(base.I64_extend_i32_u(O+1072693248) << 32)
	if uint32(h-57) <= 4294967237 {
		goto R
	}
	if uint32(h) <= 19 {
		goto S
	}
	at = base.F64_add(p, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-O)<<32))
	au = float64(1)
T:
	av = base.F64_mul(base.F64_add(base.F64_sub(d, at), au), ar)
	goto j
e:
	al = base.F64_sub(w, v)
	d = al
	G = base.F64_sub(base.F64_sub(w, al), v)
	h = C
	goto k
f:
	if s != 0 {
		goto U
	}
	aj = float64(0.5)
V:
	N = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(c, float64(1.4426950408889634)), aj))
	ak = base.F64_convert_i32_s(N)
	v = base.F64_mul(ak, float64(1.9082149292705877e-10))
	C = N
	w = base.F64_add(c, base.F64_mul(ak, float64(-0.6931471803691238)))
	goto e
r:
	if uint32(n) < 1082535490 {
		goto W
	}
	if 2146435072 <= uint32(n) {
		goto X
	}
	if base.F64_gt(c, float64(709.782712893384)) != 0 {
		az = 25936976
		aD = *(*float64)(unsafe.Add(k, _consts[24]))
		aE = *(*float64)(unsafe.Add(k, _consts[24]))
		e = base.F64_mul(aD, aE)
		goto a
	}
W:
	if base.F64_lt(base.F64_add(c, float64(1e-300)), float64(0)) == 0 {
		goto f
	}
	if s != 0 {
		av = float64(-1)
		goto j
	}
	goto f
X:
	if s != 0 {
		goto Y
	}
	ag = c
Z:
	if base.I32_wrap_i64(J)|B&1048575 != 0 {
		goto aa
	}
	ah = ag
ab:
	e = ah
	goto a
Y:
	ag = float64(-1)
	goto Z
aa:
	ah = base.F64_add(c, c)
	goto ab
s:
	if 1072734897 < uint32(n) {
		goto f
	}
	if s != 0 {
		v = float64(-1.9082149292705877e-10)
		C = -1
		w = base.F64_add(c, float64(0.6931471803691238))
		goto e
	}
	v = float64(1.9082149292705877e-10)
	C = 1
	w = base.F64_add(c, float64(-0.6931471803691238))
	goto e
t:
	d = c
	G = float64(0)
	h = 0
	goto k
U:
	aj = float64(-0.5)
	goto V
O:
	e = base.F64_sub(d, base.F64_sub(base.F64_mul(d, ap), j))
	goto a
Q:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto ac
	}
	aq = base.F64_sub(d, p)
	e = base.F64_add(base.F64_add(aq, aq), float64(1))
	goto a
P:
	e = base.F64_add(base.F64_mul(base.F64_sub(d, p), float64(0.5)), float64(-0.5))
	goto a
ac:
	e = base.F64_mul(base.F64_sub(p, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
R:
	H = base.F64_add(base.F64_sub(d, p), float64(1))
	if h == 1024 {
		goto ad
	}
	as = base.F64_mul(H, ar)
ae:
	e = base.F64_add(as, float64(-1))
	goto a
ad:
	as = base.F64_mul(base.F64_add(H, H), float64(8.98846567431158e+307))
	goto ae
S:
	at = p
	au = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(h)%32))) << 32)
	goto T
n:
	aw = base.F64_neg(x)
	goto o
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var q, d, g, h, r, i, j int32
	var e, f, k, l, n int64
	var o, s, p, a float64
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	g = l2 + 16
	e = *(*int64)(unsafe.Add(c, uint32(g)))
	if uint64(e) <= 18446743536838639615 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	r = Fn1672(m, l0, g, d+8)
	c = m.M
	b = m.StepsLeft
	if r == h {
		j = h
		goto c
	}
	s = *(*float64)(unsafe.Add(c, uint32(d)+8))
	p = s
d:
	a = base.F64_trunc(p)
	f = base.I64_reinterpret_f64(a)
	k = f & 9223372036854775807
	l = 9218868437227405312
	i = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(k == l)|base.B2i32(uint64(l) < uint64(k))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == i)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == i)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
		goto e
	}
	n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
f:
	*(*int64)(unsafe.Add(c, uint32(l2))) = n
g:
	j = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
a:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto g
b:
	if uint64(e) < 18446743528248705024 {
		goto h
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(e))
i:
	p = o
	goto d
h:
	o = base.F64_reinterpret_i64(e)
	goto i
e:
	n = f
	goto f
}
func Fn1727(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, e, o, aA, p, F, f, aB, aC, c, aD, g, G, q, H, j int32
	var I, J, K, L, r, N, O, P, aE, Q, R, S, T, U, s, t int32
	var u, V, aF, W, X, Y, v, w, Z, aG, aH, aa, ab, aI, aJ, k int32
	var aK, aL, ac, x, ad, h, aM, aN, d, aO, i, ae, y, af, l, ag int32
	var ah, ai, aj, z, ak, al, am, aP, an, ao, ap, aq, ar, A, B, C int32
	var as, aQ, at, au, av, D, E, aw, aR, aS, ax, ay, aT, aU, n, aV int32
	var aW int32
	_, _ = aK, aV
	az = m.G0
	e = az - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aA&1 != 0 {
		goto e
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if ad == ac {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aM != 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if x == aN {
		goto f
	}
	d = h + 128
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aO == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = -2
	y = *(*int32)(unsafe.Add(a, uint32(e+12)))
	af = y * -480352335
	if uint32(af) <= 1 {
		goto g
	}
	l = af & ae
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ah = int32(uint32(l) >> (uint(ag) % 32))
	ai = ah << 2
	aj = i + ai
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	if z == 0 {
		goto a
	}
	ak = 32 - ag
	if i != 0 {
		goto i
	}
	al = 0
j:
	am = i + al<<2
	if l == z&-2 {
		goto k
	}
l:
	an = -1
	ao = int32(int64(an<<(uint(ak)%32)) ^ int64(an))
	ap = ao & (ah + 1)
	aq = i + ap<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto a
	}
	A = 2
	B = ar
	C = ap
	as = aq
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == B&-2 {
		goto n
	}
o:
	at = (A + C) & ao
	au = i + at<<2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != 0 {
		A = A + 1
		B = av
		C = at
		as = au
		goto m
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW - 1
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aB != 1 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if p == aC {
		goto p
	}
	c = f + 128
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = -2
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	H = q * -480352335
	if uint32(H) <= 1 {
		goto q
	}
	j = H & G
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(uint32(j) >> (uint(I) % 32))
	K = J << 2
	L = g + K
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	if r == 0 {
		goto b
	}
	N = 32 - I
	if g != 0 {
		goto s
	}
	O = 0
t:
	P = g + O<<2
	if j == r&-2 {
		goto u
	}
v:
	Q = -1
	R = int32(int64(Q<<(uint(N)%32)) ^ int64(Q))
	S = R & (J + 1)
	T = g + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		goto b
	}
	s = 2
	t = U
	u = S
	V = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == t&-2 {
		goto x
	}
y:
	W = (s + u) & R
	X = g + W<<2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		s = s + 1
		t = Y
		u = W
		V = X
		goto w
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL + 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto b
q:
	j = G
	goto r
s:
	O = int32(1) << (uint(N) % 32)
	goto t
c:
	if uint32(v) < 2 {
		goto b
	}
	if v&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = 1
	ab = aH - aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != 0 {
		goto B
	}
	k = 0
C:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(ab)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aK = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, uint32(K+P)))
	if aE == q {
		v = r
		w = L
		goto c
	}
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(P+u<<2)))
	if aF == q {
		v = t
		w = V
		goto c
	}
	goto y
z:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG + Z
	goto A
B:
	k = aa << (uint(32-aI) % 32)
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
g:
	l = ae
	goto h
i:
	al = int32(1) << (uint(ak) % 32)
	goto j
d:
	if uint32(D) < 2 {
		goto a
	}
	if D&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = 1
	ay = aS - ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto F
	}
	n = 0
G:
	if base.B2i32(uint32(n) < 5)|base.B2i32(uint32(int32(uint32(n)>>2)) < uint32(ay)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn1135(m, d, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
k:
	aP = *(*int32)(unsafe.Add(a, uint32(ai+am)))
	if aP == y {
		D = z
		E = aj
		goto d
	}
	goto l
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(am+C<<2)))
	if aQ == y {
		D = B
		E = as
		goto d
	}
	goto o
D:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR + aw
	goto E
F:
	n = ax << (uint(32-aT) % 32)
	goto G
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, f, u, v, n, g, o, p, q, w, x, y, z, A int32
	var B, r, C, D, d, s, E, F, G, H, I, h, t, J, K, L int32
	var i, N, O, P, e, j, Q int32
	_, _ = D, N
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = base.I64_extend_i32_u(k) | -498216206336
	b = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 2 <= uint32(f) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n = v + f
	if n == 0 {
		goto b
	}
	g = n
e:
	o = base.B2i32(f != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	p = 2
	if uint32(g) <= uint32(p) {
		goto f
	}
	q = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q - o
	m.StepsLeft = c
	return
h:
	P = m.G0
	e = P - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	j = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, j, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	Fn973(m, Q, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if w != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if x != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(z) < uint32(A) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if B == 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	s = *(*int32)(unsafe.Add(a, uint32(d)+144))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+968))
	if F == 3 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if G != 99 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = I - 1
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= uint32(h) {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = K - -1048576
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(L)+68))
	N = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i)+1260)), base.Ui32(int32(1))))
	O = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+1276)), uint32(O))
	m.StepsLeft = c - 1
	Fn7353(m, i)
	a = m.M
	c = m.StepsLeft
c:
	goto a
d:
	if f != 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = u + 2
	goto e
f:
	q = p
	goto g
i:
	m.StepsLeft = c - 1
	y = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if y == 0 {
		goto h
	}
	goto j
k:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(r)
	C = *(*int32)(unsafe.Add(a, uint32(b)+252))
	D = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+2284)), base.Ui32(r)))
	goto l
m:
	m.StepsLeft = c - 1
	Fn10874(m, h, t)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, l, n, o, p, f, q, g, r, s, t, u, v, w, h int32
	var i, j, k, d, x, y, z, A, B, C int32
	e = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l == 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(u-c) <= 5 {
		goto b
	}
	h = c
c:
	i = h + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	if uint32(c) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(c+6) {
		goto e
	}
	f = c
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + q
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + 6
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	o = Fn1105(m, e, 6)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = p
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn1106(m, e, 6)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = w
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto g
	}
	k = 2
h:
	d = c<<1 + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(C)
	m.StepsLeft = b
	return 1
g:
	k = j
	goto h
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var q, d, g, h, r, i, j int32
	var e, f, k, l, n int64
	var o, s, p, a float64
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	g = l2 + 16
	e = *(*int64)(unsafe.Add(c, uint32(g)))
	if uint64(e) <= 18446743536838639615 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	r = Fn1672(m, l0, g, d+8)
	c = m.M
	b = m.StepsLeft
	if r == h {
		j = h
		goto c
	}
	s = *(*float64)(unsafe.Add(c, uint32(d)+8))
	p = s
d:
	a = base.F64_ceil(p)
	f = base.I64_reinterpret_f64(a)
	k = f & 9223372036854775807
	l = 9218868437227405312
	i = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(k == l)|base.B2i32(uint64(l) < uint64(k))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == i)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == i)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
		goto e
	}
	n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
f:
	*(*int64)(unsafe.Add(c, uint32(l2))) = n
g:
	j = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
a:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto g
b:
	if uint64(e) < 18446743528248705024 {
		goto h
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(e))
i:
	p = o
	goto d
h:
	o = base.F64_reinterpret_i64(e)
	goto i
e:
	n = f
	goto f
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var s, e, j, t, b, g, k, l, n, o, h, p, i, q int32
	var f, u, c, r int64
	s = m.G0
	e = s - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	j = l2 + 16
	f = *(*int64)(unsafe.Add(d, uint32(j)))
	if f&-4294967296 == -541165879296 {
		goto c
	}
	if 18446743528248705024 <= uint64(f) {
		goto d
	}
	c = f
e:
	b = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if base.B2i32(uint32(b) < 1023)|base.B2i32(1106 < uint32(b)) != 0 {
		i = 0
		goto a
	}
	g = (b - 1023) & 65535
	k = 52
	if 1076 <= uint32(b) {
		goto f
	}
	r = int64(uint64(c) >> (uint(base.I64_extend_i32_u(k-g)) % 64))
g:
	l = base.I32_wrap_i64(r)
	n = 1
	o = n << (uint(g) % 32)
	if uint32(b) < 1055 {
		goto h
	}
	h = l
i:
	if c < 0 {
		goto j
	}
	p = h
k:
	i = p
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = base.I64_extend_i32_u(base.I32_clz(i)) | -541165879296
l:
	q = 1
m:
	m.G0 = e + 16
	m.StepsLeft = a
	return q
n:
	q = 0
	goto m
b:
	*(*int64)(unsafe.Add(d, uint32(l2))) = -541165879264
	goto l
c:
	i = base.I32_wrap_i64(f)
	goto a
d:
	m.StepsLeft = a - 1
	t = Fn1672(m, l0, j, e+8)
	d = m.M
	a = m.StepsLeft
	if t == 0 {
		goto n
	}
	u = *(*int64)(unsafe.Add(d, uint32(e)+8))
	c = u
	goto e
f:
	r = c << (uint(base.I64_extend_i32_u(g-k)) % 64)
	goto g
h:
	h = int32(int64(l&(o-n)) + int64(o))
	goto i
j:
	p = 0 - h
	goto k
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var q, d, g, h, r, i, j int32
	var e, f, k, l, n int64
	var o, s, p, a float64
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	g = l2 + 16
	e = *(*int64)(unsafe.Add(c, uint32(g)))
	if uint64(e) <= 18446743536838639615 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	r = Fn1672(m, l0, g, d+8)
	c = m.M
	b = m.StepsLeft
	if r == h {
		j = h
		goto c
	}
	s = *(*float64)(unsafe.Add(c, uint32(d)+8))
	p = s
d:
	a = base.F64_floor(p)
	f = base.I64_reinterpret_f64(a)
	k = f & 9223372036854775807
	l = 9218868437227405312
	i = 0
	if base.B2i32(f == int64(-9223372036854775807-1))|base.B2i32(k == l)|base.B2i32(uint64(l) < uint64(k))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == i)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == i)|base.F64_ne(a, base.F64_trunc(a))) != 0 {
		goto e
	}
	n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
f:
	*(*int64)(unsafe.Add(c, uint32(l2))) = n
g:
	j = 1
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
a:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 9221120237041090560
	goto g
b:
	if uint64(e) < 18446743528248705024 {
		goto h
	}
	o = base.F64_convert_i32_s(base.I32_wrap_i64(e))
i:
	p = o
	goto d
h:
	o = base.F64_reinterpret_i64(e)
	goto i
e:
	n = f
	goto f
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, n, e, g, h, o, p, i, q, r, s, t, u, v int32
	var w, x, j, k int32
	var y, l, z int64
	_, _ = t, x
	d = m.G0
	c = d + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = n + 8
		g = f * 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500568
			h = e + 8
			y = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
			o = 1
			*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(o)
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
			m.StepsLeft = b - 1
			Fn3522(m, d+-40, d+-16, d+-52)
			a = m.M
			b = m.StepsLeft
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
			if p == 0 {
			} else {
				l = *(*int64)(unsafe.Add(a, uint32(c)+24))
				z = *(*int64)(unsafe.Add(a, uint32(c)+48))
				if l == z {
				} else {
					*(*int64)(unsafe.Add(a, uint32(h))) = l
				}
			}
			i = e - 4
			q = *(*int32)(unsafe.Add(a, uint32(i)))
			if q != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l1)))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				m.StepsLeft = b - 1
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, i, 8457654)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			u = *(*int32)(unsafe.Add(a, uint32(e)))
			if u != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(l1)))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				m.StepsLeft = b - 1
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8457199)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			j = 24
			k = g - j
			if k != 0 {
				e = e + j
				g = k
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, s, c, i, j, t, u, v, w, k, l, x, y, n int32
	var z, d, A, o, e, p, B, C, q, r, D, E int32
	f = l0 + 4
	g = 1
	h = l1 + l2<<(uint(g)%32)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if s != g {
		d = l1
		goto a
	}
	if l2 == 0 {
		goto c
	}
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(i) <= 255 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = h - d
	e = int32(uint32(o) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(A) < uint32(e+p) {
		goto f
	}
	q = p
g:
	r = o & -2
	if r != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + e
	goto b
c:
	m.StepsLeft = b
	return 1
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == t {
		goto j
	}
	k = i
	l = j
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(x+l))) = uint8(k)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	n = c + 2
	if uint32(n) < uint32(h) {
		c = n
		goto d
	}
	goto b
j:
	m.StepsLeft = b - 1
	u = Fn1105(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		k = w
		l = v
		goto k
	}
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	B = Fn1106(m, f, e)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		q = C
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, D+q<<1, d, r)
	goto i
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, c, o, p, A, q, r, h, s, i, t, u, d int32
	var v, w, B, C, x, j, y, D, f, E, z, F, g, G int32
	var H, I int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = l2 - e
	l = 9
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k+l) < uint32(n*l) {
		c = k + e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			H = *(*int64)(unsafe.Add(a, uint32(c+10)))
			*(*int64)(unsafe.Add(a, uint32(c+1))) = H
			o = 9
			p = c + o
			A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
			q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			if uint32(c+18) < uint32(q+r*o) {
				c = p
				continue
			}
			break
			break
		}
		h = r
		s = q
	} else {
		h = n
		s = e
	}
	if h != 0 {
		i = h - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
		t = l1 - e
		u = 9
		if uint32(t+u) < uint32(i*u) {
			d = t + s
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				I = *(*int64)(unsafe.Add(a, uint32(d+10)))
				*(*int64)(unsafe.Add(a, uint32(d+1))) = I
				v = 9
				w = d + v
				B = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
				C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if uint32(d+18) < uint32(C+x*v) {
					d = w
					continue
				}
				break
				break
			}
			j = x
		} else {
			j = i
		}
		if j == 0 {
			z = 0
			F = m.G0
			g = F - 16
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			m.StepsLeft = b - 1
			G = Fn10873(m, 8584077, g)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[18])) = G
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j - 1
			m.StepsLeft = b
			return
		}
	} else {
		y = 0
		D = m.G0
		f = D - 16
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(f))) = y
		m.StepsLeft = b - 1
		E = Fn10873(m, 8584077, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[18])) = E
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, d, az, aA, g, aB, aC, c, p, ag, q, r, s, h, ah int32
	var t, u, v, ai, w, x, y, i, aj, z, A, B, ak, C, D, E int32
	var j, al, F, G, H, am, I, J, K, k, an, L, N, O, ao, P int32
	var Q, R, l, ap, S, T, aq, ar, as, U, at, V, W, X, n, au int32
	var Y, Z, aa, av, ab, ac, ad, o, aw, ae, af, ax, aD, aE, aF, e int32
	f = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+64))
	m.StepsLeft = b - 1
	g = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	m.StepsLeft = b - 1
	c = m.T0[aC].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if base.B2i32(p == f)|base.B2i32(p != ag) != 0 {
		t = p
		u = ag
		goto c
	}
	q = c + 1
	r = 8477200
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if h == 0 {
		t = h
		u = s
		goto c
	}
	ah = 1
	if h == s {
		q = q + ah
		r = r + ah
		goto j
	}
	t = h
	u = s
c:
	if t-u == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if base.B2i32(v == 0)|base.B2i32(v != ai) != 0 {
		z = v
		A = ai
		goto d
	}
	w = c + 1
	x = 8578501
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if i == 0 {
		z = i
		A = y
		goto d
	}
	aj = 1
	if i == y {
		w = w + aj
		x = x + aj
		goto k
	}
	z = i
	A = y
d:
	if z-A == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if base.B2i32(B == 0)|base.B2i32(B != ak) != 0 {
		F = B
		G = ak
		goto e
	}
	C = c + 1
	D = 8408229
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if j == 0 {
		F = j
		G = E
		goto e
	}
	al = 1
	if j == E {
		C = C + al
		D = D + al
		goto l
	}
	F = j
	G = E
e:
	if F-G == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	am = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(H == 0)|base.B2i32(H != am) != 0 {
		L = H
		N = am
		goto f
	}
	I = c + 1
	J = 8505272
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if k == 0 {
		L = k
		N = K
		goto f
	}
	an = 1
	if k == K {
		I = I + an
		J = J + an
		goto m
	}
	L = k
	N = K
f:
	if L-N == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(O == 0)|base.B2i32(O != ao) != 0 {
		S = O
		T = ao
		goto g
	}
	P = c + 1
	Q = 8533224
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if l == 0 {
		S = l
		T = R
		goto g
	}
	ap = 1
	if l == R {
		P = P + ap
		Q = Q + ap
		goto n
	}
	S = l
	T = R
g:
	if S-T != 0 {
		goto o
	}
a:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	m.StepsLeft = b - 1
	Fn9363(m, g, d+12)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar <= aq {
		e = f
		goto b
	}
	if ar == 7 {
		goto p
	}
	as = 5
q:
	e = as
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if base.B2i32(U == 0)|base.B2i32(U != at) != 0 {
		Y = U
		Z = at
		goto h
	}
	V = c + 1
	W = 8505264
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if n == 0 {
		Y = n
		Z = X
		goto h
	}
	au = 1
	if n == X {
		V = V + au
		W = W + au
		goto r
	}
	Y = n
	Z = X
h:
	if Y-Z != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn2230(m, d+4, g)
	a = m.M
	b = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax == 0 {
		goto u
	}
	e = ax | 1
	goto b
p:
	as = 3
	goto q
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if base.B2i32(aa == 0)|base.B2i32(aa != av) != 0 {
		ae = aa
		af = av
		goto i
	}
	ab = c + 1
	ac = 8487805
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if o == 0 {
		ae = o
		af = ad
		goto i
	}
	aw = 1
	if o == ad {
		ab = ab + aw
		ac = ac + aw
		goto v
	}
	ae = o
	af = ad
i:
	if ae-af != 0 {
		e = f
		goto b
	}
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	e = f
	goto b
}
func Fn2277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, g, e, A, c, B, k, l, C, n, o, D, p, E int32
	var q, r, i, F, G, j, f, H, s, d, I, t, J, K, L, u int32
	var N, v, O, w, P, Q, x, R int32
	_, _, _ = J, P, Q
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		z = *(*int32)(unsafe.Add(a, uint32(y)+4))
		m.StepsLeft = b - 1
		m.T0[z].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(g)+4))
		if e == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if A != 1178881536 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
				c = e + 24
				*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25882208
				*(*int32)(unsafe.Add(a, uint32(c))) = 25887356
				B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+408)))
				if B == 1 {
					k = *(*int32)(unsafe.Add(a, uint32(c)+400))
					if k != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, k)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					l = 0
					*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(l)
					*(*int32)(unsafe.Add(a, uint32(c)+400)) = l
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25882208
				C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
				if C == 1 {
					n = *(*int32)(unsafe.Add(a, uint32(c)+336))
					if n != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, n)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					o = 0
					*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(c)+336)) = o
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = 25879664
				D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
				if D == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)+140))
					if p == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, p)
						a = m.M
						b = m.StepsLeft
					}
				}
				E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
				if E != 1 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if q != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					r = *(*int32)(unsafe.Add(a, uint32(c)+88))
					if r == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, r)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25887324
				i = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if i != 0 {
					F = *(*int32)(unsafe.Add(a, uint32(i)))
					G = *(*int32)(unsafe.Add(a, uint32(F)+4))
					m.StepsLeft = b - 1
					m.T0[G].(func(*base.Module, int32))(m, i)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				j = 0
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
				*(*int32)(unsafe.Add(a, uint32(e))) = j
				if e == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(g)))
		if f == 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(f)))
			if H != 1314014720 {
			} else {
				s = f + 8
				d = *(*int32)(unsafe.Add(a, uint32(s)+520))
				if d == 0 {
				} else {
					I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
					if I == 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(d)+1480))
						if t == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, t)
							a = m.M
							b = m.StepsLeft
						}
					}
					m.StepsLeft = b - 1
					J = Fn9543(m, d+1016)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(d)+952)) = 25837860
					K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+956)))
					if K&4 == 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(d)+968))
						u = L - 4
						N = *(*int32)(unsafe.Add(a, uint32(u)))
						v = N - 1
						*(*int32)(unsafe.Add(a, uint32(u))) = v
						if v != 0 {
						} else {
							O = *(*int32)(unsafe.Add(a, uint32(d)+968))
							w = O - 4
							if w == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, w)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					m.StepsLeft = b - 1
					P = Fn9543(m, d+472)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Q = Fn9543(m, d+8)
					a = m.M
					b = m.StepsLeft
					if d == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, d)
						a = m.M
						b = m.StepsLeft
					}
				}
				m.StepsLeft = b - 1
				Fn9909(m, s)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f))) = 0
				if f == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, f)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if x != 0 {
		m.StepsLeft = b - 1
		R = Fn2210(m, x)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, R)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, e, S, p, T, d, U, V, W, X, Y, Z, aa, ab, w int32
	var ac, x, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f, q int32
	var l, ap, c, aq, n, ar, y, h, as, z, at, au, r, A, B, av int32
	var aw, ax, j, ay, az, C, D, E, aA, aB, aC, F, G, H, s, aD int32
	var aE, I, t, aF, aG, J int32
	var aH, K, L, u, aI, g, i, N, O, aJ, aK, v, k, P, Q, aL int64
	o = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == -506806140923 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	if l1 != 0 {
		goto h
	}
	p = 8637704
i:
	K = *(*int64)(unsafe.Add(a, uint32(p)))
	L = K & -4294967296
	if L == -523986010112 {
		goto c
	}
	if L == -489626271744 {
		goto j
	}
	T = m.G0
	d = T - 16
	m.G0 = d
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if u&-4294967296 == -498216206336 {
		goto k
	}
	g = u
l:
	i = g & -4294967296
	if i != -541165879296 {
		goto m
	}
	m.StepsLeft = b - 1
	Y = Fn1778(m, l0, base.I32_wrap_i64(g), 0)
	a = m.M
	b = m.StepsLeft
	f = Y
a:
	m.G0 = d + 16
	q = f
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	if q != 0 {
		goto c
	}
	t = o
d:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	J = t
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return J
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8479662
	m.StepsLeft = b - 1
	Fn11038(m, l0, 14, e, 1)
	a = m.M
	b = m.StepsLeft
	J = o
	goto o
c:
	l = 0
	ap = m.G0
	c = ap - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if n == l {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar&8 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn6706(m, l0, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if y != 0 {
		goto b
	}
	s = l
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	m.G0 = c + 32
	if s == 0 {
		t = o
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(s) | -485331304448
	t = 1
	goto d
h:
	p = l2 + 16
	goto i
j:
	q = base.I32_wrap_i64(K)
	goto n
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22])))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+1300))
	f = ao
	goto a
s:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	f = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	m.StepsLeft = b - 1
	V = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto s
	}
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	g = aI
	goto l
t:
	if uint64(g) <= 18446743528248705023 {
		goto u
	}
	if i <= -493921239041 {
		goto v
	}
	if i != -493921239040 {
		goto w
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b - 1
	ae = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	f = ae
	goto a
m:
	if i != -489626271744 {
		goto t
	}
	f = base.I32_wrap_i64(g)
	goto a
u:
	m.StepsLeft = b - 1
	Z = Fn1790(m, l0, base.F64_reinterpret_i64(g), 10)
	a = m.M
	b = m.StepsLeft
	f = Z
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+2112))
	f = aj
	goto a
v:
	if i == -532575944704 {
		goto r
	}
	if i != -515396075520 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	if base.I32_wrap_i64(g) != 0 {
		goto x
	}
	w = 544
y:
	ac = *(*int32)(unsafe.Add(a, uint32(ab+w)))
	f = ac
	goto a
x:
	w = 1876
	goto y
w:
	if i != -485331304448 {
		goto e
	}
	x = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, x)
	a = m.M
	b = m.StepsLeft
	f = x
	goto a
z:
	I = 0
	m.StepsLeft = b - 1
	Fn10874(m, I, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+824)))
	if as == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(h)+816))
	aK = *(*int64)(unsafe.Add(a, uint32(h)+808))
	v = aK
	k = aJ
B:
	*(*int64)(unsafe.Add(a, uint32(h)+808)) = k
	P = v<<23 ^ v
	Q = int64(uint64(k)>>26) ^ int64(uint64(P)>>17) ^ k ^ P
	*(*int64)(unsafe.Add(a, uint32(h)+816)) = Q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(B)+944))
	if av == A {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)+940))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ax
	m.StepsLeft = b - 1
	j = Fn3396(m, l0, 38)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	if r != 0 {
		goto E
	}
	C = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	D = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	if j != 0 {
		goto G
	}
	F = E
	G = l
	H = D
H:
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	s = G
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	goto b
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = c + 16
	m.StepsLeft = b - 1
	Fn943(m, z)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn943(m, z)
	a = m.M
	b = m.StepsLeft
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if N|O == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+824)))
	if at != 0 {
		goto A
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+824)) = uint8(au)
	v = N
	k = O
	goto B
C:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ay))
	aL = Q + k
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(aL)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	goto D
E:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = az
	goto F
G:
	m.StepsLeft = b - 1
	aA = Fn6029(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = aB
	G = aA
	H = aC
	goto H
}
func Fn2360(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var K, f, b, p, q, L, N, r, h, O, s, c, P, t, u, v int32
	var g, w, i, j, x, y, z, A, B, C, D, k, l, n, E, F int32
	var o, G int32
	var H, I, J, Q, d, R, S int64
	K = m.G0
	f = K - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto g
	}
	q = 8637704
h:
	H = *(*int64)(unsafe.Add(a, uint32(q)))
	I = H & -4294967296
	if I == -498216206336 {
		goto b
	}
	if I == -485331304448 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b-16))) = -515396075520
c:
	m.G0 = f + 16
	m.StepsLeft = e
	return 1
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(b-8)))
	J = *(*int64)(unsafe.Add(a, uint32(N+16)))
	if J&-4294967296 == -523986010112 {
		goto a
	}
	r = base.I32_wrap_i64(J)
	if r == 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	h = r + 32
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O == 0 {
		goto l
	}
	d = *(*int64)(unsafe.Add(a, uint32(f+8)))
	s = base.I32_wrap_i64(d)
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d&-4294967296 == -485331304448 {
		goto m
	}
	t = -1640531527
	u = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(s*t, int32(5))) * t
n:
	v = u * -1640531527
	if uint32(v) <= 1 {
		goto o
	}
	g = v & -2
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	i = int32(uint32(g) >> (uint(w) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if j == 0 {
		goto d
	}
	x = 32 - w
	if c != 0 {
		goto q
	}
	y = 0
r:
	z = c + y<<2
	if g == j&-2 {
		goto s
	}
t:
	A = -1
	B = int32(int64(A<<(uint(x)%32)) ^ int64(A))
	C = B & (i + 1)
	D = *(*int32)(unsafe.Add(a, uint32(c+C<<2)))
	if D == 0 {
		goto d
	}
	k = 2
	l = D
	n = C
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if g == l&-2 {
		goto v
	}
e:
	E = (k + n) & B
	F = *(*int32)(unsafe.Add(a, uint32(c+E<<2)))
	if F != 0 {
		k = k + 1
		l = F
		n = E
		goto u
	}
d:
	o = 0
f:
	G = base.B2i32(1 < uint32(o))
w:
	if G == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b-16))) = -515396075519
	goto c
g:
	q = b
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))+4))
	if L != -2 {
		goto b
	}
	goto j
a:
	*(*int64)(unsafe.Add(a, uint32(b-16))) = -515396075520
	goto c
l:
	G = 0
	goto w
m:
	P = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = P
	goto n
o:
	g = -2
	goto p
q:
	y = int32(1) << (uint(x) % 32)
	goto r
s:
	R = *(*int64)(unsafe.Add(a, uint32(z+i<<4)))
	if R == d {
		o = j
		goto f
	}
	goto t
v:
	S = *(*int64)(unsafe.Add(a, uint32(z+n<<4)))
	if S == d {
		o = l
		goto f
	}
	goto e
	goto e
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, f, y, z, A, B, l, n, C, D, E, F, G, H int32
	var o, I, d, J, p, q, K, L, r, g, s, N, t, O, P, Q int32
	var R, e, u, v, h int32
	var i, w, j int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	k = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 25394792 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if G&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn5044(m, l0, 1301, 1306, c+8)
	a = m.M
	b = m.StepsLeft
	h = H
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	o = c + 8
	I = m.G0
	d = I - 32
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	p = J - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	if l1 != 0 {
		goto h
	}
	l = 8637704
i:
	if uint32(l1) <= 1 {
		goto j
	}
	n = l2 + 24
k:
	m.StepsLeft = b - 1
	C = Fn2373(m, l0, c+28, l, n, l2)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	h = C
	goto d
h:
	l = k
	goto i
j:
	n = 8637704
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto l
	}
	goto g
m:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	j = *(*int64)(unsafe.Add(a, uint32(N-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	t = 0
p:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	t = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, f, y, z, A, B, l, n, C, D, E, F, G, o int32
	var H, d, I, p, q, J, K, r, g, s, L, t, N, O, P, Q int32
	var e, u, v, h int32
	var i, R, w, j int64
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	k = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 25394816 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 1310, 1311, c+8)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	o = c + 8
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	if l1 != 0 {
		goto h
	}
	l = 8637704
i:
	m.StepsLeft = b - 1
	n = Fn2389(m, l0, c+28, l)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	h = n
	goto d
h:
	l = k
	goto i
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, d+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	if u == v {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	q = base.I32_wrap_i64(w)
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto l
	}
	goto g
m:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto o
	}
	t = 0
p:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto q
	case 6:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto n
s:
	e = 8477382
	goto a
t:
	e = 8534366
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
	goto a
v:
	e = 8411591
	goto a
x:
	e = 8479425
	goto a
w:
	e = 8493787
	goto a
q:
	e = 8480040
	goto a
r:
	e = 8529440
	goto a
o:
	t = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto p
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, h, k, l, o, e, c, p, q, r, i, n, f, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = l2 + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(g-h) < uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 + h
	if d == 0 {
		goto b
	}
	n = d
	f = h + d
d:
	if uint32(l1) < uint32(g) {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, f, l1+d, l2)
a:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(s)
b:
	m.StepsLeft = b
	return
c:
	k = d
	l = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o != 0 {
		goto b
	}
	e = l << 1
	m.StepsLeft = b - 1
	c = Fn1064(m, k, e)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e-1))) = uint8(r)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(e-i) < uint32(j) {
		k = c
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 + i
	n = c
	f = c + i
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
e:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, f, l1+n, l2)
	goto a
}
func Fn2441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, d, k, h, v, l, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, w, n, x, e, af, ag, c, ah, f, y, o, z, i, A, B int32
	var C, D, p, E, F, G, ai, H, I, J, K, L, q, r, s, N int32
	var aj, O, P, Q, t, u, R, ak, al, S, T, am, an, j, ao int32
	_ = ao
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25394716
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	k = l0 + 12
	h = d & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto d
	}
	e = v
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if k == ag {
		goto f
	}
	c = e + 128
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = -2
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	z = o * -480352335
	if uint32(z) <= 1 {
		goto g
	}
	i = z & y
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(uint32(i) >> (uint(A) % 32))
	C = B << 2
	D = f + C
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	if p == 0 {
		goto a
	}
	E = 32 - A
	if f != 0 {
		goto i
	}
	F = 0
j:
	G = f + F<<2
	if i == p&-2 {
		goto k
	}
l:
	H = -1
	I = int32(int64(H<<(uint(E)%32)) ^ int64(H))
	J = I & (B + 1)
	K = f + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	q = 2
	r = L
	s = J
	N = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r&-2 {
		goto n
	}
o:
	O = (q + s) & I
	P = f + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		q = q + 1
		r = Q
		s = O
		N = P
		goto m
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if V == 0 {
		goto a
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(W)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		n = d
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if X == 1 {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, ac, d, ae)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto a
	}
	n = w
b:
	x = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if x == 0 {
		goto a
	}
	e = x
	goto e
p:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if Z != ab {
		n = d
		goto b
	}
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
g:
	i = y
	goto h
i:
	F = int32(1) << (uint(E) % 32)
	goto j
c:
	if uint32(t) < 2 {
		goto a
	}
	if t&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 1
	T = al - S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto t
	}
	j = 0
u:
	if base.B2i32(uint32(j) < 5)|base.B2i32(uint32(int32(uint32(j)>>2)) < uint32(T)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn1135(m, c, int32(uint32(j)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(C+G)))
	if ai == o {
		t = p
		u = D
		goto c
	}
	goto l
n:
	aj = *(*int32)(unsafe.Add(a, uint32(G+s<<2)))
	if aj == o {
		t = r
		u = N
		goto c
	}
	goto o
r:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak + R
	goto s
t:
	j = S << (uint(32-am) % 32)
	goto u
}
func Fn2510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, d, e, C, D, E, l, F, n, f, G, H, I int32
	var J, K, o, p, L, N, g, h, O, c, P, q, i, r, s, t int32
	var j, Q, R, u, S, T, v, U, V, W, X, w, k, Y, Z, aa int32
	var x int32
	_ = Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+576)))
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if z == 0 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+568)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	d = A + B
	e = d & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+968))
	if D&-2 == 2 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto a
	}
	l = e - -64
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-256)))))
	n = int32(uint32(d) >> 3)
	if int32(uint32(F)>>(uint(n)%32))&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	if G != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == 1 {
		goto a
	}
	o = 1
	p = n&131071 + o
	L = 0
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(p)>>3)&32764-256)))))
	if int32(uint32(N)>>(uint(p)%32))&o == L {
		goto a
	}
	g = d | 7
	h = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if q != 0 {
		goto f
	}
	t = h
g:
	j = g & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g&-8-8)))
	u = R & -4
i:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T != 1 {
		goto j
	}
	w = t
k:
	if w == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto b
	}
	Y = 8
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	aa = Z - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(aa))
b:
	m.G0 = c + 16
a:
	m.StepsLeft = b
	return d
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, H, d&-8, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
f:
	i = *(*int32)(unsafe.Add(a, uint32(q)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i != 0 {
		goto l
	}
m:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	t = s
	goto g
l:
	r = 0
	m.StepsLeft = b - 1
	Fn1154(m, i, 8495374, r, c+8, 31, r)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	x = 0
	m.StepsLeft = b - 1
	Fn10874(m, x, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = j + 32
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)+3444))
	if U == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)+3440))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn3524(m, W, g)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	w = X
	goto k
}
func Fn2548(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, t, h, n, i, u, d, e, v, f, j, k, p, w, x int32
	var q, r, s, y, z, l, g, A int32
	o = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if c != 0 {
		goto b
	}
	h = o
c:
	n = c + h<<2
	i = n + h<<3
	if c == 0 {
		f = n
		j = o
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(u) {
		goto d
	}
	d = h<<2 + c + 8
	e = c + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(d) {
		f = d
		j = e
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(v) < 2 {
		d = d + 8
		e = e + 4
		goto e
	}
	f = d
	j = e
a:
	if f != i {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	h = int32(1) << (uint(32-t) % 32)
	goto c
d:
	f = n
	j = c
	goto a
f:
	k = f
	p = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	q = 6
	r = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if r != 0 {
		goto i
	}
	s = q
j:
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, w, x|7, q, s)
	b = m.M
	a = m.StepsLeft
	l = p + 4
	g = k + 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(g) {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(A) < 2 {
		l = l + 4
		g = g + 8
		goto k
	}
l:
	if g != i {
		k = g
		p = l
		goto h
	}
	goto g
i:
	s = r
	goto j
}
func Fn2592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aK, aL, aM, aN, G, aO, aP, ac, d, p, aQ, k, ad, ae, q int32
	var af, H, I, ag, ah, ai, aj, aR, ak, al, am, an, J, K, L, ao int32
	var aS, ap, aq, ar, N, aT, aU, aV, e, r, O, aW, s, i, aX, aY int32
	var aZ, a0, a1, l, t, a2, as, u, a3, v, P, n, g, w, a4, a5 int32
	var Q, R, a6, a7, x, a8, y, a9, z, S, j, A, ba, T, U, bb int32
	var h, bc, bd, be, bf, bg, bh, bi, V, bj, bk, at, f, B, bl, o int32
	var au, av, C, aw, W, X, ax, ay, az, aA, bm, aB, aC, aD, aE, Y int32
	var Z, aa, aF, bn, aG, aH, aI, ab, bo, bp, bq, c, aJ, D, br, E int32
	_, _, _, _ = a2, a6, a7, ba
	F = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch aK {
	case 0:
		E = F
		goto d
	case 1:
		goto g
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return E
e:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = base.B2i32(D == br)
	goto d
k:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	at = bj - bk
	f = 0
	B = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	if B == f {
		c = f
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bl == 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	au = -2
	av = V * -480352335
	if uint32(av) <= 1 {
		goto l
	}
	C = av & au
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	W = int32(uint32(C) >> (uint(aw) % 32))
	X = *(*int32)(unsafe.Add(a, uint32(o+W<<2)))
	if X == 0 {
		c = f
		goto a
	}
	ax = 32 - aw
	if o != 0 {
		goto n
	}
	ay = 0
o:
	az = o + ay<<2
	if C == X&-2 {
		goto p
	}
q:
	aB = -1
	aC = int32(int64(aB<<(uint(ax)%32)) ^ int64(aB))
	aD = aC & (W + 1)
	aE = *(*int32)(unsafe.Add(a, uint32(o+aD<<2)))
	if aE == 0 {
		c = f
		goto a
	}
	Y = 2
	Z = aE
	aa = aD
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == Z&-2 {
		goto s
	}
t:
	aG = (Y + aa) & aC
	aH = *(*int32)(unsafe.Add(a, uint32(o+aG<<2)))
	if aH != 0 {
		Y = Y + 1
		Z = aH
		aa = aG
		goto r
	}
	c = f
a:
	if c != 0 {
		goto u
	}
	aJ = 0
v:
	D = aJ
	goto e
w:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = bh
	goto e
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch bc - 1 {
	case 0:
		goto g
	case 1:
		goto x
	default:
		goto w
	}
y:
	r = l1 + 44
	O = 0
	aW = m.G0
	s = aW - 32
	m.G0 = s
	i = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+292))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+12)))
	if aY != 1 {
		h = O
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+48)))
	if aZ&1 != 0 {
		h = O
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+320))
	if uint32(a0) < uint32(a1) {
		h = O
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+44))
	t = 1
	a2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(t)))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+276))))
	u = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if u != 0 {
		goto z
	}
A:
	a6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(int32(1))))
	h = t
c:
	m.G0 = s + 32
	if h == 0 {
		E = F
		goto d
	}
	goto f
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if aL != 1 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aM == 1 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	ac = aO - aP
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if p == d {
		e = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aQ == 0 {
		e = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ad = -2
	ae = G * -480352335
	if uint32(ae) <= 1 {
		goto B
	}
	q = ae & ad
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	H = int32(uint32(q) >> (uint(af) % 32))
	I = *(*int32)(unsafe.Add(a, uint32(k+H<<2)))
	if I == 0 {
		e = d
		goto b
	}
	ag = 32 - af
	if k != 0 {
		goto D
	}
	ah = 0
E:
	ai = k + ah<<2
	if q == I&-2 {
		goto F
	}
G:
	ak = -1
	al = int32(int64(ak<<(uint(ag)%32)) ^ int64(ak))
	am = al & (H + 1)
	an = *(*int32)(unsafe.Add(a, uint32(k+am<<2)))
	if an == 0 {
		e = d
		goto b
	}
	J = 2
	K = an
	L = am
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == K&-2 {
		goto I
	}
J:
	ap = (J + L) & al
	aq = *(*int32)(unsafe.Add(a, uint32(k+ap<<2)))
	if aq != 0 {
		J = J + 1
		K = aq
		L = ap
		goto H
	}
	e = d
b:
	if e != 0 {
		goto f
	}
	E = F
	goto d
B:
	q = ad
	goto C
D:
	ah = int32(1) << (uint(ag) % 32)
	goto E
h:
	if uint32(ar) < 2 {
		e = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(aT) <= uint32(ac) {
		e = d
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ac<<2)))
	e = aV
	goto b
F:
	aj = ai + H*20
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aR == G {
		ar = I
		N = aj
		goto h
	}
	goto G
I:
	ao = ai + L*20
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aS == G {
		ar = K
		N = ao
		goto h
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn10874(m, j, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, n, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+280)), base.Ui32(int32(1))))
	x = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if x == 0 {
		h = t
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = l - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+128))
	z = 0
	S = x
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(uint32(S-z)>>1) + z
	if uint32(x) <= uint32(j) {
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(a9+j<<2)))
	if A != y {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7090(m, s+12, g+104, j, g+84)
	a = m.M
	b = m.StepsLeft
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	h = base.B2i32(bb != 7)
	goto c
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	v = 0
	P = u
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(uint32(P-v)>>1) + v
	if uint32(u) <= uint32(n) {
		goto L
	}
	g = *(*int32)(unsafe.Add(a, uint32(a3+n<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a4 = base.B2i32(uint32(l) < uint32(w))
	if a4 == 0 {
		goto Q
	}
R:
	if uint32(l) < uint32(w) {
		goto S
	}
	Q = P
T:
	if uint32(l) < uint32(w) {
		goto U
	}
	R = n + 1
V:
	if Q != R {
		v = R
		P = Q
		goto P
	}
	goto A
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(l) < uint32(w+a5) {
		goto M
	}
	goto R
S:
	Q = n
	goto T
U:
	R = v
	goto V
O:
	ba = base.B2i32(uint32(y) < uint32(A))
	if uint32(y) < uint32(A) {
		goto W
	}
	T = S
X:
	if uint32(y) < uint32(A) {
		goto Y
	}
	U = j + 1
Z:
	if T != U {
		z = U
		S = T
		goto N
	}
	h = t
	goto c
W:
	T = j
	goto X
Y:
	U = z
	goto Z
x:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if bd != 1 {
		bg = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		D = bg - 32 | 3
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if be != 1 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	D = bf - 48 | 1
	goto e
l:
	C = au
	goto m
n:
	ay = int32(1) << (uint(ax) % 32)
	goto o
i:
	if uint32(aI) < 2 {
		c = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(bo) <= uint32(at) {
		c = f
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+at<<2)))
	c = bq
	goto a
p:
	aA = az + W*20
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bm == V {
		aI = X
		ab = aA
		goto i
	}
	goto q
s:
	aF = az + aa*20
	bn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bn == V {
		aI = Z
		ab = aF
		goto i
	}
	goto t
u:
	aJ = c | 2
	goto v
}
func Fn2621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, s, f, c, g, h, t, u, v, i, d, j, k, w int32
	var x, y, l, e, n, o, p int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b == 1 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	c = s
f:
	if c != 0 {
		goto g
	}
	g = f
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if uint32(h) <= 19 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if b != 0 {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	d = v
l:
	if d != 0 {
		goto m
	}
	j = i
n:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if uint32(k) < 17 {
		goto c
	}
	switch k - 17 {
	case 0, 1:
		p = 1
		goto d
	case 2:
		goto c
	default:
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = q
	c = 0
	goto f
g:
	g = c
	goto h
i:
	if int32(1)<<(uint(h)%32)&937487 != 0 {
		goto j
	}
	return 1
d:
	return p
c:
	if b != 0 {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
	e = y
p:
	if e != 0 {
		goto q
	}
	n = l
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if 20 <= uint32(o) {
		goto b
	}
	p = base.B2i32(o == 19)
	goto d
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = t
	d = 0
	goto l
m:
	j = d
	goto n
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = w
	e = 0
	goto p
q:
	n = e
	goto r
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, o, d, p, q, r, e, s, t, f, i, j, k, u, v int32
	var l, w, x, c, y, z, A, g int32
	var B int64
	n = l3
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = b - 1
	p = Fn2617(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if p == h {
		g = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn2678(m, d+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if q == 0 {
		g = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(s) <= 27 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = (0-i)&7 + i
	k = j + 28
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(u) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	if j != 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b - 1
	v = Fn2611(m, e, 28)
	a = m.M
	b = m.StepsLeft
	l = v
e:
	if l != 0 {
		c = l
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(x)
	g = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
c:
	y = 1077
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	A = z & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(A)
	B = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = B
	g = c
	goto a
d:
	m.StepsLeft = b - 1
	t = Fn2612(m, e, 28)
	a = m.M
	b = m.StepsLeft
	l = t
	goto e
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, q, r, i, s, t, j, u, f, v, d int32
	var k, w, l, e int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	q = Fn3341(m, l0+936, c+15, h)
	a = m.M
	b = m.StepsLeft
	if q == h {
		e = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = r + i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (s - i) & 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	j = t
c:
	switch j&255 - 8 {
	case 0, 7:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(p+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	j = g
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u + f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (v - f) & 3
	d = 0
	m.StepsLeft = b - 1
	k = Fn2780(m, l0, d, l1, f, d)
	a = m.M
	b = m.StepsLeft
	if k == d {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		e = d
		goto a
	}
	if k == 32 {
		goto e
	}
	l = 1
f:
	e = l
	goto a
e:
	l = 3
	goto f
}
func Fn2930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, q, r, i, s, t, j, u, f, v, d int32
	var k, w, l, e int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	q = Fn3359(m, l0+936, c+15, h)
	a = m.M
	b = m.StepsLeft
	if q == h {
		e = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = r + i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (s - i) & 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	j = t
c:
	switch j&255 - 8 {
	case 0, 7:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(p+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	j = g
	goto c
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = u + f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (v - f) & 3
	d = 0
	m.StepsLeft = b - 1
	k = Fn2906(m, l0, d, l1, f, d)
	a = m.M
	b = m.StepsLeft
	if k == d {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		e = d
		goto a
	}
	if k == 32 {
		goto e
	}
	l = 1
f:
	e = l
	goto a
e:
	l = 3
	goto f
}
func Fn2960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, l, n, o, p, q, j, f, r, s, t, k, u, g int32
	var e, v, w, h, x int32
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = d + 1
	if i < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == o {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	f = c << 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	if r&1 != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(c)
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	if 0 <= k {
		e = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(u+d)+1)))
	if 3 <= uint32(c-131) {
		goto g
	}
	e = g + 3
a:
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = v + (w - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(x) < uint32(h) {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+74)) = uint8(n)
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	p = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = q + 1
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = s + 1
	goto f
g:
	if c == 227 {
		e = g
		goto a
	}
	e = g + 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	goto i
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, i, o, p, q, r, s, j, f, t, u, v, k, l int32
	var w, g, e, x, y, h, z int32
	c = l1
	n = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = d + 2
	if i < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(q-d) <= 1 {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	f = c << 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	if t&1 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = v + d
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	l = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	if 0 <= l {
		e = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(w+d)+1)))
	if 3 <= uint32(c-131) {
		goto g
	}
	e = g + 3
a:
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = x + (y - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(z) < uint32(h) {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+74)) = uint8(p)
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	r = Fn11124(m, l0+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = s + 2
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = u + 1
	goto f
g:
	if c == 227 {
		e = g
		goto a
	}
	e = g + 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	goto i
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, n, o, p, q, r, j, f, s, t, u, k, l, v int32
	var g, e, w, x, h, y int32
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = d + 5
	if i < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p-d) <= 4 {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	f = c << 3
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	if s&1 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = u + d
	*(*int32)(unsafe.Add(a, uint32(k)+1)) = l2
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	l = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	if 0 <= l {
		e = l
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(v+d)+1)))
	if 3 <= uint32(c-131) {
		goto g
	}
	e = g + 3
a:
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = w + (x - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(y) < uint32(h) {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(o)
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	q = Fn11124(m, l0+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = r + 5
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = t + 1
	goto f
g:
	if c == 227 {
		e = g
		goto a
	}
	e = g + 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	goto i
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, d, i, p, q, r, s, t, u, g, v, e, w, x, y int32
	var z, h, j, A, B, C, D, E, k, F, G, l, n, H, c int32
	f = 0
	m.StepsLeft = b - 1
	o = Fn3021(m, l0, l1, f, f)
	a = m.M
	b = m.StepsLeft
	if o == f {
		c = f
		goto a
	}
	if uint32(l2) < 2 {
		c = 1
		goto a
	}
	if l2 != 3 {
		goto b
	}
	e = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	z = Fn3021(m, l0, y, e, e)
	a = m.M
	b = m.StepsLeft
	if z == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = h + 1
	if j < 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == C {
		goto d
	}
	k = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 231
	*(*uint8)(unsafe.Add(a, uint32(F+h))) = uint8(G)
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(n) <= uint32(H) {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = n
	c = l
a:
	m.StepsLeft = b
	return c
b:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	r = Fn3021(m, l0, q, d, d)
	a = m.M
	b = m.StepsLeft
	if r == d {
		c = d
		goto a
	}
	if l3 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
f:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = 0
	m.StepsLeft = b - 1
	v = Fn3021(m, l0, u, g, g)
	a = m.M
	b = m.StepsLeft
	if v == g {
		c = d
		goto a
	}
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+74)) = uint8(B)
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	D = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		c = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = E + 1
	goto e
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, e, u, v, f, g, w, h, x, c, i, y, j, z int32
	var A, k, l, n, B, o, d, C, D, p, E, F, q, G int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if r == 1 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 0 {
		goto b
	}
	e = l0 + 4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if u&2 != 0 {
		goto g
	}
	g = 0
	m.StepsLeft = b - 1
	w = Fn6539(m, l1, e, g)
	a = m.M
	b = m.StepsLeft
	if w == g {
		goto a
	}
b:
	if l2 != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = x
	i = h * 52
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	if y&2 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	k = *(*int32)(unsafe.Add(a, uint32(A)+360))
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
d:
	l = 52
	n = i - l
	if n != 0 {
		c = c + l
		i = n
		goto h
	}
c:
	if l1 == 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B&1 == 0 {
		goto e
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1304)))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1304)) = uint8(D)
	m.StepsLeft = b - 1
	Fn1069(m, l1, 135, o)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if base.B2i32(p < 2)|base.B2i32(p == 3) == o {
		goto j
	}
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+1304)) = uint8(C)
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	if E != 1 {
		goto a
	}
	if l1 != 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	f = *(*int32)(unsafe.Add(a, uint32(v)+360))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	j = 0
	m.StepsLeft = b - 1
	z = Fn6539(m, l1, c, j)
	a = m.M
	b = m.StepsLeft
	if z == j {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 4
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = F + q
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = G - q
	goto a
}
func Fn3198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, B, C, g, c, r, d, D, s, t, j, k, u, l, E, F int32
	var n, v, w, x, o, p, y, q, G, H, h, z, i, e int32
	var A int64
	f = 0
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if B != C {
		e = f
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	g = base.I32_wrap_i64(int64(uint64(A) >> 32))
	c = base.I32_wrap_i64(A)
	r = l1 + 12
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if D&1 != 0 {
		goto c
	}
	if d == 0 {
		i = c
		goto b
	}
	w = g - c
	if uint32(w) <= uint32(g) {
		goto d
	}
	x = 0
e:
	o = c
	p = x
	y = d
	q = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if G != H {
		e = f
		goto a
	}
	h = 1
	z = y - h
	if z != 0 {
		o = o + h
		p = p - h
		y = z
		q = q + h
		goto f
	}
	i = c + d
b:
	e = base.B2i32(uint32(g) <= uint32(i))
a:
	m.StepsLeft = a
	return e
c:
	if d == 0 {
		i = c
		goto b
	}
	s = g - c
	if uint32(s) <= uint32(g) {
		goto g
	}
	t = 0
h:
	j = c
	k = t
	u = d
	l = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		e = f
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != F {
		e = f
		goto a
	}
	n = 1
	v = u - n
	if v != 0 {
		j = j + n
		k = k - n
		u = v
		l = l + 2
		goto i
	}
	i = c + d
	goto b
g:
	t = s
	goto h
d:
	x = w
	goto e
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, C, c, o, i, p, e, q, f, j, r, s, k, D, t, u int32
	var v, w, l, g, n, E, x, y, z, A, B, h int32
	d = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == d {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = -2
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = i * -480352335
	if uint32(p) <= 1 {
		goto d
	}
	e = p & o
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = int32(uint32(e) >> (uint(q) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	if j == 0 {
		h = d
		goto a
	}
	r = 32 - q
	if c != 0 {
		goto f
	}
	s = 0
g:
	k = c + s<<2
	if e == j&-2 {
		goto h
	}
i:
	t = -1
	u = int32(int64(t<<(uint(r)%32)) ^ int64(t))
	v = u & (f + 1)
	w = *(*int32)(unsafe.Add(a, uint32(c+v<<2)))
	if w == 0 {
		h = d
		goto a
	}
	l = 2
	g = v
	n = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == n&-2 {
		goto k
	}
l:
	x = (l + g) & u
	y = *(*int32)(unsafe.Add(a, uint32(c+x<<2)))
	if y != 0 {
		l = l + 1
		g = x
		n = y
		goto j
	}
	h = d
a:
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return 0
d:
	e = o
	goto e
f:
	s = int32(1) << (uint(r) % 32)
	goto g
b:
	if 1 < uint32(A) {
		goto m
	}
	B = 0
n:
	h = B
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(k+f*48)))
	if D == i {
		z = f
		A = j
		goto b
	}
	goto i
k:
	E = *(*int32)(unsafe.Add(a, uint32(k+g*48)))
	if E == i {
		z = g
		A = n
		goto b
	}
	goto l
m:
	B = k + z*48 + 8
	goto n
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, y, c, l, e, h, n, o, i, z, p, q, r, s, j, f int32
	var k, A, t, u, v, w, x, g int32
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == d {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = int32(base.Ui32(int32(1598609732)) >> (uint(l) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	if h == 0 {
		g = d
		goto a
	}
	n = 32 - l
	if c != 0 {
		goto d
	}
	o = 0
e:
	i = c + o<<2
	if h&-2 == 1598609732 {
		goto f
	}
g:
	p = -1
	q = int32(int64(p<<(uint(n)%32)) ^ int64(p))
	r = q & (e + 1)
	s = *(*int32)(unsafe.Add(a, uint32(c+r<<2)))
	if s == 0 {
		g = d
		goto a
	}
	j = 2
	f = r
	k = s
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k&-2 == 1598609732 {
		goto i
	}
j:
	t = (j + f) & q
	u = *(*int32)(unsafe.Add(a, uint32(c+t<<2)))
	if u != 0 {
		j = j + 1
		f = t
		k = u
		goto h
	}
	g = d
a:
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b
	return 0
d:
	o = int32(1) << (uint(n) % 32)
	goto e
b:
	if 1 < uint32(w) {
		goto k
	}
	x = 0
l:
	g = x
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(i+e*48)))
	if z == 25952900 {
		v = e
		w = h
		goto b
	}
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(i+f*48)))
	if A == 25952900 {
		v = f
		w = k
		goto b
	}
	goto j
k:
	x = i + v*48 + 8
	goto l
}
func Fn3228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, j, k, v, w, x, f, l, g, n, y, h, z, A, i int32
	var o, B, p, C, q, r, s, D, E, F, d, G, H, e, I int32
	var t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b - 1
	I = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = I
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	G = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto e
	}
	f = j - 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(l) <= uint32(f) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)+68))
	t = *(*int64)(unsafe.Add(a, uint32(y+f<<3)))
	h = base.I32_wrap_i64(t)
	if uint32(n) <= uint32(h) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+80))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+h*20)+18)))
	if A&4 == 0 {
		goto f
	}
	q = g
	r = n
g:
	s = base.I32_wrap_i64(int64(uint64(t) >> 32))
	if uint32(r) <= uint32(s) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+80))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+s*20)+16)))
	m.StepsLeft = b
	return E
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+80))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	m.StepsLeft = b
	return x
f:
	i = h - 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(o) <= uint32(i) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+i<<2)))))
	C = *(*int32)(unsafe.Add(a, uint32(p)+76))
	q = p
	r = C
	goto g
}
func Fn3244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, C, c, p, D, e, E, j, q, r, s, F, t, G, H int32
	var f, k, u, v, w, I, x, J, K, g, l, y, z, A, L, B int32
	var N, n, O int32
	var h, d int64
	_ = O
	o = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = h
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	c = l0 + 20
	p = 512
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			q = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			r = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = q
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if s != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, s)
				a = m.M
				b = m.StepsLeft
				F = *(*int32)(unsafe.Add(a, uint32(c)))
				t = F
			} else {
				t = r
			}
			if t == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, j)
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
		f = l0 + 28
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			u = 0
			*(*int32)(unsafe.Add(a, uint32(f))) = u
			v = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = u
			w = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if w != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, w)
				a = m.M
				b = m.StepsLeft
				I = *(*int32)(unsafe.Add(a, uint32(f)))
				x = I
			} else {
				x = v
			}
			if x == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, k)
			a = m.M
			b = m.StepsLeft
			J = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if J != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K != 0 {
		g = l0 + 36
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			l = *(*int32)(unsafe.Add(a, uint32(g)))
			y = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			z = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = y
			A = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if A != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, A)
				a = m.M
				b = m.StepsLeft
				L = *(*int32)(unsafe.Add(a, uint32(g)))
				B = L
			} else {
				B = z
			}
			if B == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, l)
			a = m.M
			b = m.StepsLeft
			N = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if N != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i
	if i != 0 {
		O = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 17179869184
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	Fn3234(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l0
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, k, S, t, i, u, aG, l, T, aH, j, n, o, U, v int32
	var aI, h, V, W, w, aJ, X, aK, x, Y, aL, Z, y, aM, aa, ab int32
	var ac, ad, z, aN, ae, aO, af, ag, ah, f, aP, ai, aQ, aj, aR, d int32
	var ak, A, al, p, B, C, D, aS, e, E, am, an, ao, F, G, ap int32
	var aq, H, I, ar, J, K, as, q, L, N, O, at, aT, aU, aV, r int32
	var aW, g, au, aX, av, aw, ax, aY, ay, aZ, a0, az, a1, P, a2, a3 int32
	var Q, a4, aA, a5, a6, aB, a7, R, a8, a9, s, aC, aD, aE int32
	aF = m.G0
	c = aF - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	if uint32(l1) < uint32(l2) {
		goto l
	}
m:
	aE = 1
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return aE
l:
	k = l1
	S = l2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	i = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= i {
		goto p
	}
	d = c + 12
	ak = 0
	A = i & 255
	al = i & 224
	if al == 192 {
		goto q
	}
	if A&240 == 224 {
		goto r
	}
	if A&248 != 240 {
		goto s
	}
	p = 3
	B = 65536
	C = ak
	D = 7
g:
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if p <= aS-e {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e - 1
b:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aV == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = m.G0
	g = aW - 16
	m.G0 = g
	au = r - 1114112
	if uint32(au) <= 4293918719 {
		goto v
	}
	aX = int32(uint32(r)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(aX)
	av = r&1023 | -9216
	aw = g + 12
w:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(av)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax == aY {
		goto x
	}
	az = ax
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*uint16)(unsafe.Add(a, uint32(a1+az<<(uint(P)%32)))) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = a3 + P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	if uint32(au) < 4293918720 {
		s = P
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a4 == Q {
		goto z
	}
	aB = Q
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	*(*uint16)(unsafe.Add(a, uint32(a7+aB<<(uint(R)%32)))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9 + R
	s = R
c:
	m.G0 = g + 16
	if s != 0 {
		goto h
	}
B:
	aE = 0
	goto n
h:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aC) < uint32(aD) {
		k = aC
		S = aD
		goto o
	}
	goto m
u:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if i != 13 {
		l = i
		goto d
	}
	u = 10
	if uint32(S) <= uint32(t) {
		l = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG != 10 {
		l = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 2
	l = u
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T == aH {
		goto C
	}
	ai = T
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(aQ+ai<<(uint(aj)%32)))) = uint16(l)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR + aj
	goto h
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == l0+16 {
		goto E
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto F
	}
	if 536870911 < uint32(n) {
		goto G
	}
	o = 1
	U = n << 2
	h = n<<(uint(o)%32) | base.B2i32(uint32(o) < uint32(o<<(uint(0-base.I32_clz(U-o))%32)-U))
i:
	if l0+16 == j {
		goto H
	}
	ab = 1
	ac = h << (uint(ab) % 32)
	m.StepsLeft = b - 1
	ad = Fn1064(m, j, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ag = ad
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&1 == 0 {
		goto I
	}
	ae = z & -2
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	m.StepsLeft = b - 1
	af = Fn5610(m, aO, 2, ac, j, ae)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		ag = af
		goto j
	}
	f = 0
a:
	if f == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = aP
	goto D
G:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 != 0 {
		goto J
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+74)) = uint8(aI)
	f = 0
	goto a
E:
	h = 64
	goto i
F:
	h = 1
	goto i
J:
	m.StepsLeft = b - 1
	Fn6732(m, v&-2)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
k:
	f = ah
	goto a
H:
	V = h << 1
	m.StepsLeft = b - 1
	W = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto K
	}
	Z = j
	y = W
L:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = aM << 1
	if aa != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	f = 1
	goto a
K:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&1 == 0 {
		goto O
	}
	X = w & -2
	aK = *(*int32)(unsafe.Add(a, uint32(X)+112))
	x = 0
	m.StepsLeft = b - 1
	Y = Fn5610(m, aK, x, V, x, X)
	a = m.M
	b = m.StepsLeft
	if Y == x {
		ah = 0
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aL
	y = Y
	goto L
O:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(aJ)
	f = 0
	goto a
M:
	base.MemoryCopy(m, y, Z, aa)
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	ah = ab
	goto k
I:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(aN)
	f = 0
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = O + (p ^ -1)
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU - 1
	goto b
q:
	p = 1
	B = 128
	C = ak
	D = 31
	goto g
r:
	p = 2
	B = 2048
	C = 1
	D = 15
	goto g
e:
	if base.B2i32(base.B2i32(N&32736 != 864)&base.B2i32(uint32(L) <= 1114111) == 0)|base.B2i32(uint32(q) < uint32(B)) != 0 {
		goto P
	}
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(at)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(at)
	goto b
Q:
	as = H << 6
	q = as | ar&63
	L = as
	N = H
	O = I
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = K + J
	goto b
R:
	an = A & D
	ao = an << 6
	F = ao | am&63
	if al == 192 {
		goto S
	}
	G = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -65 < ap {
		J = G
		K = -3
		goto f
	}
	aq = F << 6
	H = aq | ap&63
	if C != 0 {
		goto T
	}
	I = e + 3
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if ar <= -65 {
		goto Q
	}
	J = I
	K = -4
	goto f
t:
	E = e + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	am = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if am < -64 {
		goto R
	}
	J = E
	K = -2
	goto f
S:
	q = F
	L = ao
	N = an
	O = E
	goto e
T:
	q = H
	L = aq
	N = F
	O = G
	goto e
v:
	av = r
	aw = g + 14
	goto w
x:
	ay = 0
	m.StepsLeft = b - 1
	aZ = Fn2167(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aZ == ay {
		s = ay
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = a0
	goto y
z:
	aA = 0
	m.StepsLeft = b - 1
	a5 = Fn2167(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if a5 == aA {
		s = aA
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = a6
	goto A
}
func Fn3426(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, d, H, I, e, q, f, r, s, t, h, u, v, w, J, K int32
	var L, b, N, O, x, k, P, Q, i, l, y, z, g, A, B, R int32
	var S, C, D, n, j, E, T, U, F, o, p, V int32
	G = m.G0
	d = G - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = H | I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	if e != 0 {
		goto f
	}
	q = -1
g:
	if e&1 != 0 {
		goto h
	}
	f = q
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	if 17 < uint32(f) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	if r == 0 {
		goto j
	}
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+152)), uint32(L))
	b = d + 12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if N != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = base.I32_ctz(e)
	goto g
h:
	f = 0
	goto i
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return
j:
	if f == 17 {
		goto a
	}
	s = int32(-2) << (uint(f) % 32) & e
	if s == 0 {
		goto a
	}
	t = base.I32_ctz(s)
	if 17 < uint32(t) {
		goto a
	}
	h = t
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+h<<2)))
	if u != 0 {
		J = 1
		*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(J)
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
		goto d
	}
	if h == 17 {
		goto a
	}
	v = int32(-2) << (uint(h) % 32) & e
	if v == 0 {
		goto a
	}
	w = base.I32_ctz(v)
	if uint32(w) <= 17 {
		h = w
		goto l
	}
	goto a
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if V != 0 {
		goto d
	}
	goto a
b:
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto b
e:
	p = -1
	goto c
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if x&1 != 0 {
		goto n
	}
	k = x & -2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k != 0 {
		goto b
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 18 {
		goto b
	}
	if uint32(i) < 32 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn10874(m, int32(uint32(i)>>5), 1)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = 0
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	y = -1
	z = l & (y << (uint(i) % 32))
	if z != 0 {
		goto q
	}
	g = y
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if 17 < uint32(g) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+g<<2)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if B != 0 {
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(S)
	C = 18
	if g == 17 {
		p = C
		goto c
	}
	D = int32(-2) << (uint(g) % 32) & l
	if D == 0 {
		goto e
	}
	n = base.I32_ctz(D)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if 17 < uint32(n) {
		goto b
	}
	j = n
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(A+j<<2)))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if E != 0 {
		goto b
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(U)
	if j == 17 {
		p = C
		goto c
	}
	F = int32(-2) << (uint(j) % 32) & l
	if F == 0 {
		goto e
	}
	o = base.I32_ctz(F)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if uint32(o) <= 17 {
		j = o
		goto s
	}
	goto b
q:
	g = base.I32_ctz(z)
	goto r
}
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, H, v, c, aA, I, aB, i, d, w, J, K, j, k, aC int32
	var L, aD, N, O, P, Q, x, R, S, T, y, l, U, z, aE, V int32
	var aF, W, X, Y, Z, e, aG, aa, A, aH, ab, aI, n, B, ac, ad int32
	var ae, af, aJ, o, f, C, ag, ah, p, q, aK, ai, aL, aj, ak, al int32
	var am, D, an, ao, ap, E, r, aq, F, aM, ar, aN, as, at, au, av int32
	var g, aO, aw, G, aP, ax, ay, aQ, s, aR, az, aS, t, aT int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != u {
		goto g
	}
	ad = u
	ae = h
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == aJ {
		goto i
	}
	aw = af
j:
	G = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	if G != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(l1)))
		ax = aP + G<<3
		*(*int32)(unsafe.Add(a, uint32(ax-4))) = ad
		*(*int32)(unsafe.Add(a, uint32(ax-8))) = ae
		m.StepsLeft = b
		return 1
	}
	az = 0
	aS = m.G0
	t = aS - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	m.StepsLeft = b - 1
	aT = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aT
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = 0
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	m.StepsLeft = b - 1
	aR = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aR
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = u
	v = h
	c = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA == 44 {
		goto m
	}
	n = H
	B = v
n:
	ac = c + 1
	if ac != n {
		H = n
		v = B
		c = ac
		goto l
	}
	ad = n
	ae = B
	goto h
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == aB {
		goto o
	}
	aa = I
p:
	A = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	if A == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aH + A<<3
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = c
	*(*int32)(unsafe.Add(a, uint32(ab-8))) = v
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aI
	B = c + 1
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 8 {
		goto q
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J != 0 {
		goto s
	}
t:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	e = P
a:
	if e == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = aG
	goto p
c:
	e = Z
	goto a
d:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Z = 1
	goto c
v:
	x = 1
	R = 0
	S = d << 4
	T = d<<(uint(x)%32) | base.B2i32(7 < uint32(x<<(uint(R-base.I32_clz(S-x))%32)-S))
	m.StepsLeft = b - 1
	y = Fn1061(m, T<<3)
	a = m.M
	b = m.StepsLeft
	if y == R {
		Z = 0
		goto c
	}
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = l + y
	z = l + i
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	V = 4
	aF = *(*int32)(unsafe.Add(a, uint32(z+V)))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = aF
	W = 8
	if uint32(z+W) < uint32(i+d<<3) {
		l = l + W
		goto w
	}
	X = y
	Y = T
	goto d
x:
	m.StepsLeft = b - 1
	Q = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		X = Q
		Y = 1
		goto d
	}
	e = 0
	goto a
q:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto x
	}
	if uint32(d) < 134217728 {
		goto v
	}
	e = 0
	goto a
r:
	e = 0
	goto a
s:
	K = 8
	j = w
	k = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	L = 4
	aD = *(*int32)(unsafe.Add(a, uint32(k+L)))
	*(*int32)(unsafe.Add(a, uint32(j+L))) = aD
	N = 8
	O = k + N
	if uint32(O) < uint32(J<<3+K) {
		j = j + N
		k = O
		goto y
	}
	goto t
u:
	m.StepsLeft = b
	return 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 8 {
		goto z
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag != 0 {
		goto B
	}
C:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	g = al
b:
	if g == 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = aO
	goto j
e:
	g = av
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	av = 1
	goto e
E:
	D = 1
	an = 0
	ao = f << 4
	ap = f<<(uint(D)%32) | base.B2i32(7 < uint32(D<<(uint(an-base.I32_clz(ao-D))%32)-ao))
	m.StepsLeft = b - 1
	E = Fn1061(m, ap<<3)
	a = m.M
	b = m.StepsLeft
	if E == an {
		av = 0
		goto e
	}
	r = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = r + E
	F = r + o
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM
	ar = 4
	aN = *(*int32)(unsafe.Add(a, uint32(F+ar)))
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = aN
	as = 8
	if uint32(F+as) < uint32(o+f<<3) {
		r = r + as
		goto F
	}
	at = E
	au = ap
	goto f
G:
	m.StepsLeft = b - 1
	am = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		at = am
		au = 1
		goto f
	}
	g = 0
	goto b
z:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto G
	}
	if uint32(f) < 134217728 {
		goto E
	}
	g = 0
	goto b
A:
	g = 0
	goto b
B:
	ah = 8
	p = C
	q = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	ai = 4
	aL = *(*int32)(unsafe.Add(a, uint32(q+ai)))
	*(*int32)(unsafe.Add(a, uint32(p+ai))) = aL
	aj = 8
	ak = q + aj
	if uint32(ak) < uint32(ag<<3+ah) {
		p = p + aj
		q = ak
		goto H
	}
	goto C
D:
	m.StepsLeft = b
	return 0
}
func Fn3494(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, p, q, r, d, s, i, j, f, k, g, t, c, l, u int32
	var v, w, n, x, y, z, o, A, B int32
	_, _, _, _ = r, w, z, B
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		h = 0
		if base.B2i32(e == l0+72)|base.B2i32(e == h) == h {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			r = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(q<<2)))
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d != 0 {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
			i = 32 - s
			j = int32(1) << (uint(i) % 32)
			f = j << 2
			k = j
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				t = *(*int32)(unsafe.Add(a, uint32(d+g)))
				if uint32(t) < 2 {
				} else {
					c = d + f
					l = *(*int32)(unsafe.Add(a, uint32(c+44)))
					switch l {
					case 0, 4:
					default:
						u = *(*int32)(unsafe.Add(a, uint32(c+40)))
						v = *(*int32)(unsafe.Add(a, uint32(c+52)))
						w = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u)+48)), base.Ui32(v<<2)))
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					}
					n = *(*int32)(unsafe.Add(a, uint32(c+24)))
					if n == 0 {
					} else {
						x = *(*int32)(unsafe.Add(a, uint32(c+8)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
						z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+48)), base.Ui32(int32(12)<<(uint(32-y)%32))))
						m.StepsLeft = b - 1
						Fn1062(m, n)
						a = m.M
						b = m.StepsLeft
					}
				}
				o = k - 1
				if o != 0 {
					f = f + 56
					k = o
					g = g + 4
					continue
				}
				break
				break
			}
			A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			B = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+48)), base.Ui32(int32(60)<<(uint(i)%32))))
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3530(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, P, Q, r, s, t, i, R, S, T, U, u, v, j, V, w int32
	var W, X, Y, Z, k, c, x, d, y, z, aa, A, ab, B, C, f int32
	var g, D, E, ac, ad, F, ae, G, af, l, h, H, I, e, n, J int32
	var K, L, ag, o, ah, p, N, ai, O, aj, ak int32
	_, _, _ = S, W, ah
	q = l1 & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	r = int32(uint32(l1) >> 3)
	s = int32(1) << (uint(r) % 32)
	t = q - -64
	i = t + int32(uint32(l1)>>6)&16380 - 256
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if s&R != 0 {
		goto a
	}
	if Q == 2 {
		goto c
	}
	u = 1
	v = r&131071 + u
	j = t + int32(uint32(v)>>3)&32764 - 256
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	w = u << (uint(v) % 32)
	if V&w != 0 {
		goto a
	}
	W = 0
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	Y = int32(int64(X) | int64(w))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(Y))
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(Z) < uint32(k+1) {
		goto e
	}
	F = k
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(ae+F<<2))) = l1 | G
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af + G
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	S = 0
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	U = int32(int64(T) | int64(s))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(U))
	goto d
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = h + 5352
	m.StepsLeft = b - 1
	I = Fn1044(m, H)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto h
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aj+40))) = I
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0 + 36
	x = 1
	d = x << (uint(0-base.I32_clz(k)) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == y {
		f = d
		g = x
		goto b
	}
	z = 0
	if 1073741823 < uint32(d) {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	A = Fn1064(m, aa, d<<2)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(B) {
		goto k
	}
	C = d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	f = d
	g = 1
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = f - D
	if E != 0 {
		goto m
	}
n:
	if g == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = ad
	goto f
i:
	f = y
	g = z
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ab
	g = z
	goto b
k:
	C = B
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, ac+D<<2, int32(159), E)
	goto n
o:
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak+40))) = O
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1 & -4096
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n&2 == 0 {
		goto p
	}
	o = n
q:
	ah = base.B2i32(l == 2)
	if l == 2 {
		goto r
	}
	p = 8
s:
	if o&p == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	O = Fn1046(m, H)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto o
	}
	goto a
p:
	J = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	K = n | 2
	if J != 0 {
		goto v
	}
	L = K
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+3456)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = ag
	goto q
v:
	L = int32(uint32(J)>>8)&16777200 | K&15
	goto w
r:
	p = 4
	goto s
t:
	if l == 2 {
		goto x
	}
	N = -9
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o&N | p
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3460)) = uint8(ai)
	goto u
x:
	N = -5
	goto y
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, u, i, j, k, l, v, w, d, n, o, p, q, e int32
	var x, y, z, A, r, s, f, B, t, C, D, E int32
	_, _ = y, C
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto a
	}
	h = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto c
	}
	k = base.B2i32(i == 3)
d:
	if k != 1 {
		goto a
	}
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == l {
		goto e
	}
	d = l
	n = g
f:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	e = q + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if p&x != 0 {
		goto b
	}
	if j == 2 {
		goto g
	}
	r = 1
	s = o&131071 + r
	f = q + int32(uint32(s)>>3)&32764 - 256
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	t = r << (uint(s) % 32)
	if B&t != 0 {
		goto b
	}
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	E = int32(int64(D) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(E))
h:
	m.StepsLeft = b - 1
	Fn3540(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
a:
	m.StepsLeft = b
	return 1
c:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	n = w
	goto f
g:
	y = 0
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	A = int32(int64(z) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(A))
	goto h
}
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, P, p, q, r, s, Q, R, f, t, u, v, w, g int32
	var S, T, U, V, x, y, h, W, z, X, Y, Z, aa, d, A, B int32
	var C, i, ab, ac, ad, ae, D, E, j, af, F, ag, ah, ai, aj, G int32
	var H, ak, e, al, I, J, K, k, am, an, ao, ap, L, N, l, aq int32
	var O, ar, as, at int32
	_, _, _, _, _, _ = T, X, ac, ag, an, ar
	n = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == n {
		goto b
	}
	o = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(o)+32))
	p = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if q == 2 {
		goto d
	}
	r = base.B2i32(p == 3)
e:
	if r != 1 {
		goto b
	}
	s = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q == s {
		goto f
	}
	f = s
	t = n
g:
	u = int32(uint32(c) >> 3)
	v = int32(1) << (uint(u) % 32)
	w = o - -64
	g = w + int32(uint32(c)>>6)&16380 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if v&S != 0 {
		goto a
	}
	if q == 2 {
		goto h
	}
	x = 1
	y = u&131071 + x
	h = w + int32(uint32(y)>>3)&32764 - 256
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	z = x << (uint(y) % 32)
	if W&z != 0 {
		goto a
	}
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	Z = int32(int64(Y) | int64(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(Z))
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(uint32(d) >> 3)
	B = int32(1) << (uint(A) % 32)
	C = d&-1048576 | 64
	i = C + int32(uint32(d)>>6)&16380 - 256
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if B&ab != 0 {
		goto c
	}
	if aa == 2 {
		goto j
	}
	D = 1
	E = A&131071 + D
	j = C + int32(uint32(E)>>3)&32764 - 256
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	F = D << (uint(E) % 32)
	if af&F != 0 {
		goto c
	}
	ag = 0
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ai = int32(int64(ah) | int64(F))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ai))
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if G != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(H) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, H)
	a = m.M
	b = m.StepsLeft
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	I = int32(uint32(e) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = e&-1048576 | 64
	k = K + int32(uint32(e)>>6)&16380 - 256
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if J&am != 0 {
		goto a
	}
	if al == 2 {
		goto n
	}
	L = 1
	N = I&131071 + L
	l = K + int32(uint32(N)>>3)&32764 - 256
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	O = L << (uint(N) % 32)
	if aq&O != 0 {
		goto a
	}
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	at = int32(int64(as) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(at))
o:
	m.StepsLeft = b - 1
	Fn3548(m, l0, e)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = t
b:
	m.StepsLeft = b
	return 1
d:
	r = base.B2i32(int32(1)<<(uint(p)%32)&140 != 0)
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	t = R
	goto g
h:
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	V = int32(int64(U) | int64(v))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(V))
	goto i
j:
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	ae = int32(int64(ad) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(ae))
	goto k
l:
	m.StepsLeft = b - 1
	Fn3530(m, l0, G)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	an = 0
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	ap = int32(int64(ao) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(ap))
	goto o
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, u, i, j, k, l, v, w, d, n, o, p, q, e int32
	var x, y, z, A, r, s, f, B, t, C, D, E int32
	_, _ = y, C
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto a
	}
	h = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto c
	}
	k = base.B2i32(i == 3)
d:
	if k != 1 {
		goto a
	}
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == l {
		goto e
	}
	d = l
	n = g
f:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	e = q + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if p&x != 0 {
		goto b
	}
	if j == 2 {
		goto g
	}
	r = 1
	s = o&131071 + r
	f = q + int32(uint32(s)>>3)&32764 - 256
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	t = r << (uint(s) % 32)
	if B&t != 0 {
		goto b
	}
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	E = int32(int64(D) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(E))
h:
	m.StepsLeft = b - 1
	Fn3548(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
a:
	m.StepsLeft = b
	return 1
c:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	n = w
	goto f
g:
	y = 0
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	A = int32(int64(z) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(A))
	goto h
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, u, g, h, i, j, v, w, d, k, l, n, o, p int32
	var x, y, q, r, s, z, t, A int32
	_, _ = y, A
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == e {
		goto a
	}
	f = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto c
	}
	i = base.B2i32(g == 3)
d:
	if i != 1 {
		goto a
	}
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == j {
		goto e
	}
	d = j
	k = e
f:
	l = int32(uint32(c) >> 3)
	n = int32(1) << (uint(l) % 32)
	o = f - -64
	p = o + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if n&x != 0 {
		goto b
	}
	if h == 2 {
		goto g
	}
	q = 1
	r = l&131071 + q
	s = o + int32(uint32(r)>>3)&32764 - 256
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	t = q << (uint(r) % 32)
	if z&t != 0 {
		goto b
	}
	A = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t)))
h:
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
a:
	m.StepsLeft = b
	return 1
c:
	i = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	k = w
	goto f
g:
	y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(n)))
	goto h
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, P, i, j, k, l, Q, R, f, n, o, p, q, r int32
	var S, T, s, t, u, U, v, V, W, d, w, x, y, z, X, Y int32
	var A, B, C, Z, D, aa, ab, E, F, ac, e, ad, G, H, I, J int32
	var ae, af, K, L, N, ag, O, ah int32
	_, _, _, _, _, _ = T, V, Y, aa, af, ah
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto b
	}
	h = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto d
	}
	k = base.B2i32(i == 3)
e:
	if k != 1 {
		goto b
	}
	l = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q == l {
		goto f
	}
	f = l
	n = g
g:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	r = q + int32(uint32(c)>>6)&16380 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if p&S != 0 {
		goto a
	}
	if j == 2 {
		goto h
	}
	s = 1
	t = o&131071 + s
	u = q + int32(uint32(t)>>3)&32764 - 256
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	v = s << (uint(t) % 32)
	if U&v != 0 {
		goto a
	}
	V = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v)))
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(uint32(d) >> 3)
	x = int32(1) << (uint(w) % 32)
	y = d&-1048576 | 64
	z = y + int32(uint32(d)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if x&X != 0 {
		goto c
	}
	if W == 2 {
		goto j
	}
	A = 1
	B = w&131071 + A
	C = y + int32(uint32(B)>>3)&32764 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	D = A << (uint(B) % 32)
	if Z&D != 0 {
		goto c
	}
	aa = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D)))
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if E != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(F) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, F)
	a = m.M
	b = m.StepsLeft
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	G = int32(uint32(e) >> 3)
	H = int32(1) << (uint(G) % 32)
	I = e&-1048576 | 64
	J = I + int32(uint32(e)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if H&ae != 0 {
		goto a
	}
	if ad == 2 {
		goto n
	}
	K = 1
	L = G&131071 + K
	N = I + int32(uint32(L)>>3)&32764 - 256
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	O = K << (uint(L) % 32)
	if ag&O != 0 {
		goto a
	}
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O)))
o:
	m.StepsLeft = b - 1
	Fn3549(m, l0, e)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = n
b:
	m.StepsLeft = b
	return 1
d:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	n = R
	goto g
h:
	T = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(p)))
	goto i
j:
	Y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(x)))
	goto k
l:
	m.StepsLeft = b - 1
	Fn3538(m, l0, E)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	af = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(H)))
	goto o
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, u, g, h, i, j, v, w, d, k, l, n, o, p int32
	var x, y, q, r, s, z, t, A int32
	_, _ = y, A
	e = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == e {
		goto a
	}
	f = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto c
	}
	i = base.B2i32(g == 3)
d:
	if i != 1 {
		goto a
	}
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == j {
		goto e
	}
	d = j
	k = e
f:
	l = int32(uint32(c) >> 3)
	n = int32(1) << (uint(l) % 32)
	o = f - -64
	p = o + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if n&x != 0 {
		goto b
	}
	if h == 2 {
		goto g
	}
	q = 1
	r = l&131071 + q
	s = o + int32(uint32(r)>>3)&32764 - 256
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	t = q << (uint(r) % 32)
	if z&t != 0 {
		goto b
	}
	A = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t)))
h:
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
a:
	m.StepsLeft = b
	return 1
c:
	i = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	k = w
	goto f
g:
	y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(n)))
	goto h
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, P, i, j, k, l, Q, R, f, n, o, p, q, r int32
	var S, T, s, t, u, U, v, V, W, d, w, x, y, z, X, Y int32
	var A, B, C, Z, D, aa, ab, E, F, ac, e, ad, G, H, I, J int32
	var ae, af, K, L, N, ag, O, ah int32
	_, _, _, _, _, _ = T, V, Y, aa, af, ah
	g = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == g {
		goto b
	}
	h = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto d
	}
	k = base.B2i32(i == 3)
e:
	if k != 1 {
		goto b
	}
	l = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q == l {
		goto f
	}
	f = l
	n = g
g:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	r = q + int32(uint32(c)>>6)&16380 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if p&S != 0 {
		goto a
	}
	if j == 2 {
		goto h
	}
	s = 1
	t = o&131071 + s
	u = q + int32(uint32(t)>>3)&32764 - 256
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	v = s << (uint(t) % 32)
	if U&v != 0 {
		goto a
	}
	V = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v)))
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(uint32(d) >> 3)
	x = int32(1) << (uint(w) % 32)
	y = d&-1048576 | 64
	z = y + int32(uint32(d)>>6)&16380 - 256
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if x&X != 0 {
		goto c
	}
	if W == 2 {
		goto j
	}
	A = 1
	B = w&131071 + A
	C = y + int32(uint32(B)>>3)&32764 - 256
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	D = A << (uint(B) % 32)
	if Z&D != 0 {
		goto c
	}
	aa = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D)))
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if E != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(F) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, F)
	a = m.M
	b = m.StepsLeft
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	G = int32(uint32(e) >> 3)
	H = int32(1) << (uint(G) % 32)
	I = e&-1048576 | 64
	J = I + int32(uint32(e)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if H&ae != 0 {
		goto a
	}
	if ad == 2 {
		goto n
	}
	K = 1
	L = G&131071 + K
	N = I + int32(uint32(L)>>3)&32764 - 256
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	O = K << (uint(L) % 32)
	if ag&O != 0 {
		goto a
	}
	ah = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O)))
o:
	m.StepsLeft = b - 1
	Fn3549(m, l0, e)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = n
b:
	m.StepsLeft = b
	return 1
d:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	n = R
	goto g
h:
	T = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(p)))
	goto i
j:
	Y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(x)))
	goto k
l:
	m.StepsLeft = b - 1
	Fn3538(m, l0, E)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	af = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(H)))
	goto o
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, u, g, h, i, j, v, w, d, k, l, n, o, p int32
	var x, y, q, r, s, z, t, A int32
	_, _ = y, A
	e = 0
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == e {
		goto a
	}
	f = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	g = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h == 2 {
		goto c
	}
	i = base.B2i32(g == 3)
d:
	if i != 1 {
		goto a
	}
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == j {
		goto e
	}
	d = j
	k = e
f:
	l = int32(uint32(c) >> 3)
	n = int32(1) << (uint(l) % 32)
	o = f - -64
	p = o + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if n&x != 0 {
		goto b
	}
	if h == 2 {
		goto g
	}
	q = 1
	r = l&131071 + q
	s = o + int32(uint32(r)>>3)&32764 - 256
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	t = q << (uint(r) % 32)
	if z&t != 0 {
		goto b
	}
	A = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(t)))
h:
	m.StepsLeft = b - 1
	Fn3549(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
a:
	m.StepsLeft = b
	return 1
c:
	i = base.B2i32(int32(1)<<(uint(g)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	k = w
	goto f
g:
	y = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(n)))
	goto h
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, u, i, j, k, l, v, w, d, n, o, p, q, e int32
	var x, y, z, A, r, s, f, B, t, C, D, E int32
	_, _ = y, C
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto a
	}
	h = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto c
	}
	k = base.B2i32(i == 3)
d:
	if k != 1 {
		goto a
	}
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == l {
		goto e
	}
	d = l
	n = g
f:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	e = q + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if p&x != 0 {
		goto b
	}
	if j == 2 {
		goto g
	}
	r = 1
	s = o&131071 + r
	f = q + int32(uint32(s)>>3)&32764 - 256
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	t = r << (uint(s) % 32)
	if B&t != 0 {
		goto b
	}
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	E = int32(int64(D) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(E))
h:
	m.StepsLeft = b - 1
	Fn3556(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
a:
	m.StepsLeft = b
	return 1
c:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	n = w
	goto f
g:
	y = 0
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	A = int32(int64(z) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(A))
	goto h
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, P, p, q, r, s, Q, R, f, t, u, v, w, g int32
	var S, T, U, V, x, y, h, W, z, X, Y, Z, aa, d, A, B int32
	var C, i, ab, ac, ad, ae, D, E, j, af, F, ag, ah, ai, aj, G int32
	var H, ak, e, al, I, J, K, k, am, an, ao, ap, L, N, l, aq int32
	var O, ar, as, at int32
	_, _, _, _, _, _ = T, X, ac, ag, an, ar
	n = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == n {
		goto b
	}
	o = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(o)+32))
	p = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if q == 2 {
		goto d
	}
	r = base.B2i32(p == 3)
e:
	if r != 1 {
		goto b
	}
	s = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Q == s {
		goto f
	}
	f = s
	t = n
g:
	u = int32(uint32(c) >> 3)
	v = int32(1) << (uint(u) % 32)
	w = o - -64
	g = w + int32(uint32(c)>>6)&16380 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if v&S != 0 {
		goto a
	}
	if q == 2 {
		goto h
	}
	x = 1
	y = u&131071 + x
	h = w + int32(uint32(y)>>3)&32764 - 256
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	z = x << (uint(y) % 32)
	if W&z != 0 {
		goto a
	}
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	Z = int32(int64(Y) | int64(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(Z))
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(uint32(d) >> 3)
	B = int32(1) << (uint(A) % 32)
	C = d&-1048576 | 64
	i = C + int32(uint32(d)>>6)&16380 - 256
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if B&ab != 0 {
		goto c
	}
	if aa == 2 {
		goto j
	}
	D = 1
	E = A&131071 + D
	j = C + int32(uint32(E)>>3)&32764 - 256
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	F = D << (uint(E) % 32)
	if af&F != 0 {
		goto c
	}
	ag = 0
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	ai = int32(int64(ah) | int64(F))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ai))
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if G != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(H) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, H)
	a = m.M
	b = m.StepsLeft
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	I = int32(uint32(e) >> 3)
	J = int32(1) << (uint(I) % 32)
	K = e&-1048576 | 64
	k = K + int32(uint32(e)>>6)&16380 - 256
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if J&am != 0 {
		goto a
	}
	if al == 2 {
		goto n
	}
	L = 1
	N = I&131071 + L
	l = K + int32(uint32(N)>>3)&32764 - 256
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	O = L << (uint(N) % 32)
	if aq&O != 0 {
		goto a
	}
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	at = int32(int64(as) | int64(O))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(at))
o:
	m.StepsLeft = b - 1
	Fn3558(m, l0, e)
	a = m.M
	b = m.StepsLeft
a:
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = t
b:
	m.StepsLeft = b
	return 1
d:
	r = base.B2i32(int32(1)<<(uint(p)%32)&140 != 0)
	goto e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	t = R
	goto g
h:
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	V = int32(int64(U) | int64(v))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(V))
	goto i
j:
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	ae = int32(int64(ad) | int64(B))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(ae))
	goto k
l:
	m.StepsLeft = b - 1
	Fn3530(m, l0, G)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	an = 0
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	ap = int32(int64(ao) | int64(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(ap))
	goto o
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, u, i, j, k, l, v, w, d, n, o, p, q, e int32
	var x, y, z, A, r, s, f, B, t, C, D, E int32
	_, _ = y, C
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto a
	}
	h = c & -1048576
	u = *(*int32)(unsafe.Add(a, uint32(h)+32))
	i = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if j == 2 {
		goto c
	}
	k = base.B2i32(i == 3)
d:
	if k != 1 {
		goto a
	}
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == l {
		goto e
	}
	d = l
	n = g
f:
	o = int32(uint32(c) >> 3)
	p = int32(1) << (uint(o) % 32)
	q = h - -64
	e = q + int32(uint32(c)>>6)&16380 - 256
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if p&x != 0 {
		goto b
	}
	if j == 2 {
		goto g
	}
	r = 1
	s = o&131071 + r
	f = q + int32(uint32(s)>>3)&32764 - 256
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	t = r << (uint(s) % 32)
	if B&t != 0 {
		goto b
	}
	C = 0
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	E = int32(int64(D) | int64(t))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(E))
h:
	m.StepsLeft = b - 1
	Fn3558(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
a:
	m.StepsLeft = b
	return 1
c:
	k = base.B2i32(int32(1)<<(uint(i)%32)&140 != 0)
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	d = l0
	n = w
	goto f
g:
	y = 0
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	A = int32(int64(z) | int64(p))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(A))
	goto h
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, g, ax, C, h, ay, D, E, az, aA, aB, aC, aD, aE, n, o int32
	var d, F, G, aF, aG, H, I, aH, J, K, L, f, aI, N, O, aJ int32
	var aK, aL, aM, aN, aO, p, i, j, c, P, Q, aP, R, aQ, S, q int32
	var r, T, s, U, V, aR, aS, W, X, Y, Z, aa, t, ab, ac, k int32
	var ad, ae, l, u, af, ag, v, ah, ai, aj, w, ak, x, y, z, aT int32
	var al, am, an, ao, ap, aU, aq, ar, aV, aW, as, aX, at, aY, au, aZ int32
	var a0, a1, a2, a3, A, av, a4, a5, a6, B, a7, a8, e int32
	_ = a7
	aw = m.G0
	g = aw - 16
	m.G0 = g
	ax = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if ax == 0 {
		goto h
	}
	d = (l3 + 7) & -8
	if 1024 < uint32(d) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = F + d
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(G) {
		goto i
	}
	J = F
	K = G
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	e = J
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	C = Fn1061(m, l3)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		e = C
		goto a
	}
	h = 0
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if D != az {
		n = h
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(D)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if aB != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, E+832)
	a = m.M
	b = m.StepsLeft
	switch h {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = o
	goto a
c:
	o = n
	goto d
k:
	m.StepsLeft = b - 1
	aE = Fn1061(m, l3)
	a = m.M
	b = m.StepsLeft
	n = aE
	goto c
m:
	m.StepsLeft = b - 1
	aD = Fn1064(m, h, l3)
	a = m.M
	b = m.StepsLeft
	o = aD
	goto d
l:
	m.StepsLeft = b - 1
	aC = Fn1063(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	o = aC
	goto d
b:
	m.StepsLeft = b - 1
	L = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto n
	}
	j = L
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	c = l0 + 40
	P = g + 12
	Q = 0
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = 32 - S
	r = int32(1) << (uint(q) % 32)
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		goto p
	}
	s = Q
q:
	if uint32(int32(uint32(s*3)>>2)) <= uint32(R+aQ) {
		goto r
	}
	Y = S
	Z = q
	aa = r
	t = T
s:
	ab = -2
	ac = aP * -480352335
	if uint32(ac) <= 1 {
		goto t
	}
	k = ac & ab
u:
	ad = int32(uint32(k) >> (uint(Y) % 32))
	ae = 2
	l = t + ad<<(uint(ae)%32)
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(u) < uint32(ae) {
		goto v
	}
	ag = -1
	v = 1
	ah = l
	ai = ad
	aj = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj | w
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = (v + ai) & int32(int64(ag<<(uint(Z)%32))^int64(ag))
	y = ak + x<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(w) < uint32(z) {
		v = v + w
		ah = y
		ai = x
		aj = z
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	al = 2
	am = y
	an = z
	ao = ak + int32(1)<<(uint(32-aT)%32)<<(uint(al)%32) + x<<(uint(al)%32)
x:
	ap = 1
	if an == ap {
		goto y
	}
	ar = k
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = ar
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW + 1
	as = ap
A:
	if as != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
i:
	m.StepsLeft = b - 1
	aG = Fn3680(m, l0)
	a = m.M
	b = m.StepsLeft
	if aG != 99 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = H + d
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(I) {
		goto b
	}
	J = H
	K = I
	goto j
n:
	f = 0
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if N != aJ {
		p = f
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if aL != 0 {
		p = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, O+832)
	a = m.M
	b = m.StepsLeft
	switch f {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == 0 {
		e = f
		goto a
	}
	j = i
	goto o
e:
	i = p
	goto f
C:
	m.StepsLeft = b - 1
	aO = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	p = aO
	goto e
E:
	m.StepsLeft = b - 1
	aN = Fn1064(m, f, d)
	a = m.M
	b = m.StepsLeft
	i = aN
	goto f
D:
	m.StepsLeft = b - 1
	aM = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	i = aM
	goto f
p:
	s = r
	goto q
r:
	U = 2
	if uint32(R) < uint32(int32(uint32(s)>>(uint(U)%32))) {
		goto F
	}
	V = r
G:
	m.StepsLeft = b - 1
	aR = Fn1135(m, c, V)
	a = m.M
	b = m.StepsLeft
	if aR == 2 {
		as = Q
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = 32 - W
	Y = W
	Z = X
	aa = int32(1) << (uint(X) % 32)
	t = aS
	goto s
F:
	V = U << (uint(q) % 32)
	goto G
t:
	k = ab
	goto u
v:
	if t != 0 {
		goto H
	}
	af = 0
I:
	am = l
	an = u
	ao = l + af<<2
	goto x
H:
	af = aa
	goto I
y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU - aq
	ar = k | aq
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	at = aX + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = at
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(aY<<3) < uint32(at) {
		goto J
	}
K:
	e = j
	goto a
J:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+968))
	if a0 == 3 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if a1 != 99 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = a3 - 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(av) <= uint32(A) {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+A<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 - -1048576
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	B = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	a7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B)+1260)), base.Ui32(int32(1))))
	a8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+1276)), uint32(a8))
	m.StepsLeft = b - 1
	Fn7353(m, B)
	a = m.M
	b = m.StepsLeft
g:
	goto K
L:
	m.StepsLeft = b - 1
	Fn10874(m, A, av)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, g, t, d, h, i, j, k, u, v, w, l, n, c int32
	var x, y, e, z, f, A, o, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if q != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	d = g
d:
	h = 1
	if d == 0 {
		f = h
		goto a
	}
	i = d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if w != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == e {
		f = e
		goto a
	}
	o = e
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return o
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = r
	goto d
i:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(A)
	o = f
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f = h
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	goto g
h:
	if l == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+196))
	y = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if x != y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	i = c
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto l
}
func Fn3837(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, g, d, h, X, u, i, l, v, Y, w, x, y, z, e, Z int32
	var aa, c, ab, f, A, n, B, j, C, D, E, F, o, G, H, I int32
	var ac, J, K, L, N, O, p, q, r, P, ad, Q, R, S, s, t int32
	var T, ae, af, U, V, ag, ah, k, ai int32
	_ = ai
	W = m.G0
	g = W - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if d != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if Z != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if l0 == aa {
		goto f
	}
	c = e + 128
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -2
	n = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = n * -480352335
	if uint32(B) <= 1 {
		goto g
	}
	j = B & A
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(uint32(j) >> (uint(C) % 32))
	E = D << 2
	F = f + E
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	if o == 0 {
		goto a
	}
	G = 32 - C
	if f != 0 {
		goto i
	}
	H = 0
j:
	I = f + H<<2
	if j == o&-2 {
		goto k
	}
l:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = f + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	p = 2
	q = O
	r = L
	P = N
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == q&-2 {
		goto n
	}
o:
	Q = (p + r) & K
	R = f + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		p = p + 1
		q = S
		r = Q
		P = R
		goto m
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if y != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	u = int32(1) << (uint(32-X) % 32)
	i = u<<2 + h + 16
	l = h
	v = u
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Y) < 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if i == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
b:
	x = v - 1
	if x != 0 {
		i = i + 32
		l = l + 4
		v = x
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
g:
	j = A
	goto h
i:
	H = int32(1) << (uint(G) % 32)
	goto j
c:
	if uint32(s) < 2 {
		goto a
	}
	if s&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
v:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 1
	V = af - U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto w
	}
	k = 0
x:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if ac == n {
		s = o
		t = F
		goto c
	}
	goto l
n:
	ad = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	if ad == n {
		s = q
		t = P
		goto c
	}
	goto o
u:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae + T
	goto v
w:
	k = U << (uint(32-ag) % 32)
	goto x
}
func Fn3838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, g, u, o, p, v, w, x, y, z, A, h, f, c int32
	var i, q, r, j, d, s, B, C, D, E, k, F, G, H, t int32
	_ = D
	l = 0
	m.StepsLeft = b - 1
	n = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if n == l {
		goto d
	}
	c = n
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 1816
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = c + 4
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25457384
	*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = r
	j = c
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = j
	if d != 0 {
		goto g
	}
	t = j
h:
	m.StepsLeft = b
	return base.B2i32(t != 0)
d:
	e = 0
	g = 56
	u = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(u+172)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if o != v {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+968))
	if x != 0 {
		h = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, p+832)
	a = m.M
	b = m.StepsLeft
	switch e {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if f == 0 {
		j = l
		goto f
	}
	c = f
	goto e
a:
	f = h
	goto b
i:
	m.StepsLeft = b - 1
	A = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	h = A
	goto a
k:
	m.StepsLeft = b - 1
	z = Fn1064(m, e, g)
	a = m.M
	b = m.StepsLeft
	f = z
	goto b
j:
	m.StepsLeft = b - 1
	y = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	f = y
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s != 0 {
		goto l
	}
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if E != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == d+4 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
c:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	t = H
	goto h
l:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	D = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+48)), base.Ui32(int32(8)<<(uint(32-C)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn3842(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, s, h, j, t, i, u, v, w, k, x, y, l, g, n int32
	var z, o, p, d, f, A, B, q, C, D, E, r, F, G, H, I int32
	var J, K, L, N int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if e != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	f = d & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d-8)))
	q = B & -4
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if D == 0 {
		goto a
	}
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(E)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if F == 1 {
		goto g
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, K, d, N)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 16 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 16 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto i
n:
	h = 32
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i-24)))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(i-16)))
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	k = j + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(k) < uint32(x) {
		h = h + 40
		j = k
		goto r
	}
	goto o
p:
	g = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	z = Fn3870(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		g = n
		goto s
	}
	goto q
j:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto m
e:
	q = f + 32
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+68))
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if H != J {
		goto a
	}
	goto b
	goto b
}
func Fn3973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, i, j, k, h, o, A, B, p, q, C, r, D, l int32
	var E, s, t, F, n, u, v, w, G, H, I, x, y, z, J, e int32
	var f int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	j = m.G0
	k = j - 256
	if uint32(j) < uint32(k) {
		e = d
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	A = base.B2i32(uint32(o) <= uint32(i))
	if A == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if p != 0 {
		goto e
	}
f:
	l = 1
b:
	if uint32(o) <= uint32(i) {
		e = d
		f = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+92+l<<2)))
	if uint32(k) <= uint32(E) {
		e = d
		f = g
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	n = F
	u = t << 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = 0
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, v, l0, w)
	a = m.M
	b = m.StepsLeft
	if I == w {
		z = g
		goto j
	}
	x = 4
	y = u - x
	if y != 0 {
		n = n + x
		u = y
		goto i
	}
	z = 1
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = J - 1
	f = z
a:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	m.G0 = j
	m.StepsLeft = b
	return f
c:
	B = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if uint32(B) < uint32(k) {
		goto g
	}
	goto d
e:
	q = 2
	C = *(*int32)(unsafe.Add(a, uint32(h)+112))
	r = *(*int32)(unsafe.Add(a, uint32(C)+568))
	if r == 0 {
		l = q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+296))
	if D != r {
		l = q
		goto b
	}
	goto f
h:
	e = d
	f = 1
	goto a
}
func Fn3975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, i, j, k, h, o, A, B, p, q, C, r, D, l int32
	var E, s, t, F, n, u, v, w, G, H, I, x, y, z, J, e int32
	var f int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	j = m.G0
	k = j - 256
	if uint32(j) < uint32(k) {
		e = d
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	A = base.B2i32(uint32(o) <= uint32(i))
	if A == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if p != 0 {
		goto e
	}
f:
	l = 1
b:
	if uint32(o) <= uint32(i) {
		e = d
		f = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+92+l<<2)))
	if uint32(k) <= uint32(E) {
		e = d
		f = g
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	n = F
	u = t << 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = 0
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, v, l0, w)
	a = m.M
	b = m.StepsLeft
	if I == w {
		z = g
		goto j
	}
	x = 4
	y = u - x
	if y != 0 {
		n = n + x
		u = y
		goto i
	}
	z = 1
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = J - 1
	f = z
a:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	m.G0 = j
	m.StepsLeft = b
	return f
c:
	B = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if uint32(B) < uint32(k) {
		goto g
	}
	goto d
e:
	q = 2
	C = *(*int32)(unsafe.Add(a, uint32(h)+112))
	r = *(*int32)(unsafe.Add(a, uint32(C)+568))
	if r == 0 {
		l = q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+296))
	if D != r {
		l = q
		goto b
	}
	goto f
h:
	e = d
	f = 1
	goto a
}
func Fn3981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, d, h, s, E, i, t, j, F, k, u, G, v, w, c int32
	var e, H, I, f, l, n, o, J, K, p, q, x, y, L, z, N int32
	var g, O, A, P, B, Q int32
	var C int64
	r = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r < D {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	d = l1 + 4
	h = 8
	s = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = E + h
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(i-4)))
	F = *(*int32)(unsafe.Add(a, uint32(i-8)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k < u {
		goto h
	}
	v = 1
	w = u<<(uint(v)%32) | v
	C = base.I64_extend_i32_u(w) * 12
	if base.I32_wrap_i64(int64(uint64(C)>>32)) != 0 {
		goto a
	}
	c = base.I32_wrap_i64(C)
	if c < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(H) < uint32(c) {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = (0-l)&7 + l
	o = n + c
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(J) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	if n != 0 {
		q = n
		goto j
	}
b:
	m.StepsLeft = b - 1
	K = Fn2611(m, e, c)
	a = m.M
	b = m.StepsLeft
	p = K
k:
	if p == 0 {
		goto l
	}
	q = p
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x <= 0 {
		goto c
	}
	y = x * 12
	if y == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, q, L, y)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = z + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = N + z*12
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	switch j {
	case 0:
		goto n
	case 1:
		A = j
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = G + k*12
	goto m
l:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	I = Fn2612(m, e, c)
	a = m.M
	b = m.StepsLeft
	p = I
	goto k
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P + A
	B = s + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B < Q {
		h = h + 12
		s = B
		goto g
	}
	goto o
n:
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	A = O
	goto d
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, d, j, k, l, n, c, o, p, q, r, s, t, u int32
	var v, w, g, h, x, y, z, A int32
	_, _ = l, n
	i = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if i == 1 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		d = *(*int32)(unsafe.Add(a, uint32(e)+20))
		m.StepsLeft = b - 1
		j = Fn3887(m, d, 8628560, 13)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		k = Fn3887(m, j, 8434531, 23)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		l = Fn3887(m, k, 8629114, 2)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn4071(m, f, l0)
		a = m.M
		b = m.StepsLeft
		if l2 != 0 {
			m.StepsLeft = b - 1
			n = Fn3887(m, d, 8629912, 2)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn4072(m, f, l2)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		Fn3986(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		q = *(*int32)(unsafe.Add(a, uint32(p)+28))
		m.StepsLeft = b - 1
		m.T0[q].(func(*base.Module, int32, int32))(m, c, l0+8)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+228))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, r)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+232))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32))(m, c, u)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < g {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		y = *(*int32)(unsafe.Add(a, uint32(x)+252))
		m.StepsLeft = b - 1
		m.T0[y].(func(*base.Module, int32, int32, int32))(m, c, h, h+g-1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, q, f, g, h, i, r, s, j, t, d, k, u, b, n int32
	var v, o, w, x, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(p) <= 67 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = (0-g)&7 + g
	i = h + 68
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(uint32(r) < uint32(i))|base.B2i32(uint32(i) < uint32(g)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if h != 0 {
		b = h
		goto b
	}
a:
	m.StepsLeft = c - 1
	s = Fn2611(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = s
d:
	if j != 0 {
		b = j
		goto b
	}
	t = m.G0
	d = t - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	k = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	Fn973(m, u, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(o)+36))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c - 1
	q = Fn2612(m, e, 68)
	a = m.M
	c = m.StepsLeft
	j = q
	goto d
}
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bd, i, be, W, bf, X, bg, k, Y, Z, u, bh, bi, v, C int32
	var D, E, bj, bk, F, j, bl, G, H, bm, aa, bn, bo, bp, bq, c int32
	var w, ab, br, ac, I, o, ad, e, J, p, q, r, d, s, f, K int32
	var ae, af, ag, l, L, N, ah, O, bs, ai, aj, ak, P, al, am, n int32
	var bt, an, ao, ap, bu, aq, ar, bv, as, at, bw, au, av, aw, bx, ax int32
	var ay, Q, R, az, aA, aB, aC, aD, aE, aF, aG, t, aH, aI, aJ, aK int32
	var S, aL, aM, aN, x, y, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, z, A, aZ, a0, a1, a2, T, a3, U, a4, a5, by, B, a6, a7 int32
	var bz, a8, bA, bB, bC, a9, bD, g int32
	var ba, V, bb, bE, bF, bG, bH, bI, bc, bJ, bK, bL, bM, bN, bO int64
	h = 0
	bd = m.G0
	i = bd - 16
	m.G0 = i
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if be != 0 {
		g = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if bf != 1 {
		g = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bg != 1 {
		g = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z == 0 {
		goto f
	}
	c = Z
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w < 2 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = br
	I = ab + 8
	o = 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint32(ac+1) < uint32(base.I32_wrap_i64(ba)) {
		goto i
	}
	if o == w {
		goto c
	}
	e = o
	J = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int64)(unsafe.Add(a, uint32(p+J<<3)))
	q = base.I32_wrap_i64(int64(uint64(V) >> 32))
	r = base.I32_wrap_i64(V)
	d = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = d << 3
	f = d
	K = p - 8 + s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 0
	if f <= ae {
		l = ae
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(K)))
	if uint32(q+1) < uint32(base.I32_wrap_i64(bb)) {
		goto n
	}
	af = 1
	ag = f - af
	if uint32(r) <= uint32(base.I32_wrap_i64(int64(uint64(bb)>>32))+af) {
		f = ag
		K = K - 8
		goto l
	}
	l = ag + 1
m:
	if d == l {
		goto o
	}
	ay = l << 3
	Q = p + ay
	R = l + 1
	if d == R {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s+p-4)))
	if uint32(q) < uint32(aD) {
		goto q
	}
	aE = q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(r) < uint32(aF) {
		goto s
	}
	aG = aF
t:
	if e <= d {
		goto b
	}
	t = e - d
	if d <= l {
		goto u
	}
	aV = 0
	if d+1 != e {
		goto v
	}
	a3 = aV
w:
	U = 3
	a4 = a3 << (uint(U) % 32)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(a5+d<<(uint(U)%32)+a4)))
	*(*int64)(unsafe.Add(a, uint32(a4+(a5+R<<(uint(U)%32))))) = bO
b:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(by+ay))) = base.I64_extend_i32_u(aG) | base.I64_extend_i32_u(aE)<<32
	B = e - d + l + 1
d:
	a6 = J + 1
	if a6 < w {
		e = B
		J = a6
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if bz&1 != 0 {
		goto x
	}
	if a7 != 1 {
		g = h
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bA != 0 {
		g = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bC != 0 {
		goto y
	}
	a9 = 65535
z:
	if uint32(bB) < uint32(a9) {
		g = h
		goto a
	}
A:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = bD
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
B:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bh) <= 11 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+4))
	D = (0-C)&7 + C
	E = D + 12
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bj) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	if D != 0 {
		j = D
		goto D
	}
e:
	m.StepsLeft = b - 1
	bk = Fn2611(m, u, 12)
	a = m.M
	b = m.StepsLeft
	F = bk
E:
	if F == 0 {
		goto F
	}
	j = F
D:
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	G = *(*int32)(unsafe.Add(a, uint32(i+8)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H < G {
		goto G
	}
	aa = 0
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bn == 0 {
		goto B
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(k)+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn4079(m, bo, j, 0, bp)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bq
	goto g
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	bi = Fn2612(m, u, 12)
	a = m.M
	b = m.StepsLeft
	F = bi
	goto E
G:
	m.StepsLeft = b - 1
	bm = Fn4037(m, bl, G)
	a = m.M
	b = m.StepsLeft
	aa = bm
	goto H
i:
	ad = o + 1
	if w != ad {
		ac = base.I32_wrap_i64(int64(uint64(ba) >> 32))
		I = I + 8
		o = ad
		goto h
	}
	goto c
n:
	d = f - 1
	goto k
o:
	if d < e {
		goto I
	}
	ax = p
J:
	*(*int64)(unsafe.Add(a, uint32(ax+d<<3))) = V
	B = e + 1
	goto d
I:
	L = e - d
	N = L & 3
	if N != 0 {
		goto K
	}
	P = L
L:
	if uint32(d-e) <= 4294967292 {
		goto M
	}
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bx
	goto J
K:
	ah = N
	O = e << 3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bs + O
	aj = 8
	bE = *(*int64)(unsafe.Add(a, uint32(ai-aj)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bE
	ak = ah - 1
	if ak != 0 {
		ah = ak
		O = O - aj
		goto O
	}
	P = L - N
	goto L
M:
	al = 3
	am = P + 4
	n = P<<(uint(al)%32) + d<<(uint(al)%32) - 32
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bt + n
	ao = 32
	ap = 24
	bF = *(*int64)(unsafe.Add(a, uint32(an+ap)))
	*(*int64)(unsafe.Add(a, uint32(an+ao))) = bF
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bu + n
	ar = 16
	bG = *(*int64)(unsafe.Add(a, uint32(aq+ar)))
	*(*int64)(unsafe.Add(a, uint32(aq+ap))) = bG
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bv + n
	at = 8
	bH = *(*int64)(unsafe.Add(a, uint32(as+at)))
	*(*int64)(unsafe.Add(a, uint32(as+ar))) = bH
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bw + n
	bI = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(au+at))) = bI
	av = 4
	aw = am - av
	if av < aw {
		am = aw
		n = n - ao
		goto P
	}
	goto N
p:
	bc = *(*int64)(unsafe.Add(a, uint32(Q)))
	az = base.I32_wrap_i64(int64(uint64(bc) >> 32))
	if uint32(az) < uint32(q) {
		goto Q
	}
	aA = az
R:
	aB = base.I32_wrap_i64(bc)
	if uint32(r) < uint32(aB) {
		goto S
	}
	aC = aB
T:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(aA)<<32 | base.I64_extend_i32_u(aC)
	B = e
	goto d
Q:
	aA = q
	goto R
S:
	aC = r
	goto T
q:
	aE = aD
	goto r
s:
	aG = r
	goto t
u:
	if t&1 != 0 {
		goto U
	}
	S = t
V:
	if e == d+1 {
		goto b
	}
	aL = S << 3
	aM = 0
	if aM < f {
		goto W
	}
	aN = aM
X:
	x = aL + aN<<3
	y = aL + s - 8
	aO = S + 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int64)(unsafe.Add(a, uint32(y+aP)))
	*(*int64)(unsafe.Add(a, uint32(aP+x))) = bK
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = 8
	bL = *(*int64)(unsafe.Add(a, uint32(y+aQ-aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ+x-aR))) = bL
	aS = 16
	aT = 2
	aU = aO - aT
	if aT < aU {
		x = x - aS
		y = y - aS
		aO = aU
		goto Y
	}
	goto b
U:
	aH = t - 1
	aI = 3
	aJ = aH << (uint(aI) % 32)
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int64)(unsafe.Add(a, uint32(aK+s+aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ+(aK+R<<(uint(aI)%32))))) = bJ
	S = aH
	goto V
W:
	aN = f
	goto X
v:
	aW = 0
	if aW < f {
		goto Z
	}
	aX = aW
aa:
	aY = aV
	z = aX<<3 + 16
	A = s
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = 8
	bM = *(*int64)(unsafe.Add(a, uint32(aZ+A)))
	*(*int64)(unsafe.Add(a, uint32(aZ+z-a0))) = bM
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int64)(unsafe.Add(a, uint32(a1+A+a0)))
	*(*int64)(unsafe.Add(a, uint32(a1+z))) = bN
	a2 = 16
	T = aY + 2
	if t&-2 != T {
		aY = T
		z = z + a2
		A = A + a2
		goto ab
	}
	if t&1 == 0 {
		goto b
	}
	a3 = T
	goto w
Z:
	aX = f
	goto aa
x:
	if a7 == 0 {
		goto A
	}
	g = h
	goto a
y:
	a9 = 255
	goto z
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, b, p, C, D, E, F, q, r, c, e, f, g, i, G, H int32
	var s, t, I, u, J, j, K, k, L, v, w, x, N, O, y, h int32
	var l, n, o, z, A int32
	_ = G
	B = m.G0
	b = B - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= 0 {
		goto e
	}
	v = p
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = v - 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	m.StepsLeft = d - 1
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, b+4, x, b)
	a = m.M
	d = m.StepsLeft
	if w == -1 {
		goto g
	}
	y = 1
	h = w << (uint(y) % 32)
	l = h | y
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch o + 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if n < l {
		goto j
	}
	z = n
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	if o < h {
		goto l
	}
	A = h
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 16
	m.StepsLeft = d
	return
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967298
	goto a
e:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	q = b + 12
	r = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = e + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	G = base.B2i32(uint32(i) <= uint32(f))
	if uint32(i) <= uint32(f) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(r) <= uint32(H) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	k = 0
c:
	if k != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = L
	goto f
b:
	s = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if s != 0 {
		goto o
	}
p:
	j = 1
d:
	if uint32(i) <= uint32(f) {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+92+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	k = base.B2i32(uint32(r) <= uint32(K))
	goto c
o:
	t = 2
	I = *(*int32)(unsafe.Add(a, uint32(g)+112))
	u = *(*int32)(unsafe.Add(a, uint32(I)+568))
	if u == 0 {
		j = t
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+296))
	if J != u {
		j = t
		goto d
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	k = 1
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(l)<<32
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(n)<<32 | 4294967294
	goto a
j:
	z = l
	goto k
l:
	A = o
	goto m
}
func Fn4210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, k, a, l, h, n, i, f, o, g, p, j, q, r int32
	_ = p
	d = l3
	e = l4
	k = m.G0
	a = k - 48
	m.G0 = a
	*(*uint16)(unsafe.Add(b, uint32(a)+42)) = uint16(d)
	*(*uint16)(unsafe.Add(b, uint32(a)+36)) = uint16(e)
	if uint32((d-32)&65535) <= 94 {
		l = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+46)) = uint16(l)
		*(*uint8)(unsafe.Add(b, uint32(a)+45)) = uint8(d)
		h = 40
	} else {
		h = 0
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+44)) = uint8(h)
	if uint32((e-32)&65535) <= 94 {
		n = 41
		*(*uint16)(unsafe.Add(b, uint32(a)+40)) = uint16(n)
		*(*uint8)(unsafe.Add(b, uint32(a)+39)) = uint8(e)
		i = 40
	} else {
		i = 0
	}
	f = 16
	*(*int32)(unsafe.Add(b, uint32(a+f))) = e
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 38
	*(*int32)(unsafe.Add(b, uint32(a+24))) = l5
	*(*int32)(unsafe.Add(b, uint32(a+28))) = l6
	*(*int32)(unsafe.Add(b, uint32(a+32))) = l7
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	*(*uint8)(unsafe.Add(b, uint32(a)+38)) = uint8(i)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 44
	o = m.G0
	g = o - f
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = a
	m.StepsLeft = c - 1
	p = Fn1052(m, 25926168, 8631786, a)
	b = m.M
	c = m.StepsLeft
	m.G0 = g + f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+132))
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, j, l1, l2, d, e, l5, l6, l7)
	b = m.M
	c = m.StepsLeft
	m.G0 = a + 48
	m.StepsLeft = c
	return
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, d, H, I, J, n, k, o, p, f, q, K, r, s, c int32
	var e, L, t, N, u, v, O, P, w, Q, x, y, z, R, S, A int32
	var B, g, C, l, T, U, D, E, V, i, W, X, Y, Z, aa, F int32
	var ab, ac, ad, ae, h int32
	var af, ag, ah, ai, aj, ak, al int64
	j = 0
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if 9 <= uint32(H-I) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		h = j
		goto a
	}
	C = 0
	l = *(*int32)(unsafe.Add(a, uint32(g)+84))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1304)))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+1304)) = uint8(U)
	m.StepsLeft = b - 1
	Fn1069(m, g, 135, C)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(g)+1100))
	if base.B2i32(D < 2)|base.B2i32(D == 3) == C {
		goto c
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l)+1304)) = uint8(T)
	h = j
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return h
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	V = *(*int32)(unsafe.Add(a, uint32(E)+8))
	i = 8
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V - i
	W = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = W - i
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = X + i
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = Y + i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = ak
	F = 1
	if l2 == 0 {
		h = F
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad - ae
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	m.StepsLeft = b - 1
	Fn4977(m, 35, 8399752, d)
	a = m.M
	b = m.StepsLeft
	h = F
	goto a
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if 7 < uint32(J) {
		goto e
	}
	n = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o < n {
		goto f
	}
	p = 1
	f = o << (uint(p) % 32)
	m.StepsLeft = b - 1
	q = Fn1063(m, f, p)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto g
	}
	c = q
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	ag = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	t = c + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = t - N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if v != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = Q << 3
	if x != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	R = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f - (S + R<<3) - 44
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	A = 1
m:
	B = A
n:
	if B != 0 {
		goto b
	}
	h = j
	goto a
f:
	m.StepsLeft = b - 1
	Fn6684(m, k)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto n
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+112))
	r = 0
	m.StepsLeft = b - 1
	s = Fn5610(m, K, 1, f, r, k)
	a = m.M
	b = m.StepsLeft
	if s == r {
		A = n
		goto m
	}
	c = s
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	base.MemoryCopy(m, u, P, v)
	goto j
k:
	y = 44
	base.MemoryCopy(m, c+y, w+y, x)
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 4
	goto d
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, p, I, q, x, J, h, K, r, i, L, s, y int32
	var z, N, A, B, O, P, Q, d, R, S, T, U, e, V, t, W int32
	var C, D, X, j, Y, f, k, n, Z, u, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, v, ak, l, al, am, an, ao, ap, o, aq int32
	var E, g, w int64
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) < uint32(H) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G0
	o = ap - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	m.StepsLeft = b - 1
	aq = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn4943(m, l2, p, 0)
	a = m.M
	b = m.StepsLeft
	if E&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(E)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	q = c + 28
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if J == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S&8 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn5362(m, l1, q, 0)
	a = m.M
	b = m.StepsLeft
	e = U
c:
	if e != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(e != 0)
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if K != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = Q
d:
	if d == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	R = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(R))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967297
	e = d
	goto c
m:
	r = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	y = s + 24
	if !(uint32(y) <= uint32(L)) {
		m.StepsLeft = b - 1
		P = Fn3395(m, l1, 1, 42, 16, r)
		a = m.M
		b = m.StepsLeft
		d = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	z = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = r | z
	N = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	A = N + z
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = A
	B = s + 8
	if A != 200 {
		d = B
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = r
	d = B
	goto d
n:
	e = 0
	goto c
j:
	m.StepsLeft = b - 1
	T = Fn5363(m, l1, q, 1)
	a = m.M
	b = m.StepsLeft
	e = T
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(e) | -493921239040
	V = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = V - 1
	W = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	C = *(*int32)(unsafe.Add(a, uint32(W)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) <= uint32(t) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	j = X + t<<3
	Y = m.G0
	f = Y - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(g)
	n = k & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aa == 0 {
		goto b
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ac == 1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, k, aj)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = w
	if uint64(w) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, v, v, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto l
o:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto b
	}
	goto p
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == am {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, l, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if ak != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto a
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, p, I, q, x, J, h, K, r, i, L, s, y int32
	var z, N, A, B, O, P, Q, d, R, S, T, U, e, V, t, W int32
	var C, D, X, j, Y, f, k, n, Z, u, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, v, ak, l, al, am, an, ao, ap, o, aq int32
	var E, g, w int64
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(G) < uint32(H) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G0
	o = ap - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	m.StepsLeft = b - 1
	aq = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8615993
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn4943(m, l2, p, 0)
	a = m.M
	b = m.StepsLeft
	if E&-4294967296 != -493921239040 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(E)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 32
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	q = c + 28
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if J == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S&8 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn5363(m, l1, q, 0)
	a = m.M
	b = m.StepsLeft
	e = U
c:
	if e != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(e != 0)
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1313)))
	if K != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = Q
d:
	if d == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	R = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(R))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967297
	e = d
	goto c
m:
	r = h + 1424
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	y = s + 24
	if !(uint32(y) <= uint32(L)) {
		m.StepsLeft = b - 1
		P = Fn3395(m, l1, 1, 42, 16, r)
		a = m.M
		b = m.StepsLeft
		d = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	z = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = r | z
	N = *(*int32)(unsafe.Add(a, uint32(h)+1440))
	A = N + z
	*(*int32)(unsafe.Add(a, uint32(h)+1440)) = A
	B = s + 8
	if A != 200 {
		d = B
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1432)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = r
	d = B
	goto d
n:
	e = 0
	goto c
j:
	m.StepsLeft = b - 1
	T = Fn5362(m, l1, q, 1)
	a = m.M
	b = m.StepsLeft
	e = T
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(e) | -493921239040
	V = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = V - 1
	W = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	C = *(*int32)(unsafe.Add(a, uint32(W)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) <= uint32(t) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	j = X + t<<3
	Y = m.G0
	f = Y - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(g)
	n = k & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aa == 0 {
		goto b
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ac == 1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, ah, k, aj)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = w
	if uint64(w) < 18446743571198377984 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if v == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(g) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, v, v, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto l
o:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af+172)))
	if ae != ag {
		goto b
	}
	goto p
e:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if al != 1 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == am {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1413(m, l, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if ak != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto a
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, l, B, r, s, C, f, D, d, g, i, E int32
	var n, F, G, H, I, J, K, L, N, O, P, o, Q, h, R, S int32
	var T, j, U int32
	var k, t, e, p int64
	var u, q, v, w float64
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(y) < uint32(z) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	j = T - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	m.StepsLeft = b - 1
	U = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = U
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4698(m, c, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4943(m, l2, c, 0)
	a = m.M
	b = m.StepsLeft
	if 18446743536838639616 <= uint64(k) {
		goto f
	}
	u = float64(0)
	if uint64(k) < 18446743528248705024 {
		goto g
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(k))
h:
	t = base.I64_reinterpret_f64(q)
	if 9218868437227405312 < uint64(t&9223372036854775807) {
		goto i
	}
	v = q
j:
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	w = v
l:
	*(*float64)(unsafe.Add(a, uint32(c))) = w
	A = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	l = A - 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(s) <= uint32(l) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	f = C + l<<3
	D = m.G0
	d = D - 16
	m.G0 = d
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if uint64(e) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(e)
	i = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if H == 1 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, N, g, P)
	a = m.M
	b = m.StepsLeft
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	if uint64(p) < 18446743571198377984 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if o == 0 {
		goto c
	}
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, o, o, d+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = d + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
g:
	q = base.F64_reinterpret_i64(k)
	goto h
i:
	v = u
	goto j
k:
	w = u
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto b
	}
	goto n
c:
	if uint64(e) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if R != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == S {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1413(m, h, d+12)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&-1048576)))
	if Q != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, p, aa, ab, d, D, ac, ad, ae, E, e, q, h int32
	var r, s, F, G, t, H, I, J, K, L, u, v, w, N, O, af int32
	var P, Q, R, S, ag, ah, ai, i, x, y, aj, z, ak, T, U, al int32
	var j, am, f, k, n, an, A, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, B, ay, l, az, aA, aB, aC, aD, o, aE int32
	var V, W, g, C int64
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(Y) < uint32(Z) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G0
	o = aD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	m.StepsLeft = b - 1
	aE = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aE
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = c + 20
	m.StepsLeft = b - 1
	Fn4698(m, p, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn4943(m, l2, p, 0)
	a = m.M
	b = m.StepsLeft
	if V&-4294967296 != -498216206336 {
		goto g
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = m.G0
	d = ab - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25515544 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8621729
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if i != 0 {
		goto j
	}
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(i != 0)
h:
	W = *(*int64)(unsafe.Add(a, uint32(D+16)))
	E = base.I32_wrap_i64(W)
	e = *(*int32)(unsafe.Add(a, uint32(E)+28))
	q = 0
	m.StepsLeft = b - 1
	h = Fn1181(m, l1, e, q, q)
	a = m.M
	b = m.StepsLeft
	r = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if h == q {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F-12)))
	if uint32(G) < uint32(e) {
		goto m
	}
	if e == 0 {
		i = h
		x = s
		y = r
		goto c
	}
n:
	J = 40
	if W&-4294967296 == -523986010112 {
		goto o
	}
	K = E + J
p:
	L = 0
	u = K
	v = L
	w = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O-16)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(v+O))) = base.I64_extend_i32_u(P&-2) | -489626271744
	Q = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if Q != 0 {
		goto r
	}
s:
	S = w + 1
	if e != S {
		u = u + 4
		v = v + 8
		w = S
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ai
	x = ah
	y = ag
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	m.G0 = d + 16
	goto i
l:
	i = 0
	x = s
	y = r
	goto c
m:
	t = F + G<<3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = -506806140927
	H = t + 8
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != I+e<<3 {
		t = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I-12))) = e
	goto n
o:
	K = J
	goto p
r:
	R = 1
	m.StepsLeft = b - 1
	Fn1174(m, Q, N, R, w+int32(uint32(af)>>21), R)
	a = m.M
	b = m.StepsLeft
	goto s
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | -498216206336
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	z = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	T = *(*int32)(unsafe.Add(a, uint32(ak)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(U) <= uint32(z) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	j = al + z<<3
	am = m.G0
	f = am - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(g)
	n = k & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if ao == 0 {
		goto b
	}
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ap)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aq == 1 {
		goto u
	}
v:
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, av, k, ax)
	a = m.M
	b = m.StepsLeft
b:
	C = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	if uint64(C) < 18446743571198377984 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if B == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(g) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, B, B, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	goto k
u:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+172)))
	if as != au {
		goto b
	}
	goto v
d:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if az != 1 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == aA {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1413(m, l, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	ay = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if ay != 0 {
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto a
}
func Fn4737(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, e, l, n, o, f, p, q, r, g, s, t, d, u, v int32
	var w, h, x, y, z, A, B, i, C, D, E, j, F, G, H int32
	k = l1
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == l {
		goto a
	}
	f = e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 19
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == d {
		goto d
	}
	h = d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == C {
		goto g
	}
	j = i
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(k)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	m.StepsLeft = b
	return
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = t
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = o
	goto b
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = w
	goto e
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = E
	goto h
}
func Fn4803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, n, o, p, f, q, r, s, g, t, u, d, v, w int32
	var x, h, y, z, A, B, C, i, j, D, E, F, k, G, H, I int32
	l = l1
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == n {
		goto a
	}
	f = e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 117
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == d {
		goto d
	}
	h = d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + i
	m.StepsLeft = b - 1
	Fn4706(m, l0, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == D {
		goto g
	}
	k = j
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+G))) = uint8(l)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
	m.StepsLeft = b
	return
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = u
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
	goto b
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	goto f
d:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = x
	goto e
k:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	E = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = F
	goto h
}
func Fn4810(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, p, q, r, t, e, h, i, j, u, v, k, w, x, y, s int32
	var l, n, z, o, f, g, A, B, b int32
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q&4 != 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	e = t
	h = q
	i = r
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e != 25358736 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = d
	return 1
a:
	m.StepsLeft = d
	return b
e:
	b = c
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if z&16 == 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(25493792 <= uint32(f))&base.B2i32(uint32(f) < 25494656) != 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g&4 != 0 {
		b = c
		goto a
	}
	if g&32 == 0 {
		e = f
		h = g
		i = o
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if B == 0 {
		e = f
		h = g
		i = o
		goto c
	}
	goto e
g:
	b = base.B2i32(s != 0)
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if k != 0 {
		goto j
	}
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&1 == 0 {
		goto l
	}
	s = h & 65536
	if l1|base.B2i32(s == 0) != 0 {
		goto g
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if v != 0 {
		b = c
		goto a
	}
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if x != 0 {
		b = c
		goto a
	}
	goto k
l:
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = d
	return 1
f:
	m.StepsLeft = d
	return 1
}
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, n, o, p, f, q, r, s, g, t, u, d, v, w int32
	var x, h, y, i, z, A, B, j, C, D, E, k, F, G, H int32
	l = l3
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == n {
		goto a
	}
	f = e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 6
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == d {
		goto d
	}
	h = d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(i)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + i
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l2), 0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == C {
		goto g
	}
	k = j
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(l)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	m.StepsLeft = b
	return
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = u
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
	goto b
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	goto f
d:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = x
	goto e
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = E
	goto h
}
func Fn4848(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, n, o, g, p, q, r, h, s, t, d, u, v, w int32
	var i, x, y, z, j, A, B, e, C, D, E, F, k, G, H, I int32
	var J int32
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == l {
		goto a
	}
	g = f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 27
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	d = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == d {
		goto d
	}
	i = d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	e = j
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == e {
		goto g
	}
	k = e
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(k+G))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
	m.StepsLeft = b
	return
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = t
	goto c
a:
	m.StepsLeft = b - 1
	n = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = o
	goto b
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = B
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = w
	goto e
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	E = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = F
	goto h
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, d, e, t, Z, u, j, v, aa, n, w, ab, x, y, z int32
	var ac, o, A, ad, B, C, ae, af, ag, ah, ai, f, g, D, aj, E int32
	var k, F, ak, p, G, al, H, I, J, am, q, K, an, L, N, ao int32
	var ap, aq, ar, as, h, i, O, at, P, l, Q, au, r, R, av, S int32
	var T, U, aw, s, V, ax, W, X, ay, az, aA, aB, aC int32
	Y = m.G0
	c = Y - 16
	m.G0 = c
	switch l0 {
	case 0, 1, 2, 3, 4, 7, 9, 10, 11, 12:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 8:
		goto i
	case 13, 14, 15, 16, 17:
		goto j
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	if l2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	i = h + 32
	O = c + 12
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if at != 1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+256))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q != 0 {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if U != 0 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if ay != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(aB) < uint32(aC) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 28)
	a = m.M
	b = m.StepsLeft
b:
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	if l2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = f + 128
	D = c + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aj != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+256))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if J != 0 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ao != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(ar) < uint32(as) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	if l2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	e = d + 128
	t = c + 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Z != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+256))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v != 0 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if z != 0 {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ae != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(ah) < uint32(ai) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 20)
	a = m.M
	b = m.StepsLeft
d:
	goto a
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n = aa
	w = v << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(u-ab) <= 1048575 {
		goto d
	}
	x = 4
	y = w - x
	if y != 0 {
		n = n + x
		w = y
		goto C
	}
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+80))
	o = ac
	A = z << 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(u-ad) <= 1048575 {
		goto d
	}
	B = 4
	C = A - B
	if C != 0 {
		o = o + B
		A = C
		goto D
	}
	goto y
z:
	m.StepsLeft = b - 1
	af = Fn1535(m, e, d+156)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto B
	}
	goto A
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = ak
	G = F << 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(E-al) <= 1048575 {
		goto c
	}
	H = 4
	I = G - H
	if I != 0 {
		p = p + H
		G = I
		goto F
	}
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(k)+80))
	q = am
	K = J << 2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(E-an) <= 1048575 {
		goto c
	}
	L = 4
	N = K - L
	if N != 0 {
		q = q + L
		K = N
		goto G
	}
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn1535(m, g, f+156)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto E
	}
	goto u
H:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = au
	R = Q << 2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(P-av) <= 1048575 {
		goto b
	}
	S = 4
	T = R - S
	if T != 0 {
		r = r + S
		R = T
		goto I
	}
	goto l
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+80))
	s = aw
	V = U << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(P-ax) <= 1048575 {
		goto b
	}
	W = 4
	X = V - W
	if X != 0 {
		s = s + W
		V = X
		goto J
	}
	goto n
o:
	m.StepsLeft = b - 1
	az = Fn1535(m, i, h+60)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto H
	}
	goto e
	goto e
}
func Fn4922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var u, j, k, c, l, d, e, n, f, o, p, q, g, r, v, h int32
	var s, t, w, i int32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = u - j
	if 7 < uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[18])) = 8609697
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(b, _consts[18])) = 8611635
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(b, _consts[18])) = 8583952
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l0 + j
	l = int32(uint32(k) >> 3)
	if l == 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(l1) < uint32(d) {
		goto b
	}
	e = l - 1
	n = *(*int32)(unsafe.Add(b, uint32(c+e<<3)))
	if uint32(n) < uint32(l1) {
		goto b
	}
	f = base.I32_div_u_s((l1-d)*e, n-d)
	o = c + f<<3
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p == l1 {
		i = o
		goto c
	}
	if uint32(p) <= uint32(l1) {
		goto f
	}
	h = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	s = h - 1
	t = c + s<<3
	w = *(*int32)(unsafe.Add(b, uint32(t)))
	if w != l1 {
		h = s
		goto g
	}
	i = t
c:
	m.StepsLeft = a
	return i
e:
	m.StepsLeft = a
	return c
f:
	q = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = q + 1
	if uint32(e) < uint32(g) {
		goto a
	}
	r = c + g<<3
	v = *(*int32)(unsafe.Add(b, uint32(r)))
	if v != l1 {
		q = g
		goto h
	}
	i = r
	goto c
}
func Fn4936(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, Q, aG, aH, j, aI, aJ, aK, aL, R, aM, aN, q, S, r, aO int32
	var aP, aQ, s, aR, aS, k, aT, aU, T, aV, t, aW, U, aX, f, V int32
	var aY, l, aZ, a0, a1, a2, W, a3, a4, u, X, v, a5, a6, a7, w int32
	var a8, a9, n, ba, bb, Y, bc, x, bd, Z, be, h, y, aa, z, bf int32
	var d, bg, ab, ac, g, ad, A, B, ae, C, af, ag, ah, D, ai, bh int32
	var E, aj, ak, bi, F, G, al, b, o, bj, am, an, bk, ao, bl, ap int32
	var bm, H, p, aq, I, e, ar, as, J, at, K, au, bn, av, bo, bp int32
	var aw, ax, ay, L, N, az, O, aA, aB, aC, aD, bq, br, i, aE, bs int32
	var bt int32
	var aF, bu, bv int64
	P = m.G0
	Q = P + -64
	m.G0 = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aG != 7 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = *(*int32)(unsafe.Add(a, uint32(br)+120))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aE)
	switch aE {
	case 0:
		goto a
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8613057
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G0
	j = aH - 16
	m.G0 = j
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aI == 7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	R = j + 12
	m.StepsLeft = c - 1
	aM = Fn4930(m, l1, R)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	S = q & 3
	if 2 <= uint32(S) {
		goto n
	}
	s = q & -4
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if aR&1 != 0 {
		goto o
	}
	k = s
p:
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if aT&1 != 0 {
		goto q
	}
	T = k
r:
	aV = *(*int32)(unsafe.Add(a, uint32(T+32)))
	t = aV
c:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	U = aW&-4 + 28
s:
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	f = aX
t:
	m.G0 = j + 16
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V == 0 {
		goto u
	}
	al = V
v:
	b = P + -56
	o = 0
	bj = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+24))
	an = am + f
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + (bk - am)
	ao = bj + an
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(f)+72))
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(bl)>>(uint(ap)%32)) + 1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(bm) >> (uint(ap) % 32))
	H = o
	p = ao + 4
	aq = o
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p - 3
	I = 1
	e = p + I
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	as = int32(int64(int32(uint32(ar)>>(uint(I)%32))<<(uint(H)%32)) | int64(aq))
	if ar&I != 0 {
		H = H + 7
		p = e
		aq = as
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	J = e - 3
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(at)
	if at == 0 {
		goto x
	}
	au = e - 2
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = e
	ax = bp
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(ax)
	ay = 0
	L = aw
	N = ay
	az = ay
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = 1
	aA = L + O
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aC = int32(int64(int32(uint32(aB)>>(uint(O)%32))<<(uint(N)%32)) | int64(az))
	if aB&O != 0 {
		L = aA
		N = N + 7
		az = aC
		goto z
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bq)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+120))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	f = aL
	goto t
m:
	U = R
	goto s
n:
	if S == 3 {
		goto A
	}
	r = q & -4
	aO = 0
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if aP&1 == aO {
		t = r
		goto c
	}
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	t = aQ & -8
	goto c
o:
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	k = aS & -8
	goto p
q:
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	T = aU & -8
	goto r
u:
	aY = m.G0
	l = aY - 16
	m.G0 = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ == 7 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	W = l + 12
	m.StepsLeft = c - 1
	a3 = Fn4930(m, l1, W)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	X = u & 3
	if 2 <= uint32(X) {
		goto D
	}
	w = u & -4
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if a8&1 != 0 {
		goto E
	}
	n = w
F:
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if ba&1 != 0 {
		goto G
	}
	Y = n
H:
	bc = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	x = bc
d:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Z = bd&-4 + 28
I:
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = be
J:
	m.G0 = l + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+44))
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(y) < uint32(z) {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if uint32(z+bf) < uint32(y) {
		goto b
	}
	d = y - z
	bg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = bg - ab
	if 7 < uint32(ac) {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8609697
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+120))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	h = a2
	goto J
C:
	Z = W
	goto I
D:
	if X == 3 {
		goto L
	}
	v = u & -4
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if a6&1 == a5 {
		x = v
		goto d
	}
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = a7 & -8
	goto d
E:
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	n = a9 & -8
	goto F
G:
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	Y = bb & -8
	goto H
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = G
	al = G
	goto v
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8611635
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8583952
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g = h + ab
	ad = int32(uint32(ac) >> 3)
	if ad == 1 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d) < uint32(A) {
		goto g
	}
	B = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(g+B<<3)))
	if uint32(ae) < uint32(d) {
		goto g
	}
	C = base.I32_div_u_s((d-A)*B, ae-A)
	af = g + C<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == d {
		F = af
		goto h
	}
	if uint32(ag) <= uint32(d) {
		goto N
	}
	E = C
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E == 0 {
		goto f
	}
	aj = E - 1
	ak = g + aj<<3
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bi != d {
		E = aj
		goto O
	}
	F = ak
h:
	G = F
	goto e
M:
	G = g
	goto e
N:
	ah = C
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = ah + 1
	if uint32(B) < uint32(D) {
		goto f
	}
	ai = g + D<<3
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bh != d {
		ah = D
		goto P
	}
	F = ai
	goto h
x:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(K)
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(K)
	aw = J
	ax = K
	goto y
a:
	m.G0 = Q - -64
	m.StepsLeft = c
	return
k:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bt)
	bv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	goto a
j:
	bu = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto a
}
func Fn4956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, d, k, h, l, e, f, i, n, c, o, p, q, r, s int32
	var t, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch j&383 - 12 {
	case 0:
		g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		k = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if uint32(int32(uint32(k-h)>>3)) <= uint32(g) {
			*(*int32)(unsafe.Add(a, _consts[18])) = 8616440
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d+h+g<<3)))
			m.StepsLeft = b
			return l
		}
	case 1:
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
		if i != 1 {
			if i == 2 {
				p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
				if int32(uint32(p)>>(uint(e)%32))&1 == 0 {
					*(*int32)(unsafe.Add(a, _consts[18])) = 8613398
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[18])) = 8598365
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if e == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(f)+4))
				r = *(*int32)(unsafe.Add(a, uint32(q)))
				m.StepsLeft = b
				return r
			}
			n = m.G0
			c = n - 16
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			m.StepsLeft = b - 1
			o = Fn10873(m, 8584077, c)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, _consts[18])) = o
			base.Wasm_trap_unreachable()
			for {
			}
		}
	case 2, 3:
		s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		u = *(*int32)(unsafe.Add(a, uint32(s-t)))
		m.StepsLeft = b
		return u
	default:
		*(*int32)(unsafe.Add(a, _consts[18])) = 8593252
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4974(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, f, c, l, h, n, o, p, i, q, r, u, j, d, e int32
	var v, w, s, x, y, z, t, A, B, C, D, E, F, G, H int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto e
	}
	j = g
f:
	if j != 4 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	e = d & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d-8)))
	s = w & -4
j:
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if y == 0 {
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(z)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if A == 1 {
		goto k
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, F, d, H)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	f = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if c != 0 {
		goto m
	}
n:
	r = f + 4
	if uint32(r) < uint32(g+k<<2) {
		f = r
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = u
	goto f
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l != 4 {
		goto o
	}
p:
	h = c + 8
	m.StepsLeft = b - 1
	Fn2610(m, h)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if n != 0 {
		goto q
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if o != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if p != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if i != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn2133(m, n)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn2133(m, o)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn2133(m, p)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q != 8 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto z
g:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	s = e + 32
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if C != E {
		goto a
	}
	goto b
	goto b
}
func Fn4981(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, i, r, s, j, t, f, u, v, k, g, e, h, w, x int32
	var y, l, z, A, B, n, C, D, o, E, p, F, G, c int32
	q = m.G0
	d = q - 16
	m.G0 = d
	i = l1 & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < 6 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if t == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, d+8, f, l0+28, 8505847)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4921(m, k, f)
	a = m.M
	b = m.StepsLeft
b:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&3 == g {
		goto d
	}
e:
	c = 0
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(c))
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(p)+44))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	c = G
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if h != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if o != 0 {
		p = o
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if E != 0 {
		c = 8
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if n != 0 {
		p = n
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(r)+840))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(y)+776))
	z = *(*int32)(unsafe.Add(a, uint32(l)+252))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+112))
	c = A + B
	goto a
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, i, j, r, f, s, t, k, g, e, h, u, v, w, l int32
	var x, y, z, n, A, B, o, C, p, D, E, c int32
	q = m.G0
	d = q - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i) < 6 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2&-1048576)+32))
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32, int32, int32))(m, d+8, f, l0+28, 8505847)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4921(m, k, f)
	a = m.M
	b = m.StepsLeft
b:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e&3 == g {
		goto d
	}
e:
	c = 0
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l2))), uint32(c))
	m.G0 = d + 16
	m.StepsLeft = b
	return i
c:
	D = *(*int32)(unsafe.Add(a, uint32(p)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c = E
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if h != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if o != 0 {
		p = o
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if C != 0 {
		c = 8
		goto a
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if n != 0 {
		p = n
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = B
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(w)+776))
	x = *(*int32)(unsafe.Add(a, uint32(l)+252))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+112))
	c = y + z
	goto a
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, b, j, k, e, l, f, n, o, p, g, q, r int32
	var h int64
	d = 0
	i = m.G0
	b = i - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
	e = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	m.StepsLeft = c - 1
	n = Fn6680(m, f, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, g)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	m.G0 = b + 96
	m.StepsLeft = c
	return n
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+48))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+100))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, f, r, g, s, h, i, t, j, u, d, v, e, w, k int32
	var l, n, x, o, y, z, A, p, B int32
	c = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = base.B2i32(uint32(r) <= uint32(f))
	if g == 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h != 0 {
		goto e
	}
f:
	d = 1
a:
	if g == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(k)
	l = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, l, k)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(n < 2)|base.B2i32(n == 3) == 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(w)
	p = l
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B - 1
	m.G0 = c
	m.StepsLeft = b
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, o, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = A
	goto k
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(s) < uint32(c) {
		goto b
	}
	goto d
e:
	i = 2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(t)+568))
	if j == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if u != j {
		d = i
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(v) < uint32(c) {
		goto b
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto j
}
func Fn5121(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, G, g, H, I, J, K, L, N, o, O, P, Q, R, p int32
	var b, h, S, q, T, r, s, U, V, W, t, u, X, Y, v, Z int32
	var w, x, aa, ab, i, ac, e, ad, y, j, z, A, B, k, ae, af int32
	var C, ag, ah, D, ai, aj, ak, al, E, l, am, an, ao, F, d int32
	_ = am
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if G&48 != 0 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H != 25437567 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+672))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if J == L {
		d = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if N == 1 {
		goto c
	}
	p = f
d:
	b = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if b == 0 {
		d = b
		goto a
	}
	h = b & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S != 0 {
		d = b
		goto a
	}
	q = h - -64
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(b)>>6)&16380-256)))))
	r = int32(uint32(b) >> 3)
	if int32(uint32(T)>>(uint(r)%32))&1 != 0 {
		d = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	if U != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == 1 {
		d = b
		goto a
	}
	w = 1
	x = r&131071 + w
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(x)%32))&w == aa {
		d = b
		goto a
	}
	i = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i)
	ad = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if y != 0 {
		goto f
	}
	B = i
g:
	k = b & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(b&-8-8)))
	C = af & -4
i:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 1 {
		goto j
	}
	E = B
k:
	if E == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == 0 {
		goto b
	}
	am = 8
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	ao = an - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(ao))
b:
	m.G0 = e + 16
	d = b
a:
	m.StepsLeft = c
	return d
c:
	o = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+152))
	m.StepsLeft = c - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, g, l0, l1)
	a = m.M
	c = m.StepsLeft
	if Q == o {
		d = o
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = R
	goto d
e:
	V = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	t = 7
	u = b & t
	if u == t {
		goto l
	}
	v = u
m:
	m.StepsLeft = c - 1
	Fn3508(m, W, b&-8, v)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return b
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b&-4096)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[19])))
	v = Y
	goto m
f:
	j = *(*int32)(unsafe.Add(a, uint32(y)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	if j != 0 {
		goto n
	}
o:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(A)
	B = A
	goto g
n:
	z = 0
	m.StepsLeft = c - 1
	Fn1154(m, j, 8495374, z, e+8, 31, z)
	a = m.M
	c = m.StepsLeft
	goto o
p:
	F = 0
	m.StepsLeft = c - 1
	Fn10874(m, F, F)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = k + 32
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+3444))
	if ai == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+3440))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = c - 1
	Fn3524(m, ak, b)
	a = m.M
	c = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	E = al
	goto k
}
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, N, c, O, p, q, P, h, r, i, d, Q, s, t, f, R int32
	var u, S, T, U, V, W, v, X, w, x, y, Y, Z, z, aa, A int32
	var B, e, j, ab, C, ac, D, k, ad, ae, E, F, af, ag, G, ah int32
	var H, I, ai, aj, l, ak, al, g, am, J, an, ao, ap, aq, ar, n int32
	var as, K, at int32
	var L, au int64
	o = 0
	L = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	au = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25436552
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if q == o {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+60))
	h = P
	r = q << 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if d != 0 {
		goto f
	}
g:
	s = 4
	t = r - s
	if t != 0 {
		h = h + s
		r = t
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8608364
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(g)+792))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = am + J
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au | -498216206336
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ao
	m.StepsLeft = b - 1
	ap = Fn5055(m, l0, 25436520, c+40, J, c+8)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	if l != 0 {
		goto h
	}
	K = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if n != 0 {
		goto j
	}
k:
	m.G0 = c + 48
	m.StepsLeft = b
	return ap
l:
	f = d & -1048576
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if S != 0 {
		goto m
	}
	v = f - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(d)>>6)&16380-256)))))
	w = int32(uint32(d) >> 3)
	if int32(uint32(X)>>(uint(w)%32))&1 != 0 {
		goto a
	}
	x = 1
	y = w&131071 + x
	Y = 0
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(Z)>>(uint(y)%32))&x == Y {
		goto a
	}
	z = 7
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[19])))
	if uint32(z) <= uint32(A) {
		goto n
	}
	B = A
o:
	m.StepsLeft = b - 1
	Fn3593(m, B|d)
	a = m.M
	b = m.StepsLeft
a:
	e = *(*int32)(unsafe.Add(a, uint32(i)+72))
	j = e & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 0 {
		goto b
	}
	C = j - -64
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(e)>>6)&16380-256)))))
	D = int32(uint32(e) >> 3)
	if int32(uint32(ac)>>(uint(D)%32))&1 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if ad != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ah == 1 {
		goto b
	}
	H = 1
	I = D&131071 + H
	ai = 0
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(aj)>>(uint(I)%32))&H == ai {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
b:
	goto c
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+839)))
	if Q&1 == 0 {
		goto l
	}
	goto g
m:
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(T)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, U, d, W)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	B = z
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = 7
	F = e & E
	if F == E {
		goto q
	}
	G = F
r:
	m.StepsLeft = b - 1
	Fn3508(m, ae, e&-8, G)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[19])))
	G = ag
	goto r
h:
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = as
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(n)+792))
	*(*int32)(unsafe.Add(a, uint32(n)+792)) = at - 1
	goto k
}
func Fn5197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, g, h, n, o, p, d, q, r, f int32
	var i, s, e int64
	j = m.G0
	c = j - 16
	m.G0 = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i&-4294967296 != -541165879296 {
		goto b
	}
	e = i
c:
	if e&-4294967296 == -493921239040 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = e&4294967295 ^ -536870912001
	f = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b - 1
	k = Fn1810(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		f = 0
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = s
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	g = base.I32_wrap_i64(e)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = c + 12
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn5362(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	d = p
f:
	if d != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	f = base.B2i32(d != 0)
	goto a
e:
	m.StepsLeft = b - 1
	o = Fn5363(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	d = o
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -493921239040
	goto h
}
func Fn5254(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b, C, l, D, E, n, o, p, q, r, s, g, F, G, h int32
	var t, H, d, I, u, v, f, J, i, e, j, K, L, w, x, N int32
	var O, P, Q, R, S, k, T, U, y, z, A, V, W int32
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(l)+72))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	n = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	if l1 != 0 {
		o = 25454128
	} else {
		o = 25454104
	}
	p = 4
	m.StepsLeft = c - 1
	q = Fn5881(m, l0, o, l, n, p, p)
	a = m.M
	c = m.StepsLeft
	r = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if q == 0 {
		y = s
		z = 0
		A = r
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		m.StepsLeft = c - 1
		g = Fn1633(m, l0, 9, 1, b+16, 0)
		a = m.M
		c = m.StepsLeft
		if g != 0 {
			*(*int64)(unsafe.Add(a, uint32(g+24))) = 0
		} else {
		}
		F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		G = *(*int32)(unsafe.Add(a, uint32(F)+796))
		if G != 0 {
			h = b + 4
			t = 0
			H = m.G0
			d = H - 16
			m.G0 = d
			I = *(*int32)(unsafe.Add(a, uint32(h)))
			u = *(*int32)(unsafe.Add(a, uint32(I)+88))
			v = *(*int32)(unsafe.Add(a, uint32(u)+248))
			*(*int32)(unsafe.Add(a, uint32(u)+248)) = t
			if v == t {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(h)))
				J = *(*int32)(unsafe.Add(a, uint32(f)+1100))
				if 1 < J {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(f)+160))
					*(*int32)(unsafe.Add(a, uint32(f)+160)) = i + 1
					e = *(*int32)(unsafe.Add(a, uint32(h)))
					j = *(*int32)(unsafe.Add(a, uint32(e)+84))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1304)))
					if K != 0 {
						k = i
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)+1100))
						if L == 4 {
							k = i
						} else {
							w = 1
							*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(w)
							x = 12
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + x
							*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
							N = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 4
							*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
							O = *(*int32)(unsafe.Add(a, uint32(e)+88))
							m.StepsLeft = c - 1
							Fn5501(m, O, e, d+x)
							a = m.M
							c = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(d)+4))
							Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
							*(*int32)(unsafe.Add(a, uint32(P))) = Q
							R = 0
							*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(R)
							S = *(*int32)(unsafe.Add(a, uint32(f)+160))
							k = S - w
						}
					}
					*(*int32)(unsafe.Add(a, uint32(f)+160)) = k
				}
			}
			m.G0 = d + 16
		} else {
		}
		T = *(*int32)(unsafe.Add(a, uint32(b)+8))
		U = *(*int32)(unsafe.Add(a, uint32(b)+12))
		y = U
		z = g
		A = T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = b + 32
	m.StepsLeft = c
	return z
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, x, y, z, A, b, B, C, h, i, D, E, F, j, G, k int32
	var H, I, l, e, J, K, L, N, O, P, n, o, p, Q, R, S int32
	var T, U, V, q, f, W, X, Y, Z, r, s, t, aa, u, ab, v int32
	var ac, ad, w, ae, af, ag, ah, ai, aj, g, ak, al int32
	var am, an int64
	_ = U
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d&7 != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d&-8)+4))
	if x != 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if z&2 != 0 {
		goto a
	}
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if C&2 == 0 {
		goto f
	}
	r = 1
g:
	m.G0 = b + 80
	if r != 0 {
		goto d
	}
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 1
d:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(al)
	goto a
c:
	if d&1 != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+1004))
	if ae == d {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+148))
	if d != ah {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if aj&8 != 0 {
		goto a
	}
j:
	g = 21
e:
	m.StepsLeft = c - 1
	ak = Fn5892(m, l0, l1, l2, g)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		goto d
	}
	m.StepsLeft = c
	return 0
f:
	h = 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E | 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + j
	H = *(*int32)(unsafe.Add(a, uint32(k)+1984))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	e = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	K = Fn6638(m, l0, J+72, k+372, b+h, b+16)
	a = m.M
	c = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if K == e {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l | 4
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	P = 631
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	n = 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	o = b + 32
	p = b + 36
	m.StepsLeft = c - 1
	Q = Fn7000(m, l0, l1, o, b+n, p)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if Q == 0 {
		f = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = V + 16
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = an&4294967293 | -541165879294
	f = 1
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	r = f
	goto g
k:
	m.StepsLeft = c - 1
	U = Fn1070(m, p, l0, l1, o)
	a = m.M
	c = m.StepsLeft
	f = e
	goto b
h:
	s = int32(uint32(d) >> 1)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if uint32(int32(uint32(aa)>>5)) <= uint32(s) {
		goto a
	}
	u = 23
	ab = *(*int32)(unsafe.Add(a, uint32(t+24)))
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	if v == 0 {
		g = u
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(d)>>4)&268435452)))
	if int32(uint32(ac)>>(uint(s)%32))&1 == 0 {
		g = u
		goto e
	}
	goto a
i:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if ag&1 == 0 {
		goto j
	}
	goto a
	goto a
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, h, u, L, ap, ba, bb, l, N, aq, ar, bc, j, as, n, o int32
	var at, au, av, bd, be, aw, O, bf, bg, bh, ax, ay, az, aA, bi, aB int32
	var bj, bk, bl, F, bm, bn, bo, aC, aD, i, v, aE, w, G, bp, P int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, c, aF, p, aG, bA, bB int32
	var aH, Q, R, S, aI, bC, bD, bE, bF, bG, x, aJ, y, H, bH, T int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, aK, q, aL, bS, bT int32
	var aM, U, V, W, aN, bU, bV, bW, bX, bY, z, aO, A, I, bZ, X int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, e, aP, r, aQ, ca, cb int32
	var aR, Y, Z, aa, aS, cc, cd, ce, cf, cg, k, B, aT, C, J, ch int32
	var ab, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, f, aU, s, aV, cs int32
	var ct, aW, ac, ad, ae, aX, cu, cv, cw, cx, cy, D, aY, E, K, cz int32
	var af, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, g, aZ, t, a0, cK int32
	var cL, a1, ag, ah, ai, a2, cM, cN, cO, cP, cQ, aj int32
	var a3, cR, a4, ak, a5, al, a6, am, cS, a7, an, a8, ao int64
	a9 = m.G0
	h = a9 - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(u+72)))
	if a3&-4294967296 != -498216206336 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -532575944704
	z = 7
	aO = u + 72
	a6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if uint64(a6) < 18446743571198377984 {
		goto g
	}
	A = base.I32_wrap_i64(a6)
	I = A & -1048576
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if bZ != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if b0 == 0 {
		goto g
	}
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(b1)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto g
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if b2 == 1 {
		goto x
	}
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, b7, A, b9)
	a = m.M
	b = m.StepsLeft
g:
	am = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = am
	if uint64(am) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if e == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aP != u {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(z) < uint32(r) {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aR = cb + r
	if uint32(aR) < uint32(z) {
		goto l
	}
	Y = 8
	Z = aR
A:
	if uint32(z) < uint32(r) {
		goto B
	}
	aa = r
C:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aa
	if uint32(Y) < uint32(Z) {
		goto D
	}
	aS = Y
E:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aS - aa
F:
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	k = base.I32_wrap_i64(a3)
	*(*int64)(unsafe.Add(a, uint32(k+16))) = base.I64_extend_i32_u(l2) | -541165879296
	B = 1
	aT = k + 24
	a7 = *(*int64)(unsafe.Add(a, uint32(aT)))
	if uint64(a7) < 18446743571198377984 {
		goto h
	}
	C = base.I32_wrap_i64(a7)
	J = C & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if ch != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)+8))))
	if ci == 0 {
		goto h
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(cj)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto h
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if ck == 1 {
		goto G
	}
H:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, cp, C, cr)
	a = m.M
	b = m.StepsLeft
h:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = an
	if uint64(an) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if f == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aU != k {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(B) < uint32(s) {
		goto I
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aW = ct + s
	if uint32(aW) < uint32(B) {
		goto m
	}
	ac = 2
	ad = aW
J:
	if uint32(B) < uint32(s) {
		goto K
	}
	ae = s
L:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ae
	if uint32(ac) < uint32(ad) {
		goto M
	}
	aX = ac
N:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aX - ae
O:
	*(*int64)(unsafe.Add(a, uint32(h))) = cS | -498216206336
	D = 2
	aY = k + 32
	a8 = *(*int64)(unsafe.Add(a, uint32(aY)))
	if uint64(a8) < 18446743571198377984 {
		goto i
	}
	E = base.I32_wrap_i64(a8)
	K = E & -1048576
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if cz != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)+32))
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if cA == 0 {
		goto i
	}
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(cB)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if cC == 1 {
		goto P
	}
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, cH, E, cJ)
	a = m.M
	b = m.StepsLeft
i:
	ao = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = ao
	if uint64(ao) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao)&-1048576)))
	if g == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aZ != k {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(D) < uint32(t) {
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a1 = cL + t
	if uint32(a1) < uint32(D) {
		goto n
	}
	ag = 3
	ah = a1
S:
	if uint32(D) < uint32(t) {
		goto T
	}
	ai = t
U:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ai
	if uint32(ag) < uint32(ah) {
		goto V
	}
	a2 = ag
W:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a2 - ai
X:
	aj = k
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return aj
w:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	ap = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ba = 25454256
	bb = m.G0
	l = bb - 16
	m.G0 = l
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq == ap {
		goto Y
	}
	j = aq
Z:
	switch j {
	case 0, 9, 10, 11:
		goto aa
	case 1:
		goto ab
	case 2, 3, 4:
		n = 0
		o = j
		goto a
	case 5, 6, 7:
		goto ac
	default:
	case 13, 14, 15:
		goto ad
	case 17, 18, 19:
		goto ae
	case 21, 22, 23:
		goto af
	case 25, 26, 27:
		as = j
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if i == 0 {
		aj = L
		goto r
	}
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(l2) | -541165879296
	v = 1
	aE = i + 24
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)))
	if uint64(a4) < 18446743571198377984 {
		goto j
	}
	w = base.I32_wrap_i64(a4)
	G = w & -1048576
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if bp != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(G)+32))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bq == 0 {
		goto j
	}
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(br)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bs == 1 {
		goto ah
	}
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, bx, w, bz)
	a = m.M
	b = m.StepsLeft
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = ak
	if uint64(ak) < 18446743571198377984 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if c == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aF != i {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(v) < uint32(p) {
		goto aj
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aH = bB + p
	if uint32(aH) < uint32(v) {
		goto o
	}
	Q = 2
	R = aH
ak:
	if uint32(v) < uint32(p) {
		goto al
	}
	S = p
am:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = S
	if uint32(Q) < uint32(R) {
		goto an
	}
	aI = Q
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aI - S
ap:
	*(*int64)(unsafe.Add(a, uint32(h))) = cR | -498216206336
	x = 2
	aJ = i + 32
	a5 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if uint64(a5) < 18446743571198377984 {
		goto k
	}
	y = base.I32_wrap_i64(a5)
	H = y & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(H)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if bI == 0 {
		goto k
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto k
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if bK == 1 {
		goto aq
	}
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, y, bR)
	a = m.M
	b = m.StepsLeft
k:
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = al
	if uint64(al) < 18446743571198377984 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if d == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aK != i {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(x) < uint32(q) {
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aM = bT + q
	if uint32(aM) < uint32(x) {
		goto p
	}
	U = 3
	V = aM
at:
	if uint32(x) < uint32(q) {
		goto au
	}
	W = q
av:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = W
	if uint32(U) < uint32(V) {
		goto aw
	}
	aN = U
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aN - W
ay:
	aj = i
	goto r
a:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[41]))
	if au == at {
		O = at
		goto t
	}
	av = 0
	bd = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if bd == av {
		O = av
		goto t
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if be&128 != 0 {
		goto az
	}
	aw = 1
aA:
	O = aw
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = *(*int32)(unsafe.Add(a, _consts[43]))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	ax = Fn5881(m, l0, ba, bf, bg, n, bh)
	a = m.M
	b = m.StepsLeft
	ay = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ax
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	if ax != 0 {
		goto aB
	}
	aC = az
	aD = ay
	i = L
aC:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	m.G0 = l + 16
	goto ag
ac:
	n = 2
	o = j
	goto a
s:
	n = 16
	o = as
	goto a
Y:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if 16 < uint32(ar) {
		as = 25
		goto s
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[44]))))
	j = bc
	goto Z
af:
	n = 12
	o = j
	goto a
ae:
	n = 8
	o = j
	goto a
ab:
	n = 7
	o = j
	goto a
ad:
	n = 6
	o = j
	goto a
aa:
	n = 4
	o = j
	goto a
az:
	aw = 2
	goto aA
aB:
	aA = 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi != 0 {
		F = aA
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, _consts[41]))
	if aB == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if bj == 0 {
		goto u
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bk&16 == 0 {
		F = aA
		goto q
	}
u:
	if N == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = bl & 1
q:
	m.StepsLeft = b - 1
	bm = Fn1633(m, l0, (o+O)&255, F, l+12, N)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = bo
	aD = bn
	i = bm
	goto aC
aD:
	F = 0
	goto q
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+172)))
	if bu != bw {
		goto j
	}
	goto ai
aE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ap
o:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bC != 1 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bD != 0 {
		goto e
	}
	if aF != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bF) < uint32(bG) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aj:
	aG = 2
	if uint32(aG) < uint32(p) {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Q = aG
	R = bA + p
	goto ak
al:
	S = v
	goto am
an:
	aI = R
	goto ao
aF:
	m.StepsLeft = b - 1
	bE = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto aE
	}
	goto aG
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+172)))
	if bM != bO {
		goto k
	}
	goto ar
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto ay
p:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bU != 1 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bV != 0 {
		goto f
	}
	if aK != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = i
	bX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bX) < uint32(bY) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto f
as:
	aL = 3
	if uint32(aL) < uint32(q) {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+196))
	U = aL
	V = bS + q
	goto at
au:
	W = x
	goto av
aw:
	aN = V
	goto ax
aI:
	m.StepsLeft = b - 1
	bW = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto aH
	}
	goto aJ
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+172)))
	if b4 != b6 {
		goto g
	}
	goto y
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto F
l:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cc != 1 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if cd != 0 {
		goto b
	}
	if aP != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = u
	cf = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cf) < uint32(cg) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	aQ = 8
	if uint32(aQ) < uint32(r) {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Y = aQ
	Z = ca + r
	goto A
B:
	aa = z
	goto C
D:
	aS = Z
	goto E
aL:
	m.StepsLeft = b - 1
	ce = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto aK
	}
	goto aM
G:
	cl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn+172)))
	if cm != co {
		goto h
	}
	goto H
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto O
m:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cu != 1 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cv != 0 {
		goto c
	}
	if aU != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = k
	cx = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cx) < uint32(cy) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	aV = 2
	if uint32(aV) < uint32(s) {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ac = aV
	ad = cs + s
	goto J
K:
	ae = B
	goto L
M:
	aX = ad
	goto N
aO:
	m.StepsLeft = b - 1
	cw = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto aN
	}
	goto aP
P:
	cD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+172)))
	if cE != cG {
		goto i
	}
	goto Q
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto X
n:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cM != 1 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cN != 0 {
		goto d
	}
	if aZ != 0 {
		goto aR
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = k
	cP = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cP) < uint32(cQ) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
R:
	a0 = 3
	if uint32(a0) < uint32(t) {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ag = a0
	ah = cK + t
	goto S
T:
	ai = D
	goto U
V:
	a2 = ah
	goto W
aR:
	m.StepsLeft = b - 1
	cO = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto aQ
	}
	goto v
	goto v
}
func Fn5394(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, u, g, d, k, v, h, l, w, n, o, p, x, i int32
	var q, y, r, s, z, A, B, j, C, D, E, t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = c & -1048576
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	if u != 0 {
		goto c
	}
	if 3 <= uint32(e) {
		goto d
	}
	t = 16
e:
	m.StepsLeft = a
	return base.I64_extend_i32_u(t)
c:
	if uint32(e) < 3 {
		j = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = *(*int32)(unsafe.Add(b, uint32(f)+4))
	k = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	if k != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[46])))
	if p == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	i = x
	q = p << 2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(g-y) <= 1048575 {
		goto b
	}
	r = 4
	s = q - r
	if s != 0 {
		i = i + r
		q = s
		goto i
	}
h:
	z = *(*int32)(unsafe.Add(b, uint32(c-8)))
	A = *(*int32)(unsafe.Add(b, uint32(z&-4)))
	m.StepsLeft = a - 1
	B = Fn3419(m, A+996, g)
	b = m.M
	a = m.StepsLeft
	j = B
a:
	m.StepsLeft = a
	return base.I64_extend_i32_u(j + 24)
b:
	j = (e<<2 + 7) & -8
	goto a
f:
	v = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[48])))
	h = v
	l = k << 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(g-w) <= 1048575 {
		goto b
	}
	n = 4
	o = l - n
	if o != 0 {
		h = h + n
		l = o
		goto j
	}
	goto g
d:
	C = *(*int32)(unsafe.Add(b, uint32(f)+32))
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	E = Fn3419(m, C+996, D)
	b = m.M
	a = m.StepsLeft
	t = E + 16
	goto e
}
func Fn5404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, o, f, g, p, h, q, r, s, i, t, c, j, u, v int32
	var k, l, w, x, y, z, n int32
	switch l1 {
	case 0:
		c = 4
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		d = 2
		goto b
	case 7:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604121
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(j)+72))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	k = *(*int32)(unsafe.Add(a, uint32(v+c<<3)))
	if k != 0 {
		goto i
	}
	l = j + 72
	m.StepsLeft = b - 1
	w = Fn6632(m, l0, l, c, 1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(x+56)))
	z = *(*int32)(unsafe.Add(a, uint32(y+c<<3)))
	n = z
k:
	m.StepsLeft = b
	return n
c:
	c = 43
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	o = *(*int32)(unsafe.Add(a, uint32(e)+72))
	f = *(*int32)(unsafe.Add(a, uint32(o+56)))
	g = d << 3
	p = *(*int32)(unsafe.Add(a, uint32(f+g)))
	if p != 0 {
		goto l
	}
	h = e + 72
	m.StepsLeft = b - 1
	q = Fn6632(m, l0, h, d, 1)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r+56)))
	i = s
n:
	t = *(*int32)(unsafe.Add(a, uint32(i+g)+4))
	m.StepsLeft = b
	return t
h:
	d = 82
	goto b
g:
	c = 46
	goto a
f:
	c = 44
	goto a
e:
	c = 11
	goto a
d:
	c = 64
	goto a
l:
	i = f
	goto n
m:
	m.StepsLeft = b
	return 0
i:
	n = k
	goto k
j:
	m.StepsLeft = b
	return 0
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, d, h, E, F, G, H, I, b, i, g, e, J, K, L, j int32
	var N, k, l, n, o, O, p, P, Q, R, q, r, s, t, f, u int32
	var S, T, v, w, x, U, y, V, W, X, z, A, B, C int32
	D = m.G0
	d = D - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	G = *(*int32)(unsafe.Add(a, uint32(F+56)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if h != H {
		goto b
	}
	I = m.G0
	b = I - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 45 {
		goto d
	}
	g = i
e:
	switch g - 2 {
	case 0:
		e = 0
		goto a
	default:
	case 3:
		goto f
	case 7:
		goto g
	case 11:
		goto h
	case 15:
		goto i
	case 19:
		goto j
	case 23:
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return C
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 45 {
		goto m
	}
	f = t
n:
	if base.B2i32(28 <= uint32(f))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(f)%32))&1 == 0) != 0 {
		goto l
	}
	u = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[49])))
	m.StepsLeft = c - 1
	v = Fn5881(m, l0, 25377512, S, h, T, u)
	a = m.M
	c = m.StepsLeft
	w = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	if v != 0 {
		goto o
	}
	z = u
	A = x
	B = w
p:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	C = z
	goto c
q:
	C = q
	goto c
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K+56)))
	j = *(*int32)(unsafe.Add(a, uint32(L+e<<2)+876))
	if j != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	k = Fn5434(m, l0, g)
	a = m.M
	c = m.StepsLeft
	l = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if k == 0 {
		goto s
	}
	o = b + 12
t:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = 0
	m.StepsLeft = c - 1
	P = Fn1633(m, l0, g, base.B2i32(O != p), o, p)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = P
	r = R
	s = Q
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	m.G0 = b + 16
	goto q
f:
	e = 1
	goto a
k:
	e = 6
	goto a
j:
	e = 5
	goto a
i:
	e = 4
	goto a
h:
	e = 3
	goto a
g:
	e = 2
	goto a
d:
	g = 2
	goto e
s:
	q = 0
	r = n
	s = l
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 20
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	o = b + 12
	goto t
m:
	f = 2
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = 0
	m.StepsLeft = c - 1
	V = Fn1633(m, l0, f, base.B2i32(U != y), d+12, y)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = V
	A = X
	B = W
	goto p
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, h, k, l, o, e, d, p, q, r, i, n, f, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = l2 + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(g-h) < uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 + h
	if c == 0 {
		goto b
	}
	n = c
	f = h + c
d:
	if base.B2i32(uint32(l1) < uint32(c))|base.B2i32(uint32(c+g) <= uint32(l1)) == 0 {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, f, l1, l2)
a:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(s)
b:
	m.StepsLeft = b
	return
c:
	k = c
	l = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o != 0 {
		goto b
	}
	e = l << 1
	m.StepsLeft = b - 1
	d = Fn1064(m, k, e)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e-1))) = uint8(r)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(e-i) < uint32(j) {
		k = d
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2 + i
	n = d
	f = d + i
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
e:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, f, n+(l1-c), l2)
	goto a
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, k, h, i, l, n, p, f, d, q, r, s, j, o, g int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = l2 + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(h-i) < uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i + l2
	if e == 0 {
		goto b
	}
	o = e
	g = i + e
d:
	if uint32(l1) < uint32(h) {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l1+e, l2)
a:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l2))) = uint8(t)
b:
	m.StepsLeft = b
	return
c:
	l = h
	n = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p != 0 {
		goto b
	}
	f = l << 1
	m.StepsLeft = b - 1
	d = Fn1064(m, n, f)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d-1))) = uint8(s)
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(f-j) < uint32(k) {
		l = f
		n = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2 + j
	o = d
	g = d + j
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
e:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l1+o, l2)
	goto a
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, g, e, h, r, i, s, j, t, d, u, k, l, v int32
	var w, x, y, z, n, A, B, o, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6986(m, c+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&8 == 0 {
		goto a
	}
	e = int32(uint32(g) >> 8)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = int32(uint32(r)>>6) & 31
	if uint32(e) < uint32(i) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = s + (e-i)<<3
d:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 25515568)&base.B2i32(l != 25515592) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if w == x {
		goto e
	}
a:
	f = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if n != 25515568 {
		goto f
	}
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if A&96 != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+24)))
	o = B
i:
	f = base.B2i32(o == l2)
	goto b
c:
	j = l0 + e<<3 + 16
	goto d
f:
	if n != 25515592 {
		f = 0
		goto b
	}
	goto g
h:
	o = 0
	goto i
}
func Fn5585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, k, X, v, w, g, x, Y, l, y, d, Z, aa, c, ab int32
	var e, z, n, A, h, B, C, D, E, o, F, G, H, ac, I, J int32
	var K, L, N, p, q, r, O, ad, P, Q, R, s, t, S, ae, af int32
	var T, U, ag, ah, i, ai, V, aj, ak, al, j, u, am, an int32
	_, _ = ai, ak
	W = m.G0
	f = W - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 0 {
		goto d
	}
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if al != 0 {
		goto b
	}
	j = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == j {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return l0
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = 32 - X
	w = int32(1) << (uint(v) % 32)
	g = k
	x = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Y) < 2 {
		goto a
	}
	l = g + w<<2
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Z != 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if aa == l {
		goto g
	}
	c = d + 128
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = -2
	n = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A = n * -480352335
	if uint32(A) <= 1 {
		goto h
	}
	h = A & z
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = int32(uint32(h) >> (uint(B) % 32))
	D = C << 2
	E = e + D
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if o == 0 {
		goto a
	}
	F = 32 - B
	if e != 0 {
		goto j
	}
	G = 0
k:
	H = e + G<<2
	if h == o&-2 {
		goto l
	}
m:
	I = -1
	J = int32(int64(I<<(uint(F)%32)) ^ int64(I))
	K = J & (C + 1)
	L = e + K<<2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto a
	}
	p = 2
	q = N
	r = K
	O = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q&-2 {
		goto o
	}
p:
	P = (p + r) & J
	Q = e + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		p = p + 1
		q = R
		r = P
		O = Q
		goto n
	}
a:
	V = x - 1
	if V != 0 {
		g = g + 4
		x = V
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj)+48)), base.Ui32(int32(8)<<(uint(v)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
h:
	h = z
	goto i
j:
	G = int32(1) << (uint(F) % 32)
	goto k
c:
	if uint32(s) < 2 {
		goto a
	}
	if s&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = 1
	U = af - T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto s
	}
	i = 0
t:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(U)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ac = *(*int32)(unsafe.Add(a, uint32(D+H)))
	if ac == n {
		s = o
		t = E
		goto c
	}
	goto m
o:
	ad = *(*int32)(unsafe.Add(a, uint32(H+r<<2)))
	if ad == n {
		s = q
		t = O
		goto c
	}
	goto p
q:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae + S
	goto r
s:
	i = T << (uint(32-ag) % 32)
	goto t
}
func Fn5586(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, o, j, k, c, f, l, p, g, q, r, s, n, t, u int32
	var v, e, h, w, x int32
	_, _ = s, u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25457236
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		j = 32 - o
		k = int32(1) << (uint(j) % 32)
		c = k<<2 + d + 16
		f = d
		l = k
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			p = *(*int32)(unsafe.Add(a, uint32(f)))
			if uint32(p) < 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c-8)))
				if base.B2i32(g == c+4)|base.B2i32(g == 0) != 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(c-12)))
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+48)), base.Ui32(r<<2)))
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
			n = l - 1
			if n != 0 {
				c = c + 28
				f = f + 4
				l = n
				continue
			}
			break
			break
		}
		t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(int32(32)<<(uint(j)%32))))
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if v != 0 {
	} else {
		e = l0 + 4
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if h == e {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(w))) = h
			x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn5595(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, f, j, W, u, v, g, w, X, k, x, d, Y, Z, c, aa int32
	var e, y, l, z, h, A, B, C, D, n, E, F, G, ab, H, I int32
	var J, K, L, o, p, q, N, ac, O, P, Q, r, s, R, ad, ae int32
	var S, T, af, ag, i, ah, U, ai, aj, ak, t, al, am int32
	_, _ = ah, aj
	V = m.G0
	f = V - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto d
	}
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ak != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == l0+4 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = am
b:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = 32 - W
	v = int32(1) << (uint(u) % 32)
	g = j
	w = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(X) < 2 {
		goto a
	}
	k = g + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if Y != 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if Z == k {
		goto g
	}
	c = d + 128
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = -2
	l = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = l * -480352335
	if uint32(z) <= 1 {
		goto h
	}
	h = z & y
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(uint32(h) >> (uint(A) % 32))
	C = B << 2
	D = e + C
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if n == 0 {
		goto a
	}
	E = 32 - A
	if e != 0 {
		goto j
	}
	F = 0
k:
	G = e + F<<2
	if h == n&-2 {
		goto l
	}
m:
	H = -1
	I = int32(int64(H<<(uint(E)%32)) ^ int64(H))
	J = I & (B + 1)
	K = e + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto a
	}
	o = 2
	p = L
	q = J
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p&-2 {
		goto o
	}
p:
	O = (o + q) & I
	P = e + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		o = o + 1
		p = Q
		q = O
		N = P
		goto n
	}
a:
	U = w - 1
	if U != 0 {
		g = g + 4
		w = U
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ai)+48)), base.Ui32(int32(8)<<(uint(u)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto a
h:
	h = y
	goto i
j:
	F = int32(1) << (uint(E) % 32)
	goto k
c:
	if uint32(r) < 2 {
		goto a
	}
	if r&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 1
	T = ae - S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto s
	}
	i = 0
t:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(T)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn1135(m, c, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(C+G)))
	if ab == l {
		r = n
		s = D
		goto c
	}
	goto m
o:
	ac = *(*int32)(unsafe.Add(a, uint32(G+q<<2)))
	if ac == l {
		r = p
		s = N
		goto c
	}
	goto p
q:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + R
	goto r
s:
	i = S << (uint(32-af) % 32)
	goto t
}
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, c, i, j, k, l, d, n, o, p, q, s, r, t int32
	var f, u, v, w int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	switch e - 1 {
	case 0:
		goto d
	case 1, 2, 3, 6:
		goto e
	case 4, 5:
		r = 16777216
		goto f
	case 7:
		goto g
	default:
	}
a:
	r = 0
f:
	m.StepsLeft = a - 1
	t = Fn5666(m, l0, e, g, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return t
b:
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+4))
	m.StepsLeft = a - 1
	w = Fn5666(m, l0, e, g, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return w
d:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(q)+4)))
	if s != 0 {
		goto a
	}
	f = q
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, _consts[18])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, _consts[18])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = c
	goto b
j:
	c = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if uint32(i) <= 14 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k != 0 {
		c = k
		goto m
	}
	goto k
n:
	j = int32(1) << (uint(i) % 32)
	if j&19871 != 0 {
		goto l
	}
	if j&12384 != 0 {
		goto a
	}
	goto o
p:
	f = d
	goto b
h:
	d = l
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if uint32(n) <= 14 {
		goto r
	}
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if p != 0 {
		d = p
		goto q
	}
	goto i
r:
	o = int32(1) << (uint(n) % 32)
	if o&19871 != 0 {
		goto p
	}
	if o&12384 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, y, j, z, A, d, B, e, C, D, f, E, F, k, G int32
	var l, n, H, I, J, g, K, L, N, O, h, P, Q, o, p, R int32
	var S, T, q, r, s, U, t, V, W int32
	var X, Y, i, u, v, w, Z int64
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(j)+72))
	A = *(*int32)(unsafe.Add(a, uint32(z+56)))
	d = *(*int32)(unsafe.Add(a, uint32(A)+844))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn6985(m, b+24, d, l0, B)
	a = m.M
	c = m.StepsLeft
	e = b + 16
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if C != 0 {
		goto c
	}
	n = 0
	m.StepsLeft = c - 1
	H = Fn6640(m, l0, j+72, l1, e)
	a = m.M
	c = m.StepsLeft
	if H == n {
		t = n
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(I-16))) = Y
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(J-8))) = i
	if i&-4294967296 != -498216206336 {
		goto b
	}
	g = base.I32_wrap_i64(i)
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+6)))
	if O&2 == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	if u&-4294967296 != -498216206336 {
		goto a
	}
	h = base.I32_wrap_i64(u)
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(o != 25515568)&base.B2i32(o != 25515592) != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if v&96 != 0 {
		goto a
	}
	p = base.I32_wrap_i64(v)
	if p&128|base.B2i32(p&7 == 6) != 0 {
		goto a
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if w == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))+8)))
	if R&14 == 0 {
		goto b
	}
a:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(g+56)))
	q = *(*int32)(unsafe.Add(a, uint32(T)+840))
	if q != 0 {
		goto f
	}
	r = g
g:
	*(*int64)(unsafe.Add(a, uint32(S-8))) = base.I64_extend_i32_u(r) | -498216206336
b:
	m.StepsLeft = c - 1
	s = Fn5155(m, l0, l3, 0, 0)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto h
	}
i:
	t = s
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	m.G0 = b + 32
	m.StepsLeft = c
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = int32(uint32(D) >> 8)
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = int32(uint32(F)>>6) & 31
	if uint32(f) < uint32(k) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = G + (f-k)<<3
k:
	X = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	goto e
j:
	l = d + f<<3 + 16
	goto k
f:
	r = q
	goto g
h:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(U-16)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Z
	goto i
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, y, l, e, n, z, o, A, B, C, D, E, F, c, i int32
	var G, p, H, q, r, I, J, s, t, K, L, f, d, N, O, u int32
	var j, P, Q, v int32
	var k, w, R, g int64
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(25493792 <= uint32(l))&base.B2i32(uint32(l) < 25494656) != 0 {
		j = h
		goto d
	}
	e = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if z&48 != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A != 25437567 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+672))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if C == E {
		goto j
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if F != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		f = c
		goto a
	}
	i = c & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		f = c
		goto a
	}
	p = i - -64
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-256)))))
	q = int32(uint32(c) >> 3)
	if int32(uint32(H)>>(uint(q)%32))&1 != 0 {
		f = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+32))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if J == 1 {
		f = c
		goto a
	}
	s = 1
	t = q&131071 + s
	K = 0
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(t)>>3)&32764-256)))))
	if int32(uint32(L)>>(uint(t)%32))&s == K {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	d = f
b:
	if d != 0 {
		goto l
	}
m:
	if d != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
d:
	k = -515396075520
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P-16))))
	if Q&8 != 0 {
		g = k
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if w&-4294967296 == -515396075520 {
		g = k
		goto c
	}
	v = base.I32_wrap_i64(w)
	if v == 0 {
		g = k
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(v+40)))
	g = int64(uint64(R)>>3)&1 | -515396075520
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	m.StepsLeft = b
	return 1
h:
	d = e
	goto b
i:
	d = e
	goto b
j:
	d = e
	goto b
k:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto b
l:
	if e != d {
		e = d
		goto g
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if 25493792 <= uint32(u) {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(u) < 25494656 {
		j = d
		goto d
	}
	goto e
	goto e
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, i, f, g, e, j, k, l, n, o, p int32
	var q, r, s int64
	h = m.G0
	b = h - 48
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(q)
	d = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = b + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if l1 == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(r)
	g = b + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if uint32(l1) <= 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	m.StepsLeft = c - 1
	e = Fn2013(m, l0, b+44, b+32, b+20)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	m.G0 = b + 48
	m.StepsLeft = c
	return base.B2i32(e != 0)
a:
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -489626271744
	goto e
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, d, i, j int32
	var k, l, n int64
	e = m.G0
	b = e - 16
	m.G0 = b
	if 1 < uint32(l1) {
		k = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
		if k<<32 != -541165879296 {
			*(*int32)(unsafe.Add(a, _consts[18])) = 8622566
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l1 == 2 {
				*(*int32)(unsafe.Add(a, _consts[18])) = 8607433
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				l = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
				if l<<32 != -541165879296 {
					*(*int32)(unsafe.Add(a, _consts[18])) = 8622528
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
					n = *(*int64)(unsafe.Add(a, uint32(l2)+16))
					*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 4
					*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(n)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
					g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
					h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
					m.StepsLeft = c - 1
					d = Fn1998(m, l0, b+12, g, h)
					a = m.M
					c = m.StepsLeft
					if d != 0 {
						*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -489626271744
					} else {
					}
					i = *(*int32)(unsafe.Add(a, uint32(b)+4))
					j = *(*int32)(unsafe.Add(a, uint32(b)+8))
					*(*int32)(unsafe.Add(a, uint32(i))) = j
					m.G0 = b + 16
					m.StepsLeft = c
					return base.B2i32(d != 0)
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[18])) = 8607433
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5862(m *base.Module, l0 float64) int32 {
	var d int64
	var b, a, c, f, g, h, e, i, j, k, l, n int32
	d = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(int64(uint64(d)>>48)) & 32768
	a = base.I32_wrap_i64(int64(uint64(d) >> 32))
	c = a & 2147483647
	if 2146435072 <= uint32(c) {
		if d&4503599627370495 == 0 {
			f = 0
		} else {
			f = int32(uint32(a)>>10)&511 | 512
		}
		return b | f | 31744
	}
	if 1089470464 <= uint32(c) {
		return b | 31744
	}
	g = base.I32_wrap_i64(d)
	if 1058013184 <= uint32(c) {
		h = int32(uint32(a) >> 10)
		return (h|base.B2i32(a&511|g != 0))&int32(uint32(a)>>9)&1 + (h&2097151 - 1032192 | b)
	}
	if 1046478848 <= uint32(c) {
		e = a&1048575 | 1048576
		i = int32(uint32(c) >> 20)
		j = 1018 - i
		k = int32(uint32(e) >> (uint(1019-i) % 32))
		l = -1
		n = int32(uint32(e)>>(uint(j)%32))&(k|base.B2i32(e&int32(int64(l<<(uint(j)%32))^int64(l))|g != 0))&1 + (k | b)
	} else {
		n = b
	}
	return n
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, o, l, p, n, q, d int32
	if uint32(l2) <= 2 {
		goto c
	}
	if uint32(l2) < 1073741823 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = o + l
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, l)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = p - 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn5976(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = q
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if n != 0 {
		d = n
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 == 0 {
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if l2 == 1 {
		goto e
	}
	if 127 < uint32(c) {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if g == 255 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 127 < uint32(h) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	if i == 255 {
		goto a
	}
	j = f + g<<8 + i<<2
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto a
	}
	d = k
	goto b
e:
	if 255 < uint32(c) {
		goto a
	}
	j = f + c<<2 + 16384
	goto f
}
func Fn6119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, f, x, y, k, z, l, A, B, C, D, E, F, n, G int32
	var d, H, o, p, I, J, q, g, r, K, s, L, N, O, P, e int32
	var t, u, h int32
	var i, Q, v, j int64
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 3513, 3515, c+8)
	a = m.M
	b = m.StepsLeft
	h = F
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	n = c + 8
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	m.StepsLeft = b - 1
	l = Fn6050(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	h = l
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int64)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto j
	}
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(j) {
		goto m
	}
	s = 0
n:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	s = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto n
}
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, f, l, c, b, e, n, o, p, q, h, r, i, s, j, t int32
	var u, v, w, g int32
	_ = w
	k = l2
	f = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	m.StepsLeft = d - 1
	b = Fn1061(m, 160)
	a = m.M
	d = m.StepsLeft
	if b == f {
		g = f
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
		*(*int32)(unsafe.Add(a, uint32(b))) = 25493436
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
		p = 258
		*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(p)
		q = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = b + 8
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25493308
		h = 7
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(h)
		m.StepsLeft = d - 1
		Fn3799(m, c+12, n|h)
		a = m.M
		d = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = *(*int32)(unsafe.Add(a, uint32(b)+152))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if uint32(i) < uint32(s) {
			j = r + i<<4
		} else {
			j = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
		if t != 0 {
			g = b
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			m.StepsLeft = d - 1
			w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
			a = m.M
			d = m.StepsLeft
			m.StepsLeft = d - 1
			Fn1062(m, b)
			a = m.M
			d = m.StepsLeft
			g = f
		}
	}
	m.G0 = c + 48
	m.StepsLeft = d
	return g
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, f, l, c, b, e, n, o, p, q, h, r, i, s, j, t int32
	var u, v, w, g int32
	_ = w
	k = l2
	f = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	m.StepsLeft = d - 1
	b = Fn1061(m, 160)
	a = m.M
	d = m.StepsLeft
	if b == f {
		g = f
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
		*(*int32)(unsafe.Add(a, uint32(b))) = 25493436
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
		*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
		p = 258
		*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(p)
		q = 7
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = b + 8
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25493308
		h = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(h)
		m.StepsLeft = d - 1
		Fn3799(m, c+12, n|h)
		a = m.M
		d = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = *(*int32)(unsafe.Add(a, uint32(b)+152))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if uint32(i) < uint32(s) {
			j = r + i<<4
		} else {
			j = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
		if t != 0 {
			g = b
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			m.StepsLeft = d - 1
			w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
			a = m.M
			d = m.StepsLeft
			m.StepsLeft = d - 1
			Fn1062(m, b)
			a = m.M
			d = m.StepsLeft
			g = f
		}
	}
	m.G0 = c + 48
	m.StepsLeft = d
	return g
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, f, k, c, b, e, l, n, o, p, q, r, h, s, i, t int32
	var u, v, w, g int32
	_ = w
	j = l2
	f = 0
	k = m.G0
	c = k - 48
	m.G0 = c
	m.StepsLeft = d - 1
	b = Fn1061(m, 160)
	a = m.M
	d = m.StepsLeft
	if b == f {
		g = f
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
		*(*int32)(unsafe.Add(a, uint32(b))) = 25493436
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
		*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
		o = 258
		*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(o)
		p = 7
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
		q = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = b + 8
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25493308
		m.StepsLeft = d - 1
		Fn3799(m, c+12, l)
		a = m.M
		d = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		h = *(*int32)(unsafe.Add(a, uint32(b)+152))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if uint32(h) < uint32(s) {
			i = r + h<<4
		} else {
			i = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
		t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
		if t != 0 {
			g = b
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			m.StepsLeft = d - 1
			w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
			a = m.M
			d = m.StepsLeft
			m.StepsLeft = d - 1
			Fn1062(m, b)
			a = m.M
			d = m.StepsLeft
			g = f
		}
	}
	m.G0 = c + 48
	m.StepsLeft = d
	return g
}
func Fn6405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, k, l, G, c, f, H, n, I, g, o, J, e, p, K, d int32
	var q, L, h, r, i, s, j, N, O, P, Q, R, t, S, T, U int32
	var u, V, v, W, w, x, y, z, A, B, C int32
	var D, E int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 25515568)&base.B2i32(l != 25515592) != 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if G&96 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if base.B2i32(base.B2i32(c == 2789)|base.B2i32(c == 2788)|(base.B2i32(c == 2787)|base.B2i32(c == 2786))|(base.B2i32(c == 2785)|base.B2i32(c == 2784)|(base.B2i32(c == 2783)|base.B2i32(c == 2782)))|(base.B2i32(c == 2781)|base.B2i32(c == 2780)|base.B2i32(c == 2778)) == 0)&base.B2i32(c != 2779) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+1072))
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1072)) = 2056
	n = *(*int32)(unsafe.Add(a, uint32(f)+1168))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+1164))
	g = I
	o = n * 48
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if f+1068 == J {
		goto d
	}
e:
	B = 48
	C = o - B
	if C != 0 {
		g = g + B
		o = C
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	e = g + 20
	p = 8503668
	K = m.G0
	d = K - 32
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	h = L
	r = q * 12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&3 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	D = *(*int64)(unsafe.Add(a, uint32(j)+88))
	if N != base.I32_wrap_i64(D) {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if O != base.I32_wrap_i64(int64(uint64(D)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, d+16)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, _consts[53]))
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[55]))
	if R == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	if t == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[57]))
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if T < 4 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	E = *(*int64)(unsafe.Add(a, uint32(U+24)))
	if E&-4294967296 == -523986010112 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))+60))
	if u != 0 {
		goto i
	}
	v = 0
j:
	W = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, t, 4, 8451795, d)
	a = m.M
	b = m.StepsLeft
a:
	w = 12
	x = r - w
	if x != 0 {
		h = h + w
		r = x
		goto g
	}
f:
	y = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, e, y, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = g + 32
	if z != A {
		goto k
	}
l:
	m.G0 = d + 32
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto m
i:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	v = V
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	goto l
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, q, J, K, L, r, N, O, c, e, s, t, u, k int32
	var v, f, g, w, x, l, n, P, h, i, y, Q, z, o, A, B int32
	var R, C, S, T, U, D, V, j, E, p, W, F, X, G, Y, Z int32
	var aa, ab int64
	H = m.G0
	d = H - 16
	m.G0 = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if I&1 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if K&128 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	m.StepsLeft = b - 1
	Fn7027(m, d+8, L+2448, d+4)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c == 0 {
		goto a
	}
	if l4&16 != 0 {
		goto b
	}
	e = int32(uint32(l4) >> 12)
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e) < uint32(s) {
		goto e
	}
	g = e + 1
	w = g << 2
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn1064(m, x, w)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = n
	i = P
g:
	if g == i {
		goto d
	}
	y = (g - i) << 2
	if y == 0 {
		goto d
	}
	base.MemoryFill(m, h+i<<2, int32(0), y)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(h+e<<2)))
	z = h
	o = int32(uint32(l4)>>7) & 30
	A = Q
h:
	B = e << 2
	*(*int32)(unsafe.Add(a, uint32(z+B))) = A & int32(int64(int32(3)<<(uint(o)%32))^int64(int32(-1)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	C = R + B
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(int64(S) | int64(int32(1)<<(uint(o)%32)))
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if l4&16 == 0 {
		goto i
	}
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if Y&64 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, j, Z)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T & int32(int64(int32(3)<<(uint(f)%32))^int64(int32(-1)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U + u
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(int64(V) | int64(int32(2)<<(uint(f)%32)))
	m.StepsLeft = b - 1
	Fn7019(m, c, l0, l4, 8394721)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = e << 2
	k = t + u
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	f = int32(uint32(l4)>>7) & 30
	switch int32(uint32(v)>>(uint(f)%32)) & 3 {
	case 0:
		z = t
		o = f
		A = v
		goto h
	case 1:
		goto k
	default:
		goto b
	}
f:
	m.StepsLeft = b - 1
	l = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		h = l
		i = s
		goto g
	}
	goto b
i:
	p = int32(uint32(l4) >> 8)
	W = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = int32(uint32(W)>>6) & 31
	if uint32(p) < uint32(F) {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = X + (p-F)<<3
m:
	aa = *(*int64)(unsafe.Add(a, uint32(G)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	if aa == ab {
		goto c
	}
	goto j
l:
	G = j + p<<3 + 16
	goto m
}
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, d, j, g, w, x, k, y, l, h, n, z, A, o, B, p int32
	var C, q, e, f, b, r, D, E, F, i, s, t, G, H, I, J int32
	var K, L, N int32
	var u int64
	v = m.G0
	d = v - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+52))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(y) <= uint32(k) {
		goto b
	}
	l = g + 8
	if l != 0 {
		goto e
	}
	h = 4
f:
	if h != 0 {
		goto g
	}
	n = 4
h:
	z = *(*int32)(unsafe.Add(a, uint32(k<<2+n)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	o = *(*int32)(unsafe.Add(a, uint32(z&-8)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = int32(uint32(B)>>6) & 31
	if uint32(p) <= 16 {
		goto i
	}
	q = 25
j:
	m.StepsLeft = c - 1
	e = Fn1633(m, l0, q&255, l3, d+12, l4)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	u = -532575944704
l:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = u
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if b == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if r != e {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch D {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if G != 1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if H != 0 {
		goto a
	}
	if r != 0 {
		goto p
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(J) < uint32(K) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
a:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	m.G0 = d + 16
	m.StepsLeft = c
	return e
b:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = l
	goto f
g:
	n = h
	goto h
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))))
	q = C
	goto j
k:
	u = base.I64_extend_i32_u(f) | -498216206336
	goto l
q:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	s = 1
	if uint32(i) <= uint32(s) {
		goto r
	}
	t = i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+196))
	i = F
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+196))
	i = E + 1
	goto d
r:
	t = s
	goto s
p:
	m.StepsLeft = c - 1
	I = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if I == 0 {
		goto q
	}
	goto c
	goto c
}
func Fn6482(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j int64
	var b, k, r, s, t, f, l, n, u, v, w, x, y, z, o, A int32
	var B, d, p, C, D, E, F, G, g, q, H, I, J, h, K, L int32
	var N, e, i, O int32
	_, _ = B, K
	if l1 != 0 {
		goto c
	}
	j = -532575944704
d:
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = j
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if k != l0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if v != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(x) < uint32(y) {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if z == 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	p = *(*int32)(unsafe.Add(a, uint32(d)+144))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+968))
	if D == 3 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E != 99 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = G - 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= uint32(g) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = I - -1048576
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(J)+68))
	K = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(h)+1260)), base.Ui32(int32(1))))
	L = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+1276)), uint32(L))
	m.StepsLeft = c - 1
	Fn7353(m, h)
	a = m.M
	c = m.StepsLeft
a:
	m.StepsLeft = c
	return
c:
	j = base.I64_extend_i32_u(l1) | -498216206336
	goto d
m:
	N = m.G0
	e = N - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	i = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, i, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	Fn973(m, O, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = i
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	l = 1
	if uint32(f) <= uint32(l) {
		goto n
	}
	n = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	m.StepsLeft = c
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = t
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	f = s + 1
	goto b
n:
	n = l
	goto o
h:
	m.StepsLeft = c - 1
	w = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto m
	}
	goto i
j:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(o)
	A = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+2284)), base.Ui32(o)))
	goto k
l:
	m.StepsLeft = c - 1
	Fn10874(m, g, q)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6538(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, i, u, j, k, v, d, l, w, x, n, y, z, f int32
	var o, p, g, A, B, C, e, D, E, F, q, h, G, r, H, I int32
	var J int32
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 128
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	j = i + 664
	k = b + 28
	v = m.G0
	d = v - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if uint32(q) < 2 {
		goto a
	}
	if q != 2 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = 1
	H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h)+4)), base.Ui32(r)))
	if H != r {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+112))
	J = *(*int32)(unsafe.Add(a, uint32(I)+348))
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < x {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if n == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n+56)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z != 0 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	e = 1
c:
	m.G0 = d + 16
	goto g
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	p = Fn5648(m, j, l0, k, b+4, 8637760)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		e = p
		goto c
	}
	A = 8
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	C = B - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(C))
	e = p
	goto c
k:
	o = 0
	m.StepsLeft = c - 1
	Fn1154(m, f, 8485822, o, d+12, 13, o)
	a = m.M
	c = m.StepsLeft
	goto l
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto i
}
func Fn6564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, d, D, E, F, G, H, I, J, c, f, r, s, K, j int32
	var l, t, n, L, e, o, u, v, N, p, O, w, P, q, Q, x int32
	var y, R, g, S, T, z, U, V, W, X, A, B, Y, Z, h, aa int32
	var ab int32
	var ac, k int64
	i = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(D+16)))
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, d+19)
	a = m.M
	b = m.StepsLeft
	if H == i {
		h = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if I == 1 {
		goto e
	}
	z = d + 28
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	A = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Y = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, z, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	h = Y
a:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	m.G0 = d + 32
	m.StepsLeft = b
	return h
e:
	J = m.G0
	c = J - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = f & 7
	if r == 0 {
		goto f
	}
	s = 1
	if f&s != 0 {
		k = base.I64_extend_i32_u(int32(uint32(f)>>(uint(s)%32))) | -541165879296
		goto b
	}
	if r != 4 {
		k = -523986010112
		goto b
	}
	k = base.I64_extend_i32_u(f&-8) | -485331304448
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 52
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	m.StepsLeft = b - 1
	j = Fn6046(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	l = 0
	if j == l {
		g = l
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t&16 == 0 {
		goto g
	}
	e = j
	o = t
h:
	u = e + 8
	v = o & 64
	if o&1024 != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto j
	}
	q = P
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + Q<<1
	x = c + 28
	m.StepsLeft = b - 1
	Fn6418(m, x, l1, c+20)
	a = m.M
	b = m.StepsLeft
	y = x
l:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	g = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	m.G0 = c + 32
	if g == 0 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	m.StepsLeft = b - 1
	Fn11038(m, l1, 64, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	h = i
	goto a
f:
	k = base.I64_extend_i32_u(f) | -489626271744
	goto b
g:
	m.StepsLeft = b - 1
	n = Fn5955(m, j, l1)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	e = n
	o = L
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto m
	}
	p = N
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + O
	w = c + 28
	m.StepsLeft = b - 1
	Fn6424(m, w, l1, c+20)
	a = m.M
	b = m.StepsLeft
	y = w
	goto l
m:
	p = u
	goto n
j:
	q = u
	goto k
c:
	m.StepsLeft = b - 1
	Z = Fn7000(m, l1, z, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	h = Z
	goto a
}
func Fn6581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, t, k, u, v, w, x, y, z, c, h, A, l, B int32
	var n, o, C, D, p, q, E, F, f, d, r, G, H, I, g, J int32
	var K, L, N, O int32
	var s int64
	if l1 != 0 {
		goto d
	}
	i = 8637704
e:
	s = *(*int64)(unsafe.Add(a, uint32(i)))
	if s&-4294967296 != -498216206336 {
		goto f
	}
	e = base.I32_wrap_i64(s)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if t&48 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u != 25437567 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+672))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == y {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if z != 0 {
		f = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		f = c
		goto a
	}
	h = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		f = c
		goto a
	}
	l = h - -64
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(c)>>6)&16380-256)))))
	n = int32(uint32(c) >> 3)
	if int32(uint32(B)>>(uint(n)%32))&1 != 0 {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+32))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if C != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if D == 1 {
		f = c
		goto a
	}
	p = 1
	q = n&131071 + p
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(q)>>3)&32764-256)))))
	if int32(uint32(F)>>(uint(q)%32))&p == E {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	d = f
b:
	if d != 0 {
		goto l
	}
m:
	if d == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if G&48 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 25436536 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
d:
	i = l2 + 16
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	m.StepsLeft = b
	return 1
h:
	d = e
	goto b
i:
	d = e
	goto b
j:
	d = e
	goto b
k:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto b
l:
	if d != e {
		e = d
		goto g
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(uint32(g) < 25511696)|base.B2i32(25512032 <= uint32(g)) == 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&16 != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	m.StepsLeft = b
	return 1
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	m.StepsLeft = b
	return 1
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+344))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(O) | -515396075520
	m.StepsLeft = b
	return 1
}
func Fn6603(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, n, o, p, q, r, s, f, j, g, t, u, v, h, w int32
	var x, d, y, z, k, A, c, B, C, l int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto b
	}
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 2 {
		goto d
	}
e:
	if e == 1 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = f & 3
	if 2 <= uint32(j) {
		goto h
	}
	h = f & -4
	w = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if w&1 != 0 {
		goto i
	}
	d = h
j:
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if y&1 != 0 {
		goto k
	}
	k = d
l:
	A = *(*int32)(unsafe.Add(a, uint32(k+32)))
	c = A
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if B&8 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn6593(m, l0)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		e = l
		goto c
	}
b:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 2 {
		goto b
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = p
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = r
	goto a
h:
	if j == 3 {
		goto m
	}
	g = f & -4
	t = 0
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if u&1 == t {
		c = g
		goto a
	}
	v = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	c = v & -8
	goto a
i:
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	d = x & -8
	goto j
k:
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	k = z & -8
	goto l
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, q, x, r, f, g, y, i, z, A, B, C, D, E, F, G int32
	var H, I, b, h, d, s, j, e, t, J, K, u, k, l, n, v int32
	var L, N, O, P, Q int32
	var w, o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = *(*int32)(unsafe.Add(a, uint32(q-16)))
	r = q + l1<<3
	w = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(w) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(w)
	g = f & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+32))
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if z == 0 {
		goto a
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(A)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if B == 1 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[19])))
	m.StepsLeft = c - 1
	Fn3508(m, G, f, I)
	a = m.M
	c = m.StepsLeft
a:
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(r))) = o
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if b == 0 {
		goto b
	}
	h = 1
	d = int32(uint32(x)>>21) + l1
	s = *(*int32)(unsafe.Add(a, uint32(b)+188))
	j = p | h
	if s != j {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(d) < uint32(e) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+196))
	u = K + e
	if uint32(u) < uint32(d) {
		goto c
	}
	k = d + h
	l = u
i:
	if uint32(d) < uint32(e) {
		goto j
	}
	n = e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	if uint32(k) < uint32(l) {
		goto l
	}
	v = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v - n
b:
	m.StepsLeft = c
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if D != F {
		goto a
	}
	goto g
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if L != 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if N != 0 {
		goto d
	}
	if s != 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(P) < uint32(Q) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, b, 21)
	a = m.M
	c = m.StepsLeft
d:
	goto b
h:
	t = d + h
	if uint32(t) < uint32(e) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+196))
	k = t
	l = J + e
	goto i
j:
	n = d
	goto k
l:
	v = l
	goto m
o:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = c - 1
	O = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto o
	}
	goto e
	goto e
}
func Fn6631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, e, f, c, k, l, n, o, p, q, d int32
	_ = q
	switch l1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64, 65, 66, 67, 69, 72, 73, 74, 75, 76, 79, 80, 81, 82, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96:
		d = 0
		goto a
	default:
	case 47, 62:
		goto c
	case 68:
		goto d
	case 83:
		goto e
	case 84:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8583363
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return d & 1
d:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if e&1|base.B2i32(e&2 == 0) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+296))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
b:
	d = 1
	goto a
f:
	i = 0
	j = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[58]))))
	d = base.B2i32(j == i)
	goto a
e:
	d = 1
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	d = h ^ 1
	goto a
}
func Fn6685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, e, k, f, l, n, o, g, p, q int32
	d = 0
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 27
	e = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 & 124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	m.StepsLeft = c - 1
	l = Fn6680(m, f, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		m.StepsLeft = c - 1
		Fn1062(m, g)
		a = m.M
		c = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	m.G0 = b + 96
	m.StepsLeft = c
	return l
}
func Fn6702(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, i, x, y, z, f, c, A, B, q, C, j, D, E, g, F int32
	var e, d, k, G, n, H, I, J, K, L, N, O, P, Q, R, o int32
	var p, S, h, T, U, r, V, s, l, W, t, X, Y, u, Z int32
	var v int64
	w = m.G0
	i = w - 16
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 25515544 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	f = base.I32_wrap_i64(v)
	if v&-4294967296 != -523986010112 {
		goto e
	}
	c = 0
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if A&8 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	E = D & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	g = f + 8
	F = m.G0
	e = F - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == j {
		goto b
	}
	k = d & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+32))
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if H == 0 {
		goto b
	}
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(I)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if J == 1 {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, P, d, R)
	a = m.M
	b = m.StepsLeft
b:
	o = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if p == 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, p, p+128, e+8, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if r&4 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	c = f
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if L != O {
		goto b
	}
	goto h
d:
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if g == U {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1413(m, h+128, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if S != 0 {
		goto a
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if V != 0 {
		goto n
	}
	u = r
o:
	Z = u & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(Z)
	goto l
n:
	s = c + 40
	l = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W & -2
	t = l + 4
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(s+X<<2) {
		l = t
		goto p
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	u = Y
	goto o
}
func Fn6751(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, h, e, i, d, p, q, r, j, s, t, u, k, l, f int32
	var n, v, w, g int32
	o = m.G0
	b = o - 16
	m.G0 = b
	h = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch e & 7 {
	case 0:
		goto c
	default:
		g = h
	case 4:
		goto d
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
d:
	i = 4
	d = e ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != -1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j == s {
		f = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 1 {
		goto f
	}
	k = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	m.StepsLeft = c - 1
	l = Fn6029(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		f = l
		goto a
	}
	n = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	g = n
	goto b
c:
	m.StepsLeft = c - 1
	Fn3402(m, l0, e)
	a = m.M
	c = m.StepsLeft
	g = h
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f | 4
	n = 1
	goto h
e:
	m.StepsLeft = c - 1
	Fn3403(m, l0, d)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = r
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	k = u
	goto g
}
func Fn6815(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, b, f, k, l, n, g, o, h, p, i int32
	var j int64
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if f == k {
		goto a
	}
	g = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	h = o + g<<3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 669
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = p + 1
c:
	j = 21474836480
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = j
	i = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l0 + 92
	m.StepsLeft = c
	return l0
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
a:
	m.StepsLeft = c - 1
	l = Fn11146(m, b+5184, 8)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	g = n
	goto b
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, d, F, G, H, q, r, I, J, K, s, L, N, t, u int32
	var O, g, v, f, h, P, l, Q, R, S, T, U, V, W, X, Y int32
	var Z, c, w, i, aa, ab, x, n, y, z, A, ac, ad, ae, af, ag int32
	var o, B, ah, j, ai, C, aj, k, ak int32
	var D, p int64
	e = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = base.B2i32(G == 1)
	m.StepsLeft = b - 1
	q = Fn5439(m, F, l3, d)
	a = m.M
	b = m.StepsLeft
	if q == e {
		o = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(q) | -498216206336
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r == I {
		goto f
	}
	s = r
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(L+s<<2))) = l3
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = *(*int32)(unsafe.Add(a, uint32(O+u<<2-4)))
	v = g + 24
	D = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(D) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(D)
	h = f & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if Q == 0 {
		goto b
	}
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(R)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if S == 1 {
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, X, f, Z)
	a = m.M
	b = m.StepsLeft
b:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(v))) = p
	if uint64(p) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if w != g {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(i) {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+196))
	x = ab + i
	if x == 0 {
		goto c
	}
	n = x
m:
	y = base.B2i32(i != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = y
	z = 2
	if uint32(n) <= uint32(z) {
		goto n
	}
	A = n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = A - y
p:
	o = 1
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
i:
	C = 0
	aj = m.G0
	k = aj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	m.StepsLeft = b - 1
	ak = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = 0
	ah = m.G0
	j = ah - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	m.StepsLeft = b - 1
	ai = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ai
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	J = Fn11117(m, l0+76, 8, 32)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		o = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = K
	goto g
j:
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+68))
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if U != W {
		goto b
	}
	goto k
q:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto p
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if ad != 0 {
		goto a
	}
	if w != 0 {
		goto r
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	af = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(af) < uint32(ag) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	if i != 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+196))
	n = aa + 2
	goto m
n:
	A = z
	goto o
r:
	m.StepsLeft = b - 1
	ae = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto q
	}
	goto e
	goto e
}
func Fn6921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, f, g, l, c, n, o, t, h, u, i, j, p, d, q int32
	var r, v, k, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+8))
		l = *(*int32)(unsafe.Add(a, uint32(f)+12))
		if l != 0 {
			c = g
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				n = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				if n != 0 {
					m.StepsLeft = b - 1
					Fn1062(m, n)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				o = c + 4
				if uint32(o) < uint32(g+l<<2) {
					c = o
					continue
				}
				break
				break
			}
			t = *(*int32)(unsafe.Add(a, uint32(f)+8))
			h = t
		} else {
			h = g
		}
		if h != 4 {
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u + 1
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+8))
		p = *(*int32)(unsafe.Add(a, uint32(i)+12))
		if p != 0 {
			d = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				q = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = 0
				if q != 0 {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				r = d + 4
				if uint32(r) < uint32(j+p<<2) {
					d = r
					continue
				}
				break
				break
			}
			v = *(*int32)(unsafe.Add(a, uint32(i)+8))
			k = v
		} else {
			k = j
		}
		if k == 4 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w - 1
	m.StepsLeft = b
	return
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, c, g, h, r, s, t, u, i, j, v, w, k, x, d int32
	var y, l, e, n, z, A, o, p, B, C int32
	f = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if q != 1 {
		d = l1
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(g) <= 255 {
		goto e
	}
	m.StepsLeft = b - 1
	x = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = l2 - d
	e = int32(uint32(l) >> 1)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(y) < uint32(e+n) {
		goto f
	}
	o = n
g:
	p = l & -2
	if p != 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + e
	goto b
c:
	m.StepsLeft = b
	return 1
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == r {
		goto j
	}
	i = g
	j = h
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(v+j))) = uint8(i)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	k = c + 2
	if uint32(k) < uint32(l2) {
		c = k
		goto d
	}
	goto b
j:
	m.StepsLeft = b - 1
	s = Fn1105(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		i = u
		j = t
		goto k
	}
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	z = Fn1106(m, f, e)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = A
		goto g
	}
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, B+o<<1, d, p)
	goto i
}
func Fn7018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, g, q, h, r, i, j, s, k, t, d, u, e, v, l int32
	var n, o, w, f, x int32
	c = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = base.B2i32(uint32(q) <= uint32(g))
	if h == 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i != 0 {
		goto f
	}
g:
	d = 1
a:
	if h == 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1304)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(l)
	n = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, n, l)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(o < 2)|base.B2i32(o == 3) == 0 {
		goto j
	}
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+1304)) = uint8(v)
	f = n
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = x - 1
	m.G0 = c
	m.StepsLeft = b
	return f
c:
	if l1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(r) < uint32(c) {
		goto c
	}
	goto e
f:
	j = 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int32)(unsafe.Add(a, uint32(s)+568))
	if k == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if t != k {
		d = j
		goto a
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0+92+d<<2)))
	if uint32(u) < uint32(c) {
		goto c
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto k
l:
	m.StepsLeft = b - 1
	w = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	f = w
	goto b
}
func Fn7102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, g, q, h, r, i, d, j, s, k, t, l, e, n int32
	var u, o int32
	var v, w, x int64
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if c == f {
	} else {
		g = 1
		q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(g)))
		if q != g {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if h != 1 {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	if d == i {
	} else {
		j = 1
		s = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(j)))
		if s != j {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if k != 1 {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	if e == l {
	} else {
		n = 1
		u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(n)))
		if u != n {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if o != 1 {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = x
	m.StepsLeft = b
	return
}
func Fn7114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, A, d, n, o, f, p, g, i, q, r, j, B, s, t, u int32
	var v, k, h, l, C, w, x, y, z, D, e int32
	c = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == c {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = -2
	o = l1 * -1640531527
	if uint32(o) <= 1 {
		goto e
	}
	f = o & n
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = int32(uint32(f) >> (uint(p) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2)))
	if i == 0 {
		e = c
		goto a
	}
	q = 32 - p
	if d != 0 {
		goto g
	}
	r = 0
h:
	j = d + r<<2
	if f == i&-2 {
		goto i
	}
j:
	s = -1
	t = int32(int64(s<<(uint(q)%32)) ^ int64(s))
	u = t & (g + 1)
	v = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if v == 0 {
		e = c
		goto a
	}
	k = 2
	h = u
	l = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == l&-2 {
		goto l
	}
b:
	w = (k + h) & t
	x = *(*int32)(unsafe.Add(a, uint32(d+w<<2)))
	if x != 0 {
		k = k + 1
		h = w
		l = x
		goto k
	}
	e = c
a:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b
	return 0
e:
	f = n
	goto f
g:
	r = int32(1) << (uint(q) % 32)
	goto h
c:
	if uint32(z) < 2 {
		e = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+y<<3)+4))
	e = D
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(j+g<<3)))
	if B == l1 {
		y = g
		z = i
		goto c
	}
	goto j
l:
	C = *(*int32)(unsafe.Add(a, uint32(j+h<<3)))
	if C == l1 {
		y = h
		z = l
		goto c
	}
	goto b
	goto b
}
func Fn7161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, j, k, l, n, v, w, o, f, x, g, y, z, d, p int32
	var A, B, C, q, D, E, r, F, e, G int32
	var s, H, c, t, h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if i != 0 {
		goto c
	}
	r = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.StepsLeft = b - 1
	G = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	j = u + i<<4
	s = *(*int64)(unsafe.Add(a, uint32(j-16)))
	k = base.I32_wrap_i64(s)
	switch k&3 - 1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	default:
	}
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	g = 0
	h = t
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if uint32(g) < uint32(y-z) {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn7123(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return E
a:
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	o = base.I32_wrap_i64(c)
	f = o & 3
	if uint32(f) < 2 {
		g = f
		h = c
		goto b
	}
	if f != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = s&-4 | 1
	goto a
e:
	l = k & -4
	n = l + 144
	v = *(*int32)(unsafe.Add(a, uint32(l)+148))
	switch v {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
	c = base.I64_extend_i32_u(n | 2)
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int64)(unsafe.Add(a, uint32(w)))
	c = H<<2 | 1
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(o&-4)+4))
	g = x
	h = c
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if p != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	q = A + B - C
k:
	m.StepsLeft = b - 1
	D = Fn7050(m, d, q, 8484937)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return D
j:
	q = p
	goto k
}
func Fn7224(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h int64
	var c, d, i, j, k, l, e, q, f, n, r, o, s, t, u, p int32
	var v, w int32
	_, _ = t, u
	g = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if g&-4294967296 == -523986010112 {
		goto a
	}
	c = base.I32_wrap_i64(g)
	h = *(*int64)(unsafe.Add(a, uint32(c)+88))
	d = int32(uint32(base.I32_wrap_i64(h))>>1)&255 - 100
	if 16 < uint32(d) {
		goto c
	}
	i = int32(1) << (uint(d) % 32)
	if i&94176 != 0 {
		goto d
	}
	j = 3
	if i&36864 != 0 {
		e = j
		goto b
	}
	if d != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(h)>>9)))+15)))
	l = 2
	if uint32(k-l) < uint32(l) {
		goto d
	}
	switch k {
	case 0:
		goto f
	case 1:
		e = j
		goto b
	default:
	}
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+96))
	f = int32(int64(q<<(uint(e)%32)) + int64(int32(120)))
	if f == 0 {
		goto e
	}
	n = l1 & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 5 {
		goto g
	}
h:
	u = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(f)))
e:
	p = 1
	v = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(p)))
	if v != p {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn7364(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	e = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o)+56)), base.Ui32(f)))
	goto h
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, g, z, A, B, l, n, C, D, E, F, o, G, c, H int32
	var p, q, I, J, r, h, s, K, t, L, N, O, P, e, u, v int32
	var f int32
	var i, j, w, x, k int64
	y = m.G0
	d = y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2 + 16
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(i)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 25520536 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if E&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn5044(m, l0, 3860, 3861, d+12)
	a = m.M
	b = m.StepsLeft
	f = F
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
d:
	o = d + 12
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	p = H - 16
	x = *(*int64)(unsafe.Add(a, uint32(p)))
	if x&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	f = 0
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(g+24)))
	j = *(*int64)(unsafe.Add(a, uint32(l)))
	w = j & 510
	if base.B2i32(w != 232)&base.B2i32(w != 210) != 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
		m.StepsLeft = b - 1
		C = Fn7433(m, l0, l+8, d, l2)
		a = m.M
		b = m.StepsLeft
		f = C
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 402, n, 3)
	a = m.M
	b = m.StepsLeft
	f = n
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	q = base.I32_wrap_i64(x)
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto h
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(K-8)))
	if 18446743528248705024 <= uint64(k) {
		goto k
	}
	t = 0
l:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto l
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, d, i, p, j, e, q, F, G, r, k, s, H, l, t, I int32
	var u, J, K, v, n, w, L, x, N, O, P, Q, g, R, b, o int32
	var S, T, U, V, W, X, Y, Z, aa, y, ab, ac, z, ad, ae, A int32
	var af, ag, ah, ai, B, C, D, aj, ak, f, al, h, am int32
	E = m.G0
	d = E - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i == 0 {
		goto b
	}
	p = 3
	if uint32(p) <= uint32(i) {
		goto c
	}
	j = i
d:
	e = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(q) <= uint32(e) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	r = 0
	k = 16
	s = d + k
	H = m.G0
	l = H - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	t = 1
	m.StepsLeft = c - 1
	I = Fn6547(m, l1, t, 344, t, s)
	a = m.M
	c = m.StepsLeft
	m.G0 = l + k
	if I == 0 {
		f = r
		goto a
	}
	u = e + 1
	if u != j {
		e = u
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(J) <= uint32(j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8527788
	K = m.G0
	v = 16
	n = K - v
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	w = 1
	m.StepsLeft = c - 1
	L = Fn6547(m, l1, w, 344, w, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = n + v
	if L == 0 {
		f = r
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if P == 1 {
		goto h
	}
	g = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	o = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	X = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	Y = Fn6850(m, l1, 25520392, b+24, b+32)
	a = m.M
	c = m.StepsLeft
	if Y == g {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	m.StepsLeft = c - 1
	am = Fn10873(m, 8584077, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = am
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return f
c:
	j = p
	goto d
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = c - 1
	O = Fn7292(m, l1, N, l2, l0+76)
	a = m.M
	c = m.StepsLeft
	f = O
	goto a
h:
	m.StepsLeft = c - 1
	Q = Fn7284(m, l1, x, l0+112, 0, l2)
	a = m.M
	c = m.StepsLeft
	f = Q
	goto a
j:
	f = C
	goto a
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+796))
	if aa != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= ab {
		goto m
	}
	B = y
	C = g
	D = o
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	m.G0 = b + 48
	goto j
k:
	m.StepsLeft = c - 1
	Fn5496(m, b+28)
	a = m.M
	c = m.StepsLeft
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1 + 52
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	z = b + 40
	m.StepsLeft = c - 1
	ad = Fn5187(m, l1, z)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		goto o
	}
	A = g
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = ah
	C = A
	D = ai
	goto n
o:
	m.StepsLeft = c - 1
	ae = Fn1981(m, l1, l2, z)
	a = m.M
	c = m.StepsLeft
	A = ae
	goto p
}
func Fn7294(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, u, v, d, w, k, x, y, z, A, e, l, B, C int32
	var D, E, g, F, h, n, G, o, i, p, H, q, j, r, I, s int32
	var J, K, L, N int64
	_, _ = A, E
	f = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	J = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	m.StepsLeft = b - 1
	Fn7106(m, c+44, u, c+4, l0+76, l0+80)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	if d == f {
	} else {
		k = 1
		x = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(k)))
		if x == k {
			y = *(*int32)(unsafe.Add(a, uint32(d)))
			z = *(*int32)(unsafe.Add(a, uint32(y)))
			m.StepsLeft = b - 1
			A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(c)+44))
		if e == 0 {
		} else {
			l = 1
			B = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(l)))
			if B != l {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				m.StepsLeft = b - 1
				E = m.T0[D].(func(*base.Module, int32) int32)(m, e)
				a = m.M
				b = m.StepsLeft
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	g = c + 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if F != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(g)+8))
		if h == 0 {
		} else {
			n = 1
			G = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(n)))
			if G != n {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(h)+4))
				if o != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(g)+4))
		if i == 0 {
		} else {
			p = 1
			H = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(p)))
			if H != p {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(i)+4))
				if q != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			}
		}
		j = *(*int32)(unsafe.Add(a, uint32(g)))
		if j == 0 {
		} else {
			r = 1
			I = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(r)))
			if I != r {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(j)+4))
				if s != 1 {
					m.StepsLeft = b - 1
					Fn1062(m, s)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var S uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, d, e, w, U, V, W, X, f, x, y, Y, Z, aa, ab int32
	var c, z, k, g, A, ac, B, C, h, ad, D, E, F, G, l, n int32
	var o, p, q, ae, r, i, af, s, t, ag, H, I, ah, ai, J, aj int32
	var ak, K, al, am, an, ao, u, ap, aq, L, ar, as, N, O, at, au int32
	var P, av, aw, Q, ax, ay, az, aA, v, aB, aC, R, aD int32
	_, _, _, _, _, _, _ = X, ab, af, ap, ar, aB, aD
	j = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == j {
		goto c
	}
	w = 1
	U = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(w)))
	if U != w {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = x
	if f == x {
		goto d
	}
	y = 1
	Y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f)+4)), base.Ui32(y)))
	if Y != y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
d:
	c = l0 + 40
	m.StepsLeft = b - 1
	z = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto f
	}
	ag = m.G1
	H = 40
	*(*int32)(unsafe.Add(a, uint32(ag+H))) = z
	I = 8530256
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+H)))
	m.StepsLeft = b - 1
	J = Fn927(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, _consts[62]))
	if aj < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ak = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	K = ak
h:
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	am = *(*int32)(unsafe.Add(a, _consts[64]))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if an == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	ap = Fn985(m, I, ao, 1, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, u)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	aq = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	L = 25925896
	m.StepsLeft = b - 1
	ar = Fn985(m, J, aq, 1, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[64])) = am
	*(*int32)(unsafe.Add(a, _consts[63])) = al
	if base.B2i32(K == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = m.G1
	N = 40
	*(*int32)(unsafe.Add(a, uint32(as+N))) = t
	O = 8530192
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at+N)))
	m.StepsLeft = b - 1
	P = Fn927(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, _consts[62]))
	if av < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	Q = aw
n:
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if az == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aA = Fn1018(m, O)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aB = Fn985(m, O, aA, 1, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, v)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	aC = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	aD = Fn985(m, P, aC, 1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[64])) = ay
	*(*int32)(unsafe.Add(a, _consts[63])) = ax
	if base.B2i32(Q == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	A = g & 128
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = g & 15
	if B == k {
		n = k
		o = k
		goto a
	}
	C = m.G1
	h = C + 52
	ad = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad != D&1073741823 {
		s = 63
		goto b
	}
	if g&3 != 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E - 1
	t = 0
r:
	if t != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5423(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	t = s
	goto r
a:
	p = l0 + 44
s:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(n)))
	if q != ae {
		goto s
	}
	r = 0
	if base.B2i32(B == r)|base.B2i32(A == r) == r {
		goto t
	}
u:
	i = 0
	if base.B2i32(ac == i)&base.B2i32(i <= q) != 0 {
		s = i
		goto b
	}
	af = base.AtomicNotify(m, p, int32(0), int32(1))
	s = i
	goto b
e:
	if A != 0 {
		goto v
	}
w:
	F = D << 1 & (g << 29) >> 31 & 2147483647
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	if l == C+124 {
		n = F
		o = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = G
	n = F
	o = h
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = l0 + 56
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
	goto u
g:
	K = 0
	goto h
j:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto k
m:
	Q = 0
	goto n
p:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, y, j, r, z, A, B, s, X, d, t, C, D, E, Y, Z int32
	var aa, ab, ac, k, F, u, G, ad, H, I, J, f, l, ae, v, af int32
	var ag, ah, ai, aj, ak, al, am, an, K, L, ao, ap, aq, n, N, w int32
	var O, ar, g, as, o, c, P, p, at, x, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, h, Q, e, R, aE, aF, aG, aH, aI, aJ, S, i int32
	var aK, aL, T, U, aM, q, aN int32
	var V int64
	W = m.G0
	y = 16
	j = W - y
	m.G0 = j
	V = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	r = int32(uint32(base.I32_wrap_i64(V))>>1)&255 - 100
	if uint32(y) < uint32(r) {
		goto g
	}
	z = int32(1) << (uint(r) % 32)
	if z&94176 != 0 {
		goto h
	}
	if z&36864 != 0 {
		goto i
	}
	if r != 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>9)))+15)))
	B = 2
	if uint32(A-B) < uint32(B) {
		goto h
	}
	switch A {
	case 0:
		goto l
	case 1:
		goto i
	default:
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aM = m.G0
	q = aM - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	m.StepsLeft = b - 1
	aN = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aN
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	if l2 == 0 {
		goto e
	}
	n = l1
	N = l2
	w = l1 << 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(O) <= uint32(n) {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = ar + w
	as = m.G0
	o = as - 16
	m.G0 = o
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto b
	}
	P = 1
	switch c&(c<<(uint(P)%32)^-1)&3 - P {
	case 0:
		goto b
	default:
	case 2:
		goto d
	}
	p = c & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if at != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+32))
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if au == 0 {
		goto b
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(av)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if aw == 1 {
		goto o
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, aB, c&-4, aD)
	a = m.M
	b = m.StepsLeft
b:
	h = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto f
	}
	Q = 1
	switch h&(h<<(uint(Q)%32)^-1)&3 - Q {
	case 0:
		goto f
	default:
	case 2:
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if e == 0 {
		goto f
	}
	if c == 0 {
		goto j
	}
	R = 1
	switch c&(c<<(uint(R)%32)^-1)&3 - R {
	case 0:
		goto j
	default:
	case 2:
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if aE != 0 {
		goto a
	}
j:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aF != 1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+228))
	if aG != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(e)+212))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(aI) < uint32(aJ) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 27)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = o + 16
	T = 1
	U = N - T
	if U != 0 {
		n = n + T
		N = U
		w = w + 4
		goto n
	}
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = m.G0
	d = X - 16
	m.G0 = d
	if s == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4 + 12
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	m.StepsLeft = b - 1
	Z = Fn6752(m, s)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
k:
	m.G0 = d + 16
	goto e
l:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, k, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l2 == 0 {
		goto k
	}
	t = l1
	C = l2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7371(m, l0, t)
	a = m.M
	b = m.StepsLeft
	D = 1
	E = C - D
	if E != 0 {
		t = t + D
		C = E
		goto w
	}
	goto k
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	ac = m.G1
	k = l1
	F = l2
	u = l1 << 3
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(G) <= uint32(k) {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = ad + u
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(J)+92))
	if f == 0 {
		goto c
	}
	l = f & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if af == 0 {
		goto c
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ah == 1 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(v)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, al, f, an)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	K = 1
	L = F - K
	if L != 0 {
		k = k + K
		F = L
		u = u + 8
		goto x
	}
	goto u
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if aj != ak {
		goto c
	}
	goto z
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az+172)))
	if ay != aA {
		goto b
	}
	goto p
A:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if c == 0 {
		goto a
	}
	S = 1
	switch c&(c<<(uint(S)%32)^-1)&3 - S {
	case 0:
		goto a
	default:
	case 2:
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+228))
	if g == aL {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, i+200, o+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	m.StepsLeft = b - 1
	aH = Fn1535(m, e+200, e+228)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto A
	}
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(i)+228)) = 0
	goto a
}
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, s, t, c int64
	var e, i, u, k, j, l, v, n, w, x, o, p, y, z, A, B int32
	var f, C, g, q, D, E, F, r, G int32
	_ = G
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if uint32(l1) < uint32(e) {
		i = e + (l1 ^ -1)
		if uint32(i) < uint32(e) {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+560))
			k = u + i<<4
			h = *(*int64)(unsafe.Add(a, uint32(k)))
			j = base.I32_wrap_i64(h)
			l = j & 3
			v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
			if v == 2 {
				if l != 2 {
					c = d
				} else {
					n = j & -4
					w = *(*int32)(unsafe.Add(a, uint32(n)+4))
					switch w {
					case 0:
						c = d
					case 1:
						x = *(*int32)(unsafe.Add(a, uint32(n)))
						s = *(*int64)(unsafe.Add(a, uint32(x)))
						c = s<<2 | 1
					default:
						c = h & 4294967295
					}
				}
			} else {
				switch l - 1 {
				case 0:
					c = h&-4 | 1
				case 1, 2:
					o = j & -4
					p = o + 144
					y = *(*int32)(unsafe.Add(a, uint32(o)+148))
					switch y {
					case 0:
						c = d
					case 1:
						z = *(*int32)(unsafe.Add(a, uint32(p)))
						t = *(*int64)(unsafe.Add(a, uint32(z)))
						c = t<<2 | 1
					default:
						c = base.I64_extend_i32_u(p | 2)
					}
				default:
					c = d
				}
			}
			*(*int64)(unsafe.Add(a, uint32(l2))) = c
			m.StepsLeft = b - 1
			A = Fn7123(m, l0, c, l3)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b
			return A
		}
		B = m.G0
		f = B - 16
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(f))) = i
		m.StepsLeft = b - 1
		C = Fn10873(m, 8584077, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[18])) = C
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
		if q != 0 {
			r = q
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(g)+12))
			E = *(*int32)(unsafe.Add(a, uint32(g)+8))
			F = *(*int32)(unsafe.Add(a, uint32(g)))
			r = D + E - F
		}
		m.StepsLeft = b - 1
		G = Fn7050(m, g, r, 8481756)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return 0
	}
}
func Fn7483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, e, y, g, h, aP, aQ, aR, aS, s, aa, ab, o, z, aT, ac int32
	var aU, ad, aV, aW, ae, aX, af, E, F, G, ag, ah, ai, aj, aY, H int32
	var aZ, ak, a0, a1, al, I, J, K, am, an, ao, ap, A, t, L, aq int32
	var a2, a3, k, N, ar, as, a4, i, at, l, n, au, av, aw, a5, a6 int32
	var ax, O, a7, a8, a9, ay, az, aA, aB, ba, aC, bb, bc, bd, B, be int32
	var bf, bg, aD, aE, f, u, c, aF, p, aG, bh, bi, aH, P, Q, R int32
	var aI, bj, bk, bl, bm, bn, v, d, aJ, q, aK, bo, bp, aL, S, T int32
	var U, aM, bq, br, bs, bt, bu, aN, w, bv, r, j, C, bw, V, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, W, X, bH, x, bI, bJ, D int32
	var bK, Y, bL, Z int64
	aO = m.G0
	e = aO - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if g == h {
		D = y
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aP != aQ {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aR&8 != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = 1024
	ab = s & aa
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z&aa == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z&64 != 0 {
		goto t
	}
	H = aY
u:
	if ab != 0 {
		goto v
	}
	if o == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s&64 != 0 {
		goto x
	}
	al = a1
y:
	I = al
	J = o - 1
	K = H
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ao = base.B2i32(am == an)
	if am != an {
		A = ao
		goto i
	}
	ap = 1
	if J != 0 {
		I = I + 2
		J = J - ap
		K = K + ap
		goto z
	}
	A = ao
i:
	t = A
g:
	if t != 0 {
		D = y
		goto f
	}
h:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	aq = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	a2 = 25541144
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == aq {
		goto A
	}
	i = ar
B:
	switch i {
	case 0, 9, 10, 11:
		goto C
	case 1:
		goto D
	case 2, 3, 4:
		l = 0
		n = i
		goto a
	case 5, 6, 7:
		goto E
	default:
	case 13, 14, 15:
		goto F
	case 17, 18, 19:
		goto G
	case 21, 22, 23:
		goto H
	case 25, 26, 27:
		at = i
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return D
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aS&8 != 0 {
		goto h
	}
	goto r
s:
	if ab == 0 {
		goto I
	}
	if o == 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s&64 != 0 {
		goto K
	}
	ae = aW
L:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z&64 != 0 {
		goto M
	}
	af = aX
N:
	E = af
	F = o - 1
	G = ae
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = base.B2i32(ag == ah)
	if ag != ah {
		A = ai
		goto i
	}
	aj = 1
	if F != 0 {
		E = E + 2
		F = F - aj
		G = G + aj
		goto O
	}
	A = ai
	goto i
I:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z&64 != 0 {
		goto P
	}
	ac = aT
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s&64 != 0 {
		goto R
	}
	ad = aU
S:
	m.StepsLeft = b - 1
	aV = Fn1011(m, ac, ad, o<<1)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(aV == 0)
	goto g
P:
	ac = h + 8
	goto Q
R:
	ad = g + 8
	goto S
J:
	t = 1
	goto g
K:
	ae = g + 8
	goto L
M:
	af = h + 8
	goto N
t:
	H = h + 8
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s&64 != 0 {
		goto T
	}
	ak = aZ
U:
	m.StepsLeft = b - 1
	a0 = Fn1011(m, H, ak, o)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(a0 == 0)
	goto g
T:
	ak = g + 8
	goto U
w:
	t = 1
	goto g
x:
	al = g + 8
	goto y
V:
	if f == 0 {
		D = L
		goto f
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(e))) = bK | -489626271744
	u = 0
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if c == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if aF != f {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(u) < uint32(p) {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aH = bi + p
	if uint32(aH) < uint32(u) {
		goto j
	}
	P = 1
	Q = aH
X:
	if uint32(u) < uint32(p) {
		goto Y
	}
	R = p
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = R
	if uint32(P) < uint32(Q) {
		goto aa
	}
	aI = P
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aI - R
ac:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(e))) = bL | -489626271744
	v = 1
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = Z
	if uint64(Z) < 18446743571198377984 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z)&-1048576)))
	if d == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aJ != f {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(v) < uint32(q) {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aL = bp + q
	if uint32(aL) < uint32(v) {
		goto k
	}
	S = 2
	T = aL
ae:
	if uint32(v) < uint32(q) {
		goto af
	}
	U = q
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = U
	if uint32(S) < uint32(T) {
		goto ah
	}
	aM = S
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aM - U
aj:
	aN = 32
	*(*int64)(unsafe.Add(a, uint32(f+aN))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	w = l0 + aN
	bv = m.G0
	r = bv - 16
	m.G0 = r
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == 0 {
		goto e
	}
	C = j & -1048576
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if bw != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if bx == 0 {
		goto e
	}
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(by)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if bz == 1 {
		goto ak
	}
al:
	bE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, bE, j, bG)
	a = m.M
	b = m.StepsLeft
e:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	if W == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if X == 0 {
		goto n
	}
	if j != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = w
	m.StepsLeft = b - 1
	Fn1422(m, X, X+128, r+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = r + 16
	D = f
	goto f
a:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[67]))
	if av == au {
		O = au
		goto o
	}
	aw = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if a5 == aw {
		O = aw
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if a6&128 != 0 {
		goto ao
	}
	ax = 1
ap:
	O = ax
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a8 = *(*int32)(unsafe.Add(a, _consts[43]))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	ay = Fn5881(m, l1, a2, a7, a8, l, a9)
	a = m.M
	b = m.StepsLeft
	az = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	if ay != 0 {
		goto aq
	}
	aD = aA
	aE = az
	f = L
ar:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	m.G0 = k + 16
	goto V
E:
	l = 2
	n = i
	goto a
m:
	l = 16
	n = at
	goto a
A:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if 16 < uint32(as) {
		at = 25
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[44]))))
	i = a4
	goto B
H:
	l = 12
	n = i
	goto a
G:
	l = 8
	n = i
	goto a
D:
	l = 7
	n = i
	goto a
F:
	l = 6
	n = i
	goto a
C:
	l = 4
	n = i
	goto a
ao:
	ax = 2
	goto ap
aq:
	aB = 1
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba != 0 {
		B = aB
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[67]))
	if aC == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if bb == 0 {
		goto p
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bc&16 == 0 {
		B = aB
		goto l
	}
p:
	if N == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	B = bd & 1
l:
	m.StepsLeft = b - 1
	be = Fn1633(m, l1, (n+O)&255, B, k+12, N)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = bg
	aE = bf
	f = be
	goto ar
as:
	B = 0
	goto l
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ac
j:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bj != 1 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if bk != 0 {
		goto b
	}
	if aF != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bm) < uint32(bn) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	aG = 1
	if uint32(aG) < uint32(p) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	P = aG
	Q = bh + p
	goto X
Y:
	R = u
	goto Z
aa:
	aI = Q
	goto ab
au:
	m.StepsLeft = b - 1
	bl = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto at
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aj
k:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bq != 1 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if br != 0 {
		goto c
	}
	if aJ != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	bt = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bt) < uint32(bu) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ad:
	aK = 2
	if uint32(aK) < uint32(q) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+196))
	S = aK
	T = bo + q
	goto ae
af:
	U = v
	goto ag
ah:
	aM = T
	goto ai
ax:
	m.StepsLeft = b - 1
	bs = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto aw
	}
	goto ay
ak:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC+172)))
	if bB != bD {
		goto e
	}
	goto al
n:
	if j == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if bI != 1 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if w == bJ {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, r+12)
	a = m.M
	b = m.StepsLeft
	goto d
am:
	bH = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if bH != 0 {
		goto d
	}
	goto an
az:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto d
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, k, u, v, d, l, f, w, x, y, z, n, A int32
	var B, C, D, E, h, o, e, g, i, F, G, H, p, q, j int32
	_ = D
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	d = Fn10785(m, t, u, v, c+12)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 15 {
		goto b
	}
	h = l
c:
	if h == 7 {
		goto d
	}
	o = 5
e:
	if 0 < h {
		j = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(g) < uint32(d) {
		goto f
	}
	q = d
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
h:
	j = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) < uint32(d) {
		goto i
	}
	n = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	D = Fn10785(m, B, C, d, c+12)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = E
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	y = Fn11068(m, f, d-x, 256)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		j = 3
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = z
	goto j
d:
	o = 3
	goto e
f:
	i = d - g
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(F-g) < uint32(i) {
		goto k
	}
	p = g
l:
	q = p + i
	goto g
k:
	m.StepsLeft = b - 1
	G = Fn11068(m, e, i, 256)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = H
	goto l
}
func Fn7569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, f, n, o, p, q, r, g, s, h, t, d int32
	var e, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = e & -4294967296
	if i == -541165879296 {
		goto b
	}
	if uint64(e) <= 18446743528248705023 {
		goto c
	}
	if i == -493921239040 {
		goto d
	}
	g = base.I32_wrap_i64(e)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s&16 != 0 {
		d = g
		goto a
	}
	h = g
e:
	m.StepsLeft = b - 1
	t = Fn5955(m, h, l1)
	a = m.M
	b = m.StepsLeft
	d = t
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	k = Fn1778(m, l1, base.I32_wrap_i64(e), 0)
	a = m.M
	b = m.StepsLeft
	d = k
	goto a
c:
	if e == int64(-9223372036854775807-1) {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn1790(m, l1, base.F64_reinterpret_i64(e), 10)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n&16 == 0 {
		h = f
		goto e
	}
	d = f
	goto a
f:
	m.StepsLeft = b - 1
	l = Fn5977(m, l1, 8578956, 2, 0)
	a = m.M
	b = m.StepsLeft
	d = l
	goto a
g:
	d = 0
	goto a
d:
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	m.StepsLeft = b - 1
	p = Fn5390(m, l1, c+12, 10)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	d = p
	goto a
}
func Fn7585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, z, A, f, l, B, n, C, D, E, F, G, H int32
	var c, i, I, o, J, p, q, K, L, r, s, N, O, g, e, P int32
	var Q, R, S, t, T, U, V, j, W, u, v, k, X, Y, h int32
	var Z int64
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25529704 {
		goto e
	}
	f = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if B&48 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C != 25437567 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+672))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if E == G {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if H != 0 {
		g = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		g = c
		goto a
	}
	i = c & -1048576
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != 0 {
		g = c
		goto a
	}
	o = i - -64
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(c)>>6)&16380-256)))))
	p = int32(uint32(c) >> 3)
	if int32(uint32(J)>>(uint(p)%32))&1 != 0 {
		g = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if L == 1 {
		g = c
		goto a
	}
	r = 1
	s = p&131071 + r
	N = 0
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(s)>>3)&32764-256)))))
	if int32(uint32(O)>>(uint(s)%32))&r == N {
		g = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	g = c
a:
	e = g
b:
	if e != 0 {
		goto k
	}
l:
	if e == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 25529704 {
		h = 0
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(Z)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	t = 3
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	V = Fn6433(m, U, l0, d+12)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		k = t
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W&16 == 0 {
		goto n
	}
	v = j
o:
	k = v
d:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	h = k
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = A
	goto c
g:
	e = f
	goto b
h:
	e = f
	goto b
i:
	e = f
	goto b
j:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto b
k:
	if f != e {
		f = e
		goto f
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = 3
	goto c
n:
	m.StepsLeft = b - 1
	u = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		k = t
		goto d
	}
	v = u
	goto o
}
func Fn7671(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var a8, c, a9, X, Y, p, ba, Z, q, b, e, j, bb, bc, aa, f int32
	var ab, n, w, bd, x, be, ac, ad, k, r, y, z, bf, ae, A, B int32
	var bg, af, ag, C, u, D, ah, E, F, G, H, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, i, g int32
	var bh, bi, aB, s, bj, aC, h, o, I, bk, J, bl, aD, aE, l, t int32
	var K, L, bm, aF, N, O, bn, aG, aH, P, v, Q, aI, R, S, T int32
	var U, V, W, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, bo, aZ, bp, a0, a1, bq, br, a2, a3, bs, bt, a4, a5 int32
	var a6, bu, a7 int32
	_, _, _, _ = be, bg, bl, bn
	a8 = m.G0
	c = a8 - 32
	m.G0 = c
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = 8
	Y = *(*int32)(unsafe.Add(a, uint32(a9-X)))
	p = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z&64 != 0 {
		goto r
	}
	q = ba
s:
	b = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z&1024 != 0 {
		goto t
	}
	if q != 0 {
		goto u
	}
	i = 2
v:
	g = 0
	if uint32(b) < 4 {
		goto b
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bh == 45 {
		h = 2
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if bi == 45 {
		h = 3
		goto a
	}
	aB = b << 1
	s = g
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(i+s))))
	if bj == 45 {
		goto x
	}
	aC = s + 2
	if aB != aC {
		s = aC
		goto w
	}
	V = b
	W = 0
c:
	aJ = V
	aK = W
	aL = g
	aM = g
	aN = g
	aO = 0
y:
	aP = 0
	aQ = aJ
	aR = aK
	aS = aO
	aT = aL
	aU = aP
	aV = aM
	aW = aN
	aX = aP
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW&255 | aV<<8
A:
	aY = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bo != 0 {
		goto B
	}
	aZ = aY
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bp != 0 {
		goto D
	}
	a0 = aZ
E:
	a1 = c + a0
	bq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bq + br
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a2 == a3 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	a4 = a2 + 1
	a5 = 0
	m.StepsLeft = d - 1
	a6 = Fn5972(m, l0, bt, a4, a3-a4, a5)
	a = m.M
	d = m.StepsLeft
	if a6 == a5 {
		a7 = aY
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bu-16))) = base.I64_extend_i32_u(a6) | -489626271744
H:
	a7 = 1
G:
	m.G0 = c + 32
	m.StepsLeft = d
	return a7
r:
	q = p + X
	goto s
t:
	if q != 0 {
		goto I
	}
	e = 1
J:
	j = 0
	if uint32(b) < 4 {
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bb == 45 {
		f = 2
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if bc == 45 {
		f = 3
		goto e
	}
	m.StepsLeft = d - 1
	aa = Fn1010(m, e, 45, b)
	a = m.M
	d = m.StepsLeft
	if aa == 0 {
		goto d
	}
	f = aa - e
e:
	if uint32(b) <= uint32(f) {
		goto K
	}
	n = f + 1
	w = f + 5
	if w == b {
		goto f
	}
	if uint32(b) <= uint32(w) {
		goto L
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	if bd == 45 {
		goto f
	}
	k = n
	r = j
g:
	if uint32(b) <= uint32(k) {
		u = 0
		D = j
		goto h
	}
	y = 2
	z = k + y
	if z == b {
		C = y
		goto i
	}
	if uint32(b) <= uint32(z) {
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	if bf != 45 {
		goto M
	}
	C = y
i:
	u = k
	D = C
h:
	if r == 0 {
		goto N
	}
	E = 4
	F = int32(uint32(r) >> 8)
	G = r
	H = 1
O:
	if u == 0 {
		goto P
	}
	at = f
	au = H
	av = u
	aw = E
	ax = D
	ay = F
	az = G
	aA = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az&255 | ay<<8
	goto A
I:
	e = q
	goto J
k:
	as = 0
	at = am
	au = an
	av = ar
	aw = ao
	ax = as
	ay = ap
	az = aq
	aA = as
	goto Q
l:
	am = aj
	an = al
	ao = ak
	ap = j
	aq = j
	ar = 0
	goto k
d:
	ai = 0
	aj = b
	ak = ai
	al = ai
	goto l
K:
	ab = 0
	aj = f
	ak = ab
	al = ab
	goto l
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ae = 3
	A = k + ae
	if A == b {
		C = ae
		goto i
	}
	if uint32(b) <= uint32(A) {
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	bg = base.B2i32(B == 45)
	if B == 45 {
		goto R
	}
	af = 0
S:
	if B == 45 {
		goto T
	}
	ag = 0
U:
	u = af
	D = ag
	goto h
V:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(b) <= uint32(n) {
		goto V
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	be = base.B2i32(uint32((x&223-65)&255) < 26)
	if uint32((x&223-65)&255) < 26 {
		goto W
	}
	ac = n
X:
	if uint32((x&223-65)&255) < 26 {
		goto Y
	}
	ad = 0
Z:
	k = ac
	r = ad
	goto g
L:
	k = n
	r = j
	goto g
W:
	ac = f + 6
	goto X
Y:
	ad = n
	goto Z
R:
	af = k
	goto S
T:
	ag = 3
	goto U
N:
	ah = 0
	E = ah
	F = j
	G = j
	H = ah
	goto O
P:
	am = f
	an = H
	ao = E
	ap = F
	aq = G
	ar = 0
	goto k
u:
	i = q
	goto v
b:
	V = b
	W = 0
	goto c
a:
	if uint32(b) <= uint32(h) {
		goto aa
	}
	o = h + 1
	I = h + 5
	if I == b {
		goto m
	}
	if uint32(b) <= uint32(I) {
		goto ab
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(i+I<<1))))
	if bk == 45 {
		goto m
	}
	l = o
	t = g
n:
	if uint32(b) <= uint32(l) {
		v = 0
		Q = g
		goto o
	}
	K = 2
	L = l + K
	if L == b {
		P = K
		goto p
	}
	if uint32(b) <= uint32(L) {
		goto q
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(i+L<<1))))
	if bm != 45 {
		goto ac
	}
	P = K
p:
	v = l
	Q = P
o:
	if t == 0 {
		goto ad
	}
	R = 4
	S = int32(uint32(t) >> 8)
	T = t
	U = 1
ae:
	if v == 0 {
		goto af
	}
	aQ = h
	aR = U
	aS = v
	aT = R
	aU = Q
	aV = S
	aW = T
	aX = 1
	goto z
x:
	if s == aB {
		goto b
	}
	h = s >> 1
	goto a
aa:
	V = h
	W = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aF = 3
	N = l + aF
	if N == b {
		P = aF
		goto p
	}
	if uint32(b) <= uint32(N) {
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i+N<<1))))
	bn = base.B2i32(O == 45)
	if O == 45 {
		goto ag
	}
	aG = 0
ah:
	if O == 45 {
		goto ai
	}
	aH = 0
aj:
	v = aG
	Q = aH
	goto o
ak:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(b) <= uint32(o) {
		goto ak
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i+o<<1))))
	bl = base.B2i32(uint32((J&65503-65)&65535) < 26)
	if uint32((J&65503-65)&65535) < 26 {
		goto al
	}
	aD = o
am:
	if uint32((J&65503-65)&65535) < 26 {
		goto an
	}
	aE = 0
ao:
	l = aD
	t = aE
	goto n
ab:
	l = o
	t = g
	goto n
al:
	aD = h + 6
	goto am
an:
	aE = o
	goto ao
ag:
	aG = l
	goto ah
ai:
	aH = 3
	goto aj
ad:
	aI = 0
	R = aI
	S = g
	T = g
	U = aI
	goto ae
af:
	aJ = h
	aK = U
	aL = R
	aM = S
	aN = T
	aO = 0
	goto y
B:
	aZ = 8
	goto C
D:
	a0 = 20
	goto E
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bs-16))) = -523986010112
	goto H
}
func Fn7712(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o int64
	var c, v, e, p, w, q, x, y, z, g, r, A, s, B, C, D int32
	var f, d, t, u int32
	_, _, _, _ = y, z, C, D
	h = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if h&-4294967296 == -523986010112 {
		goto c
	}
	c = base.I32_wrap_i64(h)
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c&1 == 0 {
		goto e
	}
	g = e << 1
	if g == 0 {
		goto d
	}
	r = l1 & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 5 {
		goto f
	}
g:
	D = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(g)))
d:
	f = c & -2
b:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
c:
	i = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if base.B2i32(i&-4294967296 == -523986010112)|base.B2i32(i&4294967295 == 0) == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
e:
	if e == 0 {
		f = c
		goto b
	}
	p = l1 & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w != 0 {
		f = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 5 {
		goto j
	}
k:
	z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+48)), base.Ui32(e)))
	f = c
	goto b
j:
	y = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+56)), base.Ui32(e)))
	goto k
f:
	C = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+56)), base.Ui32(g)))
	goto g
h:
	j = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if j&-4294967296 != -523986010112 {
		goto l
	}
	d = 0
m:
	k = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	l = -4294967296
	n = -523986010112
	t = base.B2i32(k&l == n) | base.B2i32(k&1 == 0)
	o = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if o&l != n {
		goto n
	}
	u = 0
o:
	switch u & 255 {
	case 0, 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	goto i
l:
	d = base.I32_wrap_i64(j)
	goto m
p:
	if t != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn367(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	if t != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn367(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	u = base.I32_wrap_i64(o)
	goto o
s:
	m.StepsLeft = b - 1
	Fn367(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	m.StepsLeft = b - 1
	Fn367(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, F, g, p, G, e, u, q, H, h, r, v, w, x, I int32
	var J, y, K, L, N, O, P, Q, R, S, z, T, U, i, j, V int32
	var f, A, s, W, k, t, B, C, D, X, Y, E, Z, aa, ab, ac int32
	var ad, ae, af, l int32
	var n, o int64
	d = m.G0
	c = d + -64
	m.G0 = c
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l2)&9223372036854775807) {
		goto e
	}
	if base.F64_lt(l2, float64(0)) != 0 {
		goto f
	}
g:
	z = 1
	if base.F64_gt(l2, float64(0)) == 0 {
		l = z
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= T {
		l = z
		goto a
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	i = 0
	j = d + -32
	V = m.G0
	f = V - 16
	m.G0 = f
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == i)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == i)|base.F64_ne(l2, base.F64_trunc(l2))) == i {
		goto i
	}
	aa = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aa&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 6
	*(*int64)(unsafe.Add(a, _consts[72])) = 94489280506
	ac = 101
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(ac)
	*(*int32)(unsafe.Add(a, _consts[74])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[75])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[76])) = 9
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	m.StepsLeft = b - 1
	Fn10886(m, l2, f+4)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(af)
j:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn11038(m, U, 737, d+-48, 1)
	a = m.M
	b = m.StepsLeft
	l = i
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	g = d + -32
	p = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == p)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == p)|base.F64_ne(l2, base.F64_trunc(l2))) == p {
		goto k
	}
	L = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if L&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 6
	*(*int64)(unsafe.Add(a, _consts[72])) = 94489280506
	O = 101
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(O)
	*(*int32)(unsafe.Add(a, _consts[74])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[75])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[76])) = 9
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	m.StepsLeft = b - 1
	Fn10886(m, l2, e+4)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(P+Q))) = uint8(R)
l:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn11038(m, F, 738, c, 1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto a
k:
	u = d + -1
	q = base.I32_trunc_sat_f64_s(l2)
	if 0 <= q {
		goto m
	}
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	h = 0 - q
	r = d + -31
n:
	v = u - r
	if v <= 9 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	J = Fn622(m, r, h)
	a = m.M
	b = m.StepsLeft
	y = J
q:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(K)
	goto l
m:
	h = q
	r = g
	goto n
o:
	w = 1
	x = int32(uint32((32-base.I32_clz(h|w))*1233) >> 12)
	I = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[70])))
	if v < x-base.B2i32(uint32(h) < uint32(I))+w {
		y = u
		goto q
	}
	goto p
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		goto h
	}
	goto g
i:
	A = d + -1
	s = base.I32_trunc_sat_f64_s(l2)
	if 0 <= s {
		goto r
	}
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(W)
	k = 0 - s
	t = d + -31
s:
	B = A - t
	if B <= 9 {
		goto t
	}
d:
	m.StepsLeft = b - 1
	Y = Fn622(m, t, k)
	a = m.M
	b = m.StepsLeft
	E = Y
u:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Z)
	goto j
r:
	k = s
	t = j
	goto s
t:
	C = 1
	D = int32(uint32((32-base.I32_clz(k|C))*1233) >> 12)
	X = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[70])))
	if B < D-base.B2i32(uint32(k) < uint32(X))+C {
		E = A
		goto u
	}
	goto d
	goto d
}
func Fn7937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, l, f, y, z, A, n, h, B, C, D, E, o, F, c int32
	var G, p, q, H, I, r, i, s, J, t, K, L, N, O, e, u int32
	var v, g int32
	var j, P, Q, w, k int64
	var R float64
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	l = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(j)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 25536296 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 4250, 4256, d+4)
	a = m.M
	b = m.StepsLeft
	g = E
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
d:
	o = d + 4
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 16
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if w&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, p, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	g = 0
	goto b
e:
	P = *(*int64)(unsafe.Add(a, uint32(f+24)))
	R = *(*float64)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if l1 != 0 {
		goto h
	}
	n = 8637704
i:
	m.StepsLeft = b - 1
	h = Fn7920(m, l0, n, d+16)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		g = h
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(B == base.I32_wrap_i64(P))&base.B2i32(Q == base.I64_trunc_sat_f64_s(R))) | -515396075520
	g = h
	goto b
h:
	n = l
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	s = Fn5683(m, l0, q, c+28)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if u == v {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	q = base.I32_wrap_i64(w)
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(r == 25515568)|base.B2i32(r == 25515592) != 0 {
		goto j
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	t = 0
n:
	switch t {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	t = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn7984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, i, P, Q, R, j, S, s, k, T, c, U, l, t, n int32
	var u, v, V, W, w, x, X, Y, Z, aa, h, ab, y, z, ac, A int32
	var ad, ae, af, g, ag, B, C, D, ah, ai, aj, ak, al, E, am, e int32
	var an, F, G, ao, ap, H, o, I, aq, J, ar, as, at, au, f, K int32
	var L, p int32
	var q, av, N, r int64
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 16
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto e
	}
	i = base.I32_wrap_i64(q)
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 25536320 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ak&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn5044(m, l0, 4263, 4277, d+8)
	a = m.M
	b = m.StepsLeft
	p = al
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
e:
	E = d + 8
	am = m.G0
	e = am - 32
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	F = an - 16
	N = *(*int64)(unsafe.Add(a, uint32(F)))
	if N&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, F, 25355324)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 32
	p = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	j = 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + j
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	s = d + 28
	k = 0
	T = m.G0
	c = T - 144
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	l = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l & 255
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l >> (uint(j) % 32)
	t = 8
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = int32(uint32(l)>>(uint(t)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954168
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(t)
	n = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 55834574849
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | u
	v = c + j
	m.StepsLeft = b - 1
	Fn8295(m, v, c+132)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int64)(unsafe.Add(a, uint32(V+24)))
	m.StepsLeft = b - 1
	W = Fn8299(m, v, av, k)
	a = m.M
	b = m.StepsLeft
	if W == k {
		g = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if w == x {
		goto k
	}
	if 1073741823 <= uint32(w-x) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ad == 1 {
		goto m
	}
	m.StepsLeft = b - 1
	af = Fn5138(m, c+12, A, 0)
	a = m.M
	b = m.StepsLeft
	g = af
b:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch ag - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
d:
	m.G0 = c + 144
	if g != 0 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	p = base.B2i32(g != 0)
	goto f
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+448))
	g = aa
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+160))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = ab + y
	z = 0
	m.StepsLeft = b - 1
	Fn1069(m, h, 129, z)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(h)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = ac - y
	g = z
	goto b
m:
	m.StepsLeft = b - 1
	ae = Fn5137(m, c+12, A, 0)
	a = m.M
	b = m.StepsLeft
	g = ae
	goto b
g:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == n {
		goto d
	}
	D = C
	goto g
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B != n {
		D = B
		goto g
	}
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn5683(m, l0, G, e+28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(e)+28))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	if K == L {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	G = base.I32_wrap_i64(N)
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(H == 25515568)|base.B2i32(H == 25515592) != 0 {
		goto r
	}
	goto j
s:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	r = *(*int64)(unsafe.Add(a, uint32(aq-8)))
	if 18446743528248705024 <= uint64(r) {
		goto u
	}
	J = 0
v:
	switch J {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 10:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto t
y:
	f = 8477382
	goto a
z:
	f = 8534366
	goto a
A:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto a
B:
	f = 8411591
	goto a
D:
	f = 8479425
	goto a
C:
	f = 8493787
	goto a
w:
	f = 8480040
	goto a
x:
	f = 8529440
	goto a
u:
	J = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto v
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, q, e, h, Q, R, S, r, s, t, i, f, u, v, j, w int32
	var x, y, z, A, T, B, C, U, D, V, k, l, W, X, Y, E int32
	var Z, c, aa, F, G, ab, ac, H, n, I, ad, J, ae, af, ag, ah int32
	var d, K, L, g int32
	var o, N, O, p int64
	P = m.G0
	q = 16
	e = P - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + q
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	h = base.I32_wrap_i64(o)
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 25536320 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4263, 4278, e+4)
	a = m.M
	b = m.StepsLeft
	g = Y
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = e + 4
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aa - 16
	O = *(*int64)(unsafe.Add(a, uint32(F)))
	if O&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, F, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	g = 0
	goto c
g:
	N = *(*int64)(unsafe.Add(a, uint32(h+24)))
	if base.B2i32(N&240 == 0) == 0 {
		goto h
	}
	r = 0
	s = 2
	t = base.I32_wrap_i64(N) & 15 << (uint(s) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	if uint32(f) <= uint32(s) {
		goto k
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = T + B
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, C)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = U - B
	l = C
l:
	if l == 0 {
		g = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l) | -489626271744
	g = 1
	goto c
e:
	l = k
	goto l
b:
	m.StepsLeft = b - 1
	V = Fn5977(m, l0, i, f, r)
	a = m.M
	b = m.StepsLeft
	k = V
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if D != 0 {
		k = D
		goto e
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto n
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	if w == 255 {
		goto b
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if x < 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))))
	if y == 255 {
		goto b
	}
	z = v + w<<8 + y<<2
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	k = A
	goto e
n:
	z = v + j<<2 + 16384
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn5683(m, l0, G, c+28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	G = base.I32_wrap_i64(O)
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(H == 25515568)|base.B2i32(H == 25515592) != 0 {
		goto p
	}
	goto j
q:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	p = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(p) {
		goto s
	}
	J = 0
t:
	switch J {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto r
w:
	d = 8477382
	goto a
x:
	d = 8534366
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto a
z:
	d = 8411591
	goto a
B:
	d = 8479425
	goto a
A:
	d = 8493787
	goto a
u:
	d = 8480040
	goto a
v:
	d = 8529440
	goto a
s:
	J = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto t
}
func Fn8101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, g, x, y, z, h, A, i, B, C, D, n, E, c, F int32
	var o, p, G, H, q, j, r, I, s, J, K, L, N, e, t, u int32
	var f int32
	var k, O, v, l int64
	w = m.G0
	d = w - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 + 16
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(k == -506806140923))
	if k&-4294967296 != -498216206336 {
		goto d
	}
	g = base.I32_wrap_i64(k)
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25540488 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if C&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn5044(m, l0, 4400, 4415, d+4)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
d:
	n = d + 4
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	j = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 32
	f = 0
	goto b
e:
	O = *(*int64)(unsafe.Add(a, uint32(g+24)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	A = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	i = Fn6851(m, l0, 25540560, 8637760, d+16)
	a = m.M
	b = m.StepsLeft
	if i == h {
		f = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i+16))) = O & 140737488355327
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	f = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	r = Fn5683(m, l0, p, c+28)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	if t == u {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	p = base.I32_wrap_i64(v)
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto h
	}
	goto g
i:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	l = *(*int64)(unsafe.Add(a, uint32(I-8)))
	if 18446743528248705024 <= uint64(l) {
		goto k
	}
	s = 0
l:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 10:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto j
o:
	e = 8477382
	goto a
p:
	e = 8534366
	goto a
q:
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = N
	goto a
r:
	e = 8411591
	goto a
t:
	e = 8479425
	goto a
s:
	e = 8493787
	goto a
m:
	e = 8480040
	goto a
n:
	e = 8529440
	goto a
k:
	s = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto l
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, f, w, x, y, z, g, A, B, C, D, E, l, F, d int32
	var G, n, o, H, I, p, h, q, J, r, K, L, N, O, e, s int32
	var t, i int32
	var j, u, k int64
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25540512 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 4438, 4443, c+8)
	a = m.M
	b = m.StepsLeft
	i = E
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	l = c + 8
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	m.StepsLeft = b - 1
	g = Fn8303(m, l0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	i = base.B2i32(g != 0)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	k = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, o, a, h, i, p, j, q, d, e int32
	var f, r, s, t, u, v, w, k, l int64
	var n float64
	g = 0
	f = 0
	o = m.G0
	a = o - 48
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	if l1 != 0 {
		h = l2 + 16
	} else {
		h = 8637704
	}
	if uint32(l1) <= 1 {
		i = 8637704
	} else {
		i = l2 + 24
	}
	m.StepsLeft = c - 1
	p = Fn8035(m, l0, h, i, a+8)
	b = m.M
	c = m.StepsLeft
	if p == 0 {
		e = g
	} else {
		j = 0
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = j
		q = 45
		*(*uint8)(unsafe.Add(b, uint32(a)+40)) = uint8(q)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = 0
		m.StepsLeft = c - 1
		d = Fn6851(m, l0, 25540560, 8637760, a+32)
		b = m.M
		c = m.StepsLeft
		if d == j {
			e = g
		} else {
			r = int64(*(*int32)(unsafe.Add(b, uint32(a)+28)))
			s = int64(*(*uint32)(unsafe.Add(b, uint32(a)+12)))
			t = int64(*(*uint32)(unsafe.Add(b, uint32(a)+8)))
			u = int64(*(*int32)(unsafe.Add(b, uint32(a)+16)))
			v = int64(*(*int32)(unsafe.Add(b, uint32(a)+20)))
			w = int64(*(*int32)(unsafe.Add(b, uint32(a)+24)))
			k = r | (s<<36 | t<<42 | u<<30 | v<<20 | w<<10)
			n = base.F64_reinterpret_i64(k)
			if base.F64_ne(n, n) != 0 {
				l = 9221120237041090560
			} else {
				l = k
			}
			*(*int64)(unsafe.Add(b, uint32(d+16))) = l
			*(*int64)(unsafe.Add(b, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
			e = 1
		}
	}
	m.G0 = a + 48
	m.StepsLeft = c
	return e
}
func Fn8184(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, e, c, h, i, j, k, l int64
	var r, b, n, s, t, o, p, u, v, g, q, w, x, y, z, A int32
	f = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n-8)))
	e = *(*int64)(unsafe.Add(a, uint32(s+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		o = n
	} else {
		o = 8637704
	}
	m.StepsLeft = d - 1
	p = Fn8035(m, l0, o, 8637704, b+8)
	a = m.M
	d = m.StepsLeft
	if p != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = -515396075520
		v = *(*int32)(unsafe.Add(a, uint32(b)+28))
		g = base.I32_wrap_i64(e)
		q = 1023
		w = *(*int32)(unsafe.Add(a, uint32(b)+24))
		if w != int32(uint32(g)>>10)&q {
			h = c
		} else {
			h = base.I64_extend_i32_u(base.B2i32(v == g&q)) | c
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if x != int32(uint32(g)>>20)&1023 {
			i = c
		} else {
			i = h
		}
		y = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if y != base.I32_wrap_i64(int64(uint64(e)>>30))&63 {
			j = c
		} else {
			j = i
		}
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if z != base.I32_wrap_i64(int64(uint64(e)>>36))&63 {
			k = c
		} else {
			k = j
		}
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if A != base.I32_wrap_i64(int64(uint64(e)>>42))&31 {
			l = c
		} else {
			l = k
		}
		*(*int64)(unsafe.Add(a, uint32(u-16))) = l
	} else {
	}
	m.G0 = b + 32
	m.StepsLeft = d
	return p
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, f, w, x, y, z, g, A, B, C, D, E, l, F, d int32
	var G, n, o, H, I, p, h, q, J, r, K, L, N, O, e, s int32
	var t, i int32
	var j, u, k int64
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 16
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(j == -506806140923))
	if j&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 25540536 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if D&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn5044(m, l0, 4465, 4474, c+8)
	a = m.M
	b = m.StepsLeft
	i = E
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	l = c + 8
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 16
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	if u&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	h = Fn6416(m, l0, 1, n, 25355324)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	i = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	m.StepsLeft = b - 1
	g = Fn8304(m, l0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	i = base.B2i32(g != 0)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -489626271744
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	q = Fn5683(m, l0, o, d+28)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	if s == t {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	o = base.I32_wrap_i64(u)
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto j
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	k = *(*int64)(unsafe.Add(a, uint32(J-8)))
	if 18446743528248705024 <= uint64(k) {
		goto m
	}
	r = 0
n:
	switch r {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	r = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto n
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, i, o, j, p, g, h int32
	var d, q, r, s, t, u, v, k, l int64
	var n float64
	e = 0
	d = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 != 0 {
		i = l2 + 16
	} else {
		i = 8637704
	}
	m.StepsLeft = c - 1
	o = Fn8243(m, l0, i, f+-56)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		h = e
	} else {
		j = 0
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
		p = 45
		*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(p)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
		m.StepsLeft = c - 1
		g = Fn6851(m, l0, 25540560, 8637760, f+-16)
		a = m.M
		c = m.StepsLeft
		if g == j {
			h = e
		} else {
			q = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
			r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
			s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
			t = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
			u = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
			v = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
			k = q | (r<<36 | s<<42 | t<<30 | u<<20 | v<<10)
			n = base.F64_reinterpret_i64(k)
			if base.F64_ne(n, n) != 0 {
				l = 9221120237041090560
			} else {
				l = k
			}
			*(*int64)(unsafe.Add(a, uint32(g+16))) = l
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -498216206336
			h = 1
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return h
}
func Fn8358(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, h, d, i, g, j, k, l int32
	var n, o, p int64
	var q float64
	e = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(h-8)))
	n = int64(*(*int8)(unsafe.Add(a, uint32(d+40))))
	q = *(*float64)(unsafe.Add(a, uint32(d+16)))
	o = *(*int64)(unsafe.Add(a, uint32(d+24)))
	p = *(*int64)(unsafe.Add(a, uint32(d+32)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + -56 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(p)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_trunc_sat_f64_s(q)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n&4294967295 | -541165879296
	m.StepsLeft = c - 1
	g = Fn8305(m, l0, f+-40, 255, e, e, e, 1, 11, 3)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(j-16))) = base.I64_extend_i32_u(g) | -489626271744
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	m.G0 = b - -64
	m.StepsLeft = c
	return base.B2i32(g != 0)
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, q, e, h, Q, R, S, r, s, t, i, f, u, v, j, w int32
	var x, y, z, A, T, B, C, U, D, V, k, l, W, X, Y, E int32
	var Z, c, aa, F, G, ab, ac, H, n, I, ad, J, ae, af, ag, ah int32
	var d, K, L, g int32
	var o, N, O, p int64
	P = m.G0
	q = 16
	e = P - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + q
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	h = base.I32_wrap_i64(o)
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 25542440 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, 4600, 4620, e+4)
	a = m.M
	b = m.StepsLeft
	g = Y
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = e + 4
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aa - 16
	O = *(*int64)(unsafe.Add(a, uint32(F)))
	if O&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, F, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	g = 0
	goto c
g:
	N = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if base.B2i32(N&240 == 0) == 0 {
		goto h
	}
	r = 0
	s = 2
	t = base.I32_wrap_i64(N) & 15 << (uint(s) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	if uint32(f) <= uint32(s) {
		goto k
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = T + B
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, C)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = U - B
	l = C
l:
	if l == 0 {
		g = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l) | -489626271744
	g = 1
	goto c
e:
	l = k
	goto l
b:
	m.StepsLeft = b - 1
	V = Fn5977(m, l0, i, f, r)
	a = m.M
	b = m.StepsLeft
	k = V
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if D != 0 {
		k = D
		goto e
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto n
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	if w == 255 {
		goto b
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if x < 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))))
	if y == 255 {
		goto b
	}
	z = v + w<<8 + y<<2
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	k = A
	goto e
n:
	z = v + j<<2 + 16384
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn5683(m, l0, G, c+28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	G = base.I32_wrap_i64(O)
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(H == 25515568)|base.B2i32(H == 25515592) != 0 {
		goto p
	}
	goto j
q:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	p = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(p) {
		goto s
	}
	J = 0
t:
	switch J {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto r
w:
	d = 8477382
	goto a
x:
	d = 8534366
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto a
z:
	d = 8411591
	goto a
B:
	d = 8479425
	goto a
A:
	d = 8493787
	goto a
u:
	d = 8480040
	goto a
v:
	d = 8529440
	goto a
s:
	J = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto t
}
func Fn8423(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, i, d, j, g, k, l, n int32
	var o, p, q, f, h int64
	var r float64
	e = m.G0
	b = e + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	o = int64(*(*int8)(unsafe.Add(a, uint32(d+40))))
	r = *(*float64)(unsafe.Add(a, uint32(d+16)))
	p = *(*int64)(unsafe.Add(a, uint32(d+24)))
	q = *(*int64)(unsafe.Add(a, uint32(d+32)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + -56 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(q)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_trunc_sat_f64_s(r)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o&4294967295 | -541165879296
	m.StepsLeft = c - 1
	g = Fn8290(m, l0, e+-40, b)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int64)(unsafe.Add(a, uint32(b)))
		if uint64(f+2147483648) < 4294967296 {
			h = f&4294967295 | -541165879296
		} else {
			h = base.I64_reinterpret_f64(base.F64_convert_i64_s(f))
		}
		*(*int64)(unsafe.Add(a, uint32(k-16))) = h
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.G0 = b - -64
	m.StepsLeft = c
	return g
}
func Fn8477(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, g, q, c, h, k, i, l, n, o, p int32
	d = *(*int32)(unsafe.Add(b, _consts[82]))
	if d == 0 {
	} else {
		e = d - 4
		j = *(*int32)(unsafe.Add(b, uint32(e)))
		if j != 0 {
			f = j * 36
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = f + d
				*(*int32)(unsafe.Add(b, uint32(g-36))) = 25543456
				q = int32(*(*uint8)(unsafe.Add(b, uint32(g-32))))
				if q != 2 {
				} else {
					c = *(*int32)(unsafe.Add(b, uint32(g-8)))
					if c == 0 {
					} else {
						h = *(*int32)(unsafe.Add(b, uint32(c)+8))
						k = 0
						if base.B2i32(h == k)|base.B2i32(h == 25542640) == k {
							m.StepsLeft = a - 1
							Fn1062(m, h)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						i = *(*int32)(unsafe.Add(b, uint32(c)+4))
						l = 0
						if base.B2i32(i == l)|base.B2i32(i == 25542640) == l {
							m.StepsLeft = a - 1
							Fn1062(m, i)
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
				n = f - 36
				if n != 0 {
					f = n
					continue
				}
				break
				break
			}
		} else {
		}
		if e == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	o = 0
	*(*uint8)(unsafe.Add(b, _consts[83])) = uint8(o)
	*(*int32)(unsafe.Add(b, _consts[82])) = o
	p = *(*int32)(unsafe.Add(b, _consts[84]))
	if p != 0 {
		m.StepsLeft = a - 1
		Fn8591(m, p)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[84])) = 0
	} else {
	}
	*(*int32)(unsafe.Add(b, _consts[85])) = 0
	m.StepsLeft = a
	return 1
}
func Fn8516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 0 < d {
		goto a
	}
	c = 0
	if base.B2i32(base.B2i32(11 < l1)|base.B2i32(5 < l3) == c)&base.B2i32(l5 < 4) == c {
		goto b
	}
	if 0 < l1 {
		goto c
	}
d:
	if 0 < l3 {
		goto e
	}
f:
	if 0 < l5 {
		goto g
	}
h:
	if 0 < l7 {
		goto i
	}
j:
	if l9 <= 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l10)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, l10, l8, l9)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l11))) = 1
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l10)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, l10, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l10)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l10, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l10)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l10, l2, l3)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l10)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l10, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l10)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l10, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	if l5 == 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l10)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, l10, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l10)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l10, l6, l7)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(l10)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l10, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn8558(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l0) {
		b = 4756
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[87]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[86]))))
	b = l0&31 + i<<2
a:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[86]))))
	if d<<(uint(j)%32)&28672 != 0 {
		goto e
	}
	if 22 < uint32(l0-9) {
		c = 0
		goto b
	}
	c = base.B2i32(uint32(l0-28) < 4294967282)
b:
	return c
c:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[86]))))
	b = l0&31 + f<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto f
	}
	e = 0
g:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[86]))))
	b = l0&31 + g<<2
	goto a
f:
	e = 640
	goto g
e:
	if base.B2i32(base.B2i32(l0 == 160)|base.B2i32(l0 == 8239) == 0)&base.B2i32(l0 != 8199) != 0 {
		c = d
		goto b
	}
	return 0
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, j, e, d, c int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+49)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1056964608
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 127
	j = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(j)
	m.StepsLeft = b - 1
	e = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto b
	}
	d = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = e + d
	g = 2147483649
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+24))) = g
	if uint32(d) <= 1487 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 63
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 2147483649
	d = d + 48
	goto c
}
func Fn8622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, w, d, h, o, x, e, i, j, k, p, f, y, q, g int32
	var z, r, s, t, u, v, l int32
	c = 0
	n = -1
	if base.B2i32(l0 == c)|base.B2i32(l1 < n)|(base.B2i32(l2 == c)|base.B2i32(l3 < n)) != 0 {
		l = c
		goto a
	}
	if l1 < 0 {
		goto c
	}
	d = l1
d:
	if l3 < 0 {
		goto e
	}
	e = l3
f:
	if d < e {
		goto g
	}
	i = e
h:
	if 0 < i {
		goto i
	}
j:
	l = d - e
a:
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a - 1
	w = Fn1018(m, l0)
	b = m.M
	a = m.StepsLeft
	d = w
	goto d
e:
	h = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = h + 2
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l2+h))))
	if x != 0 {
		h = o
		goto k
	}
	e = (o - 2) >> 1
	goto f
g:
	i = d
	goto h
i:
	j = l0
	k = l2
	p = i + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if 0 <= f {
		goto m
	}
n:
	q = -1
o:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if uint32(g) <= 127 {
		goto p
	}
b:
	r = -2
q:
	s = q - r
	if s != 0 {
		l = s
		goto a
	}
	t = 1
	u = 2
	v = p - t
	if u <= v {
		j = j + t
		k = k + u
		p = v
		goto l
	}
	goto j
m:
	y = *(*int32)(unsafe.Add(b, uint32(int32(uint32(f)>>3)&536870908)+uint32(_consts[88])))
	if int32(uint32(y)>>(uint(f)%32))&1 != 0 {
		q = f
		goto o
	}
	goto n
p:
	z = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(z)>>(uint(g)%32))&1 != 0 {
		r = g
		goto q
	}
	goto b
	goto b
}
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var n, o, w, g, d, p, h, q, e, r, a, x, s, i, j, t int32
	var f, y, u, k, v, z, l int32
	if l3 != 0 {
		goto b
	}
	n = 1
c:
	o = 0
	if base.B2i32(n == o)|base.B2i32(l3 < o) != 0 {
		l = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if g < 0 {
		goto d
	}
	d = g >> 5
e:
	p = 0
	if d <= p {
		goto f
	}
	h = p
g:
	q = d - h
	if l1 < q {
		goto h
	}
	e = q
i:
	r = 0
	if r <= l1 {
		goto j
	}
	a = r
k:
	if a <= l3 {
		goto l
	}
m:
	if a < l3 {
		goto n
	}
o:
	l = a
a:
	m.StepsLeft = c
	return l
b:
	n = l2
	goto c
d:
	d = w
	goto e
f:
	h = d
	goto g
h:
	e = l1
	goto i
j:
	a = e
	goto k
l:
	if 0 < a {
		goto p
	}
q:
	if a < 0 {
		l = e
		goto a
	}
	goto m
p:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g&2 != 0 {
		goto r
	}
	s = x
s:
	i = l2
	j = h<<1 + s
	t = e + 1
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if uint32(f) <= 127 {
		goto u
	}
v:
	u = 0
w:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
	k = 1
	v = t - k
	if k < v {
		i = i + k
		j = j + 2
		t = v
		goto t
	}
	goto q
r:
	s = l0 + 6
	goto s
u:
	y = *(*int32)(unsafe.Add(b, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(y)>>(uint(f)%32))&1 != 0 {
		u = f
		goto w
	}
	goto v
n:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+a))) = uint8(z)
	goto o
}
func Fn8779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, e, p, f, q, r, g, s, h, t, i, u, v int32
	var j, w, k, x, l, y int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&16 == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	if l1 == 0 {
		goto f
	}
	if l2 < 0 {
		goto g
	}
	if c&4 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = v - 4
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = x - 4
	if l == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	goto e
f:
	if c&4 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = p - 4
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	m.StepsLeft = b
	return
g:
	if c&4 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = r - 4
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = t - 4
	if i == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aj, r, ak, al, d, am, s, G, u, H, an, ao, c, j, I int32
	var v, ap, J, aq, ar, as, at, w, au, k, l, av, e, n, i, p int32
	var K, L, x, N, y, O, z, aw, P, ax, ay, Q, R, S, T, A int32
	var az, aA, U, V, B, W, aB, X, Y, Z, aa, ab, C, aC, ac, ad int32
	var aD, h, D, aE, aF, t, q, E, aG, ae, aH, aI, aJ, af, aK, F int32
	var ag, aL, ah, o, ai, aM, aN, f int32
	g = 0
	aj = m.G0
	r = aj - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	if l3 == g {
		f = g
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		f = g
		goto a
	}
	if l0 == 0 {
		goto g
	}
	if l1 < 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if al <= l1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(d) >> 28) {
	case 0, 6:
		goto h
	case 1, 7, 14:
		goto i
	case 2, 4, 5:
		goto j
	case 3:
		goto k
	case 8, 9:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	f = g
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	f = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	f = g
	goto a
k:
	m.StepsLeft = b - 1
	aN = Fn8843(m, l0, d, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	f = aN
	goto a
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = aF + 20
	q = -1
	if l1 < 0 {
		o = q
		goto c
	}
	E = d & 268435455
	switch int32(uint32(d)>>28) - 8 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		o = q
	}
c:
	ai = o
o:
	m.StepsLeft = b - 1
	aM = Fn8843(m, l0, ai, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	f = aM
	goto a
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = av + 20
	n = r + 12
	i = -1
	if l1 < 0 {
		h = i
		goto b
	}
	p = d & 268435455
	switch int32(uint32(d)>>28) - 2 {
	case 0:
		goto p
	default:
		h = i
	case 2:
		goto q
	case 3:
		goto r
	}
b:
	D = h
f:
	m.StepsLeft = b - 1
	aE = Fn8843(m, l0, D, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	f = aE
	goto a
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = am + 20
	G = 0
	if d&-268435456 == 1610612736 {
		goto s
	}
	if 268435455 < uint32(d) {
		k = G
		l = G
		goto d
	}
	if d != 0 {
		goto t
	}
	w = 25856192
u:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	k = w + 4
	l = au
d:
	if l2 != 0 {
		goto v
	}
w:
	f = k
	goto a
s:
	u = d & 268435455
	H = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if u < H {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = ao + (u-H)<<1
y:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if j&64512 != 56320 {
		goto z
	}
	if uint32(j) <= 57326 {
		goto A
	}
	if uint32(j) <= 57342 {
		goto B
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	k = c + 6
	l = ar | as<<16
	goto d
x:
	an = *(*int32)(unsafe.Add(a, uint32(s)+24))
	c = an + u<<1
	goto y
z:
	if j != 0 {
		goto C
	}
	J = c
D:
	k = c
	l = (J - c) >> 1
	goto d
C:
	I = c
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = I + 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if ap != 0 {
		I = v
		goto E
	}
	J = v
	goto D
A:
	k = c + 2
	l = j & 1023
	goto d
B:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	k = c + 4
	l = aq | j<<16 + 537985024
	goto d
t:
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	w = at + d<<2
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto w
q:
	if p == 0 {
		h = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = Y + p<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= l1 {
		h = i
		goto b
	}
	ab = Z + 4
	if n != 0 {
		goto F
	}
G:
	ad = 2
	aD = *(*int32)(unsafe.Add(a, uint32(ab+aa<<(uint(ad)%32)+l1<<(uint(ad)%32))))
	h = aD
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = ay + p<<1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if uint32(R) <= uint32(l1) {
		h = i
		goto b
	}
	S = Q + 2
	if n != 0 {
		goto H
	}
I:
	V = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(S+l1<<(uint(V)%32)+R<<(uint(V)%32)))))
	W = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if W <= B {
		goto J
	}
	X = B
K:
	D = X | 1610612736
	goto f
p:
	if p == 0 {
		h = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = K + p<<2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(x) <= uint32(l1) {
		h = i
		goto b
	}
	N = L + 2
	y = 1
	if n != 0 {
		goto L
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(N+x<<(uint(y)%32)+(x^-1)&y<<(uint(y)%32)+l1<<2)))
	D = ax
	goto f
L:
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(N+l1<<1))))
	if z < O {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = aw + z - O
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	goto M
N:
	P = z + K
	goto O
H:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(S+l1<<1))))
	if A < T {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = aA + A - T
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	goto I
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = az + A
	goto Q
J:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	X = aB + (B - W)
	goto K
F:
	C = *(*int32)(unsafe.Add(a, uint32(ab+l1<<2)))
	if 0 <= C {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = aC + C&2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	goto G
R:
	ac = C + Y
	goto S
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = aJ + E<<1
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if uint32(aK) <= uint32(l1) {
		o = q
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(af+l1<<1)+2)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if ag <= F {
		goto T
	}
	ah = F
U:
	o = ah | 1610612736
	goto c
m:
	if E == 0 {
		o = q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ae = aG + E<<2
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aH <= l1 {
		o = q
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ae+l1<<2)+4))
	ai = aI
	goto o
T:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ah = aL + (F - ag)
	goto U
}
func Fn8859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, s, c, t, d, e, f, u, v, k, g, l, H, w, x, y int32
	var z, A, B, I, C, n, D, o, p, h, J, E, F, G, q, r int32
	var K, i int32
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if e != f {
		goto c
	}
d:
	if c == d {
		goto e
	}
	C = 0
	if base.B2i32(d == C)|base.B2i32(c == C) != 0 {
		i = j
		goto a
	}
	n = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D == n {
		q = n
		r = c
		goto b
	}
	o = d + 1
	p = D
	h = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J != p&255 {
		goto g
	}
	E = 1
	F = h + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if G != 0 {
		o = o + E
		p = G
		h = F
		goto f
	}
	q = n
	r = F
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	i = base.B2i32(K == q&255)
a:
	m.StepsLeft = b
	return i
c:
	u = 0
	if base.B2i32(e == u)|base.B2i32(f == u) != 0 {
		i = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v != 0 {
		goto h
	}
	z = f
i:
	A = 0
	B = z
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if I != A&255 {
		i = j
		goto a
	}
	goto d
h:
	k = v
	g = f
	l = e + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != k&255 {
		A = k
		B = g
		goto j
	}
	w = 1
	x = g + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		k = y
		g = x
		l = l + w
		goto k
	}
	z = x
	goto i
e:
	m.StepsLeft = b
	return 1
g:
	q = p
	r = h
	goto b
}
func Fn8870(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, d, j, g, k, h, p, l, e, n, q int32
	var i int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if f != 0 {
			if f != 25542640 {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
		} else {
		}
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if o != 0 {
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		} else {
			i = 0
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
			*(*int64)(unsafe.Add(a, uint32(c))) = i
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	if base.B2i32(d == 25542640)|base.B2i32(d == j)|base.B2i32(d == l0+60) == j {
		m.StepsLeft = b - 1
		Fn1062(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
		m.StepsLeft = b - 1
		Fn1062(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(h)+64))
		*(*int32)(unsafe.Add(a, uint32(h)+64)) = p - 1
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		e = l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if n != 0 {
				e = n
				continue
			}
			break
			break
		}
		q = *(*int32)(unsafe.Add(a, uint32(e)+64))
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = q - 1
	} else {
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
func Fn8886(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, k, h, l, n, o, p, i, q, r, d, j, s int32
	var t, u, v, w, x, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = e & 268435455
	if f == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= 268435455 {
		goto b
	}
	if e&-268435456 != 1610612736 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if f < i {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = r + (f-i)<<1
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 56323 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if v != 8709 {
		c = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w != 8709 {
		c = b
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	c = base.B2i32(x == 8709)
a:
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = k + e<<2
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != 3 {
		c = b
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if n != 8709 {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if o != 8709 {
		c = b
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	return base.B2i32(p == 8709)
c:
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = q + f<<1
	goto d
e:
	if j != 8709 {
		c = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if s != 8709 {
		c = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if t != 8709 {
		c = b
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	return base.B2i32(u == 0)
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, d, h, i, u, n, c, o, j, k, v, w, l, e, x int32
	var f, p, q, r, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t <= 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r+q<<2))) = l1
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p
	r = f
	s = p + 1
	goto c
d:
	g = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < -1 {
		e = g
		goto b
	}
	h = d + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < i {
		goto f
	}
	if 1073741823 < i {
		e = g
		goto b
	}
	n = i << 1
	if h < n {
		goto g
	}
	c = h
h:
	if 536870911 < uint32(c) {
		e = g
		goto b
	}
	o = c << 2
	j = 25542640
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto i
	}
	if c == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	w = Fn1064(m, k, o)
	a = m.M
	b = m.StepsLeft
	l = w
k:
	if l != 0 {
		f = l
		goto a
	}
	e = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = d
	r = u
	s = h
	goto c
g:
	c = n
	goto h
i:
	if c == 0 {
		f = j
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	l = v
	goto k
j:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	f = j
	goto a
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, e, f, g, h, p, i, q, r, s, t int32
	var u, j int32
	c = 0
	k = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857564
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	o = n & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(o)
	m.StepsLeft = b - 1
	d = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 25543456
	if d != 0 {
		goto a
	}
	e = c
b:
	m.StepsLeft = b - 1
	Fn8478(m, l0+164, d+e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25543456
	if f != 0 {
		goto c
	}
	h = g
d:
	m.StepsLeft = b - 1
	Fn8478(m, l0+200, f+h+4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p <= 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l0
a:
	e = 648
	goto b
c:
	h = 648
	goto d
e:
	i = 0
	base.MemoryFill(m, l0+4, i, int32(120))
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	s = r & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	j = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = j
	if j != i {
		m.StepsLeft = b - 1
		Fn8949(m, l0, l2, 0, l3)
		a = m.M
		b = m.StepsLeft
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return l0
}
func Fn8959(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, c, f, j, g, k, r, d, h, l, i, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25857564
	e = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25543456
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if q != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			j = 0
			if base.B2i32(f == j)|base.B2i32(f == 25542640) == j {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			k = 0
			if base.B2i32(g == k)|base.B2i32(g == 25542640) == k {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 25543456
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	if r != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			l = 0
			if base.B2i32(h == l)|base.B2i32(h == 25542640) == l {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			n = 0
			if base.B2i32(i == n)|base.B2i32(i == 25542640) == n {
				m.StepsLeft = b - 1
				Fn1062(m, i)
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
func Fn8966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, c, s, t, u, v, w, x, e, h, i, y, j, z, A int32
	var B, f, k, l, C, n, o, p, g int32
	var D, E, q float64
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if u == d {
		g = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if v&1 == 0 {
		goto c
	}
	j = d
d:
	D = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if z&1 == 0 {
		goto e
	}
	n = j
f:
	E = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	o = n
	q = E
g:
	if base.F64_eq(D, q) != 0 {
		p = o
		goto b
	}
	g = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	g = base.B2i32(p <= 0)
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < e {
		p = e
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&20 == 4 {
		goto h
	}
	i = -12
i:
	y = i&h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	j = e
	goto d
h:
	i = -10
	goto i
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+124))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < f {
		o = f
		q = float64(0)
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if k&20 == 4 {
		goto j
	}
	l = -12
k:
	C = l&k | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(C)
	n = f
	goto f
j:
	l = -10
	goto k
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, C, D, E, F, f, c, G, s, H, t, i, j, k, I, J int32
	var u, d, K, g, l, n, L, v, e, w, o, p, N, O, q, h int32
	var x, y, z, A int32
	var B int64
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < C {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i <= 0 {
		d = f
		goto d
	}
	j = 0
	k = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j < i {
		goto i
	}
j:
	u = j + 1
	if u != i {
		j = u
		k = k + 4
		goto h
	}
	d = f
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K <= 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	d = c
	goto d
g:
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto m
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = B
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H <= s {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn8930(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	t = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto o
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+k)))
	if l1 == J {
		goto a
	}
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A+y<<2))) = l1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = x
	z = x + 1
	A = h
	goto e
k:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g <= -2 {
		goto b
	}
	l = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < n {
		goto p
	}
	if 1073741824 <= n {
		goto b
	}
	v = n << 1
	if l < v {
		goto q
	}
	e = l
r:
	if 536870912 <= uint32(e) {
		goto b
	}
	w = e << 2
	o = 25542640
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == o {
		goto s
	}
	if e == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	O = Fn1064(m, p, w)
	a = m.M
	b = m.StepsLeft
	q = O
u:
	if q != 0 {
		h = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = g
	z = l
	A = L
	goto e
q:
	e = v
	goto r
s:
	if e == 0 {
		h = o
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	q = N
	goto u
t:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	h = o
	goto c
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, c, S, T, U, t, u, g, V, d, n, W, o, X, p int32
	var v, q, r, w, Y, x, y, z, A, B, C, D, e, f, E, Z int32
	var F, aa, G, ab, H, ac, k, ad, ae, af, ag, I, J, K, ah, ai int32
	var aj, L, ak, N, al, O, am, an, ao, ap, l, aq, ar, as, at, au int32
	var h, av, aw, P, ax, Q, ay, R, i int32
	j = 0
	s = m.G0
	c = s + -64
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j < S {
		i = j
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch T {
	case 0:
		g = 8637602
		goto b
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
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
b:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if g != 0 {
		goto h
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&1 != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	m.StepsLeft = b - 1
	l = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		h = j
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, 0, l3)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	h = as
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&4 == 0 {
		i = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = aw - 4
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		i = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ay - 4
	if R == 25542640 {
		i = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	i = h
	goto a
f:
	g = l1 + 19
	goto b
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if t != 0 {
		goto j
	}
	u = 8637602
k:
	g = u
	goto b
j:
	u = t
	goto k
h:
	m.StepsLeft = b - 1
	d = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	n = 0
	m.StepsLeft = b - 1
	W = Fn8754(m, c, d, d, n, n, n)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if W != 0 {
		goto l
	}
	if o&4 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = aj - 4
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ak - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = al - 4
	if O == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
d:
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
l:
	if 0 < d {
		goto m
	}
	K = o
n:
	ah = K&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ai = J | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ai)
	goto c
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto p
	}
	p = X
q:
	v = d & 7
	if v == 0 {
		goto r
	}
	q = g
	r = p
	w = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Y)
	x = r + 2
	y = 1
	z = q + y
	A = w - y
	if A != 0 {
		q = z
		r = x
		w = A
		goto s
	}
	B = z
	C = x
	D = d & -8
t:
	if 8 <= uint32(d) {
		goto u
	}
v:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(d) {
		goto o
	}
	K = J
	goto n
p:
	p = s + -58
	goto q
r:
	B = g
	C = p
	D = d
	goto t
u:
	e = B
	f = C
	E = D + 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Z)
	F = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+F))) = uint16(aa)
	G = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	*(*uint16)(unsafe.Add(a, uint32(f+G))) = uint16(ab)
	H = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+H))) = uint16(ac)
	k = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	*(*uint16)(unsafe.Add(a, uint32(f+k))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(ag)
	I = E - k
	if k < I {
		e = e + k
		f = f + 16
		E = I
		goto w
	}
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	h = j
	goto e
}
func Fn9083(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, d, b, h, l, i, n, j, f, o, p, q, g int32
	e = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	m.StepsLeft = c - 1
	b = Fn1061(m, 144)
	a = m.M
	c = m.StepsLeft
	if b == e {
		g = e
	} else {
		h = 32
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
		l = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
		*(*int32)(unsafe.Add(a, uint32(b))) = 25863332
		i = 0
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4771
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 25857440
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
		n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
		m.StepsLeft = c - 1
		j = Fn1061(m, h)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
		if j == i {
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8
		}
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		m.StepsLeft = c - 1
		Fn9048(m, l0, b+116, d+12)
		a = m.M
		c = m.StepsLeft
		o = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if o <= f {
			g = b
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			q = *(*int32)(unsafe.Add(a, uint32(p)+4))
			m.StepsLeft = c - 1
			m.T0[q].(func(*base.Module, int32))(m, b)
			a = m.M
			c = m.StepsLeft
			g = f
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return g
}
func Fn9279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, r, d, ah, n, c, u, f, ai, J, K, aj, g, v, o, L int32
	var ak, N, al, am, w, an, ao, ap, aq, ar, O, P, as, at, au, av int32
	var Q, aw, ax, ay, j, R, az, k, x, s, l, y, z, A, aA, aB int32
	var S, T, B, C, D, aC, aD, U, V, E, F, W, aE, aF, aG, aH int32
	var aI, e, aJ, p, G, h, aK, X, Y, aL, i, H, q, Z, aM, aa int32
	var aN, aO, I, aP, aQ, aR, aS, aT, ab, ac, aU, aV, aW, aX, ad, aY int32
	var aZ, a0, a1, ae, a2, a3, af, a4, ag int32
	_, _, _, _ = an, aq, aP, aS
	t = 0
	r = m.G0
	d = r + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + -47
	if l0 != 0 {
		goto n
	}
	n = t
o:
	c = r + -56
	u = m.G0
	f = u + -64
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		goto a
	}
	J = 0
	if l0|base.B2i32(n == J) != 0 {
		goto p
	}
	K = J
q:
	if K == 0 {
		goto r
	}
	if n < 0 {
		goto s
	}
	g = n
t:
	if g <= 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	L = v + o
	if L == l0 {
		goto u
	}
	if base.B2i32(uint32(l0) < uint32(v))|base.B2i32(uint32(L) <= uint32(l0)) != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < am-o {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u + -47
	m.StepsLeft = b - 1
	an = Fn8440(m, u+-56, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	aq = Fn8440(m, c, ao, ap, l2)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ar == w {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f - -64
	ay = *(*int32)(unsafe.Add(a, uint32(d)+60))
	j = ay + 2
	R = 0
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < az {
		E = R
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j <= k {
		E = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s = x + 1
	l = j + k
	if base.B2i32(l <= j)|base.B2i32(l <= 0) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto e
	}
	if x < 0 {
		goto f
	}
	if s < k {
		goto v
	}
	z = k
w:
	if z < l {
		goto x
	}
	A = l
y:
	if A == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, y, aA, A)
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aB == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
g:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	F = T
h:
	if F != 0 {
		goto z
	}
A:
	e = r + -56
	if l1 != 0 {
		goto B
	}
	p = 0
C:
	G = m.G0
	h = G + -64
	m.G0 = h
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aK {
		goto b
	}
	X = 0
	if l1|base.B2i32(p == X) != 0 {
		goto D
	}
	Y = X
E:
	if Y == 0 {
		goto F
	}
	if p < 0 {
		goto G
	}
	i = p
H:
	if i <= 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	Z = H + q
	if Z == l1 {
		goto I
	}
	if base.B2i32(uint32(l1) < uint32(H))|base.B2i32(uint32(Z) <= uint32(l1)) != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i < aO-q {
		goto i
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G + -47
	m.StepsLeft = b - 1
	aP = Fn8440(m, G+-56, l1, i, l2)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	aS = Fn8440(m, e, aQ, aR, l2)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aT == I {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ab == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h - -64
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ae = Fn8593(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto J
	}
	af = ae
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a4 == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = d - -64
	m.StepsLeft = b
	return af
n:
	m.StepsLeft = b - 1
	ah = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	n = ah
	goto o
p:
	K = base.B2i32(-1 <= n)
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
s:
	m.StepsLeft = b - 1
	aj = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	g = aj
	goto t
u:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(ak-o <= g) {
		N = g + o
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
		al = 0
		*(*uint8)(unsafe.Add(a, uint32(N+v))) = uint8(al)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
d:
	P = 0
	m.StepsLeft = b - 1
	as = Fn8438(m, c, g+o+1, P, l2)
	a = m.M
	b = m.StepsLeft
	if as == P {
		goto a
	}
	if g != 0 {
		goto L
	}
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Q = av + g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+Q))) = uint8(ax)
	goto a
L:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, at+au, l0, g)
	goto M
c:
	F = E
	goto h
e:
	if j <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto k
	}
	if x < 0 {
		goto l
	}
	if s < k {
		goto N
	}
	C = k
O:
	if C < j {
		goto P
	}
	D = j
Q:
	if D == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, B, aC, D)
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aD == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
m:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = V
	goto h
v:
	z = s
	goto w
x:
	A = z
	goto y
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	E = 0
	goto c
N:
	C = s
	goto O
P:
	D = C
	goto Q
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = W + 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = 95
	*(*uint8)(unsafe.Add(a, uint32(W+aE))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+aH))) = uint8(aI)
	goto A
B:
	m.StepsLeft = b - 1
	aJ = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	p = aJ
	goto C
D:
	Y = base.B2i32(-1 <= p)
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
G:
	m.StepsLeft = b - 1
	aL = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	i = aL
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(aM-q <= i) {
		aa = i + q
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = aa
		aN = 0
		*(*uint8)(unsafe.Add(a, uint32(aa+H))) = uint8(aN)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
i:
	ac = 0
	m.StepsLeft = b - 1
	aU = Fn8438(m, e, i+q+1, ac, l2)
	a = m.M
	b = m.StepsLeft
	if aU == ac {
		goto b
	}
	if i != 0 {
		goto R
	}
S:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ad = aX + i
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ad
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+ad))) = uint8(aZ)
	goto b
R:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, aV+aW, l1, i)
	goto S
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	a3 = Fn8593(m, a2, l1)
	a = m.M
	b = m.StepsLeft
	af = a3
	goto K
}
func Fn9305(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, c, e, t, f, u, v, b, g, h, i, j, k, l, n int32
	var o, p, q, r int32
	d = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < d {
		goto c
	}
	e = c >> 5
d:
	switch e - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return -1
b:
	return r
g:
	r = 3
	goto b
h:
	return 2
i:
	return 1
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto j
	}
	b = v
k:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch g - 72 {
	case 0:
		goto l
	case 1, 2:
		goto a
	case 3:
		goto m
	default:
	}
	if g != 104 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if h == 66 {
		goto n
	}
	i = -1
o:
	if h == 98 {
		goto p
	}
	j = i
q:
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto r
	}
	f = t
s:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch u - 72 {
	case 0:
		goto i
	default:
		goto a
	case 3:
		goto h
	case 32:
		r = d
		goto b
	case 35:
		goto g
	}
c:
	e = s
	goto d
r:
	f = l0 + 6
	goto s
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if o == 66 {
		goto t
	}
	p = -1
u:
	if o == 98 {
		goto v
	}
	q = p
w:
	return q
m:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if k == 66 {
		goto x
	}
	l = -1
y:
	if k == 98 {
		goto z
	}
	n = l
A:
	return n
j:
	b = l0 + 6
	goto k
n:
	i = 5
	goto o
p:
	j = 4
	goto q
x:
	l = 7
	goto y
z:
	n = 6
	goto A
t:
	p = 9
	goto u
v:
	q = 8
	goto w
}
func Fn9341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, e, j, f, k, r, l, n, s, d, g, o, h, p int32
	var t int32
	if l0 != l1 {
		i = 8
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		if q != 2 {
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
			if c == 0 {
			} else {
				e = *(*int32)(unsafe.Add(b, uint32(c)+8))
				j = 0
				if base.B2i32(e == j)|base.B2i32(e == 25542640) == j {
					m.StepsLeft = a - 1
					Fn1062(m, e)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				f = *(*int32)(unsafe.Add(b, uint32(c)+4))
				k = 0
				if base.B2i32(f == k)|base.B2i32(f == 25542640) == k {
					m.StepsLeft = a - 1
					Fn1062(m, f)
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
		r = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(r)
		m.StepsLeft = a - 1
		Fn8478(m, l0+i, l1+i)
		b = m.M
		a = m.StepsLeft
		l = 44
		n = l0 + l
		s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
		if s != 2 {
		} else {
			d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
			if d == 0 {
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(d)+8))
				o = 0
				if base.B2i32(g == o)|base.B2i32(g == 25542640) == o {
					m.StepsLeft = a - 1
					Fn1062(m, g)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				h = *(*int32)(unsafe.Add(b, uint32(d)+4))
				p = 0
				if base.B2i32(h == p)|base.B2i32(h == 25542640) == p {
					m.StepsLeft = a - 1
					Fn1062(m, h)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				if d == 25542640 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, d)
					b = m.M
					a = m.StepsLeft
				}
			}
		}
		t = 0
		*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(t)
		m.StepsLeft = a - 1
		Fn8478(m, n, l1+l)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return l0
}
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	a := m.M
	var k, h, f, l, b, n, o, c, g, i, p, q, r, d, j int32
	k = m.G0
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	f = base.I32_extend16_s(h)
	if h&17 != 0 {
		b = 0
		goto a
	}
	if f&2 != 0 {
		b = l1 + 10
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if b == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f < 0 {
		goto e
	}
	c = f >> 5
f:
	if -1 <= c {
		goto g
	}
h:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(k-16)+12)) = b
	m.StepsLeft = e
	return
d:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	goto b
c:
	if d <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	j = 65512
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	goto b
e:
	c = o
	goto f
g:
	if c == -1 {
		goto k
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	if q == 0 {
		d = c
		goto c
	}
	goto h
k:
	g = 0
l:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	i = g + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g+b))))
	if p != 0 {
		g = i
		goto l
	}
	d = (i - 2) >> 1
	goto c
i:
	j = d<<5 | 8
	goto j
}
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, i, b, p, q, j, r, s, t, u, d, v, k, w, h, e int32
	var x, l, y, n, z, o, f int32
	g = 0
	i = m.G0
	b = i + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < p {
		f = g
	} else {
		if l0 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
			f = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)))
			if q != 1430672896 {
				*(*int32)(unsafe.Add(a, uint32(l2))) = 3
				f = g
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				r = *(*int32)(unsafe.Add(a, uint32(j)))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				m.StepsLeft = c - 1
				m.T0[s].(func(*base.Module, int32, int32, int32))(m, b, j, l2)
				a = m.M
				c = m.StepsLeft
				t = *(*int32)(unsafe.Add(a, uint32(l2)))
				if 0 < t {
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
					h = u
					e = 0
				} else {
					d = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
					if l1 != 0 {
						v = *(*int32)(unsafe.Add(a, uint32(b)+8))
						if d < 0 {
							k = v
						} else {
							k = d >> 5
						}
						*(*int32)(unsafe.Add(a, uint32(l1))) = k
					} else {
					}
					if d&17 != 0 {
						h = d
						e = 0
					} else {
						if d&2 != 0 {
							h = d
							e = i + -58
						} else {
							w = *(*int32)(unsafe.Add(a, uint32(b)+16))
							h = d
							e = w
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
				if h&4 == 0 {
					f = e
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(b)+16))
					l = x - 4
					y = *(*int32)(unsafe.Add(a, uint32(l)))
					n = y - 1
					*(*int32)(unsafe.Add(a, uint32(l))) = n
					if n != 0 {
						f = e
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(b)+16))
						o = z - 4
						if o == 25542640 {
							f = e
						} else {
							m.StepsLeft = c - 1
							Fn1062(m, o)
							a = m.M
							c = m.StepsLeft
							f = e
						}
					}
				}
			}
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return f
}
func Fn9358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, n, d, e, o, j, p, q, r, s, t, k, u, f int32
	var g, v, w, l int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(l1 == h)|base.B2i32(h < i) != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto e
	}
	if c&3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if f != 0 {
		goto j
	}
	l = -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	k = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < u {
		goto a
	}
	f = k
	goto b
d:
	if l1 == 0 {
		goto a
	}
	goto g
c:
	if i <= 0 {
		f = l1
		goto b
	}
	goto d
l:
	d = n + 12
	e = 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < c {
		goto n
	}
	j = 0
o:
	p = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if p < j {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
f:
	if c < 3 {
		f = l1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto l
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	j = o
	goto o
p:
	if c <= e+3 {
		goto c
	}
	d = d + 16
	e = e + 4
	goto m
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	l = 0
	goto k
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.M
	var t, a, j, u, k, v, g, b, w, l, x, c, d, y, n, z int32
	var h, e, A, o, B, f, p, q, r, s int32
	t = *(*int32)(unsafe.Add(i, uint32(l2)))
	if t <= 0 {
		goto a
	}
	s = 0
b:
	return s
a:
	a = l0 + 719162
	if a < l0 {
		goto c
	}
	j = 146097
	u = base.I32_div_u_s(a, j)
	k = -1
	v = base.I32_div_u_s(a^k, j)
	if 0 <= a {
		goto d
	}
	g = v ^ k
e:
	b = g*-146097 + a
	if 0 <= b {
		goto f
	}
	l = -1
	x = base.I32_div_u_s(b^l, int32(36524))
	c = x ^ l
g:
	d = c*-36524 + b
	if 0 <= d {
		goto h
	}
	n = -1
	z = base.I32_div_u_s(d^n, int32(1461))
	h = z ^ n
i:
	e = h*-1461 + d
	if 0 <= e {
		goto j
	}
	o = -1
	B = base.I32_div_u_s(e^o, int32(365))
	f = B ^ o
k:
	p = 4
	q = base.B2i32(c != p) & base.B2i32(f != p)
	if q != 0 {
		goto l
	}
	r = 366
m:
	*(*uint16)(unsafe.Add(i, uint32(l1))) = uint16(r)
	s = c*100 + g*400 + h<<2 + f + q
	goto b
c:
	*(*int32)(unsafe.Add(i, uint32(l2))) = 1
	return 0
d:
	g = u
	goto e
f:
	w = base.I32_div_u_s(b, int32(36524))
	c = w
	goto g
h:
	y = base.I32_div_u_s(d, int32(1461))
	h = y
	goto i
j:
	A = base.I32_div_u_s(e, int32(365))
	f = A
	goto k
l:
	r = f*65171 + e + 1
	goto m
}
func Fn9585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, q, e, i, j, f, k, l, r, s, n, t, c, o, p int32
	var u, g int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == q {
		goto d
	}
e:
	m.StepsLeft = b - 1
	c = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(u+p<<2))) = c
	g = c
a:
	m.StepsLeft = b
	return g
d:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		g = h
		goto a
	}
	i = e << 2
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		g = h
		goto a
	}
	f = j
k:
	if d <= 0 {
		goto b
	}
	if uint32(d) < uint32(e) {
		goto l
	}
	k = e
m:
	l = k << 2
	if l == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
h:
	e = 32
	goto i
j:
	f = 25542640
	goto k
l:
	k = d
	goto m
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	goto g
}
func Fn9620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, s, d, i, j, A, B, C, c, t, k, l, D, E, F, e int32
	var f, u, n, g, v, o, G, H, I, p, q, J, K, L, r, w int32
	var x, h, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
		s = l0 + 16
		d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		i = d - 1
		j = *(*int32)(unsafe.Add(a, uint32(s+i<<2)))
		if j != 0 {
			A = *(*int32)(unsafe.Add(a, uint32(j)))
			B = *(*int32)(unsafe.Add(a, uint32(A)+16))
			m.StepsLeft = b - 1
			C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, j, l1)
			a = m.M
			b = m.StepsLeft
			c = C
		} else {
			c = l1
		}
		if d < 2 {
			h = c
		} else {
			if i&1 == 0 {
				e = c
				f = i
			} else {
				t = 2
				k = d - t
				l = *(*int32)(unsafe.Add(a, uint32(s+k<<(uint(t)%32))))
				if l == 0 {
					e = c
					f = k
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(l)))
					E = *(*int32)(unsafe.Add(a, uint32(D)+16))
					m.StepsLeft = b - 1
					F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l, c-1)
					a = m.M
					b = m.StepsLeft
					e = F
					f = k
				}
			}
			if d == 2 {
				h = e
			} else {
				u = 2
				n = e
				g = f<<(uint(u)%32) + l0 + 12
				v = f + u
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					o = *(*int32)(unsafe.Add(a, uint32(g)))
					if o != 0 {
						G = *(*int32)(unsafe.Add(a, uint32(o)))
						H = *(*int32)(unsafe.Add(a, uint32(G)+16))
						m.StepsLeft = b - 1
						I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, o, n-1)
						a = m.M
						b = m.StepsLeft
						p = I
					} else {
						p = n
					}
					q = *(*int32)(unsafe.Add(a, uint32(g-4)))
					if q != 0 {
						J = *(*int32)(unsafe.Add(a, uint32(q)))
						K = *(*int32)(unsafe.Add(a, uint32(J)+16))
						m.StepsLeft = b - 1
						L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, q, p-1)
						a = m.M
						b = m.StepsLeft
						r = L
					} else {
						r = p
					}
					w = 2
					x = v - w
					if w < x {
						n = r
						g = g - 8
						v = x
						continue
					}
					break
					break
				}
				h = r
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		y = h
	} else {
		y = l1
	}
	m.StepsLeft = b
	return y
}
func Fn9637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, al, J, K, w, d, x, L, y, am, f, an, ao, e, j int32
	var g, N, ap, k, O, aq, ar, P, as, Q, R, z, l, at, S, T int32
	var U, V, W, n, o, X, p, au, Y, q, av, Z, A, aa, aw, ax int32
	var ab, ac, ad, ay, az, ae, r, s, B, C, D, af, ag, E, F, G int32
	var t, ah, H, I, u, aA, ai, aj, h, aB, ak, v int32
	_ = aA
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if J < 0 {
		goto g
	}
	K = J >> 5
h:
	if K == 0 {
		goto i
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + -51
	d = i + -60
	x = i + -4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	y = base.I32_extend16_s(L)
	if L&17 != 0 {
		f = w
		goto c
	}
	if y&2 != 0 {
		f = l0 + 6
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = am
c:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y < 0 {
		goto j
	}
	e = y >> 5
k:
	j = f
	g = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g < 0 {
		goto m
	}
	if g == 0 {
		goto d
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	k = ap
	O = g - 1
n:
	if uint32(k&65535) <= 127 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = 26
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < az {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 7
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r <= s {
		goto t
	}
	B = int32(uint32(r+s) >> 1)
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[90])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(D == 0)|base.B2i32(D != af) != 0 {
		H = D
		I = af
		goto e
	}
	ag = 1
	E = ae + ag
	F = C + ag
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if t == 0 {
		H = t
		I = G
		goto e
	}
	ah = 1
	if t == G {
		E = E + ah
		F = F + ah
		goto u
	}
	H = t
	I = G
e:
	u = H - I
	aA = base.B2i32(0 < u)
	if 0 < u {
		goto v
	}
	ai = B
w:
	if 0 < u {
		goto x
	}
	aj = s
y:
	if u != 0 {
		r = ai
		s = aj
		goto s
	}
	h = C
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB == 0 {
		v = h
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 25542640 {
		v = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	v = h
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return v
g:
	K = al
	goto h
i:
	v = 8637602
	goto b
a:
	goto q
j:
	e = ao
	goto k
d:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+52))
	P = 0
	m.StepsLeft = b - 1
	as = Fn8438(m, d, e+ar+1, P, x)
	a = m.M
	b = m.StepsLeft
	if as == P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+52))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < e {
		goto z
	}
	ab = R
	ac = Q
A:
	ad = ac + e
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ad
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ab))) = uint8(ay)
	goto a
m:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if N != 0 {
		k = N
		O = g
		goto n
	}
	goto d
o:
	aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(aq)>>(uint(k)%32))&1 != 0 {
		j = j + 2
		g = O
		goto l
	}
	goto p
z:
	z = Q + R
	if e&1 != 0 {
		goto B
	}
	U = z
	V = f
	W = e
C:
	if e != 1 {
		goto D
	}
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ab = aw
	ac = ax
	goto A
B:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(l) <= 127 {
		goto F
	}
G:
	S = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(S)
	T = 1
	U = z + T
	V = f + 2
	W = e - T
	goto C
F:
	at = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(at)>>(uint(l)%32))&1 != 0 {
		S = l
		goto H
	}
	goto G
D:
	n = U
	o = V
	X = W + 2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(p) <= 127 {
		goto J
	}
K:
	Y = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(q) <= 127 {
		goto M
	}
N:
	Z = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Z)
	A = 2
	aa = X - A
	if A < aa {
		n = n + A
		o = o + 4
		X = aa
		goto I
	}
	goto E
J:
	au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(au)>>(uint(p)%32))&1 != 0 {
		Y = p
		goto L
	}
	goto K
M:
	av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[88])))
	if int32(uint32(av)>>(uint(q)%32))&1 != 0 {
		Z = q
		goto O
	}
	goto N
r:
	h = 8637602
	goto f
t:
	h = 8637602
	goto f
v:
	ai = r
	goto w
x:
	aj = B + 1
	goto y
}
func Fn9781(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, k, e, f, l, g, n, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25887356
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if j == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+400)) = d
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25882208
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+344)))
	if k == 1 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+344)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879664
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if l == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n != 1 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		if i == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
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
func Fn9873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, i, f, g, e, j, h, k, l, n, o, q, r int32
	p = l1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if c != 0 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a
	return r
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	i = d + 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if d < f {
		goto d
	}
	g = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = g << 1
	if e <= i {
		g = e
		goto e
	}
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn1061(m, g<<2)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto g
	}
	h = j
h:
	if d <= 0 {
		goto a
	}
	k = d << 1
	if k == 0 {
		goto a
	}
	l = 1
	base.MemoryCopy(m, h+(e-d)<<(uint(l)%32), c+(f-d)<<(uint(l)%32), k)
a:
	if c != 25542640 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = h
	n = h
	o = e
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = i
	*(*uint16)(unsafe.Add(b, uint32(n+(o-i)<<1))) = uint16(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a
	return q
g:
	if c != 25542640 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+84)) = 0
	goto c
d:
	n = c
	o = f
	goto k
f:
	h = 25542640
	goto h
i:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto j
l:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn9882(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, d, x, c, e, n, o, p, f, q, r, y, g, s int32
	var z, h, t, A, u, B, i, v, C, w int32
	j = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j < k {
		l = k
		d = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = *(*int32)(unsafe.Add(b, uint32(x+d<<2)))
			if c != 0 {
				e = *(*int32)(unsafe.Add(b, uint32(c)+60))
				n = 0
				if base.B2i32(e == n)|base.B2i32(e == 25542640) == n {
					m.StepsLeft = a - 1
					Fn1062(m, e)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				o = *(*int32)(unsafe.Add(b, uint32(c)+12))
				if 0 < o {
					p = 0
					f = p
					q = o
					r = p
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						y = *(*int32)(unsafe.Add(b, uint32(c)+16))
						g = *(*int32)(unsafe.Add(b, uint32(y+f)))
						s = 0
						if base.B2i32(g == s)|base.B2i32(g == 25542640) == s {
							m.StepsLeft = a - 1
							Fn1062(m, g)
							b = m.M
							a = m.StepsLeft
							z = *(*int32)(unsafe.Add(b, uint32(c)+12))
							h = z
						} else {
							h = q
						}
						t = r + 1
						if t < h {
							f = f + 4
							q = h
							r = t
							continue
						}
						break
						break
					}
				} else {
				}
				A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
				if A == 0 {
				} else {
					u = *(*int32)(unsafe.Add(b, uint32(c)+16))
					if u == 25542640 {
					} else {
						m.StepsLeft = a - 1
						Fn1062(m, u)
						b = m.M
						a = m.StepsLeft
					}
				}
				if c != 25542640 {
					m.StepsLeft = a - 1
					Fn1062(m, c)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				B = *(*int32)(unsafe.Add(b, uint32(l0)))
				i = B
			} else {
				i = l
			}
			v = d + 1
			if v < i {
				l = i
				d = v
				continue
			}
			break
			break
		}
	} else {
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if C == 0 {
	} else {
		w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if w == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, w)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return
}
func Fn9888(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, f, t, u, T, c, g, h, v, i, w, x, U, j, y int32
	var V, k, z, W, A, X, Y, B, Z, C, aa, D, E, F, l, G int32
	var H, ab, d, ac, n, I, ad, J, ae, o, K, af, L, N, O, p int32
	var P, Q, ag, q, ah, ai, aj, r, R, ak, S int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25891228
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e < s {
		f = e
		t = s
		u = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			c = *(*int32)(unsafe.Add(a, uint32(T+f)))
			if c != 0 {
				g = 0
				h = *(*int32)(unsafe.Add(a, uint32(c)+228))
				if base.B2i32(h == g)|base.B2i32(h == 25542640) == g {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				v = *(*int32)(unsafe.Add(a, uint32(c)+180))
				if 0 < v {
					i = 0
					w = v
					x = g
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						U = *(*int32)(unsafe.Add(a, uint32(c)+184))
						j = *(*int32)(unsafe.Add(a, uint32(U+i)))
						y = 0
						if base.B2i32(j == y)|base.B2i32(j == 25542640) == y {
							m.StepsLeft = b - 1
							Fn1062(m, j)
							a = m.M
							b = m.StepsLeft
							V = *(*int32)(unsafe.Add(a, uint32(c)+180))
							k = V
						} else {
							k = w
						}
						z = x + 1
						if z < k {
							i = i + 4
							w = k
							x = z
							continue
						}
						break
						break
					}
				} else {
				}
				W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
				if W == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(c)+184))
					if A == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, A)
						a = m.M
						b = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25837860
				X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
				if X&4 == 0 {
				} else {
					Y = *(*int32)(unsafe.Add(a, uint32(c)+128))
					B = Y - 4
					Z = *(*int32)(unsafe.Add(a, uint32(B)))
					C = Z - 1
					*(*int32)(unsafe.Add(a, uint32(B))) = C
					if C != 0 {
					} else {
						aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
						D = aa - 4
						if D == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, D)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				m.StepsLeft = b - 1
				Fn9882(m, c+56)
				a = m.M
				b = m.StepsLeft
				E = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if 0 < E {
					F = 0
					l = F
					G = E
					H = F
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
						d = *(*int32)(unsafe.Add(a, uint32(ab+l)))
						if d != 0 {
							m.StepsLeft = b - 1
							Fn9883(m, d+8)
							a = m.M
							b = m.StepsLeft
							if d != 25542640 {
								m.StepsLeft = b - 1
								Fn1062(m, d)
								a = m.M
								b = m.StepsLeft
							} else {
							}
							ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
							n = ac
						} else {
							n = G
						}
						I = H + 1
						if I < n {
							l = l + 4
							G = n
							H = I
							continue
						}
						break
						break
					}
				} else {
				}
				ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
				if ad == 0 {
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if J == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, J)
						a = m.M
						b = m.StepsLeft
					}
				}
				if c != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				o = ae
			} else {
				o = t
			}
			K = u + 1
			if K < o {
				f = f + 4
				t = o
				u = K
				continue
			}
			break
			break
		}
	} else {
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if af == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if L == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, L)
			a = m.M
			b = m.StepsLeft
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < N {
		O = 0
		p = O
		P = O
		Q = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			q = *(*int32)(unsafe.Add(a, uint32(ag+p)))
			if q != 0 {
				ah = *(*int32)(unsafe.Add(a, uint32(q)))
				ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
				m.StepsLeft = b - 1
				m.T0[ai].(func(*base.Module, int32))(m, q)
				a = m.M
				b = m.StepsLeft
				aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				r = aj
			} else {
				r = Q
			}
			R = P + 1
			if R < r {
				p = p + 4
				P = R
				Q = r
				continue
			}
			break
			break
		}
	} else {
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if S == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, S)
			a = m.M
			b = m.StepsLeft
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
func Fn9922(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, d, u, v, e, w, x, f, y, z, l, n, g, o int32
	var p, A, h, B, C, D, i, q, E, j, r int32
	var k int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		t = *(*int32)(unsafe.Add(a, uint32(s)+4))
		m.StepsLeft = b - 1
		m.T0[t].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+4))
		m.StepsLeft = b - 1
		m.T0[v].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		x = *(*int32)(unsafe.Add(a, uint32(w)+4))
		m.StepsLeft = b - 1
		m.T0[x].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		z = *(*int32)(unsafe.Add(a, uint32(y)+4))
		m.StepsLeft = b - 1
		m.T0[z].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if l == 0 {
	} else {
		n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
		if 0 < n {
			g = 0
			o = n
			p = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				A = *(*int32)(unsafe.Add(a, uint32(l0)+136))
				h = *(*int32)(unsafe.Add(a, uint32(A+g)))
				if h != 0 {
					B = *(*int32)(unsafe.Add(a, uint32(h)))
					C = *(*int32)(unsafe.Add(a, uint32(B)+4))
					m.StepsLeft = b - 1
					m.T0[C].(func(*base.Module, int32))(m, h)
					a = m.M
					b = m.StepsLeft
					D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+140)))
					i = D
				} else {
					i = o
				}
				q = p + 1
				if q < base.I32_extend16_s(i) {
					g = g + 4
					o = i
					p = q
					continue
				}
				break
				break
			}
			E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			j = E
		} else {
			j = l
		}
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(r)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = k
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(r)
	m.StepsLeft = b
	return
}
func Fn9925(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, g, k, l, n, o, p, q, d, r, s, t, h, i int32
	var u int32
	var v, w, e int64
	var x float64
	_ = k
	m.StepsLeft = c - 1
	b = Fn1061(m, 160)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
	} else {
		j = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(j)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b))) = 25906288
		f = 4
		g = 0
		m.StepsLeft = c - 1
		k = Fn8750(m, b+f, l0+f, g)
		a = m.M
		c = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
		*(*int32)(unsafe.Add(a, uint32(b))) = 25891840
		if l0 == b {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
			*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
			n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
			v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
			*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(o)
			p = *(*int32)(unsafe.Add(a, uint32(l0)+70))
			*(*int32)(unsafe.Add(a, uint32(b)+70)) = p
			q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
			*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(q)
			w = *(*int64)(unsafe.Add(a, uint32(l0)+92))
			*(*int64)(unsafe.Add(a, uint32(b)+92)) = w
			d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			if d != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				s = *(*int32)(unsafe.Add(a, uint32(r)+48))
				m.StepsLeft = c - 1
				t = m.T0[s].(func(*base.Module, int32) int32)(m, d)
				a = m.M
				c = m.StepsLeft
				h = t
			} else {
				h = 0
			}
			*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
			i = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(i)
			e = 0
			*(*int64)(unsafe.Add(a, uint32(b)+132)) = e
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
			*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(i)
			u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
			x = *(*float64)(unsafe.Add(a, uint32(l0)+104))
			*(*float64)(unsafe.Add(a, uint32(b)+104)) = x
		}
	}
	m.StepsLeft = c
	return b
}
func Fn9948(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, g, l, d, h, n, o, i, e, p, q, r, s int32
	var f int64
	_, _, _ = o, p, r
	j = m.G0
	c = j - 160
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if k == 0 {
		g = 1
		*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(g)
		*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(g)
		f = 0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(l)
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967321
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808120
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808064
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4785074604081152
		d = -156
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = c + 8
			n = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
			m.StepsLeft = b - 1
			o = Fn8669(m, h, n)
			a = m.M
			b = m.StepsLeft
			i = d + 2
			if i != 0 {
				d = i
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		e = Fn1061(m, 152)
		a = m.M
		b = m.StepsLeft
		if e != 0 {
			m.StepsLeft = b - 1
			p = Fn8671(m, e, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		q = Fn8705(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[94])) = 1363
		*(*int32)(unsafe.Add(a, _consts[95])) = q
		*(*int32)(unsafe.Add(a, _consts[96])) = 5798
		m.StepsLeft = b - 1
		r = Fn8674(m, c+8)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	m.G0 = c + 160
	m.StepsLeft = b
	return s
}
func Fn10007(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, e, g, c, h, j, k, l, n, i, v, o, w, x, p int32
	var q, r, s, y, t, z, f int32
	d = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 == d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	if uint32(g-536870912) < 3758096385 {
		goto b
	}
	h = g
c:
	m.StepsLeft = b - 1
	j = Fn1061(m, h<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		goto d
	}
	t = 25857440
e:
	z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	f = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	h = 8
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if g <= 0 {
		goto f
	}
	k = 0
	l = k
	n = k
	i = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(v+i)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	p = m.T0[x].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto h
	}
	q = 7
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	m.StepsLeft = b - 1
	Fn8933(m, c, p, e+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < r {
		goto j
	}
	s = n + 1
	if g != s {
		l = r
		n = s
		i = i + 4
		goto g
	}
	f = c
	goto a
f:
	f = c
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	t = y
	goto e
h:
	q = l
	goto i
}
func Fn10301(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, l, f, d, n, e, o, g, p, h, q, i, r, j, s, k int32
	var t, b int32
	a = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = int32(*(*int16)(unsafe.Add(c, uint32(l0)+12)))
	if f < a {
		d = l
	} else {
		d = f >> 5
	}
	if uint32(d) <= uint32(l1) {
		b = a
	} else {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+24))
		if f&2 != 0 {
			e = l0 + 14
		} else {
			e = n
		}
		o = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if o&65503 != 83 {
			b = a
		} else {
			g = l1 + 1
			if uint32(d) <= uint32(g) {
				b = a
			} else {
				p = int32(*(*uint16)(unsafe.Add(c, uint32(e+g<<1))))
				if p&65503 != 69 {
					b = a
				} else {
					h = l1 + 2
					if uint32(d) <= uint32(h) {
						b = a
					} else {
						q = int32(*(*uint16)(unsafe.Add(c, uint32(e+h<<1))))
						if q&65503 != 76 {
							b = a
						} else {
							i = l1 + 3
							if uint32(d) <= uint32(i) {
								b = a
							} else {
								r = int32(*(*uint16)(unsafe.Add(c, uint32(e+i<<1))))
								if r&65503 != 69 {
									b = a
								} else {
									j = l1 + 4
									if uint32(d) <= uint32(j) {
										b = a
									} else {
										s = int32(*(*uint16)(unsafe.Add(c, uint32(e+j<<1))))
										if s&65503 != 67 {
											b = a
										} else {
											k = l1 + 5
											if uint32(d) <= uint32(k) {
												b = a
											} else {
												t = int32(*(*uint16)(unsafe.Add(c, uint32(e+k<<1))))
												b = base.B2i32(t&65503 == 84)
											}
										}
									}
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
func Fn10442(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, d, e, i, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w int32
	var x, g int64
	_ = j
	m.StepsLeft = c - 1
	b = Fn1061(m, 136)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
	} else {
		h = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(h)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(b))) = 25906288
		d = 4
		e = l0 + d
		m.StepsLeft = c - 1
		i = Fn8750(m, b+d, e, 0)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = 25903012
		if l0 == b {
		} else {
			f = 0
			m.StepsLeft = c - 1
			j = Fn8750(m, i, e, f)
			a = m.M
			c = m.StepsLeft
			k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
			*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(l)
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+69)))
			*(*uint16)(unsafe.Add(a, uint32(b)+69)) = uint16(n)
			x = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
			o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
			p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
			*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(p)
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
			*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(q)
			r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
			s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
			t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
			*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(f)
			g = 0
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
			u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
			v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(w)
		}
	}
	m.StepsLeft = c
	return b
}
func Fn10479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, h, L, o, d, N, v, w, x, O, P, g, p, y, Q int32
	var q, R, z, i, A, S, r, T, j, U, V, k, s, B, l, t int32
	var e, W, u, f, X, C, D, E, Y, F, G, Z, n, aa, ab, H int32
	var ac, I, ad, J int32
	_, _, _ = O, Y, Z
	K = m.G0
	c = K - 80
	m.G0 = c
	if base.B2i32(l1 < 0)|base.B2i32(l3 <= l1) != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	g = c + 8
	p = 1
	m.StepsLeft = b - 1
	Fn8545(m, g, l4, p, p, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2 + l1<<6
	y = c + 76
	Q = m.G0
	q = Q - 16
	m.G0 = q
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < R {
		goto b
	}
	if base.B2i32(y == 0)&1|0 != 0 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	i = base.I32_extend16_s(z)
	A = z & 17
	if A != 0 {
		r = 0
		goto d
	}
	if i&2 != 0 {
		r = c + 18
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i < 0 {
		goto h
	}
	j = i >> 5
i:
	if j != 0 {
		goto j
	}
k:
	if A != 0 {
		k = 0
		goto e
	}
	if i&2 != 0 {
		k = c + 18
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	k = V
e:
	if j < 2 {
		goto b
	}
	s = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	l = s + B
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k+s<<(uint(B)%32)))))
	if uint32(t) <= 255 {
		goto m
	}
	F = k + l<<1
	G = t - 256
	m.StepsLeft = b - 1
	Z = Fn8749(m, l0, F, 0, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	n = G + l
f:
	if n < j {
		s = n
		goto l
	}
b:
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&4 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	H = ab - 4
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ac - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = ad - 4
	if J == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	h = l2 + l1<<6
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if o < 0 {
		goto n
	}
	d = o >> 5
o:
	if d == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto p
	}
	v = N
q:
	w = 0
	if w < d {
		goto r
	}
	x = w
s:
	m.StepsLeft = b - 1
	O = Fn8749(m, l0, v, d>>31&d, x)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	d = L
	goto o
p:
	v = h + 6
	goto q
r:
	x = d
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto b
h:
	j = T
	goto i
j:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(p) < uint32(U) {
		goto c
	}
	goto k
m:
	e = *(*int32)(unsafe.Add(a, uint32(y+t<<2)))
	if base.B2i32(e == 0)|base.B2i32(e == l0) != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if u < 0 {
		goto t
	}
	f = u >> 5
u:
	if f == 0 {
		n = l
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u&2 != 0 {
		goto v
	}
	C = X
w:
	D = 0
	if D < f {
		goto x
	}
	E = D
y:
	m.StepsLeft = b - 1
	Y = Fn8749(m, l0, C, f>>31&f, E)
	a = m.M
	b = m.StepsLeft
	n = l
	goto f
t:
	f = W
	goto u
v:
	C = e + 6
	goto w
x:
	E = f
	goto y
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, c, g, o, p, d, q, i, r, s, t, u, j, v, k int32
	var w, l, h, f, x, y, z, A int32
	e = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn899(m, l4, 25896052, 25895488, e)
	a = m.M
	b = m.StepsLeft
	if l3|base.B2i32(g == e) == e {
		goto c
	}
	h = l4
	f = e
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, h, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25904500
	q = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(q)
	i = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+184))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if t&4 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = u - 4
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = w - 4
	if l == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25904500
	h = d
	f = d
	goto d
}
func Fn10680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, e, f, d, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, g, C, D, h, E, i, F, j int32
	_, _, _ = s, x, B
	k = m.G0
	c = k + -64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < l {
	} else {
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		if uint32(n) < 32 {
		} else {
			o = 2
			*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
			*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
			if l3 <= 0 {
			} else {
				e = l2
				f = l3
				d = l5
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					q = *(*int32)(unsafe.Add(a, uint32(l0)))
					r = *(*int32)(unsafe.Add(a, uint32(q)+40))
					m.StepsLeft = b - 1
					s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, p, d)
					a = m.M
					b = m.StepsLeft
					t = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
					if uint32(t) <= 31 {
						u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
						if uint32(u) <= 31 {
							v = *(*int32)(unsafe.Add(a, uint32(l0)))
							w = *(*int32)(unsafe.Add(a, uint32(v)+28))
							m.StepsLeft = b - 1
							x = m.T0[w].(func(*base.Module, int32, int32, float64, int32) int32)(m, l0, l1, l4, c)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						y = *(*int32)(unsafe.Add(a, uint32(e)))
						z = *(*int32)(unsafe.Add(a, uint32(l0)))
						A = *(*int32)(unsafe.Add(a, uint32(z)+36))
						m.StepsLeft = b - 1
						B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, y, d)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					g = f - 1
					if g != 0 {
						e = e + 4
						f = g
						d = d - -64
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
				C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
				if C&4 == 0 {
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(c)+16))
					h = D - 4
					E = *(*int32)(unsafe.Add(a, uint32(h)))
					i = E - 1
					*(*int32)(unsafe.Add(a, uint32(h))) = i
					if i != 0 {
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(c)+16))
						j = F - 4
						if j == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, j)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
			}
		}
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, q, d, g, e, h, r, s, i, t, j, u, k, v, w int32
	var l, x, y, n, o, p, z int32
	var A, B float64
	_ = z
	m.StepsLeft = b - 1
	c = Fn10820(m, l1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = q
	g = f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(l2, A) != 0 {
		goto d
	}
e:
	h = g - 1
	if h != 0 {
		d = d + 4
		g = h
		goto c
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if r&4 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	i = s - 4
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = u - 4
	if k == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
a:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
f:
	m.StepsLeft = b
	return l3
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if l&1 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = base.I32_extend16_s(l)
	if n < 0 {
		goto i
	}
	o = n >> 5
j:
	p = o
k:
	m.StepsLeft = b - 1
	z = Fn8759(m, l3, 0, p, w, 0, -1)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	if base.F64_gt(B, l2) != 0 {
		goto g
	}
	goto e
h:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(x)
	p = 0
	goto k
i:
	o = y
	goto j
}
func Fn10757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, f, i, j, k, l, n, o, p, q, r, d, e, s, g int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k-f)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j != n {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if o != p {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q != r {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if d != e {
		goto d
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if N != O {
		b = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	b = base.B2i32(P == Q)
a:
	return b
c:
	return 1
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 4
	t = *(*int32)(unsafe.Add(a, uint32(s-g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v-g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if u != x {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y != z {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != B {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != D {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E != F {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != H {
		b = c
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I != J {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	L = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if K != L {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, I, J, K, e, L, N, O, p, P, Q, c, R, f, q, S int32
	var g, r, s, t, h, u, v, i, d, j, k, w, x, l, y, z int32
	var A, B, C, D, T, E, F, G, n, U, H int32
	o = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O == 30 {
		goto b
	}
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	if c != 0 {
		goto d
	}
	f = o
e:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = S
	r = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		goto g
	}
	h = 8637602
h:
	if f == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == 0 {
		goto j
	}
	v = 1
	i = h + v
	d = c
	j = f - v
	k = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(j == w)|(base.B2i32(k != x)|base.B2i32(x == w)) != 0 {
		A = d
		B = k
		goto l
	}
	l = 1
	y = d + l
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		i = i + l
		d = y
		j = j - l
		k = z
		goto k
	}
	A = y
	B = 0
l:
	C = A
	D = B
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = D - T
n:
	if E != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if G != 0 {
		goto p
	}
	n = 8637602
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b - 1
	U = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	R = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	f = R
	goto e
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.StepsLeft = b
	return
g:
	h = t
	goto h
i:
	E = 0
	goto n
j:
	C = c
	D = 0
	goto m
o:
	F = r - 1
	if F != 0 {
		g = g + 4
		r = F
		goto f
	}
	goto c
p:
	n = G
	goto q
}
func Fn10817(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, g, h, c, l, n, i, d, o, p, e, q, r, j int32
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	if f != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[98])) = 0
	} else {
	}
	k = 0
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(k)
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, g)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[100])) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, h)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[102])) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, _consts[103]))
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+4))
		m.StepsLeft = b - 1
		m.T0[n].(func(*base.Module, int32))(m, c)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	*(*int32)(unsafe.Add(a, _consts[103])) = i
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		m.StepsLeft = b - 1
		m.T0[p].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		m.StepsLeft = b - 1
		m.T0[r].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = 0
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(j)
	*(*int32)(unsafe.Add(a, _consts[106])) = j
	m.StepsLeft = b
	return 1
}
func Fn10908(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, e, d, f, k, h, l, b, i int32
	var c, n, o, p, q, r, s int64
	g = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	d = e + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	if base.B2i32(f < g)|base.B2i32(f&2147483646 == 2) != 0 {
		h = 28
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = k&-2147483648 | f
		h = 0
	}
	if h == 0 {
		l = m.G0
		b = l - 48
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		n = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		o = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		p = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		q = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		r = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		s = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = s
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i & 2147483647
			if 0 <= i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = -1
			}
		}
		m.G0 = e + 16
		return l0
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, f, k, c, b, e, l, n, o, p, q, r, h, s, i, t int32
	var u, v, w, g int32
	_ = w
	j = l2
	f = 0
	k = m.G0
	c = k - 48
	m.G0 = c
	m.StepsLeft = d - 1
	b = Fn1061(m, 160)
	a = m.M
	d = m.StepsLeft
	if b == f {
		g = f
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
		*(*int32)(unsafe.Add(a, uint32(b))) = 25493436
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
		*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
		o = 258
		*(*uint16)(unsafe.Add(a, uint32(c)+37)) = uint16(o)
		p = 7
		*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
		q = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = b + 8
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25493308
		m.StepsLeft = d - 1
		Fn3799(m, c+12, l3|l)
		a = m.M
		d = m.StepsLeft
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		h = *(*int32)(unsafe.Add(a, uint32(b)+152))
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if uint32(h) < uint32(s) {
			i = r + h<<4
		} else {
			i = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
		t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
		if t != 0 {
			g = b
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			m.StepsLeft = d - 1
			w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
			a = m.M
			d = m.StepsLeft
			m.StepsLeft = d - 1
			Fn1062(m, b)
			a = m.M
			d = m.StepsLeft
			g = f
		}
	}
	m.G0 = c + 48
	m.StepsLeft = d
	return g
}
func Fn10931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, k, f, x, y, z, A, l, B, C, D, E, F, G, n int32
	var H, d, I, o, p, J, K, q, g, r, L, s, N, O, P, Q int32
	var e, t, u, h int32
	var i, v, j int64
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	k = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(i == -506806140923))
	if i&-4294967296 != -498216206336 {
		goto c
	}
	f = base.I32_wrap_i64(i)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 25524992 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if F&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, l0, 4031, l3, c+8)
	a = m.M
	b = m.StepsLeft
	h = G
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	n = c + 8
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 16
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	if v&-4294967296 == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 32
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	if l1 != 0 {
		goto h
	}
	l = 8637704
i:
	m.StepsLeft = b - 1
	B = Fn7472(m, l0, c+28, l, l4, l2)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	h = B
	goto d
h:
	l = k
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	r = Fn5683(m, l0, p, d+28)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	if t == u {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	p = base.I32_wrap_i64(v)
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(q == 25515568)|base.B2i32(q == 25515592) != 0 {
		goto j
	}
	goto g
k:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int64)(unsafe.Add(a, uint32(L-8)))
	if 18446743528248705024 <= uint64(j) {
		goto m
	}
	s = 0
n:
	switch s {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 10:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
	a = m.M
	b = m.StepsLeft
	goto l
q:
	e = 8477382
	goto a
r:
	e = 8534366
	goto a
s:
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	e = Q
	goto a
t:
	e = 8411591
	goto a
v:
	e = 8479425
	goto a
u:
	e = 8493787
	goto a
o:
	e = 8480040
	goto a
p:
	e = 8529440
	goto a
m:
	s = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto n
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, q, e, h, Q, R, S, r, s, t, i, f, u, v, j, w int32
	var x, y, z, A, T, B, C, U, D, V, k, l, W, X, Y, E int32
	var Z, c, aa, F, G, ab, ac, H, n, I, ad, J, ae, af, ag, ah int32
	var d, K, L, g int32
	var o, N, O, p int64
	P = m.G0
	q = 16
	e = P - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + q
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(o == -506806140923))
	if o&-4294967296 != -498216206336 {
		goto f
	}
	h = base.I32_wrap_i64(o)
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == l6 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn5044(m, l0, l4, l3, e+4)
	a = m.M
	b = m.StepsLeft
	g = Y
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = e + 4
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aa - 16
	O = *(*int64)(unsafe.Add(a, uint32(F)))
	if O&-4294967296 == -498216206336 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, F, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 32
	g = 0
	goto c
g:
	N = *(*int64)(unsafe.Add(a, uint32(h+l5)))
	if base.B2i32(N&240 == 0) == 0 {
		goto h
	}
	r = 0
	s = 2
	t = base.I32_wrap_i64(N) & 15 << (uint(s) % 32)
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	if uint32(f) <= uint32(s) {
		goto k
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = T + B
	C = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, C)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = U - B
	l = C
l:
	if l == 0 {
		g = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l) | -489626271744
	g = 1
	goto c
e:
	l = k
	goto l
b:
	m.StepsLeft = b - 1
	V = Fn5977(m, l0, i, f, r)
	a = m.M
	b = m.StepsLeft
	k = V
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if D != 0 {
		k = D
		goto e
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 1 {
		goto n
	}
	if base.I32_extend8_s(j) < 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	if w == 255 {
		goto b
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if x < 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))))
	if y == 255 {
		goto b
	}
	z = v + w<<8 + y<<2
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	k = A
	goto e
n:
	z = v + j<<2 + 16384
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	I = Fn5683(m, l0, G, c+28)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	if K == L {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	G = base.I32_wrap_i64(O)
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(H == 25515568)|base.B2i32(H == 25515592) != 0 {
		goto p
	}
	goto j
q:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	p = *(*int64)(unsafe.Add(a, uint32(ad-8)))
	if 18446743528248705024 <= uint64(p) {
		goto s
	}
	J = 0
t:
	switch J {
	case 0, 2:
		d = 8463970
		goto a
	default:
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto r
w:
	d = 8477382
	goto a
x:
	d = 8534366
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto a
z:
	d = 8411591
	goto a
B:
	d = 8479425
	goto a
A:
	d = 8493787
	goto a
u:
	d = 8480040
	goto a
v:
	d = 8529440
	goto a
s:
	J = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto t
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, f, o, p, q, r, g, c, h, s, i, d, t, j, k int32
	var x, u, v, w, l int32
	e = 1
	if l1 != e {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == l2 {
		j = e
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		i = g
		d = e
		goto b
	}
	if uint32(l6) < uint32(c) {
		goto e
	}
	h = 1
	s = c << (uint(l5) % 32)
	i = g
	d = c<<(uint(h)%32) | base.B2i32(uint32(l4) < uint32(h<<(uint(0-base.I32_clz(s-h))%32)-s))
b:
	m.StepsLeft = a - 1
	t = Fn1064(m, i, d<<(uint(l3)%32))
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	v = t
	w = d
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	l = 1
c:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a - 1
	k = Fn1061(m, j<<(uint(l3)%32))
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = x << (uint(l3) % 32)
	if u != 0 {
		goto i
	}
j:
	v = k
	w = j
	goto g
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = n + l1
	if base.B2i32(uint32(f) < uint32(n))|base.B2i32(uint32(l6) < uint32(f)) != 0 {
		l = 0
		goto c
	}
	o = 0
	p = (o - base.I32_clz(f<<(uint(l3)%32)-1)) & 31
	if uint32(p) < uint32(l3) {
		l = o
		goto c
	}
	q = int32(uint32(int32(1)<<(uint(p)%32)) >> (uint(l3) % 32))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r != l2 {
		i = r
		d = q
		goto b
	}
	j = q
	goto a
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, k, l2, u)
	goto j
}
func Fn11081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, d, f, C, D, o, E, F, G, g, H, I, J, K, L int32
	var h, N, O, P, p, Q, R, S, T, c, U, q, r, V, W, s int32
	var i, t, X, u, Y, Z, aa, ab, e, v, w, j, k, ac, ad, ae int32
	var l, x, y, z, n int64
	_, _, _ = F, I, ac
	A = l6
	B = m.G0
	d = B - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + 16
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(l == -506806140923))
	if l&-4294967296 != -498216206336 {
		goto c
	}
	h = base.I32_wrap_i64(l)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == l5 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if R&48 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	S = Fn5044(m, l0, l4, l3, d)
	a = m.M
	b = m.StepsLeft
	j = S
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	C = 8499071
	D = d + 12
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(o) {
		goto j
	}
k:
	F = 4
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	g = G + o*40
	H = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+4)), uint32(C))
	I = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(D))
	J = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+32)), uint32(J))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+24)), uint32(H))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	L = K + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(L))
	goto f
j:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
c:
	T = m.G0
	c = T - 32
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	q = U - 16
	z = *(*int64)(unsafe.Add(a, uint32(q)))
	if z&-4294967296 == -498216206336 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	i = Fn6416(m, l0, 1, q, 25355324)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	j = 0
	goto d
g:
	x = *(*int64)(unsafe.Add(a, uint32(h+48)))
	p = base.I32_wrap_i64(x)
	if p < 0 {
		goto n
	}
	y = x&4294967295 | -541165879296
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	j = 1
	goto d
n:
	y = base.I64_reinterpret_f64(base.F64_convert_i32_u(p))
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	t = Fn5683(m, l0, r, c+28)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if v == w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	r = base.I32_wrap_i64(z)
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(s == 25515568)|base.B2i32(s == 25515592) != 0 {
		goto p
	}
	goto m
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int64)(unsafe.Add(a, uint32(X-8)))
	if 18446743528248705024 <= uint64(n) {
		goto s
	}
	u = 0
t:
	switch u {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto u
	case 6:
		goto v
	case 8:
		goto w
	case 10:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto r
w:
	e = 8477382
	goto a
x:
	e = 8534366
	goto a
y:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto a
z:
	e = 8411591
	goto a
B:
	e = 8479425
	goto a
A:
	e = 8493787
	goto a
u:
	e = 8480040
	goto a
v:
	e = 8529440
	goto a
s:
	u = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto t
h:
	ac = 8
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	ae = ad - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(ae))
	goto i
}
func Fn11087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, f, j, o, g, c, e, p, h, q, r, s, t, u int32
	var v, w, x, y, k, z, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return l0
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto d
	}
	i = f
e:
	if i != 4 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	o = m.G1
	g = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if q == 0 {
		goto a
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(r)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if s == 1 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, w, c, y)
	a = m.M
	b = m.StepsLeft
a:
	k = g + 4
	if uint32(k) < uint32(f+j<<2) {
		g = k
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = z
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+68))
	v = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if u != v {
		goto a
	}
	goto j
f:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn11091(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, f, j, o, g, c, e, p, h, q, r, s, t, u int32
	var v, w, x, y, k, z, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto d
	}
	i = f
e:
	if i != 4 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	o = m.G1
	g = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	e = c & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	if q == 0 {
		goto a
	}
	r = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(r)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if s == 1 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, w, c, y)
	a = m.M
	b = m.StepsLeft
a:
	k = g + 4
	if uint32(k) < uint32(f+j<<2) {
		g = k
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = z
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+68))
	v = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if u != v {
		goto a
	}
	goto j
f:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn11126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, e, c, f, o, p, q, g, r, s, h, t, i, u, v int32
	var w, j, x, k, l, y, z, A int32
	d = l1
	n = l2
	e = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 1 {
		goto c
	}
	i = c + 2
	if i < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(u-c) <= 1 {
		goto d
	}
	j = i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = x + c
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(n)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(l) <= uint32(y) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
b:
	m.StepsLeft = b
	return 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+74)) = uint8(A)
	m.StepsLeft = b
	return 0
c:
	f = c + 1
	if f < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == o {
		goto f
	}
	g = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 231
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(s)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(h) <= uint32(t) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	p = Fn11124(m, e, 1, 128)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = q + 1
		goto g
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	v = Fn11124(m, e, 2, 128)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = w + 2
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn11147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, q, r, s, i, O, P, Q, R, t, u, j, S, v, T, U int32
	var V, W, k, c, w, d, x, y, X, z, Y, A, B, f, g, C int32
	var D, Z, aa, E, ab, ac, l, h, F, G, e, n, H, I, J, ad int32
	var o, ae, p, K, af, L, ag, ah int32
	_, _, _ = P, T, ae
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	q = int32(uint32(l1) >> 3)
	r = int32(1) << (uint(q) % 32)
	s = l1&-1048576 | 64
	i = s + int32(uint32(l1)>>6)&16380 - 256
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if r&O != 0 {
		goto a
	}
	if N == 2 {
		goto c
	}
	t = 1
	u = q&131071 + t
	j = s + int32(uint32(u)>>3)&32764 - 256
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	v = t << (uint(u) % 32)
	if S&v != 0 {
		goto a
	}
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	V = int32(int64(U) | int64(v))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(V))
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(W) < uint32(k+1) {
		goto e
	}
	E = k
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(ab+E<<2))) = l1 | l2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac + 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	R = int32(int64(Q) | int64(r))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(R))
	goto d
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = h + 5352
	m.StepsLeft = b - 1
	G = Fn1044(m, F)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto h
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(ag+40))) = G
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0 + 36
	w = 1
	d = w << (uint(0-base.I32_clz(k)) % 32)
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == x {
		f = d
		g = w
		goto b
	}
	y = 0
	if 1073741823 < uint32(d) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn1064(m, X, d<<2)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(A) {
		goto k
	}
	B = d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	f = d
	g = 1
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = f - C
	if D != 0 {
		goto m
	}
n:
	if g == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = aa
	goto f
i:
	f = x
	g = y
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Y
	g = y
	goto b
k:
	B = A
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, Z+C<<2, int32(159), D)
	goto n
o:
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah+40))) = L
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1 & -4096
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n&2 == 0 {
		goto p
	}
	o = n
q:
	ae = base.B2i32(l == 2)
	if l == 2 {
		goto r
	}
	p = 8
s:
	if o&p == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	L = Fn1046(m, F)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto o
	}
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	I = n | 2
	if H != 0 {
		goto v
	}
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+3456)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = ad
	goto q
v:
	J = int32(uint32(H)>>8)&16777200 | I&15
	goto w
r:
	p = 4
	goto s
t:
	if l == 2 {
		goto x
	}
	K = -9
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o&K | p
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3460)) = uint8(af)
	goto u
x:
	K = -5
	goto y
}
func Fn11171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, e, n, o, p, f, q, r, g, s, t, d, u, v int32
	var w, h, x, y, z, A, B, i, C, D, E, j, F, G, H int32
	k = l2
	l = l3
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == n {
		goto a
	}
	f = e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(l)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == d {
		goto d
	}
	h = d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == C {
		goto g
	}
	j = i
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(k)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	m.StepsLeft = b
	return
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = t
	goto c
a:
	m.StepsLeft = b - 1
	o = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
	goto b
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	goto f
d:
	m.StepsLeft = b - 1
	v = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = w
	goto e
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = E
	goto h
}
func Fn11172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, c, f, p, q, r, g, s, t, h, u, v, d, w int32
	var x, y, i, z, A, j, B, C, e, D, E, F, G, k, H, I int32
	var J int32
	l = l1
	n = l2
	o = l3
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	g = f
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(o)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	d = h
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == d {
		goto d
	}
	i = d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(n)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	e = j
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == e {
		goto g
	}
	k = e
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+H))) = uint8(l)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + 1
	m.StepsLeft = b
	return
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = v
	goto c
a:
	m.StepsLeft = b - 1
	q = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = r
	goto b
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto f
d:
	m.StepsLeft = b - 1
	x = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = y
	goto e
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	F = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = G
	goto h
}
func Fn11173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, e, o, p, q, f, r, s, g, t, u, d, v, w int32
	var x, h, y, i, z, A, B, j, C, D, E, k, F, G, H int32
	l = l3
	n = l4
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == o {
		goto a
	}
	f = e
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(n)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	d = g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == d {
		goto d
	}
	h = d
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(i)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + i
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == C {
		goto g
	}
	k = j
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(l)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	m.StepsLeft = b
	return
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = u
	goto c
a:
	m.StepsLeft = b - 1
	p = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = q
	goto b
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	goto f
d:
	m.StepsLeft = b - 1
	w = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = x
	goto e
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = E
	goto h
}
func Fn11190(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, l, f, s, t, n, g, h, o, u, v, w, x, y, z, p int32
	var A, B, d, q, C, D, E, F, G, i, r, H, I, J, j, K int32
	var L, N, e, k, O int32
	_, _ = B, K
	*(*int64)(unsafe.Add(a, uint32(l0+l6))) = base.I64_extend_i32_u(l1) | l5
	b = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l != l0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l3) <= uint32(f) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n = t + f
	if uint32(n) < uint32(l4) {
		goto b
	}
	g = n
e:
	if uint32(l4) <= uint32(f) {
		goto f
	}
	h = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	if uint32(g) <= uint32(l3) {
		goto h
	}
	o = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o - h
	m.StepsLeft = c
	return
j:
	N = m.G0
	e = N - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	k = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, k, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	Fn973(m, O, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if v != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(x) < uint32(y) {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if z == 0 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	q = *(*int32)(unsafe.Add(a, uint32(d)+144))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+968))
	if D == 3 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E != 99 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = G - 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(r) <= uint32(i) {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = I - -1048576
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	j = *(*int32)(unsafe.Add(a, uint32(J)+68))
	K = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(j)+1260)), base.Ui32(int32(1))))
	L = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+1276)), uint32(L))
	m.StepsLeft = c - 1
	Fn7353(m, j)
	a = m.M
	c = m.StepsLeft
c:
	goto a
d:
	if l3 != f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = s + l3
	goto e
f:
	h = l4
	goto g
h:
	o = l3
	goto i
k:
	m.StepsLeft = c - 1
	w = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if w == 0 {
		goto j
	}
	goto l
m:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(p)
	A = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+2284)), base.Ui32(p)))
	goto n
o:
	m.StepsLeft = c - 1
	Fn10874(m, i, r)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, c, q, i, r, s, g, d, e, j, t, k, l, n, u int32
	var v, w, x, y, z, A, h, o, B, C, D, E int32
	_, _, _ = w, A, E
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == f {
		goto a
	}
	i = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, c+4, l1, i, 8461967)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto a
	}
	if d != 1 {
		goto b
	}
	o = f
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2+g+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B & -4
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8511596)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = l3 + g
	j = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-4)))
	k = -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t & k
	l = c + 12
	n = 8511596
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l, n)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x & k
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l1, l, n)
	a = m.M
	b = m.StepsLeft
	h = j + 2
	if d&-2 != h {
		e = e + 8
		j = h
		goto d
	}
	if d&1 == 0 {
		goto a
	}
	o = h
	goto c
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, f, n, y, z, A, h, B, C, o, D, p, E, F int32
	var i, q, G, c, H, r, s, g, I, j, e, k, J, K, t, u int32
	var L, N, O, P, Q, R, l int32
	var v int64
	w = m.G0
	d = w - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	f = Fn6851(m, l0, l4, l3, d+12)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto d
	}
e:
	p = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(E)+796))
	if F != 0 {
		goto g
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8612353
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	if v == -1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))) = v + 1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+32))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto i
	}
	o = l2 + 24
j:
	m.StepsLeft = b - 1
	D = Fn3832(m, z, l1, o)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
i:
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	B = base.I32_rem_u_s(l2, h)
	C = base.I32_rem_u_s(h-B, h)
	o = h + l2 + C
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(l1)
	p = f
	goto f
g:
	i = d + 28
	q = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(H)+88))
	s = *(*int32)(unsafe.Add(a, uint32(r)+248))
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = q
	if s == q {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+1100))
	if 1 < I {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = j + 1
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1304)))
	if J != 0 {
		l = j
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+1100))
	if K == 4 {
		l = j
		goto c
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+1304)) = uint8(t)
	u = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+88))
	m.StepsLeft = b - 1
	Fn5501(m, N, e, c+u)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+1304)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(g)+160))
	l = R - t
c:
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = l
b:
	m.G0 = c + 16
	goto a
	goto a
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, i, D, E, f, p, F, c, q, r, s, t, G, l, H int32
	var u, I, J, v, K, w, x, L, e, N, y, O, P, z, g, n int32
	var A, j, k, Q, R, B, S, o, T, U, V, W int32
	var h int64
	C = m.G0
	d = C - 80
	m.G0 = d
	if l2 == 8 {
		goto d
	}
	i = 477
e:
	if l1 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= E {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+71)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	F = m.G0
	c = F - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d + 16
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 184
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = q + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r != 0 {
		goto g
	}
h:
	l = 1
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0+l<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = H
	u = c + 12
	I = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	J = Fn6541(m, u, i, 1, d+24, I)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if v != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn3107(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 128
	if J != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	x = 8637602
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, l0, l2, l3, x)
	a = m.M
	b = m.StepsLeft
	e = d + 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if N&4 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if y == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	P = O & 251
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(P)
c:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = z
	if g != 0 {
		goto n
	}
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if T&1 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
r:
	m.G0 = d + 80
	m.StepsLeft = b
	return
d:
	i = 478
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8618754
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn11038(m, l0, i, d, 1)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	s = 2
	t = *(*int32)(unsafe.Add(a, uint32(q)+568))
	if t == 0 {
		l = s
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+296))
	if G != t {
		l = s
		goto b
	}
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn3111(m, u, v, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		x = w
		goto m
	}
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 0 {
		goto s
	}
	o = n
t:
	if g+12 != o {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto o
s:
	j = n
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if k != 0 {
		goto x
	}
y:
	B = j + 4
	if uint32(B) < uint32(n+A<<2) {
		j = B
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	o = S
	goto t
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if Q&1 != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto A
u:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto v
p:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	W = V & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(W)
	goto q
}
